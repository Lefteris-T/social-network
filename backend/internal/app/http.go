package app

import (
	"bufio"
	"bytes"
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
		log.Print("encode JSON response failed")
	}
}

func writeError(w http.ResponseWriter, status int, message string, fields map[string]string) {
	if status == http.StatusInternalServerError {
		log.Print("internal server error")
		message = "Something went wrong."
	}
	if status != http.StatusBadRequest && status != http.StatusConflict {
		fields = nil
	}

	writeJSON(w, status, errorResponse{
		Error:  message,
		Fields: fields,
	})
}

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

	decoder := json.NewDecoder(bytes.NewReader(body))
	if err := decoder.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return false
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		writeError(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return false
	}

	return true
}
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
			log.Printf("database operation %s failed: sqlite code=%d extended=%d", operation, sqliteErr.Code, sqliteErr.ExtendedCode)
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

type flushResponse struct{ *responseState }

func (w flushResponse) Flush() { _ = w.FlushError() }

func (w flushResponse) FlushError() error {
	w.committed = true
	return http.NewResponseController(w.ResponseWriter).Flush()
}

type hijackResponse struct{ *responseState }

func (w hijackResponse) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	conn, rw, err := http.NewResponseController(w.ResponseWriter).Hijack()
	if err == nil {
		w.committed = true
	}
	return conn, rw, err
}

type pushResponse struct{ *responseState }

func (w pushResponse) Push(target string, opts *http.PushOptions) error {
	return w.ResponseWriter.(http.Pusher).Push(target, opts)
}

type flushCapability interface {
	http.Flusher
	FlushError() error
}

type flushErrorResponse struct{ *responseState }
type flushErrorCapability interface{ FlushError() error }

func (w flushErrorResponse) FlushError() error {
	w.committed = true
	return http.NewResponseController(w.ResponseWriter).Flush()
}

// wrappedResponse preserves the optional interfaces of the underlying writer.
func wrappedResponse(w http.ResponseWriter, state *responseState) http.ResponseWriter {
	_, canFlush := w.(http.Flusher)
	_, canFlushError := w.(interface{ FlushError() error })
	_, canHijack := w.(http.Hijacker)
	_, canPush := w.(http.Pusher)
	f, h, p := flushResponse{state}, hijackResponse{state}, pushResponse{state}
	if canFlushError && !canFlush {
		e := flushErrorResponse{state}
		switch {
		case canHijack && canPush:
			return struct {
				*responseState
				flushErrorCapability
				http.Hijacker
				http.Pusher
			}{state, e, h, p}
		case canHijack:
			return struct {
				*responseState
				flushErrorCapability
				http.Hijacker
			}{state, e, h}
		case canPush:
			return struct {
				*responseState
				flushErrorCapability
				http.Pusher
			}{state, e, p}
		default:
			return struct {
				*responseState
				flushErrorCapability
			}{state, e}
		}
	}
	switch {
	case canFlush && canHijack && canPush:
		return struct {
			*responseState
			flushCapability
			http.Hijacker
			http.Pusher
		}{state, f, h, p}
	case canFlush && canHijack:
		return struct {
			*responseState
			flushCapability
			http.Hijacker
		}{state, f, h}
	case canFlush && canPush:
		return struct {
			*responseState
			flushCapability
			http.Pusher
		}{state, f, p}
	case canHijack && canPush:
		return struct {
			*responseState
			http.Hijacker
			http.Pusher
		}{state, h, p}
	case canFlush:
		return struct {
			*responseState
			flushCapability
		}{state, f}
	case canHijack:
		return struct {
			*responseState
			http.Hijacker
		}{state, h}
	case canPush:
		return struct {
			*responseState
			http.Pusher
		}{state, p}
	default:
		return state
	}
}

func recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		state := &responseState{ResponseWriter: w}
		defer func() {
			if err := recover(); err != nil {
				if err == http.ErrAbortHandler {
					panic(err)
				}
				log.Printf("handler panic recovered\n%s", debug.Stack())

				if state.committed {
					panic(http.ErrAbortHandler)
				}
				writeError(state, http.StatusInternalServerError, "Something went wrong.", nil)
			}
		}()

		next.ServeHTTP(wrappedResponse(w, state), r)
	})
}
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

	// Delete expired sessions.
	_, err = tx.ExecContext(r.Context(),
		"DELETE FROM sessions WHERE expires_at <= CURRENT_TIMESTAMP")
	if err != nil {
		dbErrorOperation(w, err, "delete expired sessions")
		return false
	}

	// Delete this browser's previous session.
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		_, err = tx.ExecContext(r.Context(),
			"DELETE FROM sessions WHERE token = ?",
			cookie.Value)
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
	_, err = tx.ExecContext(r.Context(), `
		DELETE FROM sessions
		WHERE user_id = ?
		AND token IN (
			SELECT token FROM sessions
			WHERE user_id = ? AND token != ?
			ORDER BY created_at DESC, rowid DESC
			LIMIT -1 OFFSET ?
		)
	`, userID, userID, token, maxSessions-1)

	if err != nil {
		dbErrorOperation(w, err, "evict old sessions")
		return false
	}

	if err := tx.Commit(); err != nil {
		dbErrorOperation(w, err, "commit session creation")
		return false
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
	cookie, err := r.Cookie(sessionCookieName)

	if err == nil {
		_, err = db.ExecContext(r.Context(),
			"DELETE FROM sessions WHERE token = ?",
			cookie.Value)

		if err != nil {
			dbErrorOperation(w, err, "delete session")
			return false
		}
	}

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
	return true
}
func requireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookieName)
		if err != nil || cookie.Value == "" {
			writeError(w, http.StatusUnauthorized,
				"Login required.", nil)
			return
		}

		var userID int64

		err = db.QueryRowContext(r.Context(), `
			SELECT user_id
			FROM sessions
			WHERE token = ?
			AND expires_at > CURRENT_TIMESTAMP
		`, cookie.Value).Scan(&userID)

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
