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
	loadOrigins() // APP_ORIGINS, read once (#16)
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
	mux.Handle("GET /api/users", requireLogin(http.HandlerFunc(usersList)))
	mux.Handle("GET /api/users/{id}", requireLogin(http.HandlerFunc(usersGet)))
	mux.Handle("PUT /api/me/privacy", requireLogin(http.HandlerFunc(usersPrivacy)))
	mux.Handle("PUT /api/me", requireLogin(http.HandlerFunc(usersUpdate)))
	mux.Handle("PUT /api/me/password", requireLogin(http.HandlerFunc(usersPassword)))
	mux.Handle("DELETE /api/me", requireLogin(http.HandlerFunc(usersDelete)))
	mux.Handle("POST /api/users/{id}/follow", requireLogin(http.HandlerFunc(followCreate)))
	mux.Handle("DELETE /api/users/{id}/follow", requireLogin(http.HandlerFunc(followDelete)))
	mux.Handle("POST /api/follow-requests/{userId}/accept", requireLogin(http.HandlerFunc(followAccept)))
	mux.Handle("POST /api/follow-requests/{userId}/decline", requireLogin(http.HandlerFunc(followDecline)))
	mux.Handle("GET /api/users/{id}/followers", requireLogin(http.HandlerFunc(followFollowers)))
	mux.Handle("GET /api/users/{id}/following", requireLogin(http.HandlerFunc(followFollowing)))

	// #9 posts
	mux.Handle("GET /api/feed", requireLogin(http.HandlerFunc(postsFeed)))
	mux.Handle("POST /api/posts", requireLogin(http.HandlerFunc(postsCreate)))
	mux.Handle("GET /api/users/{id}/posts", requireLogin(http.HandlerFunc(postsOfUser)))
	mux.Handle("GET /api/groups/{id}/posts", requireLogin(http.HandlerFunc(groupPosts)))
	mux.Handle("POST /api/groups/{id}/posts", requireLogin(http.HandlerFunc(groupPostCreate)))
	mux.Handle("GET /api/posts/{id}/comments", requireLogin(http.HandlerFunc(commentsList)))
	mux.Handle("POST /api/posts/{id}/comments", requireLogin(http.HandlerFunc(commentsCreate)))
	mux.Handle("PUT /api/posts/{id}", requireLogin(http.HandlerFunc(postsUpdate)))
	mux.Handle("DELETE /api/posts/{id}", requireLogin(http.HandlerFunc(postsDelete)))
	mux.Handle("PUT /api/comments/{id}", requireLogin(http.HandlerFunc(commentsUpdate)))
	mux.Handle("DELETE /api/comments/{id}", requireLogin(http.HandlerFunc(commentsDelete)))

	// #10 groups
	mux.Handle("GET /api/groups", requireLogin(http.HandlerFunc(groupsList)))
	mux.Handle("POST /api/groups", requireLogin(http.HandlerFunc(groupsCreate)))
	mux.Handle("GET /api/groups/{id}", requireLogin(http.HandlerFunc(groupsGet)))
	mux.Handle("POST /api/groups/{id}/invite", requireLogin(http.HandlerFunc(groupsInvite)))
	mux.Handle("POST /api/groups/{id}/invitation/accept", requireLogin(http.HandlerFunc(groupsInvitationAccept)))
	mux.Handle("POST /api/groups/{id}/invitation/decline", requireLogin(http.HandlerFunc(groupsInvitationDecline)))
	mux.Handle("POST /api/groups/{id}/join", requireLogin(http.HandlerFunc(groupsJoin)))
	mux.Handle("POST /api/groups/{id}/requests/{userId}/accept", requireLogin(http.HandlerFunc(groupsRequestAccept)))
	mux.Handle("POST /api/groups/{id}/requests/{userId}/decline", requireLogin(http.HandlerFunc(groupsRequestDecline)))
	mux.Handle("GET /api/groups/{id}/events", requireLogin(http.HandlerFunc(groupsEventsList)))
	mux.Handle("POST /api/groups/{id}/events", requireLogin(http.HandlerFunc(groupsEventsCreate)))
	mux.Handle("PUT /api/events/{id}/response", requireLogin(http.HandlerFunc(eventsRespond)))
	mux.Handle("DELETE /api/groups/{id}", requireLogin(http.HandlerFunc(groupsDelete)))
	mux.Handle("POST /api/groups/{id}/leave", requireLogin(http.HandlerFunc(groupsLeave)))

	// #11 chat
	mux.Handle("GET /api/chats", requireLogin(http.HandlerFunc(chatsList)))
	mux.Handle("GET /api/chats/users/{id}/messages", requireLogin(http.HandlerFunc(chatPrivateMessages)))
	mux.Handle("GET /api/chats/groups/{id}/messages", requireLogin(http.HandlerFunc(chatGroupMessages)))
	mux.Handle("POST /api/chats/users/{id}/read", requireLogin(http.HandlerFunc(chatPrivateRead)))
	mux.Handle("POST /api/chats/groups/{id}/read", requireLogin(http.HandlerFunc(chatGroupRead)))
	mux.Handle("PUT /api/messages/{id}", requireLogin(http.HandlerFunc(chatMessageUpdate)))
	mux.Handle("DELETE /api/messages/{id}", requireLogin(http.HandlerFunc(chatMessageDelete)))

	// #12 notifications
	mux.Handle("GET /api/notifications", requireLogin(http.HandlerFunc(notificationsList)))
	mux.Handle("POST /api/notifications/read", requireLogin(http.HandlerFunc(notificationsRead)))

	mux.HandleFunc("/api/", notFound(mux))

	return recoverPanic(withCORS(mux))
}
