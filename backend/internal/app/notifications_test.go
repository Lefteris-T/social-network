package app

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"
)

func TestNotificationsList(t *testing.T) {
	d := setupApp(t)

	w := requestAs(t, http.MethodGet, "/api/notifications", "", 3)
	if w.Code != http.StatusOK {
		t.Fatalf("list status %d: %s", w.Code, w.Body.String())
	}
	var items []notificationItem
	if err := json.Unmarshal(w.Body.Bytes(), &items); err != nil {
		t.Fatalf("decode notifications: %v: %s", err, w.Body.String())
	}
	if len(items) != 2 {
		t.Fatalf("notifications=%d: %s", len(items), w.Body.String())
	}
	if items[0].Type != "group_event" || items[0].Sender.ID != 1 ||
		items[0].Group == nil || items[0].Group.Title != "Go study" ||
		items[0].Event == nil || items[0].Event.Title != "Go meetup" {
		t.Fatalf("event notification: %#v", items[0])
	}
	if items[1].Type != "follow_request" || items[1].Sender.ID != 2 ||
		items[1].Group != nil || items[1].Event != nil {
		t.Fatalf("follow notification: %#v", items[1])
	}

	firstPage := requestAs(t, http.MethodGet, "/api/notifications?limit=1", "", 3)
	var page []notificationItem
	if err := json.Unmarshal(firstPage.Body.Bytes(), &page); err != nil || len(page) != 1 {
		t.Fatalf("first page: err=%v body=%s", err, firstPage.Body.String())
	}
	secondPage := requestAs(t, http.MethodGet,
		"/api/notifications?limit=1&before="+strconv.FormatInt(page[0].ID, 10), "", 3)
	if err := json.Unmarshal(secondPage.Body.Bytes(), &page); err != nil || len(page) != 1 || page[0].Type != "follow_request" {
		t.Fatalf("second page: err=%v body=%s", err, secondPage.Body.String())
	}

	checkError(t, requestAs(t, http.MethodGet, "/api/notifications?before=bad", "", 3), http.StatusBadRequest)

	// The badge count covers every unread row, not only the first page.
	if _, err := d.Exec(`
		WITH RECURSIVE counter(n) AS (
			SELECT 1 UNION ALL SELECT n + 1 FROM counter WHERE n < 23
		)
		INSERT INTO notifications (user_id, type, from_user_id, ref_id)
		SELECT 3, 'follow_accepted', 1, 0 FROM counter`); err != nil {
		t.Fatal(err)
	}
	w = requestAs(t, http.MethodGet, "/api/notifications", "", 3)
	if err := json.Unmarshal(w.Body.Bytes(), &items); err != nil {
		t.Fatalf("decode full first page: %v: %s", err, w.Body.String())
	}
	if len(items) != 20 || items[0].UnreadCount != 25 {
		t.Fatalf("first page=%d unread=%d, want 20 and 25", len(items), items[0].UnreadCount)
	}
}

func TestNotificationsRead(t *testing.T) {
	d := setupApp(t)
	tabs := []*wsClient{
		{userID: 3, send: make(chan []byte, 1), done: make(chan struct{})},
		{userID: 3, send: make(chan []byte, 1), done: make(chan struct{})},
	}
	wsMu.Lock()
	wsClients[3] = map[*wsClient]bool{tabs[0]: true, tabs[1]: true}
	wsMu.Unlock()
	t.Cleanup(func() {
		wsMu.Lock()
		delete(wsClients, 3)
		wsMu.Unlock()
	})

	for i := 0; i < 2; i++ {
		response := decodeObject(t,
			requestAs(t, http.MethodPost, "/api/notifications/read", "", 3),
			http.StatusOK)
		if response["status"] != "read" {
			t.Fatalf("read response: %#v", response)
		}
		for tabIndex, tab := range tabs {
			select {
			case raw := <-tab.send:
				var message wsMessage
				if err := json.Unmarshal(raw, &message); err != nil || message.Type != "notifications.read" {
					t.Fatalf("tab %d message: err=%v raw=%s", tabIndex, err, raw)
				}
			case <-time.After(time.Second):
				t.Fatalf("tab %d did not receive notifications.read", tabIndex)
			}
		}
	}
	response := decodeObject(t,
		requestAs(t, http.MethodPost, "/api/notifications/read", "", testUserID),
		http.StatusOK)
	if response["status"] != "read" {
		t.Fatalf("empty read response: %#v", response)
	}

	var unread int
	if err := d.QueryRow(`SELECT COUNT(*) FROM notifications WHERE user_id = 3 AND read = 0`).Scan(&unread); err != nil || unread != 0 {
		t.Fatalf("unread notifications=%d err=%v", unread, err)
	}
	if err := d.QueryRow(`SELECT COUNT(*) FROM notifications WHERE user_id = 2 AND read = 0`).Scan(&unread); err != nil || unread != 1 {
		t.Fatalf("other user's unread notifications=%d err=%v", unread, err)
	}
}
