package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sort"
)

// chat.go: private and group chat, the chat list and the unread counts (#11).
// Private messages are allowed when one user follows the other; group messages
// need a membership. Old messages stay readable after an unfollow.

const maxChatBody = 2000

func init() {
	wsHandle("chat.send", chatSend)
	wsHandle("typing", chatTyping)
}

// chatMessage is one saved message, as the browser gets it.
type chatMessage struct {
	ID          int64       `json:"id"`
	Sender      userSummary `json:"sender"`
	RecipientID *int64      `json:"recipient_id"`
	GroupID     *int64      `json:"group_id"`
	Body        string      `json:"body"`
	EditedAt    *string     `json:"edited_at"`
	CreatedAt   string      `json:"created_at"`
}

// chatSummary is one row of GET /api/chats: a user or a group chat.
type chatSummary struct {
	Peer          *userSummary `json:"peer"`
	Group         *chatGroup   `json:"group"`
	LastMessageAt *string      `json:"last_message_at"`
	Unread        int64        `json:"unread"`
	sortKey       string
}

// chatGroup is the group part of a chat summary.
type chatGroup struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

// chatDeleted is the chat.deleted payload sent to every participant.
type chatDeleted struct {
	ID          int64  `json:"id"`
	SenderID    int64  `json:"sender_id"`
	RecipientID *int64 `json:"recipient_id"`
	GroupID     *int64 `json:"group_id"`
}

// chatSelect loads a message with its sender.
const chatSelect = `
	SELECT m.id, u.id, u.first_name, u.last_name, COALESCE(u.nickname, ''), COALESCE(u.avatar, ''),
		m.recipient_id, m.group_id, m.body,
		CASE WHEN m.edited_at IS NULL THEN NULL
			ELSE strftime('%Y-%m-%dT%H:%M:%SZ', m.edited_at) END,
		strftime('%Y-%m-%dT%H:%M:%SZ', m.created_at)
	FROM messages m JOIN users u ON u.id = m.sender_id`

func scanChatMessage(row rowScanner) (chatMessage, error) {
	var m chatMessage
	var recipientID, groupID sql.NullInt64
	var editedAt sql.NullString
	err := row.Scan(&m.ID, &m.Sender.ID, &m.Sender.FirstName, &m.Sender.LastName,
		&m.Sender.Nickname, &m.Sender.Avatar, &recipientID, &groupID, &m.Body,
		&editedAt, &m.CreatedAt)
	if err != nil {
		return m, err
	}
	if recipientID.Valid {
		m.RecipientID = &recipientID.Int64
	}
	if groupID.Valid {
		m.GroupID = &groupID.Int64
	}
	if editedAt.Valid {
		m.EditedAt = &editedAt.String
	}
	return m, nil
}

// chatMessageByID loads one message with its sender.
func chatMessageByID(ctx context.Context, id int64) (chatMessage, error) {
	return scanChatMessage(db.QueryRowContext(ctx, chatSelect+" WHERE m.id = ?", id))
}

// chatMessages runs a chatSelect query and returns the rows.
func chatMessages(ctx context.Context, query string, args ...any) ([]chatMessage, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := []chatMessage{}
	for rows.Next() {
		m, err := scanChatMessage(rows)
		if err != nil {
			return nil, err
		}
		messages = append(messages, m)
	}
	return messages, rows.Err()
}

// chatSend handles chat.send: save the message, then send chat.message to every
// tab of every participant.
func chatSend(userID int64, data json.RawMessage) error {
	var in struct {
		To      int64  `json:"to"`
		GroupID int64  `json:"group_id"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(data, &in); err != nil {
		return errors.New("Invalid message.")
	}

	content, length := textLength(in.Content)
	if length < 1 || length > maxChatBody {
		return errors.New("Write 1 to 2000 characters.")
	}
	if (in.To > 0) == (in.GroupID > 0) {
		return errors.New("Send to one user or one group.")
	}

	ctx := context.Background()
	var messageID int64
	var recipients []int64

	if in.To > 0 {
		if in.To == userID {
			return errors.New("You cannot message yourself.")
		}
		if !canMessage(userID, in.To) {
			return errors.New("You can only message someone who follows you, or someone you follow.")
		}
		err := db.QueryRowContext(ctx, `
			INSERT INTO messages (sender_id, recipient_id, body)
			VALUES (?, ?, ?)
			RETURNING id`, userID, in.To, content).Scan(&messageID)
		if err != nil {
			log.Printf("save private message: %v", err)
			return errors.New("Something went wrong.")
		}
		recipients = []int64{userID, in.To}
	} else {
		if !isMember(userID, in.GroupID) {
			return errors.New("Group not found.")
		}
		err := db.QueryRowContext(ctx, `
			INSERT INTO messages (sender_id, group_id, body)
			VALUES (?, ?, ?)
			RETURNING id`, userID, in.GroupID, content).Scan(&messageID)
		if err != nil {
			log.Printf("save group message: %v", err)
			return errors.New("Something went wrong.")
		}
		members, err := groupMemberIDs(ctx, in.GroupID)
		if err != nil {
			log.Printf("list group message recipients: %v", err)
			members = []int64{userID}
		}
		recipients = members
	}

	message, err := chatMessageByID(ctx, messageID)
	if err != nil {
		log.Printf("reload sent message: %v", err)
		return errors.New("Something went wrong.")
	}
	wsSendUsers(recipients, "chat.message", message)
	return nil
}

// chatTyping handles typing. It saves nothing and ignores a user the sender
// may not chat with.
func chatTyping(userID int64, data json.RawMessage) error {
	var in struct {
		To     int64 `json:"to"`
		Active bool  `json:"active"`
	}
	if err := json.Unmarshal(data, &in); err != nil {
		return errors.New("Invalid message.")
	}
	if in.To <= 0 || !canMessage(userID, in.To) {
		return nil
	}

	var nickname string
	err := db.QueryRow(`
		SELECT CASE WHEN COALESCE(nickname, '') = '' THEN first_name ELSE nickname END
		FROM users WHERE id = ?`, userID).Scan(&nickname)
	if err != nil {
		log.Printf("load typing user: %v", err)
		return errors.New("Something went wrong.")
	}
	wsSendUser(in.To, "typing", map[string]any{
		"from": userID, "nickname": nickname, "active": in.Active,
	})
	return nil
}

// groupMemberIDs returns every member of a group.
func groupMemberIDs(ctx context.Context, groupID int64) ([]int64, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT user_id FROM group_members
		WHERE group_id = ? AND status = 'member'`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// chatsList handles GET /api/chats: every user the viewer can message, every
// group the viewer is in, newest first, empty chats last.
func chatsList(w http.ResponseWriter, r *http.Request) {
	me := sessionUserID(r)
	chats := []chatSummary{}

	peers, err := chatPeers(r.Context(), me)
	if err != nil {
		dbErrorOperation(w, err, "list chat users")
		return
	}
	chats = append(chats, peers...)

	groups, err := chatGroups(r.Context(), me)
	if err != nil {
		dbErrorOperation(w, err, "list chat groups")
		return
	}
	chats = append(chats, groups...)

	sort.SliceStable(chats, func(i, j int) bool {
		left, right := chats[i].LastMessageAt, chats[j].LastMessageAt
		if left != nil && right != nil {
			if *left != *right {
				return *left > *right
			}
			return chats[i].sortKey < chats[j].sortKey
		}
		if left == nil && right != nil {
			return false
		}
		if left != nil && right == nil {
			return true
		}
		return chats[i].sortKey < chats[j].sortKey
	})
	writeJSON(w, http.StatusOK, chats)
}

// chatPeers returns the user chats of the viewer.
func chatPeers(ctx context.Context, me int64) ([]chatSummary, error) {
	rows, err := db.QueryContext(ctx, `
		WITH viewer(id) AS (VALUES (?))
		SELECT u.id, u.first_name, u.last_name, COALESCE(u.nickname, ''), COALESCE(u.avatar, ''),
			(SELECT strftime('%Y-%m-%dT%H:%M:%SZ', MAX(m.created_at))
			 FROM messages m
			 WHERE (m.sender_id = viewer.id AND m.recipient_id = u.id)
			    OR (m.sender_id = u.id AND m.recipient_id = viewer.id)),
			(SELECT COUNT(*) FROM messages m
			 WHERE ((m.sender_id = viewer.id AND m.recipient_id = u.id)
			     OR (m.sender_id = u.id AND m.recipient_id = viewer.id))
			   AND m.id > COALESCE((SELECT cr.last_read_id FROM chat_reads cr
			                        WHERE cr.user_id = viewer.id AND cr.peer_id = u.id), 0)
			   AND m.sender_id != viewer.id)
		FROM users u, viewer
		WHERE u.id != viewer.id
		  AND EXISTS (
			SELECT 1 FROM follows f
			WHERE f.status = 'accepted'
			  AND ((f.follower_id = viewer.id AND f.followed_id = u.id)
			    OR (f.follower_id = u.id AND f.followed_id = viewer.id))
		  )`, me)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	chats := []chatSummary{}
	for rows.Next() {
		var peer userSummary
		var last sql.NullString
		var unread int64
		if err := rows.Scan(&peer.ID, &peer.FirstName, &peer.LastName,
			&peer.Nickname, &peer.Avatar, &last, &unread); err != nil {
			return nil, err
		}
		chat := chatSummary{Peer: &peer, Unread: unread, sortKey: "u:" + peer.FirstName + " " + peer.LastName}
		if last.Valid {
			chat.LastMessageAt = &last.String
		}
		chats = append(chats, chat)
	}
	return chats, rows.Err()
}

// chatGroups returns the group chats of the viewer.
func chatGroups(ctx context.Context, me int64) ([]chatSummary, error) {
	rows, err := db.QueryContext(ctx, `
		WITH viewer(id) AS (VALUES (?))
		SELECT g.id, g.title,
			(SELECT strftime('%Y-%m-%dT%H:%M:%SZ', MAX(m.created_at))
			 FROM messages m WHERE m.group_id = g.id),
			(SELECT COUNT(*) FROM messages m
			 WHERE m.group_id = g.id
			   AND m.id > COALESCE((SELECT cr.last_read_id FROM chat_reads cr
			                        WHERE cr.user_id = viewer.id AND cr.group_id = g.id), 0)
			   AND m.sender_id != viewer.id)
		FROM groups g
		CROSS JOIN viewer
		JOIN group_members gm ON gm.group_id = g.id AND gm.user_id = viewer.id
		WHERE gm.status = 'member'`, me)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	chats := []chatSummary{}
	for rows.Next() {
		var group chatGroup
		var last sql.NullString
		var unread int64
		if err := rows.Scan(&group.ID, &group.Title, &last, &unread); err != nil {
			return nil, err
		}
		chat := chatSummary{Group: &group, Unread: unread, sortKey: "g:" + group.Title}
		if last.Valid {
			chat.LastMessageAt = &last.String
		}
		chats = append(chats, chat)
	}
	return chats, rows.Err()
}

// chatPrivateMessages handles GET /api/chats/users/{id}/messages.
// Old messages stay readable after an unfollow.
func chatPrivateMessages(w http.ResponseWriter, r *http.Request) {
	peerID, ok := pathIntID(w, r, "id", "user")
	if !ok {
		return
	}
	me := sessionUserID(r)
	if !chatUserExists(w, r, peerID) {
		return
	}
	before, limit, ok := readPage(w, r, 10)
	if !ok {
		return
	}

	messages, err := chatMessages(r.Context(), chatSelect+`
		WHERE ((m.sender_id = ? AND m.recipient_id = ?)
		    OR (m.sender_id = ? AND m.recipient_id = ?))
		  AND (? = 0 OR m.id < ?)
		ORDER BY m.id DESC
		LIMIT ?`, me, peerID, peerID, me, before, before, limit)
	if err != nil {
		dbErrorOperation(w, err, "list private messages")
		return
	}
	writeJSON(w, http.StatusOK, messages)
}

// chatGroupMessages handles GET /api/chats/groups/{id}/messages for members.
func chatGroupMessages(w http.ResponseWriter, r *http.Request) {
	groupID, ok := groupPathID(w, r)
	if !ok {
		return
	}
	if !isMember(sessionUserID(r), groupID) {
		writeError(w, http.StatusNotFound, "Group not found.", nil)
		return
	}
	before, limit, ok := readPage(w, r, 10)
	if !ok {
		return
	}

	messages, err := chatMessages(r.Context(), chatSelect+`
		WHERE m.group_id = ? AND (? = 0 OR m.id < ?)
		ORDER BY m.id DESC
		LIMIT ?`, groupID, before, before, limit)
	if err != nil {
		dbErrorOperation(w, err, "list group messages")
		return
	}
	writeJSON(w, http.StatusOK, messages)
}

// chatPrivateRead handles POST /api/chats/users/{id}/read.
func chatPrivateRead(w http.ResponseWriter, r *http.Request) {
	peerID, ok := pathIntID(w, r, "id", "user")
	if !ok {
		return
	}
	me := sessionUserID(r)
	if !chatUserExists(w, r, peerID) {
		return
	}

	var lastReadID int64
	err := db.QueryRowContext(r.Context(), `
		SELECT COALESCE(MAX(id), 0) FROM messages
		WHERE (sender_id = ? AND recipient_id = ?)
		   OR (sender_id = ? AND recipient_id = ?)`,
		me, peerID, peerID, me).Scan(&lastReadID)
	if err != nil {
		dbErrorOperation(w, err, "load newest private message")
		return
	}
	_, err = db.ExecContext(r.Context(), `
		INSERT INTO chat_reads (user_id, peer_id, last_read_id)
		VALUES (?, ?, ?)
		ON CONFLICT DO UPDATE SET last_read_id = excluded.last_read_id`,
		me, peerID, lastReadID)
	if err != nil {
		dbErrorOperation(w, err, "save private read marker")
		return
	}

	wsSendUser(me, "chat.read", map[string]int64{"peer_id": peerID})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// chatGroupRead handles POST /api/chats/groups/{id}/read for members.
func chatGroupRead(w http.ResponseWriter, r *http.Request) {
	groupID, ok := groupPathID(w, r)
	if !ok {
		return
	}
	me := sessionUserID(r)
	if !isMember(me, groupID) {
		writeError(w, http.StatusNotFound, "Group not found.", nil)
		return
	}

	var lastReadID int64
	err := db.QueryRowContext(r.Context(),
		"SELECT COALESCE(MAX(id), 0) FROM messages WHERE group_id = ?",
		groupID).Scan(&lastReadID)
	if err != nil {
		dbErrorOperation(w, err, "load newest group message")
		return
	}
	_, err = db.ExecContext(r.Context(), `
		INSERT INTO chat_reads (user_id, group_id, last_read_id)
		VALUES (?, ?, ?)
		ON CONFLICT DO UPDATE SET last_read_id = excluded.last_read_id`,
		me, groupID, lastReadID)
	if err != nil {
		dbErrorOperation(w, err, "save group read marker")
		return
	}

	wsSendUser(me, "chat.read", map[string]int64{"group_id": groupID})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// chatMessageUpdate handles PUT /api/messages/{id} (bonus).
func chatMessageUpdate(w http.ResponseWriter, r *http.Request) {
	messageID, ok := pathIntID(w, r, "id", "message")
	if !ok {
		return
	}
	var in struct {
		Content string `json:"content"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	content, length := textLength(in.Content)
	if length < 1 || length > maxChatBody {
		writeError(w, http.StatusBadRequest, "Check the form.",
			map[string]string{"content": "Use 1 to 2000 characters."})
		return
	}

	me := sessionUserID(r)
	message, err := chatMessageByID(r.Context(), messageID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Message not found.", nil)
		return
	}
	if err != nil {
		dbErrorOperation(w, err, "load message for edit")
		return
	}
	if !chatVisibleTo(message, me) {
		writeError(w, http.StatusNotFound, "Message not found.", nil)
		return
	}
	if message.Sender.ID != me {
		writeError(w, http.StatusForbidden, "Only the sender can edit this message.", nil)
		return
	}
	if content == message.Body {
		writeJSON(w, http.StatusOK, message)
		return
	}

	if _, err := db.ExecContext(r.Context(),
		"UPDATE messages SET body = ?, edited_at = CURRENT_TIMESTAMP WHERE id = ?",
		content, messageID); err != nil {
		dbErrorOperation(w, err, "edit message")
		return
	}
	updated, err := chatMessageByID(r.Context(), messageID)
	if err != nil {
		dbErrorOperation(w, err, "reload edited message")
		return
	}
	wsSendUsers(chatParticipants(updated), "chat.updated", updated)
	writeJSON(w, http.StatusOK, updated)
}

// chatVisibleTo reports whether a user can see a message: the sender or the
// recipient of a private message, or a member of the group chat.
func chatVisibleTo(message chatMessage, userID int64) bool {
	if message.GroupID != nil {
		return isMember(userID, *message.GroupID)
	}
	return message.Sender.ID == userID ||
		(message.RecipientID != nil && *message.RecipientID == userID)
}

// chatMessageDelete handles DELETE /api/messages/{id} for the sender (bonus).
func chatMessageDelete(w http.ResponseWriter, r *http.Request) {
	messageID, ok := pathIntID(w, r, "id", "message")
	if !ok {
		return
	}
	me := sessionUserID(r)
	message, err := chatMessageByID(r.Context(), messageID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Message not found.", nil)
		return
	}
	if err != nil {
		dbErrorOperation(w, err, "load message for delete")
		return
	}
	if !chatVisibleTo(message, me) {
		writeError(w, http.StatusNotFound, "Message not found.", nil)
		return
	}
	if message.Sender.ID != me {
		writeError(w, http.StatusForbidden, "Only the sender can delete this message.", nil)
		return
	}

	participants := chatParticipants(message)
	if _, err := db.ExecContext(r.Context(), "DELETE FROM messages WHERE id = ?", messageID); err != nil {
		dbErrorOperation(w, err, "delete message")
		return
	}
	wsSendUsers(participants, "chat.deleted", chatDeleted{
		ID: messageID, SenderID: message.Sender.ID,
		RecipientID: message.RecipientID, GroupID: message.GroupID,
	})
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// chatParticipants returns every user who sees the chat of a message.
func chatParticipants(message chatMessage) []int64 {
	if message.GroupID != nil {
		members, err := groupMemberIDs(context.Background(), *message.GroupID)
		if err != nil {
			log.Printf("list message chat members: %v", err)
			return []int64{message.Sender.ID}
		}
		return members
	}
	ids := []int64{message.Sender.ID}
	if message.RecipientID != nil {
		ids = append(ids, *message.RecipientID)
	}
	return ids
}

// chatUserExists answers 404 for an unknown user id.
func chatUserExists(w http.ResponseWriter, r *http.Request, userID int64) bool {
	var exists bool
	if err := db.QueryRowContext(r.Context(),
		"SELECT EXISTS (SELECT 1 FROM users WHERE id = ?)", userID).Scan(&exists); err != nil {
		dbErrorOperation(w, err, "find chat user")
		return false
	}
	if !exists {
		writeError(w, http.StatusNotFound, "User not found.", nil)
		return false
	}
	return true
}
