package app

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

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
