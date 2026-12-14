package app

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

// userSummary is the public identity returned in user and follow lists.
type userSummary struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Nickname  string `json:"nickname"`
	Avatar    string `json:"avatar"`
}

// pathID parses a positive canonical integer from a named route parameter.
func pathID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	return pathIntID(w, r, name, "user")
}

// pathIntID parses the route parameter and names the thing in the error it answers.
func pathIntID(w http.ResponseWriter, r *http.Request, name, label string) (int64, bool) {
	value := r.PathValue(name)
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 || strconv.FormatInt(id, 10) != value {
		writeError(w, http.StatusBadRequest, "Invalid "+label+" id.", map[string]string{name: "Must be a positive whole number."})
		return 0, false
	}
	return id, true
}

// usersList handles GET /api/users without exposing email or private details.
func usersList(w http.ResponseWriter, r *http.Request) {
	rows, err := db.QueryContext(r.Context(), `
		SELECT id, first_name, last_name, COALESCE(nickname, ''), COALESCE(avatar, '')
		FROM users ORDER BY first_name COLLATE NOCASE, last_name COLLATE NOCASE, id`)
	if err != nil {
		dbErrorOperation(w, err, "list users")
		return
	}
	defer rows.Close()

	users := []userSummary{}
	for rows.Next() {
		var u userSummary
		if err := rows.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Nickname, &u.Avatar); err != nil {
			dbErrorOperation(w, err, "scan user list")
			return
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		dbErrorOperation(w, err, "read user list")
		return
	}
	writeJSON(w, http.StatusOK, users)
}

// followStatus returns the follow state in both directions between two users.
func followStatus(viewerID, userID int64) (iFollow, followsMe string, err error) {
	iFollow, followsMe = "none", "none"
	rows, err := db.Query(`
		SELECT follower_id, status FROM follows
		WHERE (follower_id = ? AND followed_id = ?)
		   OR (follower_id = ? AND followed_id = ?)`, viewerID, userID, userID, viewerID)
	if err != nil {
		return "", "", err
	}
	defer rows.Close()
	for rows.Next() {
		var followerID int64
		var status string
		if err := rows.Scan(&followerID, &status); err != nil {
			return "", "", err
		}
		if followerID == viewerID {
			iFollow = status
		} else {
			followsMe = status
		}
	}
	return iFollow, followsMe, rows.Err()
}

// usersGet handles GET /api/users/{id} and hides private profile fields when required.
func usersGet(w http.ResponseWriter, r *http.Request) {
	userID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	u, err := userByID(userID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "User not found.", nil)
		return
	}
	if err != nil {
		dbErrorOperation(w, err, "load profile")
		return
	}

	me := sessionUserID(r)
	iFollow, followsMe, err := followStatus(me, userID)
	if err != nil {
		dbErrorOperation(w, err, "load follow status")
		return
	}
	canSee := canSeeProfile(me, userID)
	profile := map[string]any{
		"id": u.ID, "first_name": u.FirstName, "last_name": u.LastName,
		"nickname": u.Nickname, "avatar": u.Avatar, "is_public": u.IsPublic,
		"can_see": canSee, "i_follow": iFollow, "follows_me": followsMe,
	}
	if canSee {
		profile["email"] = u.Email
		profile["date_of_birth"] = u.DateOfBirth
		profile["about_me"] = u.AboutMe
	}
	if me == userID {
		rows, err := db.QueryContext(r.Context(), "SELECT title FROM groups WHERE creator_id = ? ORDER BY title COLLATE NOCASE, id", me)
		if err != nil {
			dbErrorOperation(w, err, "list created groups")
			return
		}
		groups := []string{}
		for rows.Next() {
			var title string
			if err := rows.Scan(&title); err != nil {
				rows.Close()
				dbErrorOperation(w, err, "scan created group")
				return
			}
			groups = append(groups, title)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			dbErrorOperation(w, err, "read created groups")
			return
		}
		rows.Close()
		profile["created_groups"] = groups
	}
	writeJSON(w, http.StatusOK, profile)
}

// usersPrivacy handles PUT /api/me/privacy without changing pending follow requests.
func usersPrivacy(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IsPublic *bool `json:"is_public"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.IsPublic == nil {
		writeError(w, http.StatusBadRequest, "Check the form.", map[string]string{"is_public": "Choose public or private."})
		return
	}
	_, err := db.ExecContext(r.Context(), "UPDATE users SET is_public = ? WHERE id = ?", *in.IsPublic, sessionUserID(r))
	if err != nil {
		dbErrorOperation(w, err, "update profile privacy")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"is_public": *in.IsPublic})
}

// validateProfile applies the registration field rules except password and privacy.
func validateProfile(r *http.Request) (registerInput, map[string]string) {
	in := registerInput{
		email:       strings.ToLower(strings.TrimSpace(r.FormValue("email"))),
		firstName:   strings.TrimSpace(r.FormValue("first_name")),
		lastName:    strings.TrimSpace(r.FormValue("last_name")),
		dateOfBirth: strings.TrimSpace(r.FormValue("date_of_birth")),
		nickname:    strings.TrimSpace(r.FormValue("nickname")),
		aboutMe:     strings.TrimSpace(r.FormValue("about_me")),
	}
	fields := map[string]string{}
	if msg := checkEmail(in.email); msg != "" {
		fields["email"] = msg
	}
	if n := utf8.RuneCountInString(in.firstName); n < 1 || n > maxName {
		fields["first_name"] = "Use 1 to 50 characters."
	}
	if n := utf8.RuneCountInString(in.lastName); n < 1 || n > maxName {
		fields["last_name"] = "Use 1 to 50 characters."
	}
	if msg := checkDateOfBirth(in.dateOfBirth); msg != "" {
		fields["date_of_birth"] = msg
	}
	if utf8.RuneCountInString(in.nickname) > maxNickname {
		fields["nickname"] = "Use at most 30 characters."
	}
	if utf8.RuneCountInString(in.aboutMe) > maxAboutMe {
		fields["about_me"] = "Use at most 500 characters."
	}
	return in, fields
}

// usersUpdate handles PUT /api/me and replaces the avatar only when a new one is uploaded.
func usersUpdate(w http.ResponseWriter, r *http.Request) {
	if !readForm(w, r) {
		return
	}
	defer r.MultipartForm.RemoveAll()
	in, fields := validateProfile(r)
	if len(fields) > 0 {
		writeError(w, http.StatusBadRequest, "Check the form.", fields)
		return
	}
	avatar, ok := imageSave(w, r, "avatar")
	if !ok {
		return
	}

	query := `UPDATE users SET email = ?, first_name = ?, last_name = ?, date_of_birth = ?,
		nickname = ?, about_me = ?`
	args := []any{in.email, in.firstName, in.lastName, in.dateOfBirth, emptyToNull(in.nickname), emptyToNull(in.aboutMe)}
	if avatar != "" {
		query += ", avatar = ?"
		args = append(args, avatar)
	}
	query += " WHERE id = ?"
	args = append(args, sessionUserID(r))
	_, err := db.ExecContext(r.Context(), query, args...)
	if err != nil {
		if avatar != "" {
			if removeErr := imageDelete(avatar); removeErr != nil {
				log.Printf("profile update: delete unused avatar: %v", removeErr)
			}
		}
		if isUniqueError(err) {
			writeError(w, http.StatusConflict, "This email is already registered.", map[string]string{"email": "This email is already registered."})
			return
		}
		dbErrorOperation(w, err, "update profile")
		return
	}
	if avatar != "" {
		imageCleanup()
	}
	u, err := userByID(sessionUserID(r))
	if err != nil {
		dbErrorOperation(w, err, "reload updated profile")
		return
	}
	writeJSON(w, http.StatusOK, u)
}

// validateNewPassword applies the registration password length rules.
func validateNewPassword(password string) string {
	if utf8.RuneCountInString(password) < minPassword {
		return "Use at least 8 characters."
	}
	if len(password) > maxPassword {
		return "This password is too long."
	}
	return ""
}

// usersPassword handles PUT /api/me/password and closes every other session.
func usersPassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Current string `json:"current_password"`
		New     string `json:"new_password"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	fields := map[string]string{}
	if in.Current == "" {
		fields["current_password"] = "Current password is required."
	}
	if msg := validateNewPassword(in.New); msg != "" {
		fields["new_password"] = msg
	}
	if len(fields) > 0 {
		writeError(w, http.StatusBadRequest, "Check the form.", fields)
		return
	}

	me := sessionUserID(r)
	var currentHash string
	if err := db.QueryRowContext(r.Context(), "SELECT password_hash FROM users WHERE id = ?", me).Scan(&currentHash); err != nil {
		dbErrorOperation(w, err, "load password")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(currentHash), []byte(in.Current)) != nil {
		writeError(w, http.StatusBadRequest, "Check the form.", map[string]string{"current_password": "Current password is wrong."})
		return
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(in.New), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "hash password: "+err.Error(), nil)
		return
	}
	current := sessionToken(r) // the cookie, or the Bearer token of the desktop app
	if current == "" {
		writeError(w, http.StatusUnauthorized, "Login required.", nil)
		return
	}

	tx, err := db.BeginTx(r.Context(), nil)
	if err != nil {
		dbErrorOperation(w, err, "begin password update")
		return
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(r.Context(), "UPDATE users SET password_hash = ? WHERE id = ?", string(newHash), me); err != nil {
		dbErrorOperation(w, err, "update password")
		return
	}
	rows, err := tx.QueryContext(r.Context(), "SELECT token FROM sessions WHERE user_id = ? AND token != ?", me, current)
	if err != nil {
		dbErrorOperation(w, err, "list other sessions")
		return
	}
	var tokens []string
	for rows.Next() {
		var token string
		if err := rows.Scan(&token); err != nil {
			rows.Close()
			dbErrorOperation(w, err, "scan other session")
			return
		}
		tokens = append(tokens, token)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		dbErrorOperation(w, err, "read other sessions")
		return
	}
	rows.Close()
	if _, err = tx.ExecContext(r.Context(), "DELETE FROM sessions WHERE user_id = ? AND token != ?", me, current); err != nil {
		dbErrorOperation(w, err, "delete other sessions")
		return
	}
	if err := tx.Commit(); err != nil {
		dbErrorOperation(w, err, "commit password update")
		return
	}
	for _, token := range tokens {
		wsCloseSession(token)
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// usersDelete handles DELETE /api/me after verifying the current password.
func usersDelete(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Password string `json:"password"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.Password == "" {
		writeError(w, http.StatusBadRequest, "Check the form.", map[string]string{"password": "Password is required."})
		return
	}
	me := sessionUserID(r)
	var hash string
	if err := db.QueryRowContext(r.Context(), "SELECT password_hash FROM users WHERE id = ?", me).Scan(&hash); err != nil {
		dbErrorOperation(w, err, "load account password")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
		writeError(w, http.StatusBadRequest, "Check the form.", map[string]string{"password": "Password is wrong."})
		return
	}
	// #17: find the peers before the DELETE. It removes the follows, and
	// after it presencePeers finds nobody.
	peers := presencePeers(me)
	if _, err := db.ExecContext(r.Context(), "DELETE FROM users WHERE id = ?", me); err != nil {
		dbErrorOperation(w, err, "delete account")
		return
	}
	imageCleanup()
	wsCloseUser(me)
	presenceOffline(me, peers)
	sessionClearCookie(w)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
