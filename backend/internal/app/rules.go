package app

import (
	"database/sql"
	"errors"
	"log"
)

// rules.go holds every "who sees what" check of PRD 3.5, once.
// Handlers call these functions; the Vue pages never decide.
// Each check returns false on a database error and logs it,
// so an error never shows something it should hide.

// visiblePost is an SQL condition for a post with the alias p.
// It is true when the viewer may see p, and false for every group post:
// group posts need isMember instead.
//
// Callers pass the viewer id once for each ? (three times), e.g.
//
//	SELECT ... FROM posts p WHERE `+visiblePost+`
//	db.Query(query, me, me, me)
const visiblePost = `(
	p.group_id IS NULL
	AND (
		p.author_id = ?
		OR p.privacy = 'public'
		OR (
			p.privacy IN ('almost_private', 'private')
			AND EXISTS (
				SELECT 1 FROM follows f
				WHERE f.follower_id = ?
				AND f.followed_id = p.author_id
				AND f.status = 'accepted'
			)
			AND (
				p.privacy = 'almost_private'
				OR EXISTS (
					SELECT 1 FROM post_viewers pv
					WHERE pv.post_id = p.id
					AND pv.user_id = ?
				)
			)
		)
	)
)`

// ruleQuery runs a query that returns one boolean.
// No row or a database error gives false.
func ruleQuery(name, query string, args ...any) bool {
	var ok bool
	err := db.QueryRow(query, args...).Scan(&ok)
	if errors.Is(err, sql.ErrNoRows) {
		return false
	}
	if err != nil {
		log.Printf("rule %s: %v", name, err)
		return false
	}
	return ok
}

// isFollower reports whether followerID follows userID.
// Only an accepted follow counts; a pending request does not.
func isFollower(followerID, userID int64) bool {
	return ruleQuery("isFollower", `
		SELECT EXISTS (
			SELECT 1 FROM follows
			WHERE follower_id = ? AND followed_id = ? AND status = 'accepted'
		)`, followerID, userID)
}

// canSeeProfile reports whether the viewer may see the full profile:
// the owner, anyone for a public profile, or a follower.
func canSeeProfile(viewerID, userID int64) bool {
	if viewerID == userID {
		return true
	}
	return ruleQuery("canSeeProfile", `
		SELECT is_public = 1 OR EXISTS (
			SELECT 1 FROM follows
			WHERE follower_id = ? AND followed_id = users.id AND status = 'accepted'
		)
		FROM users WHERE id = ?`, viewerID, userID)
}

// isMember reports whether the user is a member of the group.
// The statuses invited and requested do not count.
func isMember(userID, groupID int64) bool {
	return ruleQuery("isMember", `
		SELECT EXISTS (
			SELECT 1 FROM group_members
			WHERE user_id = ? AND group_id = ? AND status = 'member'
		)`, userID, groupID)
}

// canMessage reports whether a and b may chat:
// two different users, and at least one follows the other.
func canMessage(a, b int64) bool {
	if a == b {
		return false
	}
	return ruleQuery("canMessage", `
		SELECT EXISTS (
			SELECT 1 FROM follows
			WHERE status = 'accepted'
			AND (
				(follower_id = ? AND followed_id = ?)
				OR (follower_id = ? AND followed_id = ?)
			)
		)`, a, b, b, a)
}

// canSeePost reports whether the viewer may see the post.
// A group post needs isMember; any other post uses visiblePost.
// A post that does not exist gives false.
func canSeePost(viewerID, postID int64) bool {
	var groupID sql.NullInt64
	err := db.QueryRow("SELECT group_id FROM posts WHERE id = ?", postID).Scan(&groupID)
	if errors.Is(err, sql.ErrNoRows) {
		return false
	}
	if err != nil {
		log.Printf("rule canSeePost: %v", err)
		return false
	}

	if groupID.Valid {
		return isMember(viewerID, groupID.Int64)
	}

	return ruleQuery("canSeePost", `
		SELECT EXISTS (
			SELECT 1 FROM posts p WHERE p.id = ? AND `+visiblePost+`
		)`, postID, viewerID, viewerID, viewerID)
}

// canSeeImage reports whether the viewer may open an uploaded image.
// It finds the row that uses the file name:
//   - a user avatar: every logged-in viewer;
//   - a post image: canSeePost of that post;
//   - a comment image: canSeePost of the comment's post;
//   - no row: false.
func canSeeImage(viewerID int64, name string) bool {
	if ruleQuery("canSeeImage", "SELECT EXISTS (SELECT 1 FROM users WHERE avatar = ?)", name) {
		return true
	}

	var postID int64
	err := db.QueryRow(`
		SELECT id FROM posts WHERE image = ?
		UNION ALL
		SELECT post_id FROM comments WHERE image = ?
		LIMIT 1`, name, name).Scan(&postID)
	if errors.Is(err, sql.ErrNoRows) {
		return false
	}
	if err != nil {
		log.Printf("rule canSeeImage: %v", err)
		return false
	}

	return canSeePost(viewerID, postID)
}
