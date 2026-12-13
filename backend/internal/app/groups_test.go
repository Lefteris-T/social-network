package app

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestGroupsListAndCreate(t *testing.T) {
	d := setupApp(t)

	w := requestAs(t, http.MethodGet, "/api/groups", "", 1)
	if w.Code != http.StatusOK {
		t.Fatalf("list status %d: %s", w.Code, w.Body.String())
	}
	var groups []groupSummary
	if err := json.Unmarshal(w.Body.Bytes(), &groups); err != nil {
		t.Fatalf("decode groups: %v: %s", err, w.Body.String())
	}
	if len(groups) != 2 {
		t.Fatalf("groups=%d: %s", len(groups), w.Body.String())
	}
	if groups[0].Title != "Go study" || groups[1].Title != "Vue study" {
		t.Fatalf("wrong order: %#v", groups)
	}
	if groups[0].Creator.ID != 1 || groups[0].MemberCount != 3 || groups[0].MyStatus != "member" {
		t.Fatalf("Go study summary: %#v", groups[0])
	}
	if groups[1].Creator.ID != 2 || groups[1].MemberCount != 1 || groups[1].MyStatus != "invited" {
		t.Fatalf("Vue study summary: %#v", groups[1])
	}

	for _, tc := range []struct {
		name string
		body string
		key  string
	}{
		{"empty title", `{"title":"","description":"x"}`, "title"},
		{"empty description", `{"title":"x","description":"   "}`, "description"},
		{"long title", `{"title":"` + strings.Repeat("a", 101) + `","description":"x"}`, "title"},
		{"long description", `{"title":"x","description":"` + strings.Repeat("a", 501) + `"}`, "description"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fields := checkError(t, requestAs(t, http.MethodPost, "/api/groups", tc.body, 1), http.StatusBadRequest)
			if !strings.Contains(string(fields["fields"]), tc.key) {
				t.Fatalf("fields: %s", fields["fields"])
			}
		})
	}

	created := decodeObject(t,
		requestAs(t, http.MethodPost, "/api/groups", `{"title":"  Test group  ","description":"  Made now.  "}`, 1),
		http.StatusCreated)
	if created["title"] != "Test group" || created["description"] != "Made now." {
		t.Fatalf("untrimmed group: %#v", created)
	}
	if created["my_status"] != "member" || created["member_count"] != float64(1) {
		t.Fatalf("created group summary: %#v", created)
	}
	groupID := int64(created["id"].(float64))

	var count int
	if err := d.QueryRow(`SELECT COUNT(*) FROM group_members
		WHERE group_id = ? AND user_id = ? AND status = 'member'`, groupID, 1).Scan(&count); err != nil || count != 1 {
		t.Fatalf("creator membership count=%d err=%v", count, err)
	}

	detail := decodeObject(t, requestAs(t, http.MethodGet, "/api/groups/"+strconv.FormatInt(groupID, 10), "", 1), http.StatusOK)
	if detail["my_status"] != "member" || detail["members"] == nil || detail["requests"] == nil {
		t.Fatalf("creator detail: %#v", detail)
	}
	if members := detail["members"].([]any); len(members) != 1 {
		t.Fatalf("creator detail members: %#v", detail["members"])
	}
	if requests := detail["requests"].([]any); len(requests) != 0 {
		t.Fatalf("creator detail requests: %#v", detail["requests"])
	}

	nonMember := decodeObject(t, requestAs(t, http.MethodGet, "/api/groups/2", "", 3), http.StatusOK)
	if nonMember["my_status"] != "none" {
		t.Fatalf("non-member status: %#v", nonMember)
	}
	for _, key := range []string{"members", "requests"} {
		if _, ok := nonMember[key]; ok {
			t.Fatalf("non-member received %s: %#v", key, nonMember)
		}
	}

	checkError(t, requestAs(t, http.MethodGet, "/api/groups/999999", "", 1), http.StatusNotFound)
	checkError(t, requestAs(t, http.MethodGet, "/api/groups/not-a-number", "", 1), http.StatusBadRequest)
}

func TestGroupsInviteAndJoin(t *testing.T) {
	d := setupApp(t)

	// Lefteris follows Kostas, so Kostas may invite him to Vue study.
	if _, err := d.Exec(`INSERT INTO follows (follower_id, followed_id, status) VALUES (3, 2, 'accepted')`); err != nil {
		t.Fatal(err)
	}

	invited := decodeObject(t,
		requestAs(t, http.MethodPost, "/api/groups/2/invite", `{"user_id":3}`, 2),
		http.StatusCreated)
	if invited["status"] != "invited" {
		t.Fatalf("invite response: %#v", invited)
	}
	var count int
	if err := d.QueryRow(`SELECT COUNT(*) FROM notifications
		WHERE user_id = 3 AND type = 'group_invite' AND from_user_id = 2 AND ref_id = 2`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("invite notification count=%d err=%v", count, err)
	}
	checkError(t, requestAs(t, http.MethodPost, "/api/groups/2/invite", `{"user_id":3}`, 2), http.StatusConflict)
	checkError(t, requestAs(t, http.MethodPost, "/api/groups/2/invite", `{"user_id":1}`, 2), http.StatusConflict)
	checkError(t, requestAs(t, http.MethodPost, "/api/groups/2/invite", `{"user_id":1000}`, 2), http.StatusForbidden)
	checkError(t, requestAs(t, http.MethodPost, "/api/groups/2/invite", `{"user_id":0}`, 2), http.StatusBadRequest)
	checkError(t, requestAs(t, http.MethodPost, "/api/groups/1/invite", `{"user_id":3}`, 1000), http.StatusNotFound)

	// Helen is invited to Vue study; joining accepts the invitation and clears the bell row.
	joined := decodeObject(t, requestAs(t, http.MethodPost, "/api/groups/2/join", "", 1), http.StatusOK)
	if joined["status"] != "member" {
		t.Fatalf("join from invited: %#v", joined)
	}
	var status string
	if err := d.QueryRow("SELECT status FROM group_members WHERE group_id = 2 AND user_id = 1").Scan(&status); err != nil || status != "member" {
		t.Fatalf("membership status=%q err=%v", status, err)
	}
	if err := d.QueryRow(`SELECT COUNT(*) FROM notifications
		WHERE user_id = 1 AND type = 'group_invite' AND ref_id = 2`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("accepted invite notification remains: count=%d err=%v", count, err)
	}
	checkError(t, requestAs(t, http.MethodPost, "/api/groups/2/join", "", 1), http.StatusConflict)

	requested := decodeObject(t,
		requestAs(t, http.MethodPost, "/api/groups/1/join", "", testUserID),
		http.StatusCreated)
	if requested["status"] != "requested" {
		t.Fatalf("join response: %#v", requested)
	}
	if err := d.QueryRow(`SELECT COUNT(*) FROM notifications
		WHERE user_id = 1 AND type = 'group_request' AND from_user_id = ? AND ref_id = 1`,
		testUserID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("join notification count=%d err=%v", count, err)
	}
	checkError(t, requestAs(t, http.MethodPost, "/api/groups/1/join", "", testUserID), http.StatusConflict)

	checkError(t, requestAs(t, http.MethodPost, "/api/groups/1/requests/1000/accept", "", 2), http.StatusForbidden)
	accepted := decodeObject(t,
		requestAs(t, http.MethodPost, "/api/groups/1/requests/1000/accept", "", 1),
		http.StatusOK)
	if accepted["status"] != "accepted" {
		t.Fatalf("accept response: %#v", accepted)
	}
	if err := d.QueryRow("SELECT status FROM group_members WHERE group_id = 1 AND user_id = 1000").Scan(&status); err != nil || status != "member" {
		t.Fatalf("accepted membership status=%q err=%v", status, err)
	}
	if err := d.QueryRow(`SELECT COUNT(*) FROM notifications
		WHERE user_id = 1 AND type = 'group_request' AND from_user_id = 1000`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("accepted request notification remains: count=%d err=%v", count, err)
	}
	checkError(t, requestAs(t, http.MethodPost, "/api/groups/1/requests/1000/accept", "", 1), http.StatusNotFound)

	if _, err := d.Exec(`INSERT INTO group_members (group_id, user_id, status) VALUES (2, 1000, 'requested')`); err != nil {
		t.Fatal(err)
	}
	declined := decodeObject(t,
		requestAs(t, http.MethodPost, "/api/groups/2/requests/1000/decline", "", 2),
		http.StatusOK)
	if declined["status"] != "declined" {
		t.Fatalf("decline response: %#v", declined)
	}
	checkError(t, requestAs(t, http.MethodPost, "/api/groups/2/requests/1000/decline", "", 2), http.StatusNotFound)

	if _, err := d.Exec(`INSERT INTO group_members (group_id, user_id, status) VALUES (2, 1000, 'invited')`); err != nil {
		t.Fatal(err)
	}
	acceptedInvite := decodeObject(t,
		requestAs(t, http.MethodPost, "/api/groups/2/invitation/accept", "", 1000),
		http.StatusOK)
	if acceptedInvite["status"] != "member" {
		t.Fatalf("accept invitation response: %#v", acceptedInvite)
	}
	checkError(t, requestAs(t, http.MethodPost, "/api/groups/2/invitation/accept", "", 1000), http.StatusNotFound)

	declinedInvite := decodeObject(t,
		requestAs(t, http.MethodPost, "/api/groups/2/invitation/decline", "", 3),
		http.StatusOK)
	if declinedInvite["status"] != "declined" {
		t.Fatalf("decline invitation response: %#v", declinedInvite)
	}
	checkError(t, requestAs(t, http.MethodPost, "/api/groups/2/invitation/decline", "", 3), http.StatusNotFound)
}

func TestGroupsEvents(t *testing.T) {
	d := setupApp(t)

	w := requestAs(t, http.MethodGet, "/api/groups/1/events", "", 2)
	if w.Code != http.StatusOK {
		t.Fatalf("events status %d: %s", w.Code, w.Body.String())
	}
	var events []groupEvent
	if err := json.Unmarshal(w.Body.Bytes(), &events); err != nil {
		t.Fatalf("decode events: %v: %s", err, w.Body.String())
	}
	if len(events) != 1 {
		t.Fatalf("events=%d: %s", len(events), w.Body.String())
	}
	if events[0].GoingCount != 1 || events[0].NotGoingCount != 1 || events[0].MyResponse != "not_going" {
		t.Fatalf("seeded event: %#v", events[0])
	}
	if _, err := time.Parse(time.RFC3339, events[0].StartsAt); err != nil {
		t.Fatalf("starts_at %q: %v", events[0].StartsAt, err)
	}
	checkError(t, requestAs(t, http.MethodGet, "/api/groups/1/events", "", testUserID), http.StatusNotFound)
	checkError(t,
		requestAs(t, http.MethodPost, "/api/groups/1/events",
			`{"title":"Not mine","description":"","starts_at":"2026-12-10T15:30:00Z"}`, testUserID),
		http.StatusNotFound)

	fields := checkError(t,
		requestAs(t, http.MethodPost, "/api/groups/1/events", `{"title":"","description":"x"}`, 1),
		http.StatusBadRequest)
	if !strings.Contains(string(fields["fields"]), "title") || !strings.Contains(string(fields["fields"]), "starts_at") {
		t.Fatalf("event validation fields: %s", fields["fields"])
	}

	created := decodeObject(t, requestAs(t, http.MethodPost, "/api/groups/1/events",
		`{"title":"  Planning  ","description":"","starts_at":"2026-12-10T15:30:00+02:00"}`, 1),
		http.StatusCreated)
	if created["starts_at"] != "2026-12-10T13:30:00Z" || created["my_response"] != "none" {
		t.Fatalf("created event: %#v", created)
	}
	eventID := int64(created["id"].(float64))
	var stored string
	if err := d.QueryRow("SELECT starts_at FROM events WHERE id = ?", eventID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored != "2026-12-10T13:30:00Z" {
		t.Fatalf("stored starts_at=%q", stored)
	}

	for _, userID := range []int64{2, 3} {
		var count int
		if err := d.QueryRow(`SELECT COUNT(*) FROM notifications
			WHERE user_id = ? AND type = 'group_event' AND from_user_id = 1 AND ref_id = ?`,
			userID, eventID).Scan(&count); err != nil || count != 1 {
			t.Fatalf("event notification for %d: count=%d err=%v", userID, count, err)
		}
	}
	var count int
	if err := d.QueryRow(`SELECT COUNT(*) FROM notifications
		WHERE user_id = 1 AND type = 'group_event' AND ref_id = ?`, eventID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("creator event notification: count=%d err=%v", count, err)
	}

	answered := decodeObject(t,
		requestAs(t, http.MethodPut, "/api/events/"+strconv.FormatInt(eventID, 10)+"/response", `{"response":"going"}`, 2),
		http.StatusOK)
	if answered["response"] != "going" {
		t.Fatalf("answer response: %#v", answered)
	}
	decodeObject(t,
		requestAs(t, http.MethodPut, "/api/events/"+strconv.FormatInt(eventID, 10)+"/response", `{"response":"not_going"}`, 2),
		http.StatusOK)
	if err := d.QueryRow(`SELECT COUNT(*) FROM event_responses WHERE event_id = ? AND user_id = 2`, eventID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("duplicate response: count=%d err=%v", count, err)
	}
	if err := d.QueryRow(`SELECT response FROM event_responses WHERE event_id = ? AND user_id = 2`, eventID).Scan(&stored); err != nil || stored != "not_going" {
		t.Fatalf("response=%q err=%v", stored, err)
	}

	w = requestAs(t, http.MethodGet, "/api/groups/1/events", "", 2)
	var listed []groupEvent
	if err := json.Unmarshal(w.Body.Bytes(), &listed); err != nil {
		t.Fatalf("decode updated events: %v: %s", err, w.Body.String())
	}
	found := false
	for _, e := range listed {
		if e.ID == eventID {
			found = true
			if e.GoingCount != 0 || e.NotGoingCount != 1 || e.MyResponse != "not_going" {
				t.Fatalf("updated counts: %#v", e)
			}
		}
	}
	if !found {
		t.Fatal("event not found in list")
	}

	checkError(t,
		requestAs(t, http.MethodPut, "/api/events/"+strconv.FormatInt(eventID, 10)+"/response", `{"response":"going"}`, testUserID),
		http.StatusNotFound)
	checkError(t,
		requestAs(t, http.MethodPut, "/api/events/"+strconv.FormatInt(eventID, 10)+"/response", `{"response":"maybe"}`, 2),
		http.StatusBadRequest)
	checkError(t,
		requestAs(t, http.MethodPut, "/api/events/999999/response", `{"response":"going"}`, 2),
		http.StatusNotFound)
}

func TestGroupsLeaveAndDelete(t *testing.T) {
	d := setupApp(t)

	checkError(t, requestAs(t, http.MethodDelete, "/api/groups/1", "", 3), http.StatusForbidden)
	checkError(t, requestAs(t, http.MethodDelete, "/api/groups/1", "", testUserID), http.StatusNotFound)

	creatorLeave := requestAs(t, http.MethodPost, "/api/groups/1/leave", "", 1)
	checkError(t, creatorLeave, http.StatusForbidden)
	if !strings.Contains(creatorLeave.Body.String(), "Delete the group instead.") {
		t.Fatalf("creator leave message: %s", creatorLeave.Body.String())
	}
	checkError(t, requestAs(t, http.MethodPost, "/api/groups/2/leave", "", 1), http.StatusNotFound)

	if _, err := d.Exec(`INSERT INTO event_responses (event_id, user_id, response) VALUES (1, 3, 'going')`); err != nil {
		t.Fatal(err)
	}
	tab := &wsClient{userID: 3, send: make(chan []byte, 1), done: make(chan struct{})}
	wsMu.Lock()
	wsClients[3] = map[*wsClient]bool{tab: true}
	wsMu.Unlock()
	t.Cleanup(func() {
		wsMu.Lock()
		delete(wsClients, 3)
		wsMu.Unlock()
	})
	left := decodeObject(t, requestAs(t, http.MethodPost, "/api/groups/1/leave", "", 3), http.StatusOK)
	if left["status"] != "left" {
		t.Fatalf("leave response: %#v", left)
	}
	select {
	case raw := <-tab.send:
		var message wsMessage
		if err := json.Unmarshal(raw, &message); err != nil || message.Type != "notifications.changed" {
			t.Fatalf("leave message: err=%v raw=%s", err, raw)
		}
	case <-time.After(time.Second):
		t.Fatal("leave sent no notifications.changed")
	}
	var count int
	if err := d.QueryRow(`SELECT COUNT(*) FROM group_members WHERE group_id = 1 AND user_id = 3`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("membership remains: count=%d err=%v", count, err)
	}
	if err := d.QueryRow(`SELECT COUNT(*) FROM event_responses WHERE event_id = 1 AND user_id = 3`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("event response remains: count=%d err=%v", count, err)
	}
	if err := d.QueryRow(`SELECT COUNT(*) FROM notifications
		WHERE user_id = 3 AND type = 'group_event'
		AND ref_id IN (SELECT id FROM events WHERE group_id = 1)`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("group event notification remains: count=%d err=%v", count, err)
	}
	for query, want := range map[string]int{
		"SELECT COUNT(*) FROM posts WHERE id = 4":          1,
		"SELECT COUNT(*) FROM comments WHERE post_id = 4":  1,
		"SELECT COUNT(*) FROM messages WHERE group_id = 1": 3,
	} {
		if err := d.QueryRow(query).Scan(&count); err != nil || count != want {
			t.Fatalf("%s: count=%d err=%v", query, count, err)
		}
	}
	checkError(t, requestAs(t, http.MethodPost, "/api/groups/1/leave", "", 3), http.StatusNotFound)

	deleted := decodeObject(t, requestAs(t, http.MethodDelete, "/api/groups/1", "", 1), http.StatusOK)
	if deleted["status"] != "deleted" {
		t.Fatalf("delete response: %#v", deleted)
	}
	for query, want := range map[string]int{
		"SELECT COUNT(*) FROM groups WHERE id = 1":                                                         0,
		"SELECT COUNT(*) FROM group_members WHERE group_id = 1":                                            0,
		"SELECT COUNT(*) FROM events WHERE group_id = 1":                                                   0,
		"SELECT COUNT(*) FROM event_responses WHERE event_id = 1":                                          0,
		"SELECT COUNT(*) FROM posts WHERE group_id = 1":                                                    0,
		"SELECT COUNT(*) FROM messages WHERE group_id = 1":                                                 0,
		"SELECT COUNT(*) FROM notifications WHERE ref_id = 1 AND type IN ('group_invite','group_request')": 0,
		"SELECT COUNT(*) FROM notifications WHERE type = 'group_event' AND ref_id = 1":                     0,
	} {
		if err := d.QueryRow(query).Scan(&count); err != nil || count != want {
			t.Fatalf("%s: count=%d err=%v", query, count, err)
		}
	}
	checkError(t, requestAs(t, http.MethodDelete, "/api/groups/1", "", 1), http.StatusNotFound)
}
