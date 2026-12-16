package app

import (
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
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

const (
	loginMaxFailures     = 5
	loginWindow          = 15 * time.Minute
	loginMaxEntries      = 10000
	loginCleanupInterval = time.Minute
)

type loginKey struct {
	email string
	ip    string
}

type loginAttempt struct {
	failures  int
	inFlight  int
	expiresAt time.Time
}

var (
	loginMu          sync.Mutex
	loginAttempts    = make(map[loginKey]*loginAttempt)
	loginLastCleanup time.Time
)

// loginClientIP returns the client address forwarded by Caddy.
// The backend must not be directly accessible to untrusted clients.
func loginClientIP(r *http.Request) string {
	forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-For"))

	if ip := net.ParseIP(forwarded); ip != nil {
		return ip.String()
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		if ip := net.ParseIP(host); ip != nil {
			return ip.String()
		}
	}

	return "unknown"
}

// The caller must hold loginMu.
func loginCleanup(now time.Time) {
	if now.Sub(loginLastCleanup) < loginCleanupInterval {
		return
	}

	for key, attempt := range loginAttempts {
		if !now.Before(attempt.expiresAt) &&
			attempt.inFlight == 0 {
			delete(loginAttempts, key)
		}
	}

	loginLastCleanup = now
}

// loginMakeRoom evicts the oldest idle entry, preferring this client IP.
// The caller must hold loginMu. In-flight reservations are never evicted.
func loginMakeRoom(ip string) bool {
	var oldest, sameIP loginKey
	var oldestAttempt, sameIPAttempt *loginAttempt
	for key, attempt := range loginAttempts {
		if attempt.inFlight != 0 {
			continue
		}
		if oldestAttempt == nil || attempt.expiresAt.Before(oldestAttempt.expiresAt) {
			oldest, oldestAttempt = key, attempt
		}
		if key.ip == ip && (sameIPAttempt == nil || attempt.expiresAt.Before(sameIPAttempt.expiresAt)) {
			sameIP, sameIPAttempt = key, attempt
		}
	}
	if sameIPAttempt != nil {
		delete(loginAttempts, sameIP)
		return true
	}
	if oldestAttempt != nil {
		delete(loginAttempts, oldest)
		return true
	}
	return false
}

func loginBegin(key loginKey) (*loginAttempt, time.Duration, bool) {
	loginMu.Lock()
	defer loginMu.Unlock()

	now := time.Now()

	loginCleanup(now)

	attempt := loginAttempts[key]

	if attempt == nil {
		if len(loginAttempts) >= loginMaxEntries && !loginMakeRoom(key.ip) {
			return nil, time.Second, false
		}

		attempt = &loginAttempt{
			expiresAt: now.Add(loginWindow),
		}

		loginAttempts[key] = attempt
	} else if !now.Before(attempt.expiresAt) {
		if attempt.inFlight > 0 {
			return nil, time.Second, false
		}

		attempt = &loginAttempt{
			expiresAt: now.Add(loginWindow),
		}

		loginAttempts[key] = attempt
	}

	if attempt.failures >= loginMaxFailures {
		return nil, attempt.expiresAt.Sub(now), false
	}

	if attempt.failures+attempt.inFlight >= loginMaxFailures {
		return nil, time.Second, false
	}

	attempt.inFlight++

	return attempt, 0, true
}

func loginFinish(
	key loginKey,
	attempt *loginAttempt,
	failed, success bool,
) {
	loginMu.Lock()
	defer loginMu.Unlock()

	if loginAttempts[key] != attempt {
		return
	}

	attempt.inFlight--

	if failed {
		attempt.failures++
	}

	if success {
		attempt.failures = 0
	}

	if attempt.inFlight == 0 &&
		(attempt.failures == 0 ||
			!time.Now().Before(attempt.expiresAt)) {
		delete(loginAttempts, key)
	}
}

func loginFailed(key loginKey) {
	log.Printf(
		"WARN login_failed ip=%q email=%q",
		key.ip,
		key.email,
	)
}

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

	// The minimum counts characters; the maximum counts bytes, the bcrypt limit.
	if utf8.RuneCountInString(in.password) < minPassword {
		fields["password"] = "Use at least 8 characters."
	} else if len(in.password) > maxPassword {
		fields["password"] = "This password is too long."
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

	// Bonus: after a GitHub login, link GitHub only when the form email is
	// the GitHub email of sn_oauth. Any other email is a plain register.
	oauthToken, pending, hasPending := oauthPending(r)
	var githubID any // NULL: no GitHub link
	if hasPending && in.email == pending.email {
		githubID = pending.githubID
	}

	// Save the avatar last, after every check, so a bad form leaves no file.
	avatar, ok := imageSave(w, r, "avatar")
	if !ok {
		return
	}

	res, err := db.ExecContext(r.Context(), `
		INSERT INTO users (email, password_hash, first_name, last_name, date_of_birth,
			is_public, avatar, nickname, about_me, github_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		in.email, string(hash), in.firstName, in.lastName, in.dateOfBirth,
		in.isPublic, emptyToNull(avatar), emptyToNull(in.nickname), emptyToNull(in.aboutMe), githubID)
	if err != nil {
		if delErr := imageDelete(avatar); delErr != nil {
			log.Printf("register: delete avatar: %v", delErr)
		}
		if isUniqueError(err) && strings.Contains(err.Error(), "users.github_id") {
			writeError(w, http.StatusConflict, "This GitHub account is already linked to another account.", nil)
			return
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
	if len(in.Email) > maxEmail*utf8.UTFMax {
		writeError(w, http.StatusBadRequest,
			"Check the form.",
			map[string]string{
				"email": "Email input is too long.",
			},
		)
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
	if utf8.RuneCountInString(email) > maxEmail {
		writeError(w, http.StatusBadRequest,
			"Check the form.",
			map[string]string{
				"email": "Use at most 254 characters.",
			},
		)
		return
	}
	// Avoid retaining the backing memory of a large request string.
	email = strings.Clone(email)
	var id int64
	var hash string

	key := loginKey{
		email: email,
		ip:    loginClientIP(r),
	}

	attempt, retryAfter, allowed := loginBegin(key)

	if !allowed {
		seconds := int((retryAfter + time.Second - 1) / time.Second)

		w.Header().Set("Retry-After", strconv.Itoa(seconds))

		writeError(w, http.StatusTooManyRequests,
			"Too many login attempts. Try again later.", nil)
		return
	}

	failed, success := false, false

	defer func() {
		loginFinish(key, attempt, failed, success)
	}()
	err := db.QueryRowContext(r.Context(),
		"SELECT id, password_hash FROM users WHERE email = ?", email).Scan(&id, &hash)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		// Same work as a known email, then the same answer.
		bcrypt.CompareHashAndPassword([]byte(dummyHash), []byte(in.Password))

		failed = true
		loginFailed(key)

		writeError(w, http.StatusUnauthorized, "Wrong email or password.", nil)
		return
	case err != nil:
		dbErrorOperation(w, err, "find user for login")
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
		failed = true
		loginFailed(key)

		writeError(w, http.StatusUnauthorized, "Wrong email or password.", nil)
		return
	}

	success = true

	// Bonus: the password proves the account. If this browser has just come
	// from GitHub with the same email, link that GitHub account now.
	oauthToken, pending, ok := oauthPending(r)
	if ok && email == pending.email {
		_, err := db.ExecContext(r.Context(),
			"UPDATE users SET github_id = ? WHERE id = ?", pending.githubID, id)
		if err != nil {
			log.Printf("login: link github: %v", err) // the login itself goes on
		}
	}
	oauthForget(w, oauthToken)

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
	token := sessionToken(r) // read it before sessionDelete clears the cookie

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
//  3. The server trades the code for a token, and asks GitHub for the
//     primary verified email and the user id.
//  4. A known github_id logs in at once.
//  5. An email that already has an account is never logged in at once
//     (pre-hijacking): the user logs in with the password once, and that
//     login links GitHub. A new email opens the register form first.
//
// An account is linked by the durable GitHub user id, never by the email:
// https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/best-practices-for-creating-an-oauth-app
// See https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/authorizing-oauth-apps
// ---------------------------------------------------------------------------

const (
	oauthStateCookie = "sn_oauth_state" // the random state, for the callback check
	oauthCookie      = "sn_oauth"       // points to a GitHub login waiting for a register or a login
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

// oauthEntry is a GitHub login with no linked account yet, waiting for a
// register or a password login with the same email.
type oauthEntry struct {
	githubID int64
	email    string
	expires  time.Time
}

var (
	oauthMu      sync.Mutex
	oauthEntries = map[string]oauthEntry{} // sn_oauth token → entry
)

// oauthRemember keeps the GitHub id and email for 10 minutes and sets sn_oauth.
func oauthRemember(w http.ResponseWriter, githubID int64, email string) {
	token := uuid.NewString()
	now := time.Now()

	oauthMu.Lock()
	for t, e := range oauthEntries { // forget the expired ones
		if now.After(e.expires) {
			delete(oauthEntries, t)
		}
	}
	oauthEntries[token] = oauthEntry{githubID: githubID, email: email, expires: now.Add(oauthPendingLife)}
	oauthMu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name: oauthCookie, Value: token, Path: "/api/",
		MaxAge: int(oauthPendingLife.Seconds()), HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

// oauthPending returns the sn_oauth token and its entry. The token is set
// whenever the browser sends the cookie, so it can be cleared; ok is false
// when there is no entry or it expired.
func oauthPending(r *http.Request) (token string, entry oauthEntry, ok bool) {
	cookie, err := r.Cookie(oauthCookie)
	if err != nil || cookie.Value == "" {
		return "", oauthEntry{}, false
	}
	oauthMu.Lock()
	defer oauthMu.Unlock()
	e, found := oauthEntries[cookie.Value]
	if !found || time.Now().After(e.expires) {
		return cookie.Value, oauthEntry{}, false
	}
	return cookie.Value, e, true
}

// oauthForget deletes the entry and clears sn_oauth, after every register
// and every correct login.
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

	// 3. Trade the code for a token, then ask for the primary verified email
	// and the profile: its id is the link, never the email.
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

	profile, err := githubProfile(r, token)
	if err != nil || profile.ID <= 0 {
		log.Printf("github profile: id %d, %v", profile.ID, err)
		http.Redirect(w, r, "/login?error=github", http.StatusFound)
		return
	}

	// 4. A known GitHub account logs in at once.
	var id int64
	err = db.QueryRowContext(r.Context(), "SELECT id FROM users WHERE github_id = ?", profile.ID).Scan(&id)
	switch {
	case err == nil:
		if !sessionCreate(w, r, id) {
			return
		}
		http.Redirect(w, r, "/", http.StatusFound)
		return
	case !errors.Is(err, sql.ErrNoRows):
		log.Printf("github callback: find user: %v", err)
		http.Redirect(w, r, "/login?error=github", http.StatusFound)
		return
	}

	// Not linked yet: remember this GitHub login for the register or login.
	oauthRemember(w, profile.ID, email)

	// 5. The email already has an account: never log in at once. Someone may
	// have made a GitHub account with another person's email. The owner logs
	// in with the password once; that login links GitHub.
	var exists bool
	err = db.QueryRowContext(r.Context(), "SELECT EXISTS (SELECT 1 FROM users WHERE email = ?)", email).Scan(&exists)
	if err != nil {
		log.Printf("github callback: find email: %v", err)
		http.Redirect(w, r, "/login?error=github", http.StatusFound)
		return
	}
	if exists {
		http.Redirect(w, r, "/login?error=link&email="+url.QueryEscape(email), http.StatusFound)
		return
	}

	// 6. A new email fills in the register form first. The names from the
	// GitHub profile are only suggestions: the user can change them.
	q := url.Values{}
	q.Set("email", email)
	first, last := splitName(profile.Name)
	login := profile.Login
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

// githubUser is the part of GET /user that we use.
type githubUser struct {
	ID    int64  `json:"id"`    // durable: the link to our account
	Login string `json:"login"` // the username
	Name  string `json:"name"`  // the display name, "" when unset
}

// githubProfile returns the GitHub user of the token.
func githubProfile(r *http.Request, token string) (githubUser, error) {
	var profile githubUser
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, githubUserURL, nil)
	if err != nil {
		return profile, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")

	err = githubDo(req, &profile)
	return profile, err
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
