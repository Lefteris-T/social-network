package app

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/mattn/go-sqlite3"

	"github.com/google/uuid"
)

const (
	sessionCookieName = "sn_session"
	sessionDuration   = 7 * 24 * time.Hour
	maxSessions       = 10
)

type contextKey string

const userIDKey contextKey = "userID"

type errorResponse struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string, fields map[string]string) {
	if status == http.StatusInternalServerError {
		log.Printf("internal server error: %s", message)
		message = "Something went wrong."
	}
	if status != http.StatusBadRequest && status != http.StatusConflict &&
		status != http.StatusRequestEntityTooLarge && status != http.StatusUnsupportedMediaType {
		fields = nil
	}

	writeJSON(w, status, errorResponse{
		Error:  message,
		Fields: fields,
	})
}

// readJSON decodes one bounded JSON body and writes an error on failure.
func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	const maxBodySize = 1 << 20 // 1 MB

	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)

	body, err := io.ReadAll(r.Body)
	if err != nil {
		var maxBytesErr *http.MaxBytesError

		if errors.As(err, &maxBytesErr) {
			writeError(w, http.StatusRequestEntityTooLarge,
				"Request body is too large.", nil)
		} else {
			writeError(w, http.StatusBadRequest,
				"Invalid JSON body.", nil)
		}

		return false
	}

	if err := json.Unmarshal(body, dst); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return false
	}

	return true
}

// readPage validates pagination parameters and returns false after an error response.
func readPage(w http.ResponseWriter, r *http.Request, defaultLimit int64) (before, limit int64, ok bool) {
	query := r.URL.Query()

	before = 0
	limit = defaultLimit

	if query.Has("before") {
		value, err := strconv.ParseInt(query.Get("before"), 10, 64)
		if err != nil || value <= 0 {
			writeError(w, http.StatusBadRequest,
				"Invalid before value.", map[string]string{"before": "Must be a positive whole number."})
			return 0, 0, false
		}

		before = value
	}

	if query.Has("limit") {
		value, err := strconv.ParseInt(query.Get("limit"), 10, 64)
		if err != nil || value <= 0 {
			writeError(w, http.StatusBadRequest,
				"Invalid limit value.", map[string]string{"limit": "Must be a positive whole number."})
			return 0, 0, false
		}

		limit = value
	}

	if limit > 50 {
		limit = 50
	}

	return before, limit, true
}

func dbError(w http.ResponseWriter, err error) {
	dbErrorOperation(w, err, "database")
}

// operation must be a fixed label, never SQL or request data.
func dbErrorOperation(w http.ResponseWriter, err error, operation string) {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		writeError(w, http.StatusNotFound,
			"Not found.", nil)

	default:
		var sqliteErr sqlite3.Error

		if errors.As(err, &sqliteErr) &&
			(sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique || sqliteErr.ExtendedCode == sqlite3.ErrConstraintPrimaryKey) {
			writeError(w, http.StatusConflict,
				"Already exists.", nil)
			return
		}

		switch {
		case errors.As(err, &sqliteErr):
			log.Printf("database operation %s failed: sqlite code=%d extended=%d: %s", operation, sqliteErr.Code, sqliteErr.ExtendedCode, sqliteErr.Error())
		case errors.Is(err, context.Canceled):
			log.Printf("database operation %s failed: canceled", operation)
		case errors.Is(err, context.DeadlineExceeded):
			log.Printf("database operation %s failed: deadline exceeded", operation)
		default:
			log.Printf("database operation %s failed: other error", operation)
		}
		writeError(w, http.StatusInternalServerError, "Something went wrong.", nil)
	}
}

// responseState tracks committed responses without buffering their contents.
type responseState struct {
	http.ResponseWriter
	committed bool
}

func (w *responseState) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *responseState) WriteHeader(status int) {
	if status >= 200 || status == http.StatusSwitchingProtocols {
		w.committed = true
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *responseState) Write(p []byte) (int, error) {
	w.committed = true
	return w.ResponseWriter.Write(p)
}

func (w *responseState) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	conn, rw, err := http.NewResponseController(w.ResponseWriter).Hijack()
	if err == nil {
		w.committed = true
	}
	return conn, rw, err
}

func recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		state := &responseState{ResponseWriter: w}
		defer func() {
			if err := recover(); err != nil {
				if err == http.ErrAbortHandler {
					panic(err)
				}
				log.Printf("handler panic recovered: %v\n%s", err, debug.Stack())

				if state.committed {
					panic(http.ErrAbortHandler)
				}
				writeError(state, http.StatusInternalServerError, "Something went wrong.", nil)
			}
		}()

		next.ServeHTTP(state, r)
	})
}

// notFound returns JSON 404 or 405 based on whether the path matches another method.
func notFound(mux *http.ServeMux) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		methods := []string{
			http.MethodGet,
			http.MethodHead,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
			http.MethodOptions,
		}

		var allowed []string

		for _, method := range methods {
			probe := r.Clone(r.Context())
			probe.Method = method

			_, pattern := mux.Handler(probe)

			if pattern != "" && pattern != "/api/" {
				allowed = append(allowed, method)
			}
		}

		if len(allowed) > 0 {
			w.Header().Set("Allow", strings.Join(allowed, ", "))
			writeError(w, http.StatusMethodNotAllowed,
				"Method not allowed.", nil)
			return
		}

		writeError(w, http.StatusNotFound,
			"Not found.", nil)
	}
}

// sessionToken returns the session token of the request: the cookie
// sn_session of the website, else the token of "Authorization: Bearer <token>"
// that the desktop app sends (#16). The cookie wins when both are there.
// An empty value counts as no token: then it returns "".
func sessionToken(r *http.Request) string {
	if cookie, err := r.Cookie(sessionCookieName); err == nil && cookie.Value != "" {
		return cookie.Value
	}
	scheme, token, found := strings.Cut(r.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}

// sessionCreate returns false after writing an error; the caller must stop.
func sessionCreate(w http.ResponseWriter, r *http.Request, userID int64) bool {
	token := uuid.NewString()
	expiresAt := time.Now().UTC().Truncate(time.Second).Add(sessionDuration)

	tx, err := db.BeginTx(r.Context(), nil)
	if err != nil {
		dbErrorOperation(w, err, "begin session creation")
		return false
	}
	defer tx.Rollback()

	var deletedTokens []string

	deleteSessions := func(query string, args ...any) error {
		rows, err := tx.QueryContext(r.Context(), query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var deletedToken string

			if err := rows.Scan(&deletedToken); err != nil {
				return err
			}

			deletedTokens = append(deletedTokens, deletedToken)
		}

		return rows.Err()
	}

	// Delete expired sessions.
	// Delete expired sessions.
	err = deleteSessions(`
    DELETE FROM sessions
    WHERE expires_at <= CURRENT_TIMESTAMP
    RETURNING token
`)
	if err != nil {
		dbErrorOperation(w, err, "delete expired sessions")
		return false
	}

	// Delete this browser's (or this app's) previous session.
	if old := sessionToken(r); old != "" {
		err = deleteSessions(`
        DELETE FROM sessions
        WHERE token = ?
        RETURNING token
    `, old)
		if err != nil {
			dbErrorOperation(w, err, "replace browser session")
			return false
		}
	}

	// Create the new session.
	_, err = tx.ExecContext(r.Context(), `
		INSERT INTO sessions (token, user_id, expires_at)
		VALUES (?, ?, ?)
	`, token, userID, expiresAt.Format(time.DateTime))

	if err != nil {
		dbErrorOperation(w, err, "insert session")
		return false
	}

	// Keep the new session and the nine newest existing sessions.
	// Keep the new session and the nine newest existing sessions.
	err = deleteSessions(`
    DELETE FROM sessions
    WHERE user_id = ?
    AND token IN (
        SELECT token FROM sessions
        WHERE user_id = ? AND token != ?
        ORDER BY created_at DESC, rowid DESC
        LIMIT -1 OFFSET ?
    )
    RETURNING token
`, userID, userID, token, maxSessions-1)

	if err != nil {
		dbErrorOperation(w, err, "evict old sessions")
		return false
	}

	if err := tx.Commit(); err != nil {
		dbErrorOperation(w, err, "commit session creation")
		return false
	}

	// Close WebSockets only after the session deletion is committed.
	for _, deletedToken := range deletedTokens {
		wsCloseSession(deletedToken)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		MaxAge:   int(time.Until(expiresAt).Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   false,
	})
	return true
}

// sessionDelete returns false after writing an error; the caller must stop.
func sessionDelete(w http.ResponseWriter, r *http.Request) bool {
	if token := sessionToken(r); token != "" {
		_, err := db.ExecContext(r.Context(),
			"DELETE FROM sessions WHERE token = ?",
			token)

		if err != nil {
			dbErrorOperation(w, err, "delete session")
			return false
		}
	}

	sessionClearCookie(w)
	return true
}

// sessionClearCookie expires the browser's session cookie without touching the database.
func sessionClearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0).UTC(),
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   false,
	})
}

// requireLogin checks the session and adds its user ID to the request context.
func requireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := sessionToken(r)
		if token == "" {
			writeError(w, http.StatusUnauthorized,
				"Login required.", nil)
			return
		}

		var userID int64

		err := db.QueryRowContext(r.Context(), `
			SELECT user_id
			FROM sessions
			WHERE token = ?
			AND expires_at > CURRENT_TIMESTAMP
		`, token).Scan(&userID)

		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusUnauthorized,
				"Login required.", nil)
			return
		}

		if err != nil {
			dbErrorOperation(w, err, "lookup session")
			return
		}

		ctx := context.WithValue(
			r.Context(), userIDKey, userID,
		)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func sessionUserID(r *http.Request) int64 {
	userID, ok := r.Context().Value(userIDKey).(int64)
	if !ok || userID <= 0 {
		panic("sessionUserID called without an authenticated user")
	}
	return userID
}
