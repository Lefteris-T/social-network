package app

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"social-network/internal/db/sqlite"
)

const testUserID int64 = 1000

func setupApp(t *testing.T) *sql.DB {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "uploads"), 0700); err != nil {
		t.Fatal(err)
	}
	d, err := sqlite.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err = sqlite.Migrate(d, os.DirFS("../db/migrations/sqlite")); err != nil {
		d.Close()
		t.Fatal(err)
	}
	_, err = d.Exec(`INSERT INTO users
		(id, email, password_hash, first_name, last_name, date_of_birth, is_public)
		VALUES (?, 'test-user@example.invalid', 'test-hash', 'Test', 'User', '2000-01-01', 1)`, testUserID)
	if err != nil {
		d.Close()
		t.Fatal(err)
	}
	oldDB, oldDir := db, dataDir
	Start(d, dir)
	t.Cleanup(func() {
		db, dataDir = oldDB, oldDir
		if err := d.Close(); err != nil {
			t.Error(err)
		}
	})
	return d
}
func checkError(t *testing.T, w *httptest.ResponseRecorder, status int) map[string]json.RawMessage {
	t.Helper()
	if w.Code != status {
		t.Fatalf("status %d, want %d: %s", w.Code, status, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("content type %q", ct)
	}
	var result map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("invalid JSON: %v: %q", err, w.Body.String())
	}
	var msg string
	if err := json.Unmarshal(result["error"], &msg); err != nil || msg == "" {
		t.Fatalf("missing error: %s", w.Body.String())
	}
	return result
}
func TestReadJSON(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}
	for _, tc := range []struct {
		name, body string
		status     int
		ok         bool
	}{
		{"empty", "", 400, false},
		{"malformed", "{", 400, false},
		{"valid", `{"name":"a"}`, 200, true},
		{"unknown", `{"name":"a","extra":true}`, 200, true},
		{"exact_limit", `{"name":"` + strings.Repeat("a", (1<<20)-11) + `"}`, 200, true},
		{"oversized", `{"name":"` + strings.Repeat("a", 1<<20) + `"}`, 413, false},
		{"oversized_malformed", "!" + strings.Repeat("x", 1<<20), 413, false},
		{"trailing", `{} {}`, 400, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest("POST", "/", strings.NewReader(tc.body))
			var p payload
			ok := readJSON(w, r, &p)
			if ok != tc.ok {
				t.Fatalf("ok=%v body=%s", ok, w.Body.String())
			}
			if !ok {
				checkError(t, w, tc.status)
			} else if tc.name == "unknown" && p.Name != "a" {
				t.Fatalf("decoded %+v", p)
			}
		})
	}
}
func TestErrorsAndPagination(t *testing.T) {
	t.Run("internal_error_logged", func(t *testing.T) {
		var logs bytes.Buffer
		previous := log.Writer()
		log.SetOutput(&logs)
		t.Cleanup(func() { log.SetOutput(previous) })
		w := httptest.NewRecorder()
		writeError(w, http.StatusInternalServerError, "diagnostic detail", nil)
		checkError(t, w, http.StatusInternalServerError)
		if !strings.Contains(logs.String(), "diagnostic detail") {
			t.Fatalf("missing error detail in log: %s", logs.String())
		}
		if strings.Contains(w.Body.String(), "diagnostic detail") {
			t.Fatal("internal detail leaked in response")
		}
	})
	t.Run("error_fields", func(t *testing.T) {
		for _, status := range []int{400, 409, 413, 415, 401, 500} {
			w := httptest.NewRecorder()
			writeError(w, status, "secret", map[string]string{"email": "bad"})
			m := checkError(t, w, status)
			_, has := m["fields"]
			if has != (status == 400 || status == 409 || status == 413 || status == 415) {
				t.Errorf("status %d fields=%v", status, has)
			}
			if status == 500 && strings.Contains(w.Body.String(), "secret") {
				t.Error("secret exposed")
			}
		}
		w := httptest.NewRecorder()
		writeError(w, 400, "bad", nil)
		if _, ok := checkError(t, w, 400)["fields"]; ok {
			t.Error("empty fields present")
		}
	})
	for _, tc := range []struct {
		q, field      string
		before, limit int64
		status        int
	}{
		{"", "", 0, 20, 200},
		{"?before=8&limit=9", "", 8, 9, 200},
		{"?limit=1000", "", 0, 50, 200},
		{"?limit=0", "limit", 0, 0, 400},
		{"?limit=-5", "limit", 0, 0, 400},
		{"?limit=abc", "limit", 0, 0, 400},
		{"?before=abc", "before", 0, 0, 400},
	} {
		t.Run("page_"+tc.q, func(t *testing.T) {
			w := httptest.NewRecorder()
			b, l, ok := readPage(w, httptest.NewRequest("GET", "/"+tc.q, nil), 20)
			if tc.status == 200 {
				if !ok || b != tc.before || l != tc.limit {
					t.Fatalf("got %d %d %v", b, l, ok)
				}
				return
			}
			if ok {
				t.Fatal("expected rejection")
			}
			m := checkError(t, w, tc.status)
			var fields map[string]string
			if err := json.Unmarshal(m["fields"], &fields); err != nil || fields[tc.field] == "" {
				t.Fatalf("fields: %s", w.Body.String())
			}
		})
	}
}
func TestDatabaseErrors(t *testing.T) {
	d := setupApp(t)
	_, err := d.Exec("INSERT INTO sessions(token,user_id,expires_at) VALUES ('duplicate',?,'2099-01-01 00:00:00')", testUserID)
	if err != nil {
		t.Fatal(err)
	}
	_, primary := d.Exec("INSERT INTO sessions(token,user_id,expires_at) VALUES ('duplicate',?,'2099-01-01 00:00:00')", testUserID)
	_, unique := d.Exec(`INSERT INTO users(email,password_hash,first_name,last_name,date_of_birth,is_public)
		SELECT email,password_hash,first_name,last_name,date_of_birth,is_public FROM users WHERE id=?`, testUserID)
	for _, tc := range []struct {
		name   string
		err    error
		status int
	}{
		{"wrapped_not_found", fmt.Errorf("wrapped: %w", sql.ErrNoRows), 404},
		{"wrapped_unique", fmt.Errorf("wrapped: %w", unique), 409},
		{"primary", primary, 409},
		{"internal", errors.New("secret SQL token"), 500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.err == nil {
				t.Fatal("expected database error")
			}
			w := httptest.NewRecorder()
			dbError(w, tc.err)
			checkError(t, w, tc.status)
			if strings.Contains(w.Body.String(), "secret") {
				t.Fatal("sensitive error returned")
			}
		})
	}
}

func TestRecoveryAndWriter(t *testing.T) {
	t.Run("before_commit", func(t *testing.T) {
		w := httptest.NewRecorder()
		recoverPanic(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("secret") })).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
		m := checkError(t, w, 500)
		if string(m["error"]) != `"Something went wrong."` {
			t.Fatalf("%s", w.Body.String())
		}
	})
	for _, tc := range []struct {
		name    string
		handler http.HandlerFunc
		body    string
	}{
		{"after_commit", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("partial")); panic("oops") }, "partial"},
		{"abort", func(w http.ResponseWriter, r *http.Request) { panic(http.ErrAbortHandler) }, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			func() {
				defer func() {
					if v := recover(); v != http.ErrAbortHandler {
						t.Errorf("panic=%v", v)
					}
				}()
				recoverPanic(tc.handler).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
			}()
			if w.Body.String() != tc.body {
				t.Fatalf("body %q", w.Body.String())
			}
		})
	}
}
func formRequest(t *testing.T, filename string, content []byte) (*http.Request, *httptest.ResponseRecorder) {
	t.Helper()
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	if filename != "" {
		part, err := mw.CreateFormFile("image", filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = part.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", "/", &b)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	return r, httptest.NewRecorder()
}
func makeImage(t *testing.T, kind string) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{255, 1, 2, 255})
	var b bytes.Buffer
	var err error
	switch kind {
	case "jpg":
		err = jpeg.Encode(&b, img, nil)
	case "png":
		err = png.Encode(&b, img)
	case "gif":
		err = gif.Encode(&b, img, nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func TestFormsAndImages(t *testing.T) {
	setupApp(t)
	t.Run("empty_optional", func(t *testing.T) {
		r, w := formRequest(t, "", nil)
		if !readForm(w, r) {
			t.Fatal(w.Body)
		}
		t.Cleanup(func() { r.MultipartForm.RemoveAll() })
		name, ok := imageSave(w, r, "image")
		if !ok || name != "" {
			t.Fatalf("%q %v", name, ok)
		}
	})
	for _, tc := range []struct {
		name, filename string
		content        []byte
		status         int
	}{
		{"fake_png", "test.png", []byte("text"), 415},
		{"large_image", "test.png", bytes.Repeat([]byte("a"), maxImageSize+1), 413},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, w := formRequest(t, tc.filename, tc.content)
			if !readForm(w, r) {
				t.Fatal(w.Body)
			}
			t.Cleanup(func() { r.MultipartForm.RemoveAll() })
			_, ok := imageSave(w, r, "image")
			if ok {
				t.Fatal("expected rejection")
			}
			m := checkError(t, w, tc.status)
			var fields map[string]string
			if err := json.Unmarshal(m["fields"], &fields); err != nil || fields["image"] == "" {
				t.Fatalf("fields: %s", w.Body.String())
			}
		})
	}
	for _, kind := range []string{"jpg", "png", "gif"} {
		t.Run(kind, func(t *testing.T) {
			content := makeImage(t, kind)
			var names []string
			for i := 0; i < 2; i++ {
				r, w := formRequest(t, "same.fake", content)
				if !readForm(w, r) {
					t.Fatal(w.Body)
				}
				t.Cleanup(func() { r.MultipartForm.RemoveAll() })
				name, ok := imageSave(w, r, "image")
				if !ok || !validImageName(name) || !strings.HasSuffix(name, "."+kind) {
					t.Fatalf("name=%q ok=%v response=%s", name, ok, w.Body)
				}
				actual, err := os.ReadFile(filepath.Join(dataDir, "uploads", name))
				if err != nil || !bytes.Equal(actual, content) {
					t.Fatalf("saved content error %v", err)
				}
				names = append(names, name)
			}
			if names[0] == names[1] {
				t.Fatal("filenames match")
			}
		})
	}
	t.Run("body_limits", func(t *testing.T) {
		r, _ := formRequest(t, "", nil)
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		exact := append(append([]byte(nil), raw...), bytes.Repeat([]byte("x"), maxFormSize-len(raw))...)
		exactReq := httptest.NewRequest("POST", "/", bytes.NewReader(exact))
		exactReq.Header.Set("Content-Type", r.Header.Get("Content-Type"))
		exactResponse := httptest.NewRecorder()
		if !readForm(exactResponse, exactReq) {
			t.Fatalf("exact limit rejected: %s", exactResponse.Body.String())
		}
		t.Cleanup(func() { _ = exactReq.MultipartForm.RemoveAll() })
		for _, tc := range []struct {
			name   string
			body   []byte
			ct     string
			status int
		}{
			{"oversized", bytes.Repeat([]byte("x"), maxFormSize+1), "multipart/form-data; boundary=x", 413},
			{"malformed", append([]byte("invalid"), bytes.Repeat([]byte("x"), maxFormSize)...), "multipart/form-data; boundary=x", 413},
			{"epilogue", append(raw, bytes.Repeat([]byte("x"), maxFormSize)...), r.Header.Get("Content-Type"), 413},
			{"invalid", []byte("invalid"), "multipart/form-data; boundary=x", 400},
		} {
			t.Run(tc.name, func(t *testing.T) {
				q := httptest.NewRequest("POST", "/", bytes.NewReader(tc.body))
				q.Header.Set("Content-Type", tc.ct)
				w := httptest.NewRecorder()
				if readForm(w, q) {
					t.Fatal("accepted invalid body")
				}
				checkError(t, w, tc.status)
			})
		}
	})
	t.Run("delete", func(t *testing.T) {
		name := uuid.NewString() + ".png"
		path := filepath.Join(dataDir, "uploads", name)
		if err := os.WriteFile(path, []byte("image"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := imageDelete(name); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("file remains: %v", err)
		}
		if err := imageDelete(name); err != nil {
			t.Fatal(err)
		}
		if imageDelete("../../etc/passwd") == nil {
			t.Fatal("accepted traversal")
		}
	})
}
func login(t *testing.T, old *http.Cookie) *http.Cookie {
	t.Helper()
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/login", nil)
	if old != nil {
		r.AddCookie(old)
	}
	if !sessionCreate(w, r, testUserID) {
		t.Fatalf("session create: %s", w.Body)
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies %v", cookies)
	}
	return cookies[0]
}
func sessionCount(t *testing.T, d *sql.DB, token string) int {
	t.Helper()
	var n int
	if err := d.QueryRow("SELECT count(*) FROM sessions WHERE token=?", token).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
func TestSessions(t *testing.T) {
	d := setupApp(t)
	t.Run("create_expiry_cookie", func(t *testing.T) {
		if _, err := d.Exec("INSERT INTO sessions(token,user_id,expires_at) VALUES('expired',?,'2000-01-01 00:00:00')", testUserID); err != nil {
			t.Fatal(err)
		}
		before := time.Now().UTC()
		c := login(t, nil)
		after := time.Now().UTC()
		id, err := uuid.Parse(c.Value)
		if err != nil || id.Version() != 4 || id.String() != c.Value {
			t.Fatalf("bad token %q", c.Value)
		}
		if c.Name != "sn_session" || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.Secure {
			t.Fatalf("cookie attributes %+v", c)
		}
		if c.Expires.Before(before.Add(7*24*time.Hour-time.Second)) || c.Expires.After(after.Add(7*24*time.Hour)) || c.MaxAge < 7*24*3600-3 || c.MaxAge > 7*24*3600 {
			t.Fatalf("cookie expiry %+v", c)
		}
		var expiry time.Time
		if err := d.QueryRow("SELECT expires_at FROM sessions WHERE token=?", c.Value).Scan(&expiry); err != nil {
			t.Fatal(err)
		}
		if !expiry.Equal(c.Expires) {
			t.Fatalf("database %v cookie %v", expiry, c.Expires)
		}
		if sessionCount(t, d, "expired") != 0 {
			t.Fatal("expired session retained")
		}
	})
	t.Run("browser_replacement", func(t *testing.T) {
		first := login(t, nil)
		other := login(t, nil)
		newCookie := login(t, first)
		if sessionCount(t, d, first.Value) != 0 || sessionCount(t, d, other.Value) != 1 || sessionCount(t, d, newCookie.Value) != 1 {
			t.Fatal("incorrect replacement")
		}
	})
	t.Run("deterministic_eviction", func(t *testing.T) {
		if _, err := d.Exec("DELETE FROM sessions"); err != nil {
			t.Fatal(err)
		}
		var cookies []*http.Cookie
		for i := 0; i < 11; i++ {
			cookies = append(cookies, login(t, nil))
		}
		if sessionCount(t, d, cookies[0].Value) != 0 {
			t.Fatal("oldest session remains")
		}
		for _, c := range cookies[1:] {
			if sessionCount(t, d, c.Value) != 1 {
				t.Fatal("newer session missing")
			}
		}
	})
	t.Run("concurrent_independent_logins", func(t *testing.T) {
		if _, err := d.Exec("DELETE FROM sessions"); err != nil {
			t.Fatal(err)
		}
		const n = 16
		start := make(chan struct{})
		errs := make(chan string, n)
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				w := httptest.NewRecorder()
				if !sessionCreate(w, httptest.NewRequest("POST", "/login", nil), testUserID) {
					errs <- w.Body.String()
				}
			}()
		}
		close(start)
		wg.Wait()
		close(errs)
		for e := range errs {
			t.Errorf("login failed: %s", e)
		}
		var count int
		if err := d.QueryRow("SELECT count(*) FROM sessions WHERE user_id=?", testUserID).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 10 {
			t.Fatalf("sessions=%d", count)
		}
	})
	t.Run("authentication_and_delete", func(t *testing.T) {
		c := login(t, nil)
		other := login(t, nil)
		h := requireLogin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if sessionUserID(r) != testUserID {
				t.Error("wrong user id")
			}
			w.WriteHeader(204)
		}))
		for _, tc := range []struct {
			name   string
			cookie *http.Cookie
			want   int
		}{
			{"missing", nil, 401},
			{"invalid", &http.Cookie{Name: sessionCookieName, Value: "bad"}, 401},
			{"valid", c, 204},
		} {
			t.Run(tc.name, func(t *testing.T) {
				r := httptest.NewRequest("GET", "/", nil)
				if tc.cookie != nil {
					r.AddCookie(tc.cookie)
				}
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				if w.Code != tc.want {
					t.Fatalf("%d %s", w.Code, w.Body)
				}
				if tc.want == 401 {
					checkError(t, w, 401)
				}
			})
		}
		if _, err := d.Exec("UPDATE sessions SET expires_at='2000-01-01 00:00:00' WHERE token=?", c.Value); err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest("GET", "/", nil)
		r.AddCookie(c)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		checkError(t, w, 401)
		r = httptest.NewRequest("POST", "/logout", nil)
		r.AddCookie(c)
		w = httptest.NewRecorder()
		if !sessionDelete(w, r) || sessionCount(t, d, c.Value) != 0 {
			t.Fatal("delete failed")
		}
		if sessionCount(t, d, other.Value) != 1 {
			t.Fatal("logout removed another browser's session")
		}
		cleared := w.Result().Cookies()
		if len(cleared) != 1 || cleared[0].MaxAge >= 0 || cleared[0].Path != "/" {
			t.Fatalf("cookie not cleared: %+v", cleared)
		}
	})
	t.Run("failure_contract", func(t *testing.T) {
		w := httptest.NewRecorder()
		if sessionCreate(w, httptest.NewRequest("POST", "/", nil), -1) {
			t.Fatal("expected foreign key failure")
		}
		checkError(t, w, 500)
		closed, err := sql.Open("sqlite3", ":memory:")
		if err != nil {
			t.Fatal(err)
		}
		closed.Close()
		original := db
		db = closed
		t.Cleanup(func() { db = original })
		w = httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/", nil)
		r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "x"})
		if sessionDelete(w, r) {
			t.Fatal("expected deletion failure")
		}
		checkError(t, w, 500)
	})
}

// usePublicImage makes name the image of a public post, so canSeeImage (#6) allows it.
func usePublicImage(t *testing.T, name string) {
	t.Helper()
	if _, err := db.Exec("INSERT INTO posts (author_id, image, privacy) VALUES (?, ?, 'public')", testUserID, name); err != nil {
		t.Fatal(err)
	}
}

func TestRoutingAndImageServing(t *testing.T) {
	setupApp(t)
	c := login(t, nil)
	name := uuid.NewString() + ".png"
	imageBytes := makeImage(t, "png")
	if err := os.WriteFile(filepath.Join(dataDir, "uploads", name), imageBytes, 0600); err != nil {
		t.Fatal(err)
	}
	usePublicImage(t, name)
	handler := Routes()
	for _, kind := range []string{"jpg", "gif"} {
		t.Run("serve_"+kind, func(t *testing.T) {
			filename := uuid.NewString() + "." + kind
			if err := os.WriteFile(filepath.Join(dataDir, "uploads", filename), makeImage(t, kind), 0600); err != nil {
				t.Fatal(err)
			}
			usePublicImage(t, filename)
			r := httptest.NewRequest("GET", "/api/images/"+filename, nil)
			r.AddCookie(c)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			want := "image/" + kind
			if kind == "jpg" {
				want = "image/jpeg"
			}
			if w.Code != 200 || w.Header().Get("Content-Type") != want || w.Header().Get("X-Content-Type-Options") != "nosniff" {
				t.Fatalf("status=%d type=%q nosniff=%q", w.Code, w.Header().Get("Content-Type"), w.Header().Get("X-Content-Type-Options"))
			}
		})
	}
	for _, tc := range []struct {
		name, method, path string
		cookie             bool
		rangeHeader        string
		status             int
		contentType        string
	}{
		{"health", "GET", "/api/health", false, "", 200, "application/json"},
		{"unknown", "GET", "/api/unknown", false, "", 404, "application/json"},
		{"wrong_method", "DELETE", "/api/health", false, "", 405, "application/json"},
		{"unauthenticated", "GET", "/api/images/abc.png", false, "", 401, "application/json"},
		{"image", "GET", "/api/images/" + name, true, "", 200, "image/png"},
		{"range", "GET", "/api/images/" + name, true, "bytes=999999-", 416, "application/json"},
		{"head", "HEAD", "/api/images/" + name, true, "", 200, "image/png"},
		{"head_health", "HEAD", "/api/health", false, "", 200, "application/json"},
		{"missing", "GET", "/api/images/" + uuid.NewString() + ".png", true, "", 404, "application/json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, tc.path, nil)
			if tc.cookie {
				r.AddCookie(c)
			}
			if tc.rangeHeader != "" {
				r.Header.Set("Range", tc.rangeHeader)
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("status %d want %d: %s", w.Code, tc.status, w.Body)
			}
			if !strings.HasPrefix(w.Header().Get("Content-Type"), tc.contentType) {
				t.Fatalf("type %q", w.Header().Get("Content-Type"))
			}
			if tc.status >= 400 {
				checkError(t, w, tc.status)
			}
			if tc.name == "wrong_method" && w.Header().Get("Allow") != "GET, HEAD" {
				t.Errorf("Allow=%q", w.Header().Get("Allow"))
			}
			if tc.name == "image" && !bytes.Equal(w.Body.Bytes(), imageBytes) {
				t.Error("wrong image")
			}
			if tc.name == "image" && w.Header().Get("X-Content-Type-Options") != "nosniff" {
				t.Error("missing nosniff")
			}
			if tc.name == "range" && w.Header().Get("Content-Range") != fmt.Sprintf("bytes */%d", len(imageBytes)) {
				t.Errorf("content-range %q", w.Header().Get("Content-Range"))
			}
			if tc.name == "head" && w.Body.Len() != 0 {
				t.Errorf("HEAD body %q", w.Body.String())
			}
		})
	}
	t.Run("traversal", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/", nil)
		r.SetPathValue("name", "../../etc/passwd")
		w := httptest.NewRecorder()
		imageServe(w, r)
		checkError(t, w, 404)
	})
}
