package app

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

func findPeerChat(chats []chatSummary, peerID int64) *chatSummary {
	for i := range chats {
		if chats[i].Peer != nil && chats[i].Peer.ID == peerID {
			return &chats[i]
		}
	}
	return nil
}

func findGroupChat(chats []chatSummary, groupID int64) *chatSummary {
	for i := range chats {
		if chats[i].Group != nil && chats[i].Group.ID == groupID {
			return &chats[i]
		}
	}
	return nil
}

func chatList(t *testing.T, userID int64) []chatSummary {
	t.Helper()
	w := requestAs(t, http.MethodGet, "/api/chats", "", userID)
	if w.Code != http.StatusOK {
		t.Fatalf("chats status %d: %s", w.Code, w.Body.String())
	}
	var chats []chatSummary
	if err := json.Unmarshal(w.Body.Bytes(), &chats); err != nil {
		t.Fatalf("decode chats: %v: %s", err, w.Body.String())
	}
	return chats
}

func TestChatsList(t *testing.T) {
	d := setupApp(t)

	// Equal times make the tie-break explicit; the empty chat must still be last.
	if _, err := d.Exec(`UPDATE messages SET created_at = '2026-01-01 00:00:00'`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Exec(`INSERT INTO users (id, email, password_hash, first_name, last_name, date_of_birth, is_public)
		VALUES (1001, 'new@example.invalid', 'x', 'New', 'Person', '2000-01-01', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Exec(`INSERT INTO follows (follower_id, followed_id, status) VALUES (1, 1001, 'accepted')`); err != nil {
		t.Fatal(err)
	}

	chats := chatList(t, 1)
	if len(chats) != 3 {
		t.Fatalf("helen chats=%d: %#v", len(chats), chats)
	}
	if chats[len(chats)-1].LastMessageAt != nil {
		t.Fatalf("empty chat is not last: %#v", chats)
	}
	if findPeerChat(chats, 3) != nil {
		t.Fatalf("helen sees lefteris: %#v", chats)
	}
	if findGroupChat(chats, 2) != nil {
		t.Fatalf("helen sees a group she was only invited to: %#v", chats)
	}

	kostas := findPeerChat(chats, 2)
	if kostas == nil || kostas.Unread != 7 || kostas.LastMessageAt == nil {
		t.Fatalf("kostas chat: %#v", kostas)
	}
	goStudy := findGroupChat(chats, 1)
	if goStudy == nil || goStudy.Unread != 2 || goStudy.LastMessageAt == nil {
		t.Fatalf("Go study chat: %#v", goStudy)
	}
	empty := findPeerChat(chats, 1001)
	if empty == nil || empty.Unread != 0 || empty.LastMessageAt != nil {
		t.Fatalf("empty chat: %#v", empty)
	}

	lefteris := chatList(t, 3)
	if len(lefteris) != 1 || findGroupChat(lefteris, 1) == nil {
		t.Fatalf("lefteris chats: %#v", lefteris)
	}
}

func TestChatHistory(t *testing.T) {
	d := setupApp(t)

	w := requestAs(t, http.MethodGet, "/api/chats/users/2/messages", "", 1)
	var page []chatMessage
	if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil || w.Code != http.StatusOK {
		t.Fatalf("first page: %d %v %s", w.Code, err, w.Body.String())
	}
	if len(page) != 10 || page[0].ID != 15 || page[9].ID != 6 {
		t.Fatalf("first page ids: %#v", page)
	}
	firstPageIDs := map[int64]bool{}
	for _, message := range page {
		firstPageIDs[message.ID] = true
	}

	w = requestAs(t, http.MethodGet, "/api/chats/users/2/messages?before=6", "", 1)
	var older []chatMessage
	if err := json.Unmarshal(w.Body.Bytes(), &older); err != nil || w.Code != http.StatusOK {
		t.Fatalf("older page: %d %v %s", w.Code, err, w.Body.String())
	}
	if len(older) != 5 || older[0].ID != 5 || older[4].ID != 1 {
		t.Fatalf("older page ids: %#v", older)
	}
	for _, message := range older {
		if firstPageIDs[message.ID] {
			t.Fatalf("message %d appears twice", message.ID)
		}
	}

	// An unfollow does not hide the history.
	if _, err := d.Exec(`DELETE FROM follows`); err != nil {
		t.Fatal(err)
	}
	w = requestAs(t, http.MethodGet, "/api/chats/users/2/messages", "", 1)
	if w.Code != http.StatusOK {
		t.Fatalf("history after unfollow: %d %s", w.Code, w.Body.String())
	}

	w = requestAs(t, http.MethodGet, "/api/chats/groups/1/messages", "", 1)
	if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil || w.Code != http.StatusOK {
		t.Fatalf("group page: %d %v %s", w.Code, err, w.Body.String())
	}
	if len(page) != 3 || page[0].ID != 18 || page[2].ID != 16 {
		t.Fatalf("group page ids: %#v", page)
	}
	checkError(t, requestAs(t, http.MethodGet, "/api/chats/groups/1/messages", "", testUserID), http.StatusNotFound)
	checkError(t, requestAs(t, http.MethodGet, "/api/chats/groups/999/messages", "", 1), http.StatusNotFound)
	checkError(t, requestAs(t, http.MethodGet, "/api/chats/users/999/messages", "", 1), http.StatusNotFound)
	checkError(t, requestAs(t, http.MethodGet, "/api/chats/users/2/messages?before=0", "", 1), http.StatusBadRequest)
}

func TestChatRead(t *testing.T) {
	d := setupApp(t)

	if chats := chatList(t, 1); findPeerChat(chats, 2).Unread != 7 {
		t.Fatalf("initial unread: %#v", chats)
	}
	w := requestAs(t, http.MethodPost, "/api/chats/users/2/read", "", 1)
	if w.Code != http.StatusOK {
		t.Fatalf("private read: %d %s", w.Code, w.Body.String())
	}
	var lastRead int64
	if err := d.QueryRow(`SELECT last_read_id FROM chat_reads WHERE user_id = 1 AND peer_id = 2`).Scan(&lastRead); err != nil || lastRead != 15 {
		t.Fatalf("private read marker=%d err=%v", lastRead, err)
	}
	if chats := chatList(t, 1); findPeerChat(chats, 2).Unread != 0 {
		t.Fatalf("unread after read: %#v", chats)
	}

	// The other user's message is unread; the sender's own message is not.
	if err := chatSend(2, json.RawMessage(`{"to":1,"content":"new message"}`)); err != nil {
		t.Fatalf("send after read: %v", err)
	}
	if err := chatSend(1, json.RawMessage(`{"to":2,"content":"my answer"}`)); err != nil {
		t.Fatalf("send own message: %v", err)
	}
	if chats := chatList(t, 1); findPeerChat(chats, 2).Unread != 1 {
		t.Fatalf("unread after new message: %#v", chats)
	}
	requestAs(t, http.MethodPost, "/api/chats/users/2/read", "", 1)
	if chats := chatList(t, 1); findPeerChat(chats, 2).Unread != 0 {
		t.Fatalf("unread after second read: %#v", chats)
	}

	w = requestAs(t, http.MethodPost, "/api/chats/groups/1/read", "", 1)
	if w.Code != http.StatusOK {
		t.Fatalf("group read: %d %s", w.Code, w.Body.String())
	}
	if err := d.QueryRow(`SELECT last_read_id FROM chat_reads WHERE user_id = 1 AND group_id = 1`).Scan(&lastRead); err != nil || lastRead != 18 {
		t.Fatalf("group read marker=%d err=%v", lastRead, err)
	}
	if chats := chatList(t, 1); findGroupChat(chats, 1).Unread != 0 {
		t.Fatalf("group unread after read: %#v", chats)
	}
	checkError(t, requestAs(t, http.MethodPost, "/api/chats/groups/1/read", "", testUserID), http.StatusNotFound)
	checkError(t, requestAs(t, http.MethodPost, "/api/chats/users/999/read", "", 1), http.StatusNotFound)
}

func TestChatSend(t *testing.T) {
	d := setupApp(t)

	countMessages := func() int {
		var count int
		if err := d.QueryRow("SELECT COUNT(*) FROM messages").Scan(&count); err != nil {
			t.Fatal(err)
		}
		return count
	}
	before := countMessages()

	if err := chatSend(1, json.RawMessage(`{"to":2,"content":"  hello  "}`)); err != nil {
		t.Fatalf("valid private send: %v", err)
	}
	var body string
	if err := d.QueryRow("SELECT body FROM messages ORDER BY id DESC LIMIT 1").Scan(&body); err != nil || body != "hello" {
		t.Fatalf("saved body=%q err=%v", body, err)
	}
	if err := chatSend(1, json.RawMessage(`{"group_id":1,"content":"group hello"}`)); err != nil {
		t.Fatalf("valid group send: %v", err)
	}
	var savedGroup *int64
	var savedRecipient *int64
	if err := d.QueryRow("SELECT group_id, recipient_id FROM messages ORDER BY id DESC LIMIT 1").Scan(&savedGroup, &savedRecipient); err != nil || savedGroup == nil || *savedGroup != 1 || savedRecipient != nil {
		t.Fatalf("saved group=%v recipient=%v err=%v", savedGroup, savedRecipient, err)
	}

	for name, tc := range map[string]struct {
		userID int64
		data   string
	}{
		"self":          {1, `{"to":1,"content":"hi"}`},
		"not following": {1, `{"to":3,"content":"hi"}`},
		"pending only":  {3, `{"to":2,"content":"hi"}`},
		"empty":         {1, `{"to":2,"content":"   "}`},
		"long":          {1, `{"to":2,"content":"` + strings.Repeat("a", 2001) + `"}`},
		"both":          {1, `{"to":2,"group_id":1,"content":"hi"}`},
		"neither":       {1, `{"content":"hi"}`},
		"bad json":      {1, `{`},
		"not member":    {testUserID, `{"group_id":1,"content":"hi"}`},
		"no group":      {1, `{"group_id":999,"content":"hi"}`},
	} {
		t.Run(name, func(t *testing.T) {
			if err := chatSend(tc.userID, json.RawMessage(tc.data)); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
	if count := countMessages(); count != before+2 {
		t.Fatalf("failed sends saved messages: count=%d want=%d", count, before+2)
	}

	// Emoji are saved as text.
	if err := chatSend(1, json.RawMessage(`{"to":2,"content":"😀"}`)); err != nil {
		t.Fatalf("emoji send: %v", err)
	}
	if err := d.QueryRow("SELECT body FROM messages ORDER BY id DESC LIMIT 1").Scan(&body); err != nil || body != "😀" {
		t.Fatalf("emoji body=%q err=%v", body, err)
	}
}

func TestChatMessageBonus(t *testing.T) {
	d := setupApp(t)

	if err := chatSend(1, json.RawMessage(`{"to":2,"content":"original"}`)); err != nil {
		t.Fatal(err)
	}
	var messageID int64
	if err := d.QueryRow("SELECT id FROM messages ORDER BY id DESC LIMIT 1").Scan(&messageID); err != nil {
		t.Fatal(err)
	}
	path := "/api/messages/" + strconv.FormatInt(messageID, 10)

	// A stranger gets 404, so the status does not reveal that the message exists.
	checkError(t, requestAs(t, http.MethodPut, path, `{"content":"hacked"}`, testUserID), http.StatusNotFound)
	checkError(t, requestAs(t, http.MethodDelete, path, "", testUserID), http.StatusNotFound)
	checkError(t, requestAs(t, http.MethodPut, path, `{"content":"hacked"}`, 2), http.StatusForbidden)
	checkError(t, requestAs(t, http.MethodPut, path, `{"content":"  "}`, 1), http.StatusBadRequest)
	checkError(t, requestAs(t, http.MethodPut, "/api/messages/999999", `{"content":"x"}`, 1), http.StatusNotFound)

	edited := decodeObject(t, requestAs(t, http.MethodPut, path, `{"content":"  changed  "}`, 1), http.StatusOK)
	if edited["body"] != "changed" || edited["edited_at"] == nil {
		t.Fatalf("edited message: %#v", edited)
	}

	// The sender may still edit after an unfollow.
	if _, err := d.Exec(`DELETE FROM follows`); err != nil {
		t.Fatal(err)
	}
	decodeObject(t, requestAs(t, http.MethodPut, path, `{"content":"after unfollow"}`, 1), http.StatusOK)

	checkError(t, requestAs(t, http.MethodDelete, path, "", 2), http.StatusForbidden)
	deleted := decodeObject(t, requestAs(t, http.MethodDelete, path, "", 1), http.StatusOK)
	if deleted["status"] != "deleted" {
		t.Fatalf("delete response: %#v", deleted)
	}
	var count int
	if err := d.QueryRow("SELECT COUNT(*) FROM messages WHERE id = ?", messageID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("message remains: count=%d err=%v", count, err)
	}
	checkError(t, requestAs(t, http.MethodDelete, path, "", 1), http.StatusNotFound)

	if err := chatSend(1, json.RawMessage(`{"group_id":1,"content":"group bonus"}`)); err != nil {
		t.Fatal(err)
	}
	var groupMessageID int64
	if err := d.QueryRow("SELECT id FROM messages ORDER BY id DESC LIMIT 1").Scan(&groupMessageID); err != nil {
		t.Fatal(err)
	}
	groupPath := "/api/messages/" + strconv.FormatInt(groupMessageID, 10)
	checkError(t, requestAs(t, http.MethodPut, groupPath, `{"content":"x"}`, testUserID), http.StatusNotFound)
	checkError(t, requestAs(t, http.MethodDelete, groupPath, "", testUserID), http.StatusNotFound)

	if err := chatTyping(1, json.RawMessage(`{"to":2,"active":true}`)); err != nil {
		t.Fatalf("typing to a former peer: %v", err)
	}
	if err := chatTyping(1, json.RawMessage(`{"to":3,"active":true}`)); err != nil {
		t.Fatalf("typing to a stranger: %v", err)
	}
	if err := chatTyping(1, json.RawMessage(`{"to":1,"active":true}`)); err != nil {
		t.Fatalf("typing to self: %v", err)
	}
	if err := chatTyping(1, json.RawMessage(`{`)); err == nil {
		t.Fatal("typing accepted invalid JSON")
	}
}
