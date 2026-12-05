package app

import (
	"database/sql"
	"testing"

	"github.com/google/uuid"
)

// The ids and emails below are not used by the seed of #5.
const (
	ruleAnna  int64 = 101 // private profile: the author
	ruleBob   int64 = 102 // follows anna (accepted)
	ruleCarl  int64 = 103 // follows anna (accepted), chosen for the private post
	ruleDora  int64 = 104 // asked to follow anna (pending)
	ruleEric  int64 = 105 // no link to anyone
	ruleFiona int64 = 106 // was chosen for the private post, then unfollowed
)

type ruleData struct {
	publicPost, almostPost, privatePost, groupPost int64
	avatar, privateImage, hiddenCommentImage       string
	group                                          int64
}

func setupRules(t *testing.T) ruleData {
	t.Helper()
	d := setupApp(t)

	exec := func(query string, args ...any) sql.Result {
		t.Helper()
		res, err := d.Exec(query, args...)
		if err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		return res
	}
	insertID := func(query string, args ...any) int64 {
		t.Helper()
		id, err := exec(query, args...).LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}

	var data ruleData
	data.avatar = uuid.NewString() + ".png"
	data.privateImage = uuid.NewString() + ".png"
	data.hiddenCommentImage = uuid.NewString() + ".gif"

	for _, u := range []struct {
		id     int64
		name   string
		public int
		avatar any
	}{
		{ruleAnna, "anna", 0, data.avatar},
		{ruleBob, "bob", 1, nil},
		{ruleCarl, "carl", 1, nil},
		{ruleDora, "dora", 1, nil},
		{ruleEric, "eric", 1, nil},
		{ruleFiona, "fiona", 1, nil},
	} {
		exec(`INSERT INTO users (id, email, password_hash, first_name, last_name, date_of_birth, is_public, avatar)
			VALUES (?, ?, 'x', ?, 'Rules', '2000-01-01', ?, ?)`,
			u.id, u.name+"@rules.invalid", u.name, u.public, u.avatar)
	}

	exec(`INSERT INTO follows (follower_id, followed_id, status) VALUES
		(?, ?, 'accepted'), (?, ?, 'accepted'), (?, ?, 'pending')`,
		ruleBob, ruleAnna, ruleCarl, ruleAnna, ruleDora, ruleAnna)

	data.publicPost = insertID(`INSERT INTO posts (author_id, body, privacy) VALUES (?, 'p', 'public')`, ruleAnna)
	data.almostPost = insertID(`INSERT INTO posts (author_id, body, privacy) VALUES (?, 'a', 'almost_private')`, ruleAnna)
	data.privatePost = insertID(`INSERT INTO posts (author_id, body, image, privacy) VALUES (?, 'x', ?, 'private')`,
		ruleAnna, data.privateImage)
	exec(`INSERT INTO post_viewers (post_id, user_id) VALUES (?, ?), (?, ?)`,
		data.privatePost, ruleCarl, data.privatePost, ruleFiona)

	// A comment with an image, on a post eric cannot see.
	exec(`INSERT INTO comments (post_id, author_id, body, image) VALUES (?, ?, 'c', ?)`,
		data.almostPost, ruleBob, data.hiddenCommentImage)

	data.group = insertID(`INSERT INTO groups (creator_id, title, description) VALUES (?, 'g', 'g')`, ruleAnna)
	exec(`INSERT INTO group_members (group_id, user_id, status) VALUES
		(?, ?, 'member'), (?, ?, 'invited'), (?, ?, 'requested')`,
		data.group, ruleAnna, data.group, ruleBob, data.group, ruleCarl)
	data.groupPost = insertID(`INSERT INTO posts (author_id, body, privacy, group_id) VALUES (?, 'g', 'public', ?)`,
		ruleAnna, data.group)

	return data
}

func TestRules(t *testing.T) {
	data := setupRules(t)

	for _, tc := range []struct {
		name string
		got  func() bool
		want bool
	}{
		{"isFollower accepted", func() bool { return isFollower(ruleBob, ruleAnna) }, true},
		{"isFollower pending", func() bool { return isFollower(ruleDora, ruleAnna) }, false},
		{"isFollower other way", func() bool { return isFollower(ruleAnna, ruleBob) }, false},

		{"canSeeProfile own private", func() bool { return canSeeProfile(ruleAnna, ruleAnna) }, true},
		{"canSeeProfile public, not follower", func() bool { return canSeeProfile(ruleEric, ruleBob) }, true},
		{"canSeeProfile private, not follower", func() bool { return canSeeProfile(ruleEric, ruleAnna) }, false},
		{"canSeeProfile private, pending", func() bool { return canSeeProfile(ruleDora, ruleAnna) }, false},
		{"canSeeProfile private, follower", func() bool { return canSeeProfile(ruleBob, ruleAnna) }, true},
		{"canSeeProfile missing user", func() bool { return canSeeProfile(ruleEric, 999999) }, false},

		{"isMember invited", func() bool { return isMember(ruleBob, data.group) }, false},
		{"isMember requested", func() bool { return isMember(ruleCarl, data.group) }, false},
		{"isMember member", func() bool { return isMember(ruleAnna, data.group) }, true},
		{"isMember no row", func() bool { return isMember(ruleEric, data.group) }, false},

		{"canMessage one follows", func() bool { return canMessage(ruleAnna, ruleBob) }, true},
		{"canMessage one follows, other order", func() bool { return canMessage(ruleBob, ruleAnna) }, true},
		{"canMessage pending only", func() bool { return canMessage(ruleDora, ruleAnna) }, false},
		{"canMessage same user", func() bool { return canMessage(ruleBob, ruleBob) }, false},
		{"canMessage no link", func() bool { return canMessage(ruleEric, ruleAnna) }, false},

		{"canSeePost public of private user", func() bool { return canSeePost(ruleEric, data.publicPost) }, true},
		{"canSeePost almost_private, not follower", func() bool { return canSeePost(ruleEric, data.almostPost) }, false},
		{"canSeePost almost_private, pending", func() bool { return canSeePost(ruleDora, data.almostPost) }, false},
		{"canSeePost almost_private, follower", func() bool { return canSeePost(ruleBob, data.almostPost) }, true},
		{"canSeePost private, follower not chosen", func() bool { return canSeePost(ruleBob, data.privatePost) }, false},
		{"canSeePost private, chosen follower", func() bool { return canSeePost(ruleCarl, data.privatePost) }, true},
		{"canSeePost private, chosen, no longer follower", func() bool { return canSeePost(ruleFiona, data.privatePost) }, false},
		{"canSeePost own private", func() bool { return canSeePost(ruleAnna, data.privatePost) }, true},
		{"canSeePost group, member", func() bool { return canSeePost(ruleAnna, data.groupPost) }, true},
		{"canSeePost group, invited", func() bool { return canSeePost(ruleBob, data.groupPost) }, false},
		{"canSeePost group, not member", func() bool { return canSeePost(ruleEric, data.groupPost) }, false},
		{"canSeePost missing post", func() bool { return canSeePost(ruleAnna, 999999) }, false},

		{"canSeeImage avatar of private user", func() bool { return canSeeImage(ruleEric, data.avatar) }, true},
		{"canSeeImage private post, chosen", func() bool { return canSeeImage(ruleCarl, data.privateImage) }, true},
		{"canSeeImage private post, not chosen", func() bool { return canSeeImage(ruleBob, data.privateImage) }, false},
		{"canSeeImage comment on hidden post", func() bool { return canSeeImage(ruleEric, data.hiddenCommentImage) }, false},
		{"canSeeImage comment on visible post", func() bool { return canSeeImage(ruleBob, data.hiddenCommentImage) }, true},
		{"canSeeImage unused name", func() bool { return canSeeImage(ruleAnna, uuid.NewString()+".png") }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.got(); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// visiblePost must never show a group post, even a public one.
func TestVisiblePostSkipsGroupPosts(t *testing.T) {
	data := setupRules(t)

	rows, err := db.Query(`SELECT p.id FROM posts p WHERE `+visiblePost, ruleEric, ruleEric, ruleEric)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	seen := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		seen[id] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	if !seen[data.publicPost] {
		t.Error("public post missing")
	}
	for _, id := range []int64{data.almostPost, data.privatePost, data.groupPost} {
		if seen[id] {
			t.Errorf("post %d must be hidden", id)
		}
	}
}
