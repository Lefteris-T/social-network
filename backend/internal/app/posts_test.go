package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// The seed (migration 000005) gives these users and posts.
const (
	helen    int64 = 1
	kostas   int64 = 2
	lefteris int64 = 3

	postKostasFollowers int64 = 2 // almost_private, by kostas
	postHelenForKostas  int64 = 3 // private, by helen, for kostas
)

// formAs sends a multipart form as the user; pairs are name, value, name, value...
func formAs(t *testing.T, target string, userID int64, pairs ...string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for i := 0; i+1 < len(pairs); i += 2 {
		if err := mw.WriteField(pairs[i], pairs[i+1]); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	token := uuid.NewString()
	if _, err := db.Exec("INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, '2099-01-01 00:00:00')", token, userID); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, target, &body)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	w := httptest.NewRecorder()
	Routes().ServeHTTP(w, r)
	return w
}

// getPosts reads a list of posts as the user.
func getPosts(t *testing.T, target string, userID int64) []post {
	t.Helper()
	w := requestAs(t, http.MethodGet, target, "", userID)
	if w.Code != http.StatusOK {
		t.Fatalf("GET %s status %d: %s", target, w.Code, w.Body.String())
	}
	var posts []post
	if err := json.Unmarshal(w.Body.Bytes(), &posts); err != nil {
		t.Fatalf("decode posts: %v", err)
	}
	return posts
}

func hasPost(posts []post, id int64) bool {
	for _, p := range posts {
		if p.ID == id {
			return true
		}
	}
	return false
}

// decodePost reads one post from the response.
func decodePost(t *testing.T, w *httptest.ResponseRecorder, status int) post {
	t.Helper()
	if w.Code != status {
		t.Fatalf("status %d, want %d: %s", w.Code, status, w.Body.String())
	}
	var p post
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
		t.Fatalf("decode post: %v", err)
	}
	return p
}

// fieldError checks the status and that the form field has a message.
func fieldError(t *testing.T, w *httptest.ResponseRecorder, status int, field string) {
	t.Helper()
	m := checkError(t, w, status)
	var fields map[string]string
	if err := json.Unmarshal(m["fields"], &fields); err != nil || fields[field] == "" {
		t.Fatalf("want fields.%s: %s", field, w.Body.String())
	}
}

func TestPostsFeedPrivacy(t *testing.T) {
	setupApp(t)

	if !hasPost(getPosts(t, "/api/feed?limit=50", helen), postKostasFollowers) {
		t.Error("helen follows kostas but misses his almost private post")
	}
	feed := getPosts(t, "/api/feed?limit=50", lefteris)
	if hasPost(feed, postKostasFollowers) || hasPost(feed, postHelenForKostas) {
		t.Error("lefteris sees a post that is not for him")
	}
	if !hasPost(getPosts(t, "/api/feed?limit=50", kostas), postHelenForKostas) {
		t.Error("kostas misses the private post that helen chose him for")
	}
	for _, p := range feed {
		if p.GroupID != nil {
			t.Errorf("group post %d in the feed", p.ID)
		}
		if p.Viewers != nil {
			t.Errorf("post %d shows its viewers to a reader", p.ID)
		}
	}

	// Pages of 20 with before = the last id: no post twice, none skipped.
	seen := map[int64]bool{}
	before := int64(0)
	for page := 0; page < 10; page++ {
		target := "/api/feed"
		if before > 0 {
			target += fmt.Sprintf("?before=%d", before)
		}
		posts := getPosts(t, target, helen)
		if len(posts) == 0 {
			break
		}
		if page == 0 && len(posts) != 20 {
			t.Fatalf("first page has %d posts", len(posts))
		}
		for _, p := range posts {
			if seen[p.ID] {
				t.Fatalf("post %d twice", p.ID)
			}
			seen[p.ID] = true
			before = p.ID
		}
	}
	var visible int
	if err := db.QueryRow("SELECT COUNT(*) FROM posts p WHERE "+visiblePost, helen, helen, helen).Scan(&visible); err != nil {
		t.Fatal(err)
	}
	if len(seen) != visible {
		t.Fatalf("paged %d posts, want %d", len(seen), visible)
	}
}

func TestPostsCreateChecks(t *testing.T) {
	setupApp(t)

	fieldError(t, formAs(t, "/api/posts", helen, "body", "   ", "privacy", "public"), 400, "body")
	fieldError(t, formAs(t, "/api/posts", helen, "body", strings.Repeat("é", 2001), "privacy", "public"), 400, "body")
	fieldError(t, formAs(t, "/api/posts", helen, "body", "Hi", "privacy", "friends"), 400, "privacy")
	fieldError(t, formAs(t, "/api/posts", helen, "body", "Hi", "privacy", "private"), 400, "viewers")
	fieldError(t, formAs(t, "/api/posts", helen, "body", "Hi", "privacy", "private", "viewers", "3"), 400, "viewers")

	p := decodePost(t, formAs(t, "/api/posts", helen,
		"body", "  <script>alert(1)</script>  ", "privacy", "private", "viewers", "2", "viewers", "2"), 201)
	if p.Body != "<script>alert(1)</script>" || p.Author.ID != helen {
		t.Fatalf("saved post: %+v", p)
	}
	if len(p.Viewers) != 1 || p.Viewers[0] != kostas {
		t.Fatalf("author viewers: %v", p.Viewers)
	}
	if !hasPost(getPosts(t, "/api/users/1/posts", kostas), p.ID) {
		t.Error("kostas misses the new private post on helen's profile")
	}
	if hasPost(getPosts(t, "/api/users/1/posts", lefteris), p.ID) {
		t.Error("lefteris sees the new private post")
	}
	checkError(t, requestAs(t, http.MethodGet, "/api/users/2/posts", "", lefteris), 404)
}

func TestPostsEditAndDelete(t *testing.T) {
	setupApp(t)

	checkError(t, requestAs(t, http.MethodPut, "/api/posts/1", `{"body":"x","privacy":"public"}`, kostas), 403)
	checkError(t, requestAs(t, http.MethodPut, "/api/posts/3", `{"body":"x","privacy":"public"}`, lefteris), 404)
	checkError(t, requestAs(t, http.MethodDelete, "/api/posts/3", "", lefteris), 404)

	same := `{"body":"Hello! This is a public post.","privacy":"public"}`
	if p := decodePost(t, requestAs(t, http.MethodPut, "/api/posts/1", same, helen), 200); p.EditedAt != nil {
		t.Fatal("edit with no change set edited_at")
	}
	p := decodePost(t, requestAs(t, http.MethodPut, "/api/posts/1", `{"body":"New text","privacy":"public"}`, helen), 200)
	if p.EditedAt == nil || p.Body != "New text" {
		t.Fatalf("edit: %+v", p)
	}

	decodeObject(t, requestAs(t, http.MethodDelete, "/api/posts/1", "", helen), 200)
	checkError(t, requestAs(t, http.MethodDelete, "/api/posts/1", "", helen), 404)
	var left int
	if err := db.QueryRow("SELECT COUNT(*) FROM comments WHERE post_id = 1").Scan(&left); err != nil || left != 0 {
		t.Fatalf("comments left %d, err %v", left, err)
	}
}

func TestComments(t *testing.T) {
	setupApp(t)

	checkError(t, requestAs(t, http.MethodGet, "/api/posts/2/comments", "", lefteris), 404)
	checkError(t, formAs(t, "/api/posts/2/comments", lefteris, "body", "Hi"), 404)
	fieldError(t, formAs(t, "/api/posts/2/comments", helen, "body", " "), 400, "body")

	w := formAs(t, "/api/posts/2/comments", helen, "body", "My comment")
	if w.Code != http.StatusCreated {
		t.Fatalf("create comment %d: %s", w.Code, w.Body.String())
	}
	var c comment
	if err := json.Unmarshal(w.Body.Bytes(), &c); err != nil {
		t.Fatal(err)
	}
	target := fmt.Sprintf("/api/comments/%d", c.ID)
	checkError(t, requestAs(t, http.MethodPut, target, `{"body":"x"}`, kostas), 403)
	decodeObject(t, requestAs(t, http.MethodPut, target, `{"body":"Changed"}`, helen), 200)
	checkError(t, requestAs(t, http.MethodDelete, target, "", kostas), 403)
	decodeObject(t, requestAs(t, http.MethodDelete, target, "", helen), 200)
	checkError(t, requestAs(t, http.MethodDelete, target, "", helen), 404)

	// Post 1 has 15 comments: a page of 10, newest first, then 5.
	var first, rest []comment
	w = requestAs(t, http.MethodGet, "/api/posts/1/comments", "", helen)
	if err := json.Unmarshal(w.Body.Bytes(), &first); err != nil || len(first) != 10 {
		t.Fatalf("post 1 first page: %d, err %v", len(first), err)
	}
	if first[0].ID < first[1].ID {
		t.Error("comments are not newest first")
	}
	next := fmt.Sprintf("/api/posts/1/comments?before=%d", first[9].ID)
	w = requestAs(t, http.MethodGet, next, "", helen)
	if err := json.Unmarshal(w.Body.Bytes(), &rest); err != nil || len(rest) != 5 {
		t.Fatalf("post 1 second page: %d, err %v", len(rest), err)
	}
	if rest[0].ID >= first[9].ID {
		t.Error("the second page repeats a comment")
	}
}

func TestGroupPosts(t *testing.T) {
	setupApp(t)

	// helen is only invited to group 2.
	checkError(t, requestAs(t, http.MethodGet, "/api/groups/2/posts", "", helen), 404)
	checkError(t, formAs(t, "/api/groups/2/posts", helen, "body", "Hi"), 404)

	p := decodePost(t, formAs(t, "/api/groups/1/posts", helen, "body", "Group hello", "privacy", "private"), 201)
	if p.Privacy != "public" || p.GroupID == nil || *p.GroupID != 1 {
		t.Fatalf("group post: %+v", p)
	}
	if !hasPost(getPosts(t, "/api/groups/1/posts", lefteris), p.ID) {
		t.Error("a member misses the group post")
	}
	if hasPost(getPosts(t, "/api/feed?limit=50", helen), p.ID) {
		t.Error("group post in the feed")
	}
}
