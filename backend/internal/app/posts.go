package app

import (
	"database/sql"
	"errors"
	"log"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// maxPostBody is the text limit of a post or a comment, in characters.
const maxPostBody = 2000

// post is one post with its author, as the pages show it.
// Viewers is set only for the author of a private post.
type post struct {
	ID        int64       `json:"id"`
	Author    userSummary `json:"author"`
	Body      string      `json:"body"`
	Image     string      `json:"image"`
	Privacy   string      `json:"privacy"`
	GroupID   *int64      `json:"group_id"`
	Viewers   []int64     `json:"viewers,omitempty"`
	EditedAt  *string     `json:"edited_at"`
	CreatedAt string      `json:"created_at"`
}

// comment is one comment with its author.
type comment struct {
	ID        int64       `json:"id"`
	PostID    int64       `json:"post_id"`
	Author    userSummary `json:"author"`
	Body      string      `json:"body"`
	Image     string      `json:"image"`
	EditedAt  *string     `json:"edited_at"`
	CreatedAt string      `json:"created_at"`
}

// postSelect loads posts with their authors in one query.
// The first ? is the viewer id: only the author gets the viewers of a private post.
const postSelect = `
	SELECT p.id, u.id, u.first_name, u.last_name, COALESCE(u.nickname, ''), COALESCE(u.avatar, ''),
		p.body, COALESCE(p.image, ''), p.privacy, p.group_id,
		CASE WHEN p.author_id = ? AND p.privacy = 'private' THEN (
			SELECT group_concat(pv.user_id) FROM post_viewers pv WHERE pv.post_id = p.id
		) END,
		p.edited_at, p.created_at
	FROM posts p JOIN users u ON u.id = p.author_id`

// commentSelect loads comments with their authors in one query.
const commentSelect = `
	SELECT c.id, c.post_id, u.id, u.first_name, u.last_name, COALESCE(u.nickname, ''), COALESCE(u.avatar, ''),
		c.body, COALESCE(c.image, ''), c.edited_at, c.created_at
	FROM comments c JOIN users u ON u.id = c.author_id`

// pageFilter keeps the rows older than before; before 0 keeps every row.
const pageFilter = ` AND (? = 0 OR p.id < ?) ORDER BY p.id DESC LIMIT ?`

// postsScan reads the rows of a postSelect query and closes them.
func postsScan(rows *sql.Rows) ([]post, error) {
	defer rows.Close()
	posts := []post{}
	for rows.Next() {
		var p post
		var groupID sql.NullInt64
		var viewers, editedAt sql.NullString
		err := rows.Scan(&p.ID, &p.Author.ID, &p.Author.FirstName, &p.Author.LastName, &p.Author.Nickname,
			&p.Author.Avatar, &p.Body, &p.Image, &p.Privacy, &groupID, &viewers, &editedAt, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		if groupID.Valid {
			p.GroupID = &groupID.Int64
		}
		if editedAt.Valid {
			p.EditedAt = &editedAt.String
		}
		p.Viewers = splitIDs(viewers.String)
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

// commentsScan reads the rows of a commentSelect query and closes them.
func commentsScan(rows *sql.Rows) ([]comment, error) {
	defer rows.Close()
	comments := []comment{}
	for rows.Next() {
		var c comment
		var editedAt sql.NullString
		err := rows.Scan(&c.ID, &c.PostID, &c.Author.ID, &c.Author.FirstName, &c.Author.LastName,
			&c.Author.Nickname, &c.Author.Avatar, &c.Body, &c.Image, &editedAt, &c.CreatedAt)
		if err != nil {
			return nil, err
		}
		if editedAt.Valid {
			c.EditedAt = &editedAt.String
		}
		comments = append(comments, c)
	}
	return comments, rows.Err()
}

// splitIDs turns the text "2,5" of group_concat into ids, sorted.
func splitIDs(s string) []int64 {
	var ids []int64
	for _, part := range strings.Split(s, ",") {
		if id, err := strconv.ParseInt(part, 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

// uniqueIDs sorts the ids and removes repeats.
func uniqueIDs(ids []int64) []int64 {
	ids = slices.Clone(ids)
	slices.Sort(ids)
	return slices.Compact(ids)
}

// formIDs reads the repeated form values of viewers as ids.
func formIDs(values []string) ([]int64, bool) {
	ids := make([]int64, 0, len(values))
	for _, value := range values {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id <= 0 {
			return nil, false
		}
		ids = append(ids, id)
	}
	return uniqueIDs(ids), true
}

// postByID loads one post as the viewer sees its fields.
// It does not check visibility: callers check it first.
func postByID(r *http.Request, viewerID, postID int64) (post, error) {
	rows, err := db.QueryContext(r.Context(), postSelect+" WHERE p.id = ?", viewerID, postID)
	if err != nil {
		return post{}, err
	}
	posts, err := postsScan(rows)
	if err != nil {
		return post{}, err
	}
	if len(posts) == 0 {
		return post{}, sql.ErrNoRows
	}
	return posts[0], nil
}

// commentByID loads one comment.
func commentByID(r *http.Request, commentID int64) (comment, error) {
	rows, err := db.QueryContext(r.Context(), commentSelect+" WHERE c.id = ?", commentID)
	if err != nil {
		return comment{}, err
	}
	comments, err := commentsScan(rows)
	if err != nil {
		return comment{}, err
	}
	if len(comments) == 0 {
		return comment{}, sql.ErrNoRows
	}
	return comments[0], nil
}

// postsWrite runs a postSelect query and answers with the list.
func postsWrite(w http.ResponseWriter, r *http.Request, query string, args ...any) {
	rows, err := db.QueryContext(r.Context(), query, args...)
	if err != nil {
		dbErrorOperation(w, err, "list posts")
		return
	}
	posts, err := postsScan(rows)
	if err != nil {
		dbErrorOperation(w, err, "read posts")
		return
	}
	writeJSON(w, http.StatusOK, posts)
}

// checkBody trims the text and returns a problem for the form, or "".
// A text may be empty only when an image comes with it.
func checkBody(raw string, hasImage bool) (body, problem string) {
	body = strings.TrimSpace(raw)
	if body == "" && !hasImage {
		return body, "Write a text or add an image."
	}
	if utf8.RuneCountInString(body) > maxPostBody {
		return body, "Use at most 2000 characters."
	}
	return body, ""
}

// checkPrivacy returns the form problems of a privacy and its viewers.
// Each viewer of a private post must be an accepted follower of the author.
func checkPrivacy(authorID int64, privacy string, viewers []int64) map[string]string {
	switch privacy {
	case "public", "almost_private":
		return nil
	case "private":
	default:
		return map[string]string{"privacy": "Choose public, almost private or private."}
	}
	if len(viewers) == 0 {
		return map[string]string{"viewers": "Choose at least one follower."}
	}
	for _, id := range viewers {
		if !isFollower(id, authorID) {
			return map[string]string{"viewers": "Choose only your followers."}
		}
	}
	return nil
}

// viewersInsert saves the chosen viewers of a private post.
func viewersInsert(tx *sql.Tx, r *http.Request, postID int64, viewers []int64) error {
	for _, id := range viewers {
		_, err := tx.ExecContext(r.Context(), "INSERT INTO post_viewers (post_id, user_id) VALUES (?, ?)", postID, id)
		if err != nil {
			return err
		}
	}
	return nil
}

// postInsert saves a post and its viewers in one transaction.
// A groupID of 0 means a post outside groups.
func postInsert(r *http.Request, authorID int64, body, image, privacy string, groupID int64, viewers []int64) (int64, error) {
	var group any
	if groupID > 0 {
		group = groupID
	}
	tx, err := db.BeginTx(r.Context(), nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(r.Context(),
		"INSERT INTO posts (author_id, body, image, privacy, group_id) VALUES (?, ?, ?, ?, ?)",
		authorID, body, emptyToNull(image), privacy, group)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if err := viewersInsert(tx, r, id, viewers); err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

// postCreate handles the multipart form of a new post.
// In a group the post is always public and has no viewers.
func postCreate(w http.ResponseWriter, r *http.Request, groupID int64) {
	if !readForm(w, r) {
		return
	}
	defer r.MultipartForm.RemoveAll()
	me := sessionUserID(r)

	hasImage := len(r.MultipartForm.File["image"]) > 0
	body, problem := checkBody(r.FormValue("body"), hasImage)
	fields := map[string]string{}
	if problem != "" {
		fields["body"] = problem
	}
	privacy := "public"
	var viewers []int64
	if groupID == 0 {
		privacy = r.FormValue("privacy")
		ids, ok := formIDs(r.MultipartForm.Value["viewers"])
		if !ok {
			fields["viewers"] = "Choose only your followers."
		} else {
			maps.Copy(fields, checkPrivacy(me, privacy, ids))
		}
		if privacy == "private" {
			viewers = ids
		}
	}
	if len(fields) > 0 {
		writeError(w, http.StatusBadRequest, "Check the form.", fields)
		return
	}

	image, ok := imageSave(w, r, "image")
	if !ok {
		return
	}
	id, err := postInsert(r, me, body, image, privacy, groupID, viewers)
	if err != nil {
		if image != "" {
			if removeErr := imageDelete(image); removeErr != nil {
				log.Printf("create post: delete unused image: %v", removeErr)
			}
		}
		dbErrorOperation(w, err, "create post")
		return
	}
	p, err := postByID(r, me, id)
	if err != nil {
		dbErrorOperation(w, err, "load new post")
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

// postsFeed handles GET /api/feed: the visible posts outside groups, newest first.
func postsFeed(w http.ResponseWriter, r *http.Request) {
	before, limit, ok := readPage(w, r, 20)
	if !ok {
		return
	}
	me := sessionUserID(r)
	postsWrite(w, r, postSelect+" WHERE "+visiblePost+pageFilter,
		me, me, me, me, before, before, limit)
}

// postsCreate handles POST /api/posts.
func postsCreate(w http.ResponseWriter, r *http.Request) {
	postCreate(w, r, 0)
}

// postsOfUser handles GET /api/users/{id}/posts: the posts of one user that the viewer may see.
func postsOfUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	me := sessionUserID(r)
	if !canSeeProfile(me, userID) {
		writeError(w, http.StatusNotFound, "User not found.", nil)
		return
	}
	before, limit, ok := readPage(w, r, 20)
	if !ok {
		return
	}
	postsWrite(w, r, postSelect+" WHERE p.author_id = ? AND "+visiblePost+pageFilter,
		me, userID, me, me, me, before, before, limit)
}

// groupMemberID reads the group id and answers 404 when the viewer is not a member.
func groupMemberID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	groupID, ok := pathID(w, r, "id")
	if !ok {
		return 0, false
	}
	if !isMember(sessionUserID(r), groupID) {
		writeError(w, http.StatusNotFound, "Group not found.", nil)
		return 0, false
	}
	return groupID, true
}

// groupPosts handles GET /api/groups/{id}/posts, for members only.
func groupPosts(w http.ResponseWriter, r *http.Request) {
	groupID, ok := groupMemberID(w, r)
	if !ok {
		return
	}
	before, limit, ok := readPage(w, r, 20)
	if !ok {
		return
	}
	postsWrite(w, r, postSelect+" WHERE p.group_id = ?"+pageFilter,
		sessionUserID(r), groupID, before, before, limit)
}

// groupPostCreate handles POST /api/groups/{id}/posts, for members only.
func groupPostCreate(w http.ResponseWriter, r *http.Request) {
	groupID, ok := groupMemberID(w, r)
	if !ok {
		return
	}
	postCreate(w, r, groupID)
}

// visiblePostID reads the post id and answers 404 when the viewer cannot see the post.
func visiblePostID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	postID, ok := pathID(w, r, "id")
	if !ok {
		return 0, false
	}
	if !canSeePost(sessionUserID(r), postID) {
		writeError(w, http.StatusNotFound, "Post not found.", nil)
		return 0, false
	}
	return postID, true
}

// commentsList handles GET /api/posts/{id}/comments: 10 per page, newest first.
func commentsList(w http.ResponseWriter, r *http.Request) {
	postID, ok := visiblePostID(w, r)
	if !ok {
		return
	}
	before, limit, ok := readPage(w, r, 10)
	if !ok {
		return
	}
	rows, err := db.QueryContext(r.Context(), commentSelect+
		" WHERE c.post_id = ? AND (? = 0 OR c.id < ?) ORDER BY c.id DESC LIMIT ?",
		postID, before, before, limit)
	if err != nil {
		dbErrorOperation(w, err, "list comments")
		return
	}
	comments, err := commentsScan(rows)
	if err != nil {
		dbErrorOperation(w, err, "read comments")
		return
	}
	writeJSON(w, http.StatusOK, comments)
}

// commentsCreate handles POST /api/posts/{id}/comments with the checks of a post.
func commentsCreate(w http.ResponseWriter, r *http.Request) {
	postID, ok := visiblePostID(w, r)
	if !ok {
		return
	}
	if !readForm(w, r) {
		return
	}
	defer r.MultipartForm.RemoveAll()

	body, problem := checkBody(r.FormValue("body"), len(r.MultipartForm.File["image"]) > 0)
	if problem != "" {
		writeError(w, http.StatusBadRequest, "Check the form.", map[string]string{"body": problem})
		return
	}
	image, ok := imageSave(w, r, "image")
	if !ok {
		return
	}
	res, err := db.ExecContext(r.Context(),
		"INSERT INTO comments (post_id, author_id, body, image) VALUES (?, ?, ?, ?)",
		postID, sessionUserID(r), body, emptyToNull(image))
	var id int64
	if err == nil {
		id, err = res.LastInsertId()
	}
	if err != nil {
		if image != "" {
			if removeErr := imageDelete(image); removeErr != nil {
				log.Printf("create comment: delete unused image: %v", removeErr)
			}
		}
		dbErrorOperation(w, err, "create comment")
		return
	}
	c, err := commentByID(r, id)
	if err != nil {
		dbErrorOperation(w, err, "load new comment")
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

// postOwned answers 404 when the viewer cannot see the post, and 403 when it is not theirs.
func postOwned(w http.ResponseWriter, r *http.Request) (int64, bool) {
	postID, ok := visiblePostID(w, r)
	if !ok {
		return 0, false
	}
	var authorID int64
	err := db.QueryRowContext(r.Context(), "SELECT author_id FROM posts WHERE id = ?", postID).Scan(&authorID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Post not found.", nil)
		return 0, false
	}
	if err != nil {
		dbErrorOperation(w, err, "load post author")
		return 0, false
	}
	if authorID != sessionUserID(r) {
		writeError(w, http.StatusForbidden, "Only the author can change this post.", nil)
		return 0, false
	}
	return postID, true
}

// commentOwned answers 404 when the viewer cannot see the comment, and 403 when it is not theirs.
// A comment is visible when its post is visible.
func commentOwned(w http.ResponseWriter, r *http.Request) (comment, bool) {
	commentID, ok := pathID(w, r, "id")
	if !ok {
		return comment{}, false
	}
	c, err := commentByID(r, commentID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !canSeePost(sessionUserID(r), c.PostID)) {
		writeError(w, http.StatusNotFound, "Comment not found.", nil)
		return comment{}, false
	}
	if err != nil {
		dbErrorOperation(w, err, "load comment")
		return comment{}, false
	}
	if c.Author.ID != sessionUserID(r) {
		writeError(w, http.StatusForbidden, "Only the author can change this comment.", nil)
		return comment{}, false
	}
	return c, true
}

// postsUpdate handles PUT /api/posts/{id}: the author changes body, privacy and viewers.
// The image stays; edited_at changes only when something changes.
func postsUpdate(w http.ResponseWriter, r *http.Request) {
	postID, ok := postOwned(w, r)
	if !ok {
		return
	}
	var in struct {
		Body    string  `json:"body"`
		Privacy string  `json:"privacy"`
		Viewers []int64 `json:"viewers"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	me := sessionUserID(r)
	current, err := postByID(r, me, postID)
	if err != nil {
		dbErrorOperation(w, err, "load post")
		return
	}

	body, problem := checkBody(in.Body, current.Image != "")
	fields := map[string]string{}
	if problem != "" {
		fields["body"] = problem
	}
	privacy, viewers := in.Privacy, uniqueIDs(in.Viewers)
	if current.GroupID != nil {
		privacy = "public"
	}
	maps.Copy(fields, checkPrivacy(me, privacy, viewers))
	if len(fields) > 0 {
		writeError(w, http.StatusBadRequest, "Check the form.", fields)
		return
	}
	if privacy != "private" {
		viewers = nil
	}
	if body == current.Body && privacy == current.Privacy && slices.Equal(viewers, current.Viewers) {
		writeJSON(w, http.StatusOK, current)
		return
	}

	tx, err := db.BeginTx(r.Context(), nil)
	if err != nil {
		dbErrorOperation(w, err, "begin post update")
		return
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(r.Context(),
		"UPDATE posts SET body = ?, privacy = ?, edited_at = CURRENT_TIMESTAMP WHERE id = ?",
		body, privacy, postID)
	if err == nil {
		_, err = tx.ExecContext(r.Context(), "DELETE FROM post_viewers WHERE post_id = ?", postID)
	}
	if err == nil {
		err = viewersInsert(tx, r, postID, viewers)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		dbErrorOperation(w, err, "update post")
		return
	}
	updated, err := postByID(r, me, postID)
	if err != nil {
		dbErrorOperation(w, err, "load updated post")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// postsDelete handles DELETE /api/posts/{id}.
// The cascade removes comments and viewers; imageCleanup removes the files.
func postsDelete(w http.ResponseWriter, r *http.Request) {
	postID, ok := postOwned(w, r)
	if !ok {
		return
	}
	if _, err := db.ExecContext(r.Context(), "DELETE FROM posts WHERE id = ?", postID); err != nil {
		dbErrorOperation(w, err, "delete post")
		return
	}
	imageCleanup()
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// commentsUpdate handles PUT /api/comments/{id}: the author changes the body.
func commentsUpdate(w http.ResponseWriter, r *http.Request) {
	current, ok := commentOwned(w, r)
	if !ok {
		return
	}
	var in struct {
		Body string `json:"body"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	body, problem := checkBody(in.Body, current.Image != "")
	if problem != "" {
		writeError(w, http.StatusBadRequest, "Check the form.", map[string]string{"body": problem})
		return
	}
	if body == current.Body {
		writeJSON(w, http.StatusOK, current)
		return
	}
	_, err := db.ExecContext(r.Context(),
		"UPDATE comments SET body = ?, edited_at = CURRENT_TIMESTAMP WHERE id = ?", body, current.ID)
	if err != nil {
		dbErrorOperation(w, err, "update comment")
		return
	}
	updated, err := commentByID(r, current.ID)
	if err != nil {
		dbErrorOperation(w, err, "load updated comment")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// commentsDelete handles DELETE /api/comments/{id}, then removes unused image files.
func commentsDelete(w http.ResponseWriter, r *http.Request) {
	current, ok := commentOwned(w, r)
	if !ok {
		return
	}
	if _, err := db.ExecContext(r.Context(), "DELETE FROM comments WHERE id = ?", current.ID); err != nil {
		dbErrorOperation(w, err, "delete comment")
		return
	}
	imageCleanup()
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
