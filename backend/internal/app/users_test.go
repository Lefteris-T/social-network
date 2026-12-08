package app

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func requestAs(t *testing.T, method, target, body string, userID int64) *httptest.ResponseRecorder {
	t.Helper()
	token := uuid.NewString()
	if _, err := db.Exec("INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, '2099-01-01 00:00:00')", token, userID); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	w := httptest.NewRecorder()
	Routes().ServeHTTP(w, r)
	return w
}

func decodeObject(t *testing.T, w *httptest.ResponseRecorder, status int) map[string]any {
	t.Helper()
	if w.Code != status {
		t.Fatalf("status %d, want %d: %s", w.Code, status, w.Body.String())
	}
	var result map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v: %s", err, w.Body.String())
	}
	return result
}

func multipartWriter(t *testing.T, body *bytes.Buffer, fields map[string]string) string {
	t.Helper()
	w := multipart.NewWriter(body)
	for name, value := range fields {
		if err := w.WriteField(name, value); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return w.FormDataContentType()
}

func containsUserID(t *testing.T, body []byte, id int64) bool {
	t.Helper()
	var users []userSummary
	if err := json.Unmarshal(body, &users); err != nil {
		t.Fatalf("decode user list: %v: %s", err, body)
	}
	for _, user := range users {
		if user.ID == id {
			return true
		}
	}
	return false
}

func TestUsersListAndProfilePrivacy(t *testing.T) {
	setupApp(t)

	w := requestAs(t, http.MethodGet, "/api/users", "", 1)
	if w.Code != http.StatusOK {
		t.Fatalf("list status %d: %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "email") {
		t.Fatalf("user list leaked email: %s", w.Body.String())
	}

	visible := decodeObject(t, requestAs(t, http.MethodGet, "/api/users/2", "", 1), http.StatusOK)
	if visible["can_see"] != true || visible["email"] != "kostas@test.com" {
		t.Fatalf("accepted follower did not receive full profile: %#v", visible)
	}
	if visible["i_follow"] != "accepted" || visible["follows_me"] != "accepted" {
		t.Fatalf("wrong relationship: %#v", visible)
	}

	hidden := decodeObject(t, requestAs(t, http.MethodGet, "/api/users/3", "", 1), http.StatusOK)
	if hidden["can_see"] != false || hidden["i_follow"] != "none" {
		t.Fatalf("private profile state: %#v", hidden)
	}
	for _, key := range []string{"email", "date_of_birth", "about_me", "created_groups"} {
		if _, ok := hidden[key]; ok {
			t.Fatalf("private profile leaked %s: %#v", key, hidden)
		}
	}

	checkError(t, requestAs(t, http.MethodGet, "/api/users/not-a-number", "", 1), http.StatusBadRequest)
	checkError(t, requestAs(t, http.MethodGet, "/api/users/999999", "", 1), http.StatusNotFound)
	checkError(t, requestAs(t, http.MethodGet, "/api/users/3/followers", "", 1), http.StatusNotFound)
}

func TestUsersPrivacyAndPassword(t *testing.T) {
	d := setupApp(t)

	privacy := decodeObject(t, requestAs(t, http.MethodPut, "/api/me/privacy", `{"is_public":true}`, 3), http.StatusOK)
	if privacy["is_public"] != true {
		t.Fatalf("privacy response: %#v", privacy)
	}
	var public bool
	if err := d.QueryRow("SELECT is_public FROM users WHERE id = 3").Scan(&public); err != nil || !public {
		t.Fatalf("privacy not saved: %v, %v", public, err)
	}
	var status string
	if err := d.QueryRow("SELECT status FROM follows WHERE follower_id = 2 AND followed_id = 3").Scan(&status); err != nil || status != "pending" {
		t.Fatalf("privacy change altered pending request: status=%q err=%v", status, err)
	}
	checkError(t, requestAs(t, http.MethodPut, "/api/me/privacy", `{}`, 3), http.StatusBadRequest)

	currentToken := uuid.NewString()
	otherToken := uuid.NewString()
	for _, token := range []string{currentToken, otherToken} {
		if _, err := d.Exec("INSERT INTO sessions (token, user_id, expires_at) VALUES (?, 1, '2099-01-01 00:00:00')", token); err != nil {
			t.Fatal(err)
		}
	}
	otherTab := &wsClient{userID: 1, token: otherToken, done: make(chan struct{})}
	wsMu.Lock()
	wsClients[1] = map[*wsClient]bool{otherTab: true}
	wsMu.Unlock()
	t.Cleanup(func() {
		wsMu.Lock()
		delete(wsClients, 1)
		wsMu.Unlock()
	})
	r := httptest.NewRequest(http.MethodPut, "/api/me/password", strings.NewReader(`{"current_password":"password123","new_password":"new-password"}`))
	r.Header.Set("Content-Type", "application/json")
	r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: currentToken})
	w := httptest.NewRecorder()
	Routes().ServeHTTP(w, r)
	decodeObject(t, w, http.StatusOK)

	var count int
	if err := d.QueryRow("SELECT COUNT(*) FROM sessions WHERE token = ?", currentToken).Scan(&count); err != nil || count != 1 {
		t.Fatalf("current session was not kept: count=%d err=%v", count, err)
	}
	if err := d.QueryRow("SELECT COUNT(*) FROM sessions WHERE token = ?", otherToken).Scan(&count); err != nil || count != 0 {
		t.Fatalf("other session was not deleted: count=%d err=%v", count, err)
	}
	select {
	case <-otherTab.done:
		if otherTab.code != wsCloseLogout {
			t.Fatalf("other tab close code=%d", otherTab.code)
		}
	default:
		t.Fatal("other session WebSocket was not closed")
	}
	var hash string
	if err := d.QueryRow("SELECT password_hash FROM users WHERE id = 1").Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte("new-password")) != nil {
		t.Fatal("new password was not saved")
	}

	wrong := requestAs(t, http.MethodPut, "/api/me/password", `{"current_password":"wrong","new_password":"another-password"}`, 2)
	fields := checkError(t, wrong, http.StatusBadRequest)
	if !bytes.Contains(fields["fields"], []byte("current_password")) {
		t.Fatalf("wrong password field missing: %s", wrong.Body.String())
	}
}

func TestUsersDeleteRequiresPassword(t *testing.T) {
	d := setupApp(t)
	hash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	res, err := d.Exec(`INSERT INTO users (email, password_hash, first_name, last_name, date_of_birth, is_public)
		VALUES ('delete@test.invalid', ?, 'Delete', 'Me', '2000-01-01', 1)`, string(hash))
	if err != nil {
		t.Fatal(err)
	}
	userID, _ := res.LastInsertId()
	group, err := d.Exec("INSERT INTO groups (creator_id, title, description) VALUES (?, 'Deleted group', 'test')", userID)
	if err != nil {
		t.Fatal(err)
	}
	groupID, _ := group.LastInsertId()
	deletedTab := &wsClient{userID: userID, token: "deleted-session", done: make(chan struct{})}
	wsMu.Lock()
	wsClients[userID] = map[*wsClient]bool{deletedTab: true}
	wsMu.Unlock()
	t.Cleanup(func() {
		wsMu.Lock()
		delete(wsClients, userID)
		wsMu.Unlock()
	})

	checkError(t, requestAs(t, http.MethodDelete, "/api/me", `{"password":"wrong"}`, userID), http.StatusBadRequest)
	var count int
	if err := d.QueryRow("SELECT COUNT(*) FROM users WHERE id = ?", userID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("wrong password deleted account: count=%d err=%v", count, err)
	}

	w := requestAs(t, http.MethodDelete, "/api/me", `{"password":"password123"}`, userID)
	decodeObject(t, w, http.StatusOK)
	if err := d.QueryRow("SELECT COUNT(*) FROM users WHERE id = ?", userID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("account remains: count=%d err=%v", count, err)
	}
	if err := d.QueryRow("SELECT COUNT(*) FROM groups WHERE id = ?", groupID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("created group remains: count=%d err=%v", count, err)
	}
	select {
	case <-deletedTab.done:
		if deletedTab.code != wsCloseLogout {
			t.Fatalf("deleted account tab close code=%d", deletedTab.code)
		}
	default:
		t.Fatal("deleted account WebSocket was not closed")
	}
	cookies := w.Result().Cookies()
	if len(cookies) == 0 || cookies[0].Name != sessionCookieName || cookies[0].MaxAge >= 0 {
		t.Fatalf("session cookie was not cleared: %#v", cookies)
	}
}

func TestImageCleanup(t *testing.T) {
	d := setupApp(t)
	uploads := filepath.Join(dataDir, "uploads")
	used := uuid.NewString() + ".png"
	orphan := uuid.NewString() + ".png"
	recent := uuid.NewString() + ".png"
	for _, name := range []string{used, orphan, recent} {
		if err := os.WriteFile(filepath.Join(uploads, name), []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	old := time.Now().Add(-2 * time.Minute)
	for _, name := range []string{used, orphan} {
		if err := os.Chtimes(filepath.Join(uploads, name), old, old); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.Exec("UPDATE users SET avatar = ? WHERE id = ?", used, testUserID); err != nil {
		t.Fatal(err)
	}
	imageCleanup()
	if _, err := os.Stat(filepath.Join(uploads, used)); err != nil {
		t.Fatalf("used upload removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(uploads, orphan)); !os.IsNotExist(err) {
		t.Fatalf("old orphan remains: %v", err)
	}
	if _, err := os.Stat(filepath.Join(uploads, recent)); err != nil {
		t.Fatalf("recent upload removed: %v", err)
	}
}

func TestUsersUpdate(t *testing.T) {
	setupApp(t)
	makeRequest := func(email, nickname string) *httptest.ResponseRecorder {
		var body bytes.Buffer
		mw := multipartWriter(t, &body, map[string]string{
			"email": email, "first_name": "Helen", "last_name": "Papadaki",
			"date_of_birth": "1995-03-14", "nickname": nickname, "about_me": "I study Go.",
		})
		r := httptest.NewRequest(http.MethodPut, "/api/me", &body)
		r.Header.Set("Content-Type", mw)
		r = r.WithContext(context.WithValue(r.Context(), userIDKey, int64(1)))
		w := httptest.NewRecorder()
		usersUpdate(w, r)
		return w
	}

	updated := decodeObject(t, makeRequest("helen@test.com", "new-nickname"), http.StatusOK)
	if updated["nickname"] != "new-nickname" {
		t.Fatalf("nickname was not updated: %#v", updated)
	}

	w := makeRequest("kostas@test.com", "new-nickname")
	fields := checkError(t, w, http.StatusConflict)
	if !bytes.Contains(fields["fields"], []byte("email")) {
		t.Fatalf("email field missing: %s", w.Body.String())
	}
}
