package app

import (
	"database/sql"
	"errors"
	"net/http"
)

// followCreate handles POST /api/users/{id}/follow, accepting public profiles immediately.
func followCreate(w http.ResponseWriter, r *http.Request) {
	userID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	me := sessionUserID(r)
	if userID == me {
		writeError(w, http.StatusBadRequest, "You cannot follow yourself.", nil)
		return
	}

	tx, err := db.BeginTx(r.Context(), nil)
	if err != nil {
		dbErrorOperation(w, err, "begin follow")
		return
	}
	defer tx.Rollback()
	var public bool
	if err := tx.QueryRowContext(r.Context(), "SELECT is_public FROM users WHERE id = ?", userID).Scan(&public); errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "User not found.", nil)
		return
	} else if err != nil {
		dbErrorOperation(w, err, "load followed user")
		return
	}
	status := "pending"
	if public {
		status = "accepted"
	}
	_, err = tx.ExecContext(r.Context(), "INSERT INTO follows (follower_id, followed_id, status) VALUES (?, ?, ?)", me, userID, status)
	if err != nil {
		dbErrorOperation(w, err, "create follow")
		return
	}
	if err := tx.Commit(); err != nil {
		dbErrorOperation(w, err, "commit follow")
		return
	}
	if status == "pending" {
		notify(userID, "follow_request", me, 0)
	} else {
		presenceRefresh(me, userID) // #17: a public profile is followed at once
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": status})
}

// followDelete handles DELETE /api/users/{id}/follow for pending and accepted rows.
func followDelete(w http.ResponseWriter, r *http.Request) {
	userID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	me := sessionUserID(r)
	var status string
	err := db.QueryRowContext(r.Context(), `
		DELETE FROM follows WHERE follower_id = ? AND followed_id = ?
		RETURNING status`, me, userID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Follow not found.", nil)
		return
	}
	if err != nil {
		dbErrorOperation(w, err, "delete follow")
		return
	}
	if status == "pending" {
		notifyRemove(userID, "follow_request", me, 0)
	} else {
		presenceRefresh(me, userID) // #17: an accepted follow is gone
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "none"})
}

// followRequest accepts or declines a pending request addressed to the logged-in user.
func followRequest(w http.ResponseWriter, r *http.Request, accept bool) {
	userID, ok := pathID(w, r, "userId")
	if !ok {
		return
	}
	me := sessionUserID(r)
	var err error
	if accept {
		var status string
		err = db.QueryRowContext(r.Context(), `
			UPDATE follows SET status = 'accepted'
			WHERE follower_id = ? AND followed_id = ? AND status = 'pending'
			RETURNING status`, userID, me).Scan(&status)
	} else {
		var status string
		err = db.QueryRowContext(r.Context(), `
			DELETE FROM follows
			WHERE follower_id = ? AND followed_id = ? AND status = 'pending'
			RETURNING status`, userID, me).Scan(&status)
	}
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Follow request not found.", nil)
		return
	}
	if err != nil {
		dbErrorOperation(w, err, "answer follow request")
		return
	}
	notifyRemove(me, "follow_request", userID, 0)
	if accept {
		notify(userID, "follow_accepted", me, 0)
		presenceRefresh(me, userID) // #17: the follow is accepted now
		writeJSON(w, http.StatusOK, map[string]string{"status": "accepted"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "declined"})
}

func followAccept(w http.ResponseWriter, r *http.Request)  { followRequest(w, r, true) }
func followDecline(w http.ResponseWriter, r *http.Request) { followRequest(w, r, false) }

// followList returns accepted followers or following users when the profile is visible.
func followList(w http.ResponseWriter, r *http.Request, followers bool) {
	userID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var exists bool
	if err := db.QueryRowContext(r.Context(), "SELECT EXISTS (SELECT 1 FROM users WHERE id = ?)", userID).Scan(&exists); err != nil {
		dbErrorOperation(w, err, "find profile for follow list")
		return
	}
	if !exists || !canSeeProfile(sessionUserID(r), userID) {
		writeError(w, http.StatusNotFound, "Profile not found.", nil)
		return
	}
	query := `
		SELECT u.id, u.first_name, u.last_name, COALESCE(u.nickname, ''), COALESCE(u.avatar, '')
		FROM follows f JOIN users u ON u.id = f.follower_id
		WHERE f.followed_id = ? AND f.status = 'accepted'`
	if !followers {
		query = `
			SELECT u.id, u.first_name, u.last_name, COALESCE(u.nickname, ''), COALESCE(u.avatar, '')
			FROM follows f JOIN users u ON u.id = f.followed_id
			WHERE f.follower_id = ? AND f.status = 'accepted'`
	}
	query += " ORDER BY u.first_name COLLATE NOCASE, u.last_name COLLATE NOCASE, u.id"
	rows, err := db.QueryContext(r.Context(), query, userID)
	if err != nil {
		dbErrorOperation(w, err, "list follows")
		return
	}
	defer rows.Close()
	users := []userSummary{}
	for rows.Next() {
		var u userSummary
		if err := rows.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Nickname, &u.Avatar); err != nil {
			dbErrorOperation(w, err, "scan follow list")
			return
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		dbErrorOperation(w, err, "read follow list")
		return
	}
	writeJSON(w, http.StatusOK, users)
}

func followFollowers(w http.ResponseWriter, r *http.Request) { followList(w, r, true) }
func followFollowing(w http.ResponseWriter, r *http.Request) { followList(w, r, false) }
