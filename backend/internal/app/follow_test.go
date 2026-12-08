package app

import (
	"net/http"
	"testing"
)

func TestFollowLifecycle(t *testing.T) {
	d := setupApp(t)

	// Lefteris follows public Helen immediately, then unfollows.
	created := decodeObject(t, requestAs(t, http.MethodPost, "/api/users/1/follow", "", 3), http.StatusCreated)
	if created["status"] != "accepted" {
		t.Fatalf("public follow is not accepted: %#v", created)
	}
	decodeObject(t, requestAs(t, http.MethodDelete, "/api/users/1/follow", "", 3), http.StatusOK)

	// Helen's request to private Lefteris stays pending and creates one notification.
	pending := decodeObject(t, requestAs(t, http.MethodPost, "/api/users/3/follow", "", 1), http.StatusCreated)
	if pending["status"] != "pending" {
		t.Fatalf("private follow is not pending: %#v", pending)
	}
	checkError(t, requestAs(t, http.MethodPost, "/api/users/3/follow", "", 1), http.StatusConflict)
	var count int
	if err := d.QueryRow(`SELECT COUNT(*) FROM notifications
		WHERE user_id = 3 AND type = 'follow_request' AND from_user_id = 1`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("follow request notification count=%d err=%v", count, err)
	}

	accepted := decodeObject(t, requestAs(t, http.MethodPost, "/api/follow-requests/1/accept", "", 3), http.StatusOK)
	if accepted["status"] != "accepted" {
		t.Fatalf("accept response: %#v", accepted)
	}
	if err := d.QueryRow(`SELECT COUNT(*) FROM notifications
		WHERE user_id = 1 AND type = 'follow_accepted' AND from_user_id = 3`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("accepted notification count=%d err=%v", count, err)
	}
	checkError(t, requestAs(t, http.MethodPost, "/api/follow-requests/1/accept", "", 3), http.StatusNotFound)
}

func TestFollowCancelAndLists(t *testing.T) {
	d := setupApp(t)

	decodeObject(t, requestAs(t, http.MethodPost, "/api/users/3/follow", "", 1), http.StatusCreated)
	decodeObject(t, requestAs(t, http.MethodDelete, "/api/users/3/follow", "", 1), http.StatusOK)
	var count int
	if err := d.QueryRow(`SELECT COUNT(*) FROM notifications
		WHERE user_id = 3 AND type = 'follow_request' AND from_user_id = 1`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("cancelled request notification remains: count=%d err=%v", count, err)
	}
	decodeObject(t, requestAs(t, http.MethodPost, "/api/users/3/follow", "", 1), http.StatusCreated)
	declined := decodeObject(t, requestAs(t, http.MethodPost, "/api/follow-requests/1/decline", "", 3), http.StatusOK)
	if declined["status"] != "declined" {
		t.Fatalf("decline response: %#v", declined)
	}

	w := requestAs(t, http.MethodGet, "/api/users/1/followers", "", 3)
	if w.Code != http.StatusOK || !containsUserID(t, w.Body.Bytes(), 2) {
		t.Fatalf("followers list: status=%d body=%s", w.Code, w.Body.String())
	}
	w = requestAs(t, http.MethodGet, "/api/users/1/following", "", 3)
	if w.Code != http.StatusOK || !containsUserID(t, w.Body.Bytes(), 2) {
		t.Fatalf("following list: status=%d body=%s", w.Code, w.Body.String())
	}
	w = requestAs(t, http.MethodGet, "/api/users/2/following", "", 1)
	if w.Code != http.StatusOK || containsUserID(t, w.Body.Bytes(), 3) {
		t.Fatalf("pending user appeared in following list: status=%d body=%s", w.Code, w.Body.String())
	}

	checkError(t, requestAs(t, http.MethodPost, "/api/users/2/follow", "", 2), http.StatusBadRequest)
	checkError(t, requestAs(t, http.MethodDelete, "/api/users/3/follow", "", 1), http.StatusNotFound)
}
