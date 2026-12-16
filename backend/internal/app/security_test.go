package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func reviewTab(t *testing.T, token string) *wsClient {
	t.Helper()
	c := &wsClient{userID: testUserID, token: token, done: make(chan struct{})}
	wsMu.Lock()
	if wsClients[testUserID] == nil {
		wsClients[testUserID] = map[*wsClient]bool{}
	}
	wsClients[testUserID][c] = true
	wsMu.Unlock()
	t.Cleanup(func() { wsMu.Lock(); delete(wsClients[testUserID], c); wsMu.Unlock() })
	return c
}
func reviewClosed(t *testing.T, c *wsClient, want bool) {
	t.Helper()
	select {
	case <-c.done:
		if !want || c.code != 4001 {
			t.Fatalf("unexpected close: want=%v code=%d", want, c.code)
		}
	default:
		if want {
			t.Fatal("tab not closed")
		}
	}
}
func reviewCreate(t *testing.T, old string) string {
	t.Helper()
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/", nil)
	if old != "" {
		r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: old})
	}
	if !sessionCreate(w, r, testUserID) {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	return w.Result().Cookies()[0].Value
}
func TestSecuritySessionInvalidation(t *testing.T) {
	t.Run("replacement and unrelated", func(t *testing.T) {
		setupApp(t)
		old := reviewCreate(t, "")
		other := reviewCreate(t, "")
		a, b, c := reviewTab(t, old), reviewTab(t, old), reviewTab(t, other)
		fresh := reviewCreate(t, old)
		reviewClosed(t, a, true)
		reviewClosed(t, b, true)
		reviewClosed(t, c, false)
		var n int
		if err := db.QueryRow("SELECT count(*) FROM sessions WHERE token IN (?,?)", old, fresh).Scan(&n); err != nil || n != 1 {
			t.Fatalf("rows=%d err=%v", n, err)
		}
	})
	t.Run("eleventh", func(t *testing.T) {
		setupApp(t)
		first := reviewCreate(t, "")
		a := reviewTab(t, first)
		for i := 0; i < 10; i++ {
			reviewCreate(t, "")
		}
		reviewClosed(t, a, true)
		var n int
		if err := db.QueryRow("SELECT count(*) FROM sessions WHERE user_id=?", testUserID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 10 {
			t.Fatal(n)
		}
	})
	t.Run("expiry", func(t *testing.T) {
		setupApp(t)
		old := reviewCreate(t, "")
		a := reviewTab(t, old)
		if _, err := db.Exec("UPDATE sessions SET expires_at='2000-01-01 00:00:00' WHERE token=?", old); err != nil {
			t.Fatal(err)
		}
		reviewCreate(t, "")
		reviewClosed(t, a, true)
	})
	t.Run("rollback", func(t *testing.T) {
		setupApp(t)
		old := reviewCreate(t, "")
		a := reviewTab(t, old)
		if _, err := db.Exec("CREATE TRIGGER review_fail BEFORE INSERT ON sessions BEGIN SELECT RAISE(FAIL, 'reject'); END"); err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/", nil)
		r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: old})
		if sessionCreate(w, r, testUserID) {
			t.Fatal("expected failure")
		}
		reviewClosed(t, a, false)
		var n int
		if err := db.QueryRow("SELECT count(*) FROM sessions WHERE token=?", old).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatal("deletion not rolled back")
		}
	})
	t.Run("concurrent", func(t *testing.T) {
		setupApp(t)
		var wg sync.WaitGroup
		results := make(chan string, 20)
		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				w := httptest.NewRecorder()
				r := httptest.NewRequest("POST", "/", nil)
				if !sessionCreate(w, r, testUserID) {
					results <- fmt.Sprintf("failure %d", w.Code)
					return
				}
				results <- ""
			}()
		}
		wg.Wait()
		close(results)
		for s := range results {
			if s != "" {
				t.Error(s)
			}
		}
		var n int
		if err := db.QueryRow("SELECT count(*) FROM sessions WHERE user_id=?", testUserID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 10 {
			t.Fatal(n)
		}
	})
}
func TestSecurityWebSocketRateLimit(t *testing.T) {
	var a, b wsRateLimiter
	now := time.Now()
	for i := 0; i < 20; i++ {
		if !a.allow(now) {
			t.Fatal(i)
		}
	}
	for i := 0; i < 5; i++ {
		if a.allow(now) {
			t.Fatal("allowed excess")
		}
	}
	if !b.allow(now) {
		t.Fatal("independent limiter")
	}
	if !a.allow(now.Add(10 * time.Second)) {
		t.Fatal("window did not expire")
	}
	for i := 0; i < 10000; i++ {
		a.allow(now.Add(time.Duration(i) * time.Second))
	}
	if len(a.timestamps) > 20 || cap(a.timestamps) > 40 {
		t.Fatalf("unbounded: %d %d", len(a.timestamps), cap(a.timestamps))
	}
}

func TestSecurityLoginRateLimit(t *testing.T) {
	setupApp(t)
	key := loginKey{email: "test-user@example.invalid", ip: "192.0.2.42"}
	loginMu.Lock()
	delete(loginAttempts, key)
	loginMu.Unlock()
	t.Cleanup(func() {
		loginMu.Lock()
		delete(loginAttempts, key)
		loginMu.Unlock()
	})

	for i := 0; i < 6; i++ {
		body := `{"email":" TEST-USER@EXAMPLE.INVALID ","password":"incorrect"}`
		r := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
		r.RemoteAddr = "192.0.2.42:1234"
		w := httptest.NewRecorder()
		authLogin(w, r)
		want := http.StatusUnauthorized
		if i == 5 {
			want = http.StatusTooManyRequests
		}
		if w.Code != want {
			t.Fatalf("attempt %d: status %d, want %d", i+1, w.Code, want)
		}
		if i == 5 && w.Header().Get("Retry-After") == "" {
			t.Fatal("missing Retry-After")
		}
	}
}
func TestSecurityRegistrationAfterInvalidation(t *testing.T) {
	setupApp(t)
	old := reviewCreate(t, "")
	entered := make(chan struct{})
	release := make(chan struct{})
	srv := httptest.NewServer(requireLogin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { close(entered); <-release; wsServe(w, r) })))
	defer srv.Close()
	var releaseOnce sync.Once
	defer releaseOnce.Do(func() { close(release) })
	type result struct {
		c   *websocket.Conn
		err error
	}
	out := make(chan result, 1)
	go func() {
		h := http.Header{}
		h.Set("Cookie", sessionCookieName+"="+old)
		c, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), h)
		out <- result{c, err}
	}()
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("auth timed out")
	}
	reviewCreate(t, old)
	releaseOnce.Do(func() { close(release) })
	res := <-out
	if res.err != nil {
		t.Fatal(res.err)
	}
	defer res.c.Close()
	res.c.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, _, err := res.c.ReadMessage()
	if !websocket.IsCloseError(err, 4001) {
		t.Fatalf("expected close 4001: %v", err)
	}
	wsMu.Lock()
	n := len(wsClients[testUserID])
	wsMu.Unlock()
	if n != 0 {
		t.Fatal("invalid client registered")
	}
}
func TestSecurityWebSocketRateIntegration(t *testing.T) {
	setupApp(t)
	token := reviewCreate(t, "")
	srv := httptest.NewServer(requireLogin(http.HandlerFunc(wsServe)))
	defer srv.Close()
	h := http.Header{}
	h.Set("Cookie", sessionCookieName+"="+token)
	c, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), h)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	checkInitialPresence(t, c)
	for i := 0; i < 25; i++ {
		if err := c.WriteMessage(websocket.TextMessage, []byte("bad")); err != nil {
			t.Fatal(err)
		}
	}
	c.SetReadDeadline(time.Now().Add(3 * time.Second))
	for i := 0; i < 25; i++ {
		_, data, err := c.ReadMessage()
		if err != nil {
			t.Fatal(i, err)
		}
		want := "Invalid message."
		if i >= 20 {
			want = "Too many messages."
		}
		if !strings.Contains(string(data), want) {
			t.Fatalf("%d: %s", i, data)
		}
	}
	if err := c.WriteMessage(websocket.TextMessage, []byte("bad")); err != nil {
		t.Fatal(err)
	}
	_, data, err := c.ReadMessage()
	if err != nil || !strings.Contains(string(data), "Too many messages.") {
		t.Fatalf("open check %s %v", data, err)
	}
}

func TestSecurityWebSocketOriginAndSize(t *testing.T) {
	setupApp(t)
	token := reviewCreate(t, "")
	srv := httptest.NewServer(requireLogin(http.HandlerFunc(wsServe)))
	defer srv.Close()
	url := "ws" + strings.TrimPrefix(srv.URL, "http")
	header := http.Header{}
	header.Set("Cookie", sessionCookieName+"="+token)
	header.Set("Origin", "http://evil.example")
	conn, response, err := websocket.DefaultDialer.Dial(url, header)
	if conn != nil {
		conn.Close()
	}
	if err == nil || response == nil || response.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin upgrade: response=%v err=%v", response, err)
	}
	response.Body.Close()

	header.Del("Origin")
	conn, _, err = websocket.DefaultDialer.Dial(url, header)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	checkInitialPresence(t, conn)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(strings.Repeat("x", 20000))); err != nil {
		t.Fatal(err)
	}
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, _, err = conn.ReadMessage()
	if !websocket.IsCloseError(err, websocket.CloseMessageTooBig) {
		t.Fatalf("expected close 1009: %v", err)
	}
}

func checkInitialPresence(t *testing.T, conn *websocket.Conn) {
	t.Helper()
	if err := conn.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	var message wsMessage
	if err := conn.ReadJSON(&message); err != nil {
		t.Fatal(err)
	}
	if message.Type != "presence.list" || !json.Valid(message.Data) {
		t.Fatalf("expected presence.list, got %+v", message)
	}
}
