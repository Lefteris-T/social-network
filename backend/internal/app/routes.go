package app

import (
	"database/sql"
	"net/http"
)

var (
	db      *sql.DB
	dataDir string
)

// Start sets the database and data directory used by handlers.
func Start(database *sql.DB, dir string) {
	db = database
	dataDir = dir
}

// Routes returns the application's HTTP handler.
func Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"status": "ok",
		})
	})

	mux.Handle("GET /api/images/{name}",
		requireLogin(http.HandlerFunc(imageServe)))

	// Each issue adds its routes under its own line only.

	// #6 rules-realtime
	mux.Handle("GET /ws", requireLogin(http.HandlerFunc(wsServe)))

	// #7 auth
	mux.HandleFunc("POST /api/register", authRegister)
	mux.HandleFunc("POST /api/login", authLogin)
	mux.HandleFunc("POST /api/logout", authLogout)
	mux.Handle("GET /api/me", requireLogin(http.HandlerFunc(authMe)))
	mux.HandleFunc("GET /api/auth/github", authGithub)
	mux.HandleFunc("GET /api/auth/github/callback", authGithubCallback)

	// #8 profile-followers

	// #9 posts

	// #10 groups

	// #11 chat

	// #12 notifications

	mux.HandleFunc("/api/", notFound(mux))

	return recoverPanic(mux)
}
