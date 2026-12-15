package app

import (
	"sort"
	"sync"
)

// presence.go: who is online (#17). The hub tells each user which of the
// users they may message (canMessage: an accepted follow, either way) have
// at least one open tab.
//
//	presence.list     {"user_ids": [2, 5]}  the new tab; both users after a follow change
//	presence.online   {"user_id": 2}        the first tab of user 2 opens
//	presence.offline  {"user_id": 2}        the last tab of user 2 closes
//
// The desktop app shows it. The website ignores these events.
//
// canMessage reads the database, so it is never called while wsMu is held:
// a slow query would block every tab of every user.

// presenceMu runs one presence step at a time, so an old offline never follows a new online.
// Lock it before wsMu, never after.
var presenceMu sync.Mutex

type presenceListData struct {
	UserIDs []int64 `json:"user_ids"`
}

type presenceUserData struct {
	UserID int64 `json:"user_id"`
}

// presenceOnline returns the ids of the users with at least one open tab,
// in ascending order.
func presenceOnline() []int64 {
	wsMu.Lock()
	ids := make([]int64, 0, len(wsClients))
	for id, tabs := range wsClients {
		if len(tabs) > 0 {
			ids = append(ids, id)
		}
	}
	wsMu.Unlock()

	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// presencePeers returns the online users that userID may message.
// It is never nil, so an empty list is sent as [], not null.
func presencePeers(userID int64) []int64 {
	peers := []int64{}
	for _, id := range presenceOnline() { // wsMu is free again here
		if canMessage(userID, id) {
			peers = append(peers, id)
		}
	}
	return peers
}

// presenceSendList sends a fresh presence.list to every tab of the user.
func presenceSendList(userID int64) {
	if len(wsTabs(func(c *wsClient) bool { return c.userID == userID })) == 0 {
		return // offline: nothing to tell
	}
	wsSendUser(userID, "presence.list", presenceListData{UserIDs: presencePeers(userID)})
}

// presenceRefresh sends a new presence.list to every tab of a and of b.
// The follow handlers call it after a follow becomes accepted or an accepted
// follow is removed, after their commit.
func presenceRefresh(a, b int64) {
	presenceMu.Lock()
	defer presenceMu.Unlock()
	presenceSendList(a)
	presenceSendList(b)
}

// presenceOffline tells the peers that userID went offline.
func presenceOffline(userID int64, peers []int64) {
	if len(peers) > 0 {
		wsSendUsers(peers, "presence.offline", presenceUserData{UserID: userID})
	}
}
