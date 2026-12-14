package app

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

// groups.go: groups, invitations, join requests and events (#10).
// The visibility rules stay in rules.go; only members see a group's content.

const (
	maxGroupOrEventTitle       = 100
	maxGroupOrEventDescription = 500
)

// groupSummary is one group as the browser gets it in a list.
type groupSummary struct {
	ID          int64       `json:"id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Creator     userSummary `json:"creator"`
	MemberCount int64       `json:"member_count"`
	MyStatus    string      `json:"my_status"`
}

// groupEvent is one event with its current counts and the viewer's answer.
type groupEvent struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	StartsAt      string `json:"starts_at"`
	GoingCount    int64  `json:"going_count"`
	NotGoingCount int64  `json:"not_going_count"`
	MyResponse    string `json:"my_response"`
}

// groupSelect returns one row of groupSummary. The single ? is the viewer id.
const groupSelect = `
	SELECT g.id, g.title, g.description,
		u.id, u.first_name, u.last_name, COALESCE(u.nickname, ''), COALESCE(u.avatar, ''),
		(SELECT COUNT(*) FROM group_members gm
			WHERE gm.group_id = g.id AND gm.status = 'member'),
		COALESCE((SELECT gm.status FROM group_members gm
			WHERE gm.group_id = g.id AND gm.user_id = ?), 'none')
	FROM groups g
	JOIN users u ON u.id = g.creator_id`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanGroup(row rowScanner) (groupSummary, error) {
	var g groupSummary
	err := row.Scan(&g.ID, &g.Title, &g.Description,
		&g.Creator.ID, &g.Creator.FirstName, &g.Creator.LastName,
		&g.Creator.Nickname, &g.Creator.Avatar,
		&g.MemberCount, &g.MyStatus)
	return g, err
}

// groupByID loads one group and the viewer's status in it.
func groupByID(ctx context.Context, viewerID, groupID int64) (groupSummary, error) {
	return scanGroup(db.QueryRowContext(ctx,
		groupSelect+" WHERE g.id = ?", viewerID, groupID))
}

// groupMembers returns the users with one membership status, sorted by name.
func groupMembers(ctx context.Context, groupID int64, status string) ([]userSummary, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT u.id, u.first_name, u.last_name, COALESCE(u.nickname, ''), COALESCE(u.avatar, '')
		FROM group_members gm
		JOIN users u ON u.id = gm.user_id
		WHERE gm.group_id = ? AND gm.status = ?
		ORDER BY u.first_name COLLATE NOCASE, u.last_name COLLATE NOCASE, u.id`,
		groupID, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := []userSummary{}
	for rows.Next() {
		var u userSummary
		if err := rows.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Nickname, &u.Avatar); err != nil {
			return nil, err
		}
		members = append(members, u)
	}
	return members, rows.Err()
}

// groupPathID parses a positive canonical integer from a group route parameter.
func groupPathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	return pathIntID(w, r, "id", "group")
}

// textLength returns the trimmed text and its character count.
func textLength(value string) (string, int) {
	value = strings.TrimSpace(value)
	return value, utf8.RuneCountInString(value)
}

// checkGroupText validates the title and description of a group.
func checkGroupText(title, description string) (string, string, map[string]string) {
	title, titleLength := textLength(title)
	description, descriptionLength := textLength(description)
	fields := map[string]string{}
	if titleLength < 1 || titleLength > maxGroupOrEventTitle {
		fields["title"] = "Use 1 to 100 characters."
	}
	if descriptionLength < 1 || descriptionLength > maxGroupOrEventDescription {
		fields["description"] = "Use 1 to 500 characters."
	}
	return title, description, fields
}

// groupsList handles GET /api/groups for every logged-in user.
func groupsList(w http.ResponseWriter, r *http.Request) {
	rows, err := db.QueryContext(r.Context(),
		groupSelect+" ORDER BY g.title COLLATE NOCASE, g.id",
		sessionUserID(r))
	if err != nil {
		dbErrorOperation(w, err, "list groups")
		return
	}
	defer rows.Close()

	groups := []groupSummary{}
	for rows.Next() {
		g, err := scanGroup(rows)
		if err != nil {
			dbErrorOperation(w, err, "scan group list")
			return
		}
		groups = append(groups, g)
	}
	if err := rows.Err(); err != nil {
		dbErrorOperation(w, err, "read group list")
		return
	}
	writeJSON(w, http.StatusOK, groups)
}

// groupsCreate handles POST /api/groups and saves the creator as a member.
func groupsCreate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	title, description, fields := checkGroupText(in.Title, in.Description)
	if len(fields) > 0 {
		writeError(w, http.StatusBadRequest, "Check the form.", fields)
		return
	}

	me := sessionUserID(r)
	tx, err := db.BeginTx(r.Context(), nil)
	if err != nil {
		dbErrorOperation(w, err, "begin group creation")
		return
	}
	defer tx.Rollback()

	var groupID int64
	err = tx.QueryRowContext(r.Context(), `
		INSERT INTO groups (creator_id, title, description)
		VALUES (?, ?, ?)
		RETURNING id`, me, title, description).Scan(&groupID)
	if err != nil {
		dbErrorOperation(w, err, "create group")
		return
	}
	_, err = tx.ExecContext(r.Context(), `
		INSERT INTO group_members (group_id, user_id, status)
		VALUES (?, ?, 'member')`, groupID, me)
	if err != nil {
		dbErrorOperation(w, err, "add group creator as member")
		return
	}
	if err := tx.Commit(); err != nil {
		dbErrorOperation(w, err, "commit group creation")
		return
	}

	g, err := groupByID(r.Context(), me, groupID)
	if err != nil {
		dbErrorOperation(w, err, "reload created group")
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

// groupsGet handles GET /api/groups/{id}. Members also receive the member list,
// and the creator receives the open join requests.
func groupsGet(w http.ResponseWriter, r *http.Request) {
	groupID, ok := groupPathID(w, r)
	if !ok {
		return
	}
	me := sessionUserID(r)
	g, err := groupByID(r.Context(), me, groupID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Group not found.", nil)
		return
	}
	if err != nil {
		dbErrorOperation(w, err, "load group")
		return
	}

	detail := map[string]any{
		"id": g.ID, "title": g.Title, "description": g.Description,
		"creator": g.Creator, "member_count": g.MemberCount, "my_status": g.MyStatus,
	}
	if g.MyStatus == "member" {
		members, err := groupMembers(r.Context(), groupID, "member")
		if err != nil {
			dbErrorOperation(w, err, "list group members")
			return
		}
		detail["members"] = members
	}
	if g.Creator.ID == me {
		requests, err := groupMembers(r.Context(), groupID, "requested")
		if err != nil {
			dbErrorOperation(w, err, "list join requests")
			return
		}
		detail["requests"] = requests
	}
	writeJSON(w, http.StatusOK, detail)
}

// groupsInvite handles POST /api/groups/{id}/invite for a member's follower.
func groupsInvite(w http.ResponseWriter, r *http.Request) {
	groupID, ok := groupPathID(w, r)
	if !ok {
		return
	}
	var in struct {
		UserID int64 `json:"user_id"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.UserID <= 0 {
		writeError(w, http.StatusBadRequest, "Check the form.",
			map[string]string{"user_id": "Must be a positive whole number."})
		return
	}

	me := sessionUserID(r)
	g, err := groupByID(r.Context(), me, groupID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && g.MyStatus != "member") {
		writeError(w, http.StatusNotFound, "Group not found.", nil)
		return
	}
	if err != nil {
		dbErrorOperation(w, err, "load group for invite")
		return
	}

	var userExists bool
	if err := db.QueryRowContext(r.Context(),
		"SELECT EXISTS (SELECT 1 FROM users WHERE id = ?)", in.UserID).Scan(&userExists); err != nil {
		dbErrorOperation(w, err, "find invited user")
		return
	}
	if !userExists {
		writeError(w, http.StatusNotFound, "User not found.", nil)
		return
	}

	var status string
	if err := db.QueryRowContext(r.Context(), `
		SELECT COALESCE((SELECT status FROM group_members
			WHERE group_id = ? AND user_id = ?), 'none')`,
		groupID, in.UserID).Scan(&status); err != nil {
		dbErrorOperation(w, err, "load invite status")
		return
	}
	if status != "none" {
		writeError(w, http.StatusConflict, "The user is already a member, invited or requested.", nil)
		return
	}
	if !isFollower(in.UserID, me) {
		writeError(w, http.StatusForbidden, "Only your followers can be invited.", nil)
		return
	}

	if _, err := db.ExecContext(r.Context(), `
		INSERT INTO group_members (group_id, user_id, status)
		VALUES (?, ?, 'invited')`, groupID, in.UserID); err != nil {
		dbErrorOperation(w, err, "invite group user")
		return
	}
	notify(in.UserID, "group_invite", me, groupID)
	writeJSON(w, http.StatusCreated, map[string]string{"status": "invited"})
}

// groupsInvitation handles POST /api/groups/{id}/invitation/accept and decline.
func groupsInvitation(w http.ResponseWriter, r *http.Request, accept bool) {
	groupID, ok := groupPathID(w, r)
	if !ok {
		return
	}
	me := sessionUserID(r)

	var err error
	status := "declined"
	if accept {
		status = "member"
		var updated string
		err = db.QueryRowContext(r.Context(), `
			UPDATE group_members SET status = 'member'
			WHERE group_id = ? AND user_id = ? AND status = 'invited'
			RETURNING status`, groupID, me).Scan(&updated)
	} else {
		var deleted string
		err = db.QueryRowContext(r.Context(), `
			DELETE FROM group_members
			WHERE group_id = ? AND user_id = ? AND status = 'invited'
			RETURNING status`, groupID, me).Scan(&deleted)
	}
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Invitation not found.", nil)
		return
	}
	if err != nil {
		dbErrorOperation(w, err, "answer group invitation")
		return
	}
	// Any member can invite, so more than one member may wait for the answer.
	// Read them before notifyRemove deletes the invitation items.
	var inviters []int64
	if accept {
		inviters, err = groupInviters(r.Context(), me, groupID)
		if err != nil {
			log.Printf("read inviters of group %d for user %d: %v", groupID, me, err)
		}
	}
	notifyRemove(me, "group_invite", 0, groupID)
	for _, inviter := range inviters {
		notify(inviter, "group_invite_accepted", me, groupID)
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": status})
}

func groupsInvitationAccept(w http.ResponseWriter, r *http.Request) {
	groupsInvitation(w, r, true)
}

func groupsInvitationDecline(w http.ResponseWriter, r *http.Request) {
	groupsInvitation(w, r, false)
}

// groupInviters returns the senders of the group_invite items of userID for groupID.
func groupInviters(ctx context.Context, userID, groupID int64) ([]int64, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT from_user_id FROM notifications
		WHERE user_id = ? AND type = 'group_invite' AND ref_id = ?`, userID, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var inviters []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		inviters = append(inviters, id)
	}
	return inviters, rows.Err()
}

// groupsJoin handles POST /api/groups/{id}/join. An invited user joins at once;
// everyone else creates a request for the creator to answer.
func groupsJoin(w http.ResponseWriter, r *http.Request) {
	groupID, ok := groupPathID(w, r)
	if !ok {
		return
	}
	me := sessionUserID(r)
	g, err := groupByID(r.Context(), me, groupID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Group not found.", nil)
		return
	}
	if err != nil {
		dbErrorOperation(w, err, "load group for join")
		return
	}

	switch g.MyStatus {
	case "member":
		writeError(w, http.StatusConflict, "You are already a member.", nil)
		return
	case "requested":
		writeError(w, http.StatusConflict, "You already asked to join.", nil)
		return
	case "invited":
		if _, err := db.ExecContext(r.Context(), `
			UPDATE group_members SET status = 'member'
			WHERE group_id = ? AND user_id = ? AND status = 'invited'`,
			groupID, me); err != nil {
			dbErrorOperation(w, err, "accept invitation on join")
			return
		}
		notifyRemove(me, "group_invite", 0, groupID)
		writeJSON(w, http.StatusOK, map[string]string{"status": "member"})
		return
	}

	if _, err := db.ExecContext(r.Context(), `
		INSERT INTO group_members (group_id, user_id, status)
		VALUES (?, ?, 'requested')`, groupID, me); err != nil {
		dbErrorOperation(w, err, "create join request")
		return
	}
	notify(g.Creator.ID, "group_request", me, groupID)
	writeJSON(w, http.StatusCreated, map[string]string{"status": "requested"})
}

// groupsRequest handles POST /api/groups/{id}/requests/{userId}/accept and decline.
func groupsRequest(w http.ResponseWriter, r *http.Request, accept bool) {
	groupID, ok := groupPathID(w, r)
	if !ok {
		return
	}
	userID, ok := pathIntID(w, r, "userId", "user")
	if !ok {
		return
	}
	me := sessionUserID(r)

	g, err := groupByID(r.Context(), me, groupID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Group not found.", nil)
		return
	}
	if err != nil {
		dbErrorOperation(w, err, "load group for join request")
		return
	}
	if g.Creator.ID != me {
		writeError(w, http.StatusForbidden, "Only the creator can answer join requests.", nil)
		return
	}

	status := "declined"
	if accept {
		status = "accepted"
		var updated string
		err = db.QueryRowContext(r.Context(), `
			UPDATE group_members SET status = 'member'
			WHERE group_id = ? AND user_id = ? AND status = 'requested'
			RETURNING status`, groupID, userID).Scan(&updated)
	} else {
		var deleted string
		err = db.QueryRowContext(r.Context(), `
			DELETE FROM group_members
			WHERE group_id = ? AND user_id = ? AND status = 'requested'
			RETURNING status`, groupID, userID).Scan(&deleted)
	}
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Join request not found.", nil)
		return
	}
	if err != nil {
		dbErrorOperation(w, err, "answer join request")
		return
	}
	notifyRemove(me, "group_request", userID, groupID)
	if accept {
		notify(userID, "group_request_accepted", me, groupID)
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": status})
}

func groupsRequestAccept(w http.ResponseWriter, r *http.Request) {
	groupsRequest(w, r, true)
}

func groupsRequestDecline(w http.ResponseWriter, r *http.Request) {
	groupsRequest(w, r, false)
}

// groupsEventsList handles GET /api/groups/{id}/events for members only.
func groupsEventsList(w http.ResponseWriter, r *http.Request) {
	groupID, ok := groupPathID(w, r)
	if !ok {
		return
	}
	me := sessionUserID(r)
	g, err := groupByID(r.Context(), me, groupID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && g.MyStatus != "member") {
		writeError(w, http.StatusNotFound, "Group not found.", nil)
		return
	}
	if err != nil {
		dbErrorOperation(w, err, "load group for events")
		return
	}

	rows, err := db.QueryContext(r.Context(), `
		SELECT e.id, e.title, e.description,
			strftime('%Y-%m-%dT%H:%M:%SZ', e.starts_at),
			COUNT(CASE WHEN r.response = 'going' THEN 1 END),
			COUNT(CASE WHEN r.response = 'not_going' THEN 1 END),
			COALESCE((SELECT er.response FROM event_responses er
				WHERE er.event_id = e.id AND er.user_id = ?), 'none')
		FROM events e
		LEFT JOIN event_responses r ON r.event_id = e.id
		WHERE e.group_id = ?
		GROUP BY e.id, e.title, e.description, e.starts_at
		ORDER BY e.starts_at, e.id`, me, groupID)
	if err != nil {
		dbErrorOperation(w, err, "list group events")
		return
	}
	defer rows.Close()

	events := []groupEvent{}
	for rows.Next() {
		var e groupEvent
		if err := rows.Scan(&e.ID, &e.Title, &e.Description, &e.StartsAt,
			&e.GoingCount, &e.NotGoingCount, &e.MyResponse); err != nil {
			dbErrorOperation(w, err, "scan group event")
			return
		}
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		dbErrorOperation(w, err, "read group events")
		return
	}
	writeJSON(w, http.StatusOK, events)
}

// groupsEventsCreate handles POST /api/groups/{id}/events for members only.
func groupsEventsCreate(w http.ResponseWriter, r *http.Request) {
	groupID, ok := groupPathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		StartsAt    string `json:"starts_at"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	title, titleLength := textLength(in.Title)
	description, descriptionLength := textLength(in.Description)
	fields := map[string]string{}
	if titleLength < 1 || titleLength > maxGroupOrEventTitle {
		fields["title"] = "Use 1 to 100 characters."
	}
	if descriptionLength > maxGroupOrEventDescription {
		fields["description"] = "Use at most 500 characters."
	}
	startsAt, err := time.Parse(time.RFC3339, strings.TrimSpace(in.StartsAt))
	if err != nil {
		fields["starts_at"] = "Use a date and time with a time zone."
	}
	if len(fields) > 0 {
		writeError(w, http.StatusBadRequest, "Check the form.", fields)
		return
	}

	me := sessionUserID(r)
	g, err := groupByID(r.Context(), me, groupID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && g.MyStatus != "member") {
		writeError(w, http.StatusNotFound, "Group not found.", nil)
		return
	}
	if err != nil {
		dbErrorOperation(w, err, "load group for event creation")
		return
	}

	starts := startsAt.UTC().Format(time.RFC3339)
	tx, err := db.BeginTx(r.Context(), nil)
	if err != nil {
		dbErrorOperation(w, err, "begin event creation")
		return
	}
	defer tx.Rollback()

	var eventID int64
	err = tx.QueryRowContext(r.Context(), `
		INSERT INTO events (group_id, title, description, starts_at)
		VALUES (?, ?, ?, ?)
		RETURNING id`, groupID, title, description, starts).Scan(&eventID)
	if err != nil {
		dbErrorOperation(w, err, "create event")
		return
	}
	rows, err := tx.QueryContext(r.Context(), `
		SELECT user_id FROM group_members
		WHERE group_id = ? AND status = 'member' AND user_id != ?`,
		groupID, me)
	if err != nil {
		dbErrorOperation(w, err, "list event recipients")
		return
	}
	var recipients []int64
	for rows.Next() {
		var userID int64
		if err := rows.Scan(&userID); err != nil {
			rows.Close()
			dbErrorOperation(w, err, "scan event recipient")
			return
		}
		recipients = append(recipients, userID)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		dbErrorOperation(w, err, "read event recipients")
		return
	}
	rows.Close()
	if err := tx.Commit(); err != nil {
		dbErrorOperation(w, err, "commit event creation")
		return
	}

	for _, userID := range recipients {
		notify(userID, "group_event", me, eventID)
	}
	writeJSON(w, http.StatusCreated, groupEvent{
		ID: eventID, Title: title, Description: description, StartsAt: starts,
		MyResponse: "none",
	})
}

// eventsRespond handles PUT /api/events/{id}/response with an upsert.
func eventsRespond(w http.ResponseWriter, r *http.Request) {
	eventID, ok := pathIntID(w, r, "id", "event")
	if !ok {
		return
	}
	var in struct {
		Response string `json:"response"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.Response != "going" && in.Response != "not_going" {
		writeError(w, http.StatusBadRequest, "Check the form.",
			map[string]string{"response": "Choose going or not_going."})
		return
	}

	me := sessionUserID(r)
	var groupID int64
	err := db.QueryRowContext(r.Context(),
		"SELECT group_id FROM events WHERE id = ?", eventID).Scan(&groupID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Event not found.", nil)
		return
	}
	if err != nil {
		dbErrorOperation(w, err, "load event")
		return
	}
	if !isMember(me, groupID) {
		writeError(w, http.StatusNotFound, "Event not found.", nil)
		return
	}

	_, err = db.ExecContext(r.Context(), `
		INSERT INTO event_responses (event_id, user_id, response)
		VALUES (?, ?, ?)
		ON CONFLICT (event_id, user_id)
		DO UPDATE SET response = excluded.response, created_at = CURRENT_TIMESTAMP`,
		eventID, me, in.Response)
	if err != nil {
		dbErrorOperation(w, err, "save event response")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"response": in.Response})
}

// groupsDelete handles DELETE /api/groups/{id} for the creator only.
func groupsDelete(w http.ResponseWriter, r *http.Request) {
	groupID, ok := groupPathID(w, r)
	if !ok {
		return
	}
	me := sessionUserID(r)
	g, err := groupByID(r.Context(), me, groupID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && g.MyStatus != "member") {
		writeError(w, http.StatusNotFound, "Group not found.", nil)
		return
	}
	if err != nil {
		dbErrorOperation(w, err, "load group for delete")
		return
	}
	if g.Creator.ID != me {
		writeError(w, http.StatusForbidden, "Only the creator can delete the group.", nil)
		return
	}

	tx, err := db.BeginTx(r.Context(), nil)
	if err != nil {
		dbErrorOperation(w, err, "begin group delete")
		return
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(r.Context(), `
		DELETE FROM notifications
		WHERE type IN ('group_invite', 'group_request',
			'group_invite_accepted', 'group_request_accepted')
		AND ref_id = ?`,
		groupID); err != nil {
		dbErrorOperation(w, err, "delete group notifications")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
		DELETE FROM notifications
		WHERE type = 'group_event'
		AND ref_id IN (SELECT id FROM events WHERE group_id = ?)`,
		groupID); err != nil {
		dbErrorOperation(w, err, "delete group event notifications")
		return
	}
	res, err := tx.ExecContext(r.Context(), "DELETE FROM groups WHERE id = ?", groupID)
	if err != nil {
		dbErrorOperation(w, err, "delete group")
		return
	}
	if deleted, err := res.RowsAffected(); err != nil || deleted == 0 {
		if err != nil {
			dbErrorOperation(w, err, "check deleted group")
		} else {
			writeError(w, http.StatusNotFound, "Group not found.", nil)
		}
		return
	}
	if err := tx.Commit(); err != nil {
		dbErrorOperation(w, err, "commit group delete")
		return
	}

	imageCleanup()
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// groupsLeave handles POST /api/groups/{id}/leave for a member who is not the creator.
func groupsLeave(w http.ResponseWriter, r *http.Request) {
	groupID, ok := groupPathID(w, r)
	if !ok {
		return
	}
	me := sessionUserID(r)
	g, err := groupByID(r.Context(), me, groupID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Group not found.", nil)
		return
	}
	if err != nil {
		dbErrorOperation(w, err, "load group for leave")
		return
	}
	if g.Creator.ID == me {
		writeError(w, http.StatusForbidden, "Delete the group instead.", nil)
		return
	}

	tx, err := db.BeginTx(r.Context(), nil)
	if err != nil {
		dbErrorOperation(w, err, "begin group leave")
		return
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(r.Context(), `
		DELETE FROM group_members
		WHERE group_id = ? AND user_id = ? AND status = 'member'`, groupID, me)
	if err != nil {
		dbErrorOperation(w, err, "delete group membership")
		return
	}
	if left, err := res.RowsAffected(); err != nil || left == 0 {
		if err != nil {
			dbErrorOperation(w, err, "check deleted membership")
		} else {
			writeError(w, http.StatusNotFound, "Membership not found.", nil)
		}
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
		DELETE FROM event_responses
		WHERE user_id = ?
		AND event_id IN (SELECT id FROM events WHERE group_id = ?)`,
		me, groupID); err != nil {
		dbErrorOperation(w, err, "delete group event responses")
		return
	}
	removed, err := tx.ExecContext(r.Context(), `
		DELETE FROM notifications
		WHERE user_id = ? AND (
			(type = 'group_event'
				AND ref_id IN (SELECT id FROM events WHERE group_id = ?))
			OR (type IN ('group_invite_accepted', 'group_request_accepted')
				AND ref_id = ?)
		)`,
		me, groupID, groupID)
	if err != nil {
		dbErrorOperation(w, err, "delete group notifications")
		return
	}
	if err := tx.Commit(); err != nil {
		dbErrorOperation(w, err, "commit group leave")
		return
	}
	// Each tab of the user loads the bell again.
	if n, _ := removed.RowsAffected(); n > 0 {
		wsSendUser(me, "notifications.changed", nil)
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "left"})
}
