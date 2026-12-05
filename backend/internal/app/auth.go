package app

import (
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

// auth.go: register, login, logout and the logged-in user (#7).
// The limits come from edge-cases.md → Limits we assume.

const (
	maxEmail    = 254
	minPassword = 8
	maxPassword = 72 // bcrypt reads only the first 72 bytes
	maxName     = 50
	maxNickname = 30
	maxAboutMe  = 500
	maxAgeYears = 120
)

// dummyHash is any valid bcrypt hash (here: the seed one). Login compares an unknown
// email against it, so a wrong email and a wrong password take the same time.
const dummyHash = "$2b$10$0CO7enn7cfsqcRTUKAeBnecZ5GMbR2XoHKETXGPyVX9eE3cikjspO"

// user is a user as the browser gets it. Never add the password hash.
// #8 reuses it for profiles.
type user struct {
	ID          int64  `json:"id"`
	Email       string `json:"email"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	DateOfBirth string `json:"date_of_birth"` // YYYY-MM-DD
	Avatar      string `json:"avatar"`        // a file name for /api/images/, or ""
	Nickname    string `json:"nickname"`
	AboutMe     string `json:"about_me"`
	IsPublic    bool   `json:"is_public"`
}

// userColumns selects every field of user, in the order of scanUser.
// Empty optional fields come back as "", never NULL.
const userColumns = `
	id, email, first_name, last_name, date(date_of_birth),
	COALESCE(avatar, ''), COALESCE(nickname, ''), COALESCE(about_me, ''), is_public`

func scanUser(row *sql.Row) (user, error) {
	var u user
	err := row.Scan(&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.DateOfBirth,
		&u.Avatar, &u.Nickname, &u.AboutMe, &u.IsPublic)
	return u, err
}

func userByID(id int64) (user, error) {
	return scanUser(db.QueryRow("SELECT "+userColumns+" FROM users WHERE id = ?", id))
}

// registerInput is the register form after trimming.
type registerInput struct {
	email, password, firstName, lastName, dateOfBirth, nickname, aboutMe string
	isPublic                                                             bool
}

// validateRegister checks every field and returns a message per bad field.
// The password is not trimmed: spaces are part of it.
func validateRegister(r *http.Request) (registerInput, map[string]string) {
	in := registerInput{
		email:       strings.ToLower(strings.TrimSpace(r.FormValue("email"))),
		password:    r.FormValue("password"),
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

	if len(in.password) < minPassword || len(in.password) > maxPassword {
		fields["password"] = "Use 8 to 72 characters."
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

	isPublic, err := strconv.ParseBool(r.FormValue("is_public"))
	if err != nil {
		fields["is_public"] = "Choose public or private."
	}
	in.isPublic = isPublic

	return in, fields
}

func checkEmail(email string) string {
	if email == "" {
		return "Email is required."
	}
	if utf8.RuneCountInString(email) > maxEmail {
		return "Use at most 254 characters."
	}
	local, domain, found := strings.Cut(email, "@")
	if !found || local == "" || domain == "" || strings.Contains(domain, "@") ||
		strings.ContainsFunc(email, unicode.IsSpace) {
		return "Enter a valid email."
	}
	return ""
}

func checkDateOfBirth(value string) string {
	if value == "" {
		return "Date of birth is required."
	}
	born, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return "Enter a valid date."
	}
	now := time.Now().UTC()
	if born.After(now) {
		return "The date cannot be in the future."
	}
	if born.Before(now.AddDate(-maxAgeYears, 0, 0)) {
		return "The date cannot be more than 120 years ago."
	}
	return ""
}

// emptyToNull stores an empty optional field as NULL.
func emptyToNull(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func isUniqueError(err error) bool {
	var sqliteErr sqlite3.Error
	return errors.As(err, &sqliteErr) && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique
}

// authRegister handles POST /api/register (multipart form).
func authRegister(w http.ResponseWriter, r *http.Request) {
	if !readForm(w, r) {
		return
	}
	defer r.MultipartForm.RemoveAll()

	// Bonus: after a GitHub login, the email comes from sn_oauth, never the form.
	oauthToken, oauthEmail := oauthPending(r)
	if oauthEmail != "" {
		r.Form.Set("email", oauthEmail)
	}

	in, fields := validateRegister(r)
	if len(fields) > 0 {
		writeError(w, http.StatusBadRequest, "Check the form.", fields)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "hash password: "+err.Error(), nil)
		return
	}

	// Save the avatar last, after every check, so a bad form leaves no file.
	avatar, ok := imageSave(w, r, "avatar")
	if !ok {
		return
	}

	res, err := db.ExecContext(r.Context(), `
		INSERT INTO users (email, password_hash, first_name, last_name, date_of_birth,
			is_public, avatar, nickname, about_me)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		in.email, string(hash), in.firstName, in.lastName, in.dateOfBirth,
		in.isPublic, emptyToNull(avatar), emptyToNull(in.nickname), emptyToNull(in.aboutMe))
	if err != nil {
		if delErr := imageDelete(avatar); delErr != nil {
			log.Printf("register: delete avatar: %v", delErr)
		}
		if isUniqueError(err) {
			writeError(w, http.StatusConflict, "This email is already registered.",
				map[string]string{"email": "This email is already registered."})
			return
		}
		dbErrorOperation(w, err, "insert user")
		return
	}

	id, err := res.LastInsertId()
	if err != nil {
		dbErrorOperation(w, err, "new user id")
		return
	}

	u, err := userByID(id)
	if err != nil {
		dbErrorOperation(w, err, "load new user")
		return
	}

	if !sessionCreate(w, r, id) {
		return
	}
	oauthForget(w, oauthToken)
	writeJSON(w, http.StatusCreated, u)
}

// authLogin handles POST /api/login with {"email", "password"}.
func authLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))

	if email == "" || in.Password == "" {
		fields := map[string]string{}
		if email == "" {
			fields["email"] = "Email is required."
		}
		if in.Password == "" {
			fields["password"] = "Password is required."
		}
		writeError(w, http.StatusBadRequest, "Check the form.", fields)
		return
	}

	var id int64
	var hash string
	err := db.QueryRowContext(r.Context(),
		"SELECT id, password_hash FROM users WHERE email = ?", email).Scan(&id, &hash)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		// Same work as a known email, then the same answer.
		bcrypt.CompareHashAndPassword([]byte(dummyHash), []byte(in.Password))
		writeError(w, http.StatusUnauthorized, "Wrong email or password.", nil)
		return
	case err != nil:
		dbErrorOperation(w, err, "find user for login")
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
		writeError(w, http.StatusUnauthorized, "Wrong email or password.", nil)
		return
	}

	u, err := userByID(id)
	if err != nil {
		dbErrorOperation(w, err, "load user for login")
		return
	}

	if !sessionCreate(w, r, id) {
		return
	}
	writeJSON(w, http.StatusOK, u)
}

// authLogout handles POST /api/logout. It answers 200 also without a session.
// It closes every tab of this browser with code 4001: they open /login.
func authLogout(w http.ResponseWriter, r *http.Request) {
	token := ""
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		token = cookie.Value
	}

	if !sessionDelete(w, r) {
		return
	}
	wsCloseSession(token)

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// authMe handles GET /api/me, behind requireLogin.
func authMe(w http.ResponseWriter, r *http.Request) {
	u, err := userByID(sessionUserID(r))
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusUnauthorized, "Login required.", nil)
		return
	}
	if err != nil {
		dbErrorOperation(w, err, "load me")
		return
	}
	writeJSON(w, http.StatusOK, u)
}

// ---------------------------------------------------------------------------
// Bonus: login with GitHub (OAuth 2.0, authorization code flow).
//
//  1. GET /api/auth/github sends the browser to GitHub, with a random state.
//  2. GitHub sends it back to GET /api/auth/github/callback with a code.
//  3. The server trades the code for a token, and asks GitHub for the email.
//  4. A known email logs in. A new email opens the register form first.
//
// See https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/authorizing-oauth-apps
// ---------------------------------------------------------------------------

const (
	oauthStateCookie = "sn_oauth_state" // the random state, for the callback check
	oauthCookie      = "sn_oauth"       // points to a new email waiting for register
	oauthStatePath   = "/api/auth/github"
	oauthStateLife   = 10 * time.Minute
	oauthPendingLife = 10 * time.Minute
)

// The GitHub addresses. Variables, so a test can point them to a fake server.
var (
	githubAuthorizeURL = "https://github.com/login/oauth/authorize"
	githubTokenURL     = "https://github.com/login/oauth/access_token"
	githubEmailsURL    = "https://api.github.com/user/emails"
	githubUserURL      = "https://api.github.com/user"
	githubClient       = &http.Client{Timeout: 10 * time.Second}
)

// githubConfig reads the two values from the env. Empty: not set up.
func githubConfig() (clientID, secret string, ok bool) {
	clientID = os.Getenv("GITHUB_CLIENT_ID")
	secret = os.Getenv("GITHUB_CLIENT_SECRET")
	return clientID, secret, clientID != "" && secret != ""
}

// githubCallbackURL is built from the Host of the request, so it works on
// any port. It must match the callback URL of the GitHub OAuth app.
func githubCallbackURL(r *http.Request) string {
	return "http://" + r.Host + "/api/auth/github/callback"
}

// oauthEntry is a new GitHub email, waiting for the register form.
type oauthEntry struct {
	email   string
	expires time.Time
}

var (
	oauthMu      sync.Mutex
	oauthEntries = map[string]oauthEntry{} // sn_oauth token → entry
)

// oauthRemember keeps a new email for 10 minutes and sets sn_oauth.
func oauthRemember(w http.ResponseWriter, email string) {
	token := uuid.NewString()
	now := time.Now()

	oauthMu.Lock()
	for t, e := range oauthEntries { // forget the expired ones
		if now.After(e.expires) {
			delete(oauthEntries, t)
		}
	}
	oauthEntries[token] = oauthEntry{email: email, expires: now.Add(oauthPendingLife)}
	oauthMu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name: oauthCookie, Value: token, Path: "/api/",
		MaxAge: int(oauthPendingLife.Seconds()), HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

// oauthPending returns the sn_oauth token and its email, or "" when there
// is none or it expired.
func oauthPending(r *http.Request) (token, email string) {
	cookie, err := r.Cookie(oauthCookie)
	if err != nil || cookie.Value == "" {
		return "", ""
	}
	oauthMu.Lock()
	defer oauthMu.Unlock()
	e, ok := oauthEntries[cookie.Value]
	if !ok || time.Now().After(e.expires) {
		return "", ""
	}
	return cookie.Value, e.email
}

// oauthForget deletes the entry and clears sn_oauth, after a register.
func oauthForget(w http.ResponseWriter, token string) {
	if token == "" {
		return
	}
	oauthMu.Lock()
	delete(oauthEntries, token)
	oauthMu.Unlock()
	http.SetCookie(w, &http.Cookie{
		Name: oauthCookie, Value: "", Path: "/api/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

// authGithub handles GET /api/auth/github: it sends the browser to GitHub.
func authGithub(w http.ResponseWriter, r *http.Request) {
	clientID, _, ok := githubConfig()
	if !ok {
		writeError(w, http.StatusNotFound, "GitHub login is not set up.", nil)
		return
	}

	// The state proves that the callback answers a login this browser started (CSRF).
	state := uuid.NewString()
	http.SetCookie(w, &http.Cookie{
		Name: oauthStateCookie, Value: state, Path: oauthStatePath,
		MaxAge: int(oauthStateLife.Seconds()), HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})

	q := url.Values{}
	q.Set("client_id", clientID)
	q.Set("redirect_uri", githubCallbackURL(r))
	q.Set("scope", "user:email")
	q.Set("state", state)
	q.Set("allow_signup", "false")
	http.Redirect(w, r, githubAuthorizeURL+"?"+q.Encode(), http.StatusFound)
}

// authGithubCallback handles GET /api/auth/github/callback.
func authGithubCallback(w http.ResponseWriter, r *http.Request) {
	clientID, secret, ok := githubConfig()
	if !ok {
		writeError(w, http.StatusNotFound, "GitHub login is not set up.", nil)
		return
	}

	// 1. The state must match the cookie. Clear the cookie: it is used once.
	cookie, err := r.Cookie(oauthStateCookie)
	state := r.URL.Query().Get("state")
	http.SetCookie(w, &http.Cookie{
		Name: oauthStateCookie, Value: "", Path: oauthStatePath, MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
	if err != nil || state == "" || subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(state)) != 1 {
		writeError(w, http.StatusBadRequest, "Invalid login state. Try again.", nil)
		return
	}

	// 2. The user pressed Cancel on GitHub, or GitHub sent no code.
	code := r.URL.Query().Get("code")
	if r.URL.Query().Get("error") != "" || code == "" {
		http.Redirect(w, r, "/login?error=github", http.StatusFound)
		return
	}

	// 3. Trade the code for a token, then ask for the primary verified email.
	token, err := githubToken(r, clientID, secret, code)
	if err != nil {
		log.Printf("github token: %v", err)
		http.Redirect(w, r, "/login?error=github", http.StatusFound)
		return
	}
	email, err := githubEmail(r, token)
	if err != nil {
		log.Printf("github email: %v", err)
		http.Redirect(w, r, "/login?error=github", http.StatusFound)
		return
	}
	if email == "" {
		http.Redirect(w, r, "/login?error=email", http.StatusFound)
		return
	}
	email = strings.ToLower(email)

	// 4. A known email logs in at once.
	var id int64
	err = db.QueryRowContext(r.Context(), "SELECT id FROM users WHERE email = ?", email).Scan(&id)
	switch {
	case err == nil:
		if !sessionCreate(w, r, id) {
			return
		}
		http.Redirect(w, r, "/", http.StatusFound)
		return
	case !errors.Is(err, sql.ErrNoRows):
		dbErrorOperation(w, err, "find github user")
		return
	}

	// 5. A new email fills in the register form first. The names from the
	// GitHub profile are only suggestions: the user can change them.
	oauthRemember(w, email)
	q := url.Values{}
	q.Set("email", email)
	login, name, err := githubProfile(r, token)
	if err != nil {
		log.Printf("github profile: %v", err) // not needed to go on
	}
	first, last := splitName(name)
	setIfNotEmpty(q, "first_name", first)
	setIfNotEmpty(q, "last_name", last)
	setIfNotEmpty(q, "nickname", cutRunes(login, maxNickname))
	http.Redirect(w, r, "/register?"+q.Encode(), http.StatusFound)
}

// githubToken trades the one-time code for an access token.
func githubToken(r *http.Request, clientID, secret, code string) (string, error) {
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("client_secret", secret)
	form.Set("code", code)
	form.Set("redirect_uri", githubCallbackURL(r))

	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, githubTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	var out struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	if err := githubDo(req, &out); err != nil {
		return "", err
	}
	if out.AccessToken == "" {
		return "", fmt.Errorf("no token: %s", out.Error)
	}
	return out.AccessToken, nil
}

// githubProfile returns the GitHub username and the display name ("" when unset).
func githubProfile(r *http.Request, token string) (login, name string, err error) {
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, githubUserURL, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")

	var profile struct {
		Login string `json:"login"`
		Name  string `json:"name"`
	}
	if err := githubDo(req, &profile); err != nil {
		return "", "", err
	}
	return profile.Login, profile.Name, nil
}

// splitName turns "Sofia Maria Papadopoulou" into "Sofia" and "Maria Papadopoulou",
// each cut to the register limit.
func splitName(name string) (first, last string) {
	first, last, _ = strings.Cut(strings.Join(strings.Fields(name), " "), " ")
	return cutRunes(first, maxName), cutRunes(last, maxName)
}

// cutRunes keeps at most n characters (not bytes).
func cutRunes(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}

func setIfNotEmpty(q url.Values, key, value string) {
	if value != "" {
		q.Set(key, value)
	}
}

// githubEmail returns the primary verified email, or "" when there is none.
func githubEmail(r *http.Request, token string) (string, error) {
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, githubEmailsURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")

	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := githubDo(req, &emails); err != nil {
		return "", err
	}
	for _, e := range emails {
		if e.Primary && e.Verified {
			return e.Email, nil
		}
	}
	return "", nil
}

// githubDo sends a request to GitHub and reads its JSON answer (at most 1 MB).
func githubDo(req *http.Request, dst any) error {
	req.Header.Set("User-Agent", "social-network") // GitHub's API needs one
	resp, err := githubClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: status %d", req.URL.Host, resp.StatusCode)
	}
	return json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 1<<20)).Decode(dst)
}
