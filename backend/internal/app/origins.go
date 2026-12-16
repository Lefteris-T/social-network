package app

import (
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// origins.go: which origins may call the server (#16).
//
// The website comes through Caddy, from the same host: it needs no CORS.
// The desktop app loads its pages from app://social-network, another origin.
// Its browser engine asks first with an OPTIONS request (the CORS preflight),
// then sends the token as "Authorization: Bearer <token>", never the cookie.
// This is the only CORS code of the project (PRD 7).

const defaultAppOrigin = "app://social-network"

// appOrigins is the allow list of APP_ORIGINS. Start fills it once.
var appOrigins map[string]bool

// loadOrigins reads APP_ORIGINS: a comma list, with the spaces trimmed.
// Empty or not set gives app://social-network. A set value replaces it.
func loadOrigins() {
	appOrigins = map[string]bool{}
	for _, origin := range strings.Split(os.Getenv("APP_ORIGINS"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			appOrigins[origin] = true
		}
	}
	if len(appOrigins) == 0 {
		appOrigins[defaultAppOrigin] = true
	}
}

// originAllowed is true when the request has no Origin header, when the
// host of Origin is the host of the request (the website, through Caddy),
// or when Origin is in APP_ORIGINS. wsUpgrader uses it too.
func originAllowed(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	if u, err := url.Parse(origin); err == nil && u.Host != "" && strings.EqualFold(u.Host, r.Host) {
		return true
	}
	return appOrigins[origin]
}

// withCORS wraps the whole mux: it runs before requireLogin and before the
// method match, so an unknown origin gets 403 on every route.
//
// It never answers "Access-Control-Allow-Origin: *", and never sets
// Access-Control-Allow-Credentials: the app sends the Bearer header, so a
// site of another origin can never use the cookie of the website.
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !originAllowed(r) {
			if r.URL.Path == "/ws" {
				log.Print("websocket upgrade rejected: origin not allowed")
			}
			writeError(w, http.StatusForbidden, "Origin not allowed.", nil)
			return
		}

		origin := r.Header.Get("Origin")
		if origin != "" && appOrigins[origin] {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Add("Vary", "Origin")

			// The preflight: answer it here, with no body.
			if r.Method == http.MethodOptions {
				h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
				h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}
