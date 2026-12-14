package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

// The desktop app (#16): the Bearer token and the CORS allow list.

const originsUserID int64 = 2001 // password123, the seed hash

// originsSetup starts the app and logs in a user with a real password.
// It returns the routes and the session token.
func originsSetup(t *testing.T) (http.Handler, string) {
	t.Helper()
	t.Setenv("APP_ORIGINS", "") // the tests expect the default list
	d := setupApp(t)
	if _, err := d.Exec(`INSERT INTO users
		(id, email, password_hash, first_name, last_name, date_of_birth, is_public)
		VALUES (?, 'origins@example.invalid', ?, 'Desk', 'Top', '2000-01-01', 1)`,
		originsUserID, dummyHash); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	if !sessionCreate(w, httptest.NewRequest("POST", "/api/login", nil), originsUserID) {
		t.Fatalf("session create: %s", w.Body)
	}
	return Routes(), w.Result().Cookies()[0].Value
}

// call sends one request; each header is "Name: value".
func call(h http.Handler, method, path, body string, headers ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	for _, header := range headers {
		name, value, _ := strings.Cut(header, ": ")
		r.Header.Add(name, value)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestBearerToken(t *testing.T) {
	h, token := originsSetup(t)
	bearer := "Authorization: Bearer " + token

	if w := call(h, "GET", "/api/me", "", bearer); w.Code != 200 {
		t.Fatalf("valid Bearer: %d %s", w.Code, w.Body)
	}
	if w := call(h, "GET", "/api/me", "", "Authorization: bearer "+token); w.Code != 200 {
		t.Errorf("the scheme ignores case: %d", w.Code)
	}
	if w := call(h, "GET", "/api/me", "", "Authorization: Bearer wrong"); w.Code != 401 {
		t.Errorf("wrong Bearer: %d", w.Code)
	}
	if w := call(h, "GET", "/api/me", "", "Authorization: Bearer "); w.Code != 401 {
		t.Errorf("empty Bearer: %d", w.Code)
	}
	if w := call(h, "GET", "/api/me", "", "Authorization: Basic "+token); w.Code != 401 {
		t.Errorf("another scheme: %d", w.Code)
	}

	// The cookie wins: a good cookie with a wrong Bearer passes, a wrong
	// cookie with a good Bearer does not.
	if w := call(h, "GET", "/api/me", "", "Cookie: sn_session="+token, "Authorization: Bearer wrong"); w.Code != 200 {
		t.Errorf("good cookie, wrong Bearer: %d", w.Code)
	}
	if w := call(h, "GET", "/api/me", "", "Cookie: sn_session=wrong", bearer); w.Code != 401 {
		t.Errorf("wrong cookie, good Bearer: %d", w.Code)
	}

	// Change the password with only the Bearer header.
	w := call(h, "PUT", "/api/me/password", `{"current_password":"password123","new_password":"password456"}`,
		bearer, "Content-Type: application/json")
	if w.Code != 200 {
		t.Fatalf("password with Bearer: %d %s", w.Code, w.Body)
	}

	// Logout with the Bearer header ends that session.
	if w := call(h, "POST", "/api/logout", "", bearer); w.Code != 200 {
		t.Fatalf("logout: %d", w.Code)
	}
	if w := call(h, "GET", "/api/me", "", bearer); w.Code != 401 {
		t.Errorf("after logout: %d", w.Code)
	}
}

func TestBearerExpired(t *testing.T) {
	h, token := originsSetup(t)
	if _, err := db.Exec("UPDATE sessions SET expires_at = '2000-01-01 00:00:00' WHERE token = ?", token); err != nil {
		t.Fatal(err)
	}
	if w := call(h, "GET", "/api/me", "", "Authorization: Bearer "+token); w.Code != 401 {
		t.Errorf("expired Bearer: %d", w.Code)
	}
}

func TestCORS(t *testing.T) {
	h, _ := originsSetup(t)

	t.Run("preflight from the app", func(t *testing.T) {
		w := call(h, "OPTIONS", "/api/me", "", "Origin: app://social-network")
		if w.Code != 204 || w.Body.Len() != 0 {
			t.Fatalf("%d %q", w.Code, w.Body)
		}
		for name, want := range map[string]string{
			"Access-Control-Allow-Origin":  "app://social-network",
			"Access-Control-Allow-Methods": "GET, POST, PUT, DELETE",
			"Access-Control-Allow-Headers": "Authorization, Content-Type",
			"Vary":                         "Origin",
		} {
			if got := w.Header().Get(name); got != want {
				t.Errorf("%s = %q, want %q", name, got, want)
			}
		}
		if w.Header().Get("Access-Control-Allow-Credentials") != "" {
			t.Error("Allow-Credentials must never be set")
		}
	})

	t.Run("preflight from another site", func(t *testing.T) {
		w := call(h, "OPTIONS", "/api/me", "", "Origin: http://evil.example")
		checkError(t, w, 403)
		if w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Error("no Allow-Origin for a refused origin")
		}
	})

	t.Run("every route refuses another site", func(t *testing.T) {
		checkError(t, call(h, "GET", "/api/health", "", "Origin: http://evil.example"), 403)
		checkError(t, call(h, "POST", "/api/login", "{}", "Origin: null"), 403)
	})

	t.Run("same host needs no CORS", func(t *testing.T) {
		// httptest requests have the host example.com.
		w := call(h, "GET", "/api/health", "", "Origin: http://example.com")
		if w.Code != 200 || w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatalf("%d, Allow-Origin %q", w.Code, w.Header().Get("Access-Control-Allow-Origin"))
		}
	})

	t.Run("no Origin header", func(t *testing.T) {
		if w := call(h, "GET", "/api/health", ""); w.Code != 200 {
			t.Fatalf("%d", w.Code)
		}
	})

	t.Run("a normal answer from the app", func(t *testing.T) {
		w := call(h, "GET", "/api/health", "", "Origin: app://social-network")
		if w.Code != 200 || w.Header().Get("Access-Control-Allow-Origin") != "app://social-network" {
			t.Fatalf("%d, Allow-Origin %q", w.Code, w.Header().Get("Access-Control-Allow-Origin"))
		}
	})
}

func TestAppOriginsEnv(t *testing.T) {
	h, _ := originsSetup(t)
	t.Cleanup(loadOrigins) // runs after t.Setenv has put the old value back
	t.Setenv("APP_ORIGINS", " a://x , b://y ")
	loadOrigins()

	for origin, want := range map[string]int{
		"a://x":                204,
		"b://y":                204,
		"app://social-network": 403,
	} {
		if w := call(h, "OPTIONS", "/api/me", "", "Origin: "+origin); w.Code != want {
			t.Errorf("%s: %d, want %d", origin, w.Code, want)
		}
	}
}

func TestWebSocketOrigins(t *testing.T) {
	h, token := originsSetup(t)
	srv := httptest.NewServer(h)
	defer srv.Close()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws"

	// The desktop app: its origin and the Bearer header.
	conn, _, err := websocket.DefaultDialer.Dial(url, http.Header{
		"Origin":        {"app://social-network"},
		"Authorization": {"Bearer " + token},
	})
	if err != nil {
		t.Fatalf("app socket: %v", err)
	}
	conn.Close()

	// Another site, even with a valid token.
	_, resp, err := websocket.DefaultDialer.Dial(url, http.Header{
		"Origin":        {"http://evil.example"},
		"Authorization": {"Bearer " + token},
	})
	if err == nil || resp == nil || resp.StatusCode != 403 {
		t.Fatalf("evil socket: %v %v", err, resp)
	}
}
