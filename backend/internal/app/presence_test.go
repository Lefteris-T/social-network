package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// Presence (#17). The users below are not in the seed of #5.
const (
	presA int64 = 3001 // follows B (accepted)
	presB int64 = 3002
	presC int64 = 3003 // no follow with anyone
	presD int64 = 3004 // a pending follow to B
)

type presenceEnv struct {
	t   *testing.T
	url string // ws://.../ws
}

// presenceSetup starts the app with A, B, C and D, and a test server.
func presenceSetup(t *testing.T) *presenceEnv {
	t.Helper()
	d := setupApp(t)
	for _, id := range []int64{presA, presB, presC, presD} {
		if _, err := d.Exec(`INSERT INTO users
			(id, email, password_hash, first_name, last_name, date_of_birth, is_public)
			VALUES (?, ?, ?, 'Pres', 'Ence', '2000-01-01', 1)`,
			id, fmt.Sprintf("presence%d@example.invalid", id), dummyHash); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.Exec(`INSERT INTO follows (follower_id, followed_id, status) VALUES
		(?, ?, 'accepted'), (?, ?, 'pending')`, presA, presB, presD, presB); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(Routes())
	t.Cleanup(srv.Close)
	// Cleanups run last-in first-out: the tabs close first, then this waits
	// until every readLoop (and its remove) has ended, and only then does
	// setupApp put db back. A late remove would call canMessage with no database.
	t.Cleanup(wsReaders.Wait)
	return &presenceEnv{t: t, url: "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws"}
}

// tab opens one tab of the user, as the website does (same origin, cookie).
func (e *presenceEnv) tab(userID int64) *websocket.Conn {
	e.t.Helper()
	token := uuid.NewString()
	if _, err := db.Exec("INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, '2099-01-01 00:00:00')", token, userID); err != nil {
		e.t.Fatal(err)
	}
	origin := "http" + strings.TrimSuffix(strings.TrimPrefix(e.url, "ws"), "/ws")
	conn, _, err := websocket.DefaultDialer.Dial(e.url, http.Header{
		"Cookie": {sessionCookieName + "=" + token},
		"Origin": {origin},
	})
	if err != nil {
		e.t.Fatalf("tab of %d: %v", userID, err)
	}
	e.t.Cleanup(func() { conn.Close() })
	return conn
}

// read returns the next message of the tab as "type data".
func (e *presenceEnv) read(conn *websocket.Conn) string {
	e.t.Helper()
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, raw, err := conn.ReadMessage()
	if err != nil {
		e.t.Fatalf("read: %v", err)
	}
	var msg wsMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		e.t.Fatal(err)
	}
	return msg.Type + " " + string(msg.Data)
}

var presenceMarker atomic.Int64

// received sends a marker to every tab of the user, and returns the
// presence messages that this tab got before it. Messages of one tab keep
// their order, so this shows what has arrived so far, without a timeout.
func (e *presenceEnv) received(conn *websocket.Conn, userID int64) []string {
	e.t.Helper()
	time.Sleep(50 * time.Millisecond) // let a closing tab finish its remove
	n := presenceMarker.Add(1)
	wsSendUser(userID, "test.marker", n)
	got := []string{}
	for {
		m := e.read(conn)
		if m == fmt.Sprintf("test.marker %d", n) {
			return got
		}
		if strings.HasPrefix(m, "presence.") {
			got = append(got, m)
		}
	}
}

func (e *presenceEnv) expect(conn *websocket.Conn, userID int64, want ...string) {
	e.t.Helper()
	if want == nil {
		want = []string{}
	}
	if got := e.received(conn, userID); !reflect.DeepEqual(got, want) {
		e.t.Fatalf("user %d got %q, want %q", userID, got, want)
	}
}

// waitTabs waits until the user has n open tabs on the server.
func (e *presenceEnv) waitTabs(userID int64, n int) {
	e.t.Helper()
	for i := 0; i < 100; i++ {
		wsMu.Lock()
		got := len(wsClients[userID])
		wsMu.Unlock()
		if got == n {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	e.t.Fatalf("user %d never had %d tabs", userID, n)
}

func list(ids ...int64) string {
	b, _ := json.Marshal(presenceListData{UserIDs: append([]int64{}, ids...)})
	return "presence.list " + string(b)
}

func online(id int64) string  { return fmt.Sprintf(`presence.online {"user_id":%d}`, id) }
func offline(id int64) string { return fmt.Sprintf(`presence.offline {"user_id":%d}`, id) }

func TestPresenceTabs(t *testing.T) {
	e := presenceSetup(t)

	a := e.tab(presA)
	e.expect(a, presA, list()) // B is offline: [], never null
	c := e.tab(presC)
	e.expect(c, presC, list())
	d := e.tab(presD)
	e.expect(d, presD, list())

	// A follows B. B connects.
	b1 := e.tab(presB)
	e.expect(b1, presB, list(presA))
	e.expect(a, presA, online(presB))
	e.expect(c, presC) // C has no follow with B
	e.expect(d, presD) // a pending follow does not count

	// B opens a second tab: A gets nothing new.
	b2 := e.tab(presB)
	e.expect(b2, presB, list(presA))
	e.expect(a, presA)

	// B closes one of two tabs: A gets nothing.
	b2.Close()
	e.waitTabs(presB, 1)
	e.expect(a, presA)

	// B closes the last tab: A gets presence.offline, once.
	b1.Close()
	e.waitTabs(presB, 0)
	e.expect(a, presA, offline(presB))
	e.expect(c, presC)
	e.expect(d, presD)
}

func TestPresenceFollowChanges(t *testing.T) {
	e := presenceSetup(t)
	a := e.tab(presA)
	e.expect(a, presA, list())
	b := e.tab(presB)
	e.expect(b, presB, list(presA))
	e.expect(a, presA, online(presB))

	// A unfollows B: both get a new list without the other.
	decodeObject(t, requestAs(t, http.MethodDelete, fmt.Sprintf("/api/users/%d/follow", presB), "", presA), http.StatusOK)
	e.expect(a, presA, list())
	e.expect(b, presB, list())

	// A follows B again. B is public, so it is accepted at once.
	decodeObject(t, requestAs(t, http.MethodPost, fmt.Sprintf("/api/users/%d/follow", presB), "", presA), http.StatusCreated)
	e.expect(a, presA, list(presB))
	e.expect(b, presB, list(presA))

	// B goes private. A unfollows, then asks again: pending changes nothing.
	if _, err := db.Exec("UPDATE users SET is_public = 0 WHERE id = ?", presB); err != nil {
		t.Fatal(err)
	}
	decodeObject(t, requestAs(t, http.MethodDelete, fmt.Sprintf("/api/users/%d/follow", presB), "", presA), http.StatusOK)
	e.expect(a, presA, list())
	e.expect(b, presB, list())
	decodeObject(t, requestAs(t, http.MethodPost, fmt.Sprintf("/api/users/%d/follow", presB), "", presA), http.StatusCreated)
	e.expect(a, presA)
	e.expect(b, presB)

	// Cancelling a pending request changes nothing either.
	decodeObject(t, requestAs(t, http.MethodDelete, fmt.Sprintf("/api/users/%d/follow", presB), "", presA), http.StatusOK)
	e.expect(a, presA)
	e.expect(b, presB)

	// B declines a request: nothing. B accepts one: both get the other.
	decodeObject(t, requestAs(t, http.MethodPost, fmt.Sprintf("/api/users/%d/follow", presB), "", presA), http.StatusCreated)
	decodeObject(t, requestAs(t, http.MethodPost, fmt.Sprintf("/api/follow-requests/%d/decline", presA), "", presB), http.StatusOK)
	e.expect(a, presA)
	e.expect(b, presB)
	decodeObject(t, requestAs(t, http.MethodPost, fmt.Sprintf("/api/users/%d/follow", presB), "", presA), http.StatusCreated)
	decodeObject(t, requestAs(t, http.MethodPost, fmt.Sprintf("/api/follow-requests/%d/accept", presA), "", presB), http.StatusOK)
	e.expect(a, presA, list(presB))
	e.expect(b, presB, list(presA))
}

func TestPresenceDeleteAccount(t *testing.T) {
	e := presenceSetup(t)
	a := e.tab(presA)
	e.expect(a, presA, list())
	e.tab(presB)
	e.expect(a, presA, online(presB))

	// B deletes the account: A gets presence.offline with B, once.
	decodeObject(t, requestAs(t, http.MethodDelete, "/api/me", `{"password":"password123"}`, presB), http.StatusOK)
	e.waitTabs(presB, 0)
	e.expect(a, presA, offline(presB))
}
