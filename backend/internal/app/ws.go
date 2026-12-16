package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"runtime/debug"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// ws.go is the WebSocket hub: one connection per browser tab, at /ws.
// Every message is {"type": "...", "data": {...}} (PRD 3.4).
//
// Each tab has two goroutines:
//   - the reader reads messages and runs their handlers;
//   - the writer is the only one that writes to the socket.
//
// Other code never touches a socket. It calls wsSendUser or wsSendUsers,
// which put the message in the send buffer of each tab.

const (
	wsPingPeriod          = 50 * time.Second // The writer sends a ping this often.
	wsPongWait            = 60 * time.Second // No pong or message for this long closes the tab.
	wsWriteWait           = 10 * time.Second // The longest time one write may take.
	wsMaxMessage          = 16 << 10         // 16 KB: a longer message closes the tab.
	wsSendBuffer          = 64               // Messages waiting for a tab. Full: the tab is too slow.
	wsCloseLogout         = 4001             // The browser opens /login on this close code.
	wsSessionCheckTimeout = 2 * time.Second
	wsMessageLimit        = 20
	wsMessageWindow       = 10 * time.Second
)

// wsUpgrader accepts a socket only from the same host (the website), or from
// an origin in APP_ORIGINS (the desktop app, #16): originAllowed decides.
// Never set CheckOrigin to a function that always returns true (OWASP, PRD 3.3).
var wsUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     originAllowed,
}

// wsClient is one open browser tab.
type wsClient struct {
	userID int64
	token  string // the sn_session token, for wsCloseSession
	conn   *websocket.Conn
	send   chan []byte   // never closed: a send after the close is harmless
	done   chan struct{} // closed once, by stop
	once   sync.Once
	code   int // the close code, set by stop before done is closed
	reason string
}

// wsHandler runs a message type for a user. A returned error is sent to
// that tab as an error message, so its text must be safe to show.
type wsHandler func(userID int64, data json.RawMessage) error

// wsReaders counts the readLoops that still run, remove included.
// Tests wait on it, so no tab outlives its test database.
var wsReaders sync.WaitGroup

var (
	wsMu       sync.Mutex
	wsClients  = map[int64]map[*wsClient]bool{} // user id → open tabs
	wsHandlers = map[string]wsHandler{}         // written only in init()
)

// wsMessage is the shape of every message, in and out.
type wsMessage struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data,omitempty"`
}

// wsHandle registers the handler of a message type sent by the browser.
// Later issues call it from an init() in their own file, e.g.
//
//	func init() { wsHandle("chat.send", chatSend) }
func wsHandle(typ string, fn wsHandler) {
	if _, exists := wsHandlers[typ]; exists {
		panic("wsHandle: type registered twice: " + typ)
	}
	wsHandlers[typ] = fn
}

// sessionValid checks that this tab still belongs to
// an existing, unexpired session.
func (c *wsClient) sessionValid() bool {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		wsSessionCheckTimeout,
	)
	defer cancel()

	var exists int

	err := db.QueryRowContext(ctx, `
        SELECT 1
        FROM sessions
        WHERE token = ?
        AND user_id = ?
        AND expires_at > CURRENT_TIMESTAMP
    `, c.token, c.userID).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return false
	}

	if err != nil {
		log.Printf(
			"websocket session validation failed for user %d",
			c.userID,
		)
		return false
	}

	return exists == 1
}

// wsServe upgrades GET /ws to a WebSocket. It runs behind requireLogin,
// so a request without a session gets 401 before the upgrade.
func wsServe(w http.ResponseWriter, r *http.Request) {
	userID := sessionUserID(r)
	token := sessionToken(r) // the cookie, or the Bearer token of the desktop app
	if token == "" {
		writeError(w, http.StatusUnauthorized, "Login required.", nil)
		return
	}

	// On failure, Upgrade has already answered the request (e.g. 403 for a bad origin).
	conn, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("websocket upgrade: %v", err)
		return
	}

	c := &wsClient{
		userID: userID,
		token:  token,
		conn:   conn,
		send:   make(chan []byte, wsSendBuffer),
		done:   make(chan struct{}),
	}

	presenceMu.Lock()
	defer presenceMu.Unlock()
	wsMu.Lock()
	if !c.sessionValid() {
		wsMu.Unlock()

		conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(
				wsCloseLogout,
				"Logged out.",
			),
			time.Now().Add(wsWriteWait),
		)

		conn.Close()
		return
	}

	first := len(wsClients[userID]) == 0 // #17: the first tab means "online"
	if wsClients[userID] == nil {
		wsClients[userID] = map[*wsClient]bool{}
	}

	wsClients[userID][c] = true
	wsMu.Unlock()

	// #17 presence, after the unlock: canMessage reads the database.
	// The new tab learns who is online. The first tab tells the peers.
	peers := presencePeers(userID)
	if msg, err := wsEncode("presence.list", presenceListData{UserIDs: peers}); err == nil {
		c.queue(msg)
	}
	if first {
		wsSendUsers(peers, "presence.online", presenceUserData{UserID: userID})
	}

	go c.writeLoop()
	wsReaders.Add(1)
	go func() {
		defer wsReaders.Done()
		c.readLoop()
	}()
}

// stop asks the writer to close the tab with a close code. Safe to call
// many times and from any goroutine: only the first call counts.
func (c *wsClient) stop(code int, reason string) {
	c.once.Do(func() {
		c.code = code
		c.reason = reason
		close(c.done)
	})
}
func (c *wsClient) isStopped() bool {
	select {
	case <-c.done:
		return true
	default:
		return false
	}
}

// remove takes the tab out of the map. When it was the last tab of the
// user, the peers get presence.offline (#17), after the unlock.
func (c *wsClient) remove() {
	presenceMu.Lock()
	defer presenceMu.Unlock()
	wsMu.Lock()
	tabs := wsClients[c.userID]
	_, present := tabs[c]
	delete(tabs, c)
	last := present && len(tabs) == 0
	if len(tabs) == 0 {
		delete(wsClients, c.userID)
	}
	wsMu.Unlock()

	if last {
		presenceOffline(c.userID, presencePeers(c.userID))
	}
}

// queue puts a message in the tab's send buffer without waiting.
// When the buffer is full, the tab is too slow: it is closed, so it never
// blocks the others. The browser then reconnects and loads again.
func (c *wsClient) queue(msg []byte) {
	select {
	case <-c.done:
	case c.send <- msg:
	default:
		c.stop(websocket.CloseTryAgainLater, "Too slow.")
	}
}

type wsRateLimiter struct {
	timestamps []time.Time
}

func (l *wsRateLimiter) allow(now time.Time) bool {
	cutoff := now.Add(-wsMessageWindow)

	for len(l.timestamps) > 0 &&
		!l.timestamps[0].After(cutoff) {
		l.timestamps = l.timestamps[1:]
	}

	if len(l.timestamps) >= wsMessageLimit {
		return false
	}

	l.timestamps = append(l.timestamps, now)

	return true
}

// readLoop reads the messages of one tab, until the socket fails or closes.

func (c *wsClient) readLoop() {
	defer func() {
		c.remove()
		c.stop(websocket.CloseNormalClosure, "")
	}()

	c.conn.SetReadLimit(wsMaxMessage)
	c.conn.SetReadDeadline(time.Now().Add(wsPongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(wsPongWait))
	})

	limiter := wsRateLimiter{
		timestamps: make([]time.Time, 0, wsMessageLimit),
	}

	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err,
				websocket.CloseNormalClosure,
				websocket.CloseGoingAway,
				websocket.CloseNoStatusReceived) {
				log.Printf("websocket read, user %d: %v",
					c.userID, err)
			}
			return
		}

		if c.isStopped() {
			return
		}

		now := time.Now()
		c.conn.SetReadDeadline(now.Add(wsPongWait))

		if !limiter.allow(now) {
			c.sendError("Too many messages.")
			continue
		}

		c.dispatch(raw)
	}
}

// dispatch runs the handler of one message. Every problem becomes an
// error message to this tab; the connection stays open.
func (c *wsClient) dispatch(raw []byte) {
	var msg wsMessage
	if err := json.Unmarshal(raw, &msg); err != nil || msg.Type == "" {
		c.sendError("Invalid message.")
		return
	}

	fn, ok := wsHandlers[msg.Type]
	if !ok {
		c.sendError("Unknown message type.")
		return
	}

	// A panic in a handler must not stop the whole server.
	defer func() {
		if p := recover(); p != nil {
			log.Printf("websocket handler %q panic: %v\n%s", msg.Type, p, debug.Stack())
			c.sendError("Something went wrong.")
		}
	}()

	if err := fn(c.userID, msg.Data); err != nil {
		c.sendError(err.Error())
	}
}

// sendError sends an error message to this tab only.
func (c *wsClient) sendError(message string) {
	msg, err := wsEncode("error", map[string]string{"message": message})
	if err != nil {
		log.Printf("websocket error message: %v", err)
		return
	}
	c.queue(msg)
}

func (c *wsClient) writeClose() {
	if c.code != websocket.CloseAbnormalClosure {
		c.conn.SetWriteDeadline(time.Now().Add(wsWriteWait))

		c.conn.WriteMessage(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(c.code, c.reason),
		)
	}
}

// writeLoop is the only goroutine that writes to the socket.
// It sends the queued messages and a ping every 50 seconds.
// On stop, it sends the close code, then closes the socket.
func (c *wsClient) writeLoop() {
	ticker := time.NewTicker(wsPingPeriod)

	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		if c.isStopped() {
			c.writeClose()
			return
		}

		select {
		case msg := <-c.send:
			if c.isStopped() {
				c.writeClose()
				return
			}

			c.conn.SetWriteDeadline(time.Now().Add(wsWriteWait))

			if err := c.conn.WriteMessage(
				websocket.TextMessage, msg,
			); err != nil {
				c.stop(websocket.CloseAbnormalClosure, "")
				return
			}

		case <-ticker.C:
			if !c.sessionValid() {
				c.stop(wsCloseLogout, "Logged out.")
				continue
			}

			if c.isStopped() {
				c.writeClose()
				return
			}

			c.conn.SetWriteDeadline(time.Now().Add(wsWriteWait))

			if err := c.conn.WriteMessage(
				websocket.PingMessage, nil,
			); err != nil {
				c.stop(websocket.CloseAbnormalClosure, "")
				return
			}

		case <-c.done:
			c.writeClose()
			return
		}
	}
}

// wsEncode builds the JSON of one message.
func wsEncode(typ string, data any) ([]byte, error) {
	var raw json.RawMessage
	if data != nil {
		b, err := json.Marshal(data)
		if err != nil {
			return nil, fmt.Errorf("encode %s: %w", typ, err)
		}
		raw = b
	}
	return json.Marshal(wsMessage{Type: typ, Data: raw})
}

// wsSendUser sends a message to every tab of the user.
func wsSendUser(userID int64, typ string, data any) {
	wsSendUsers([]int64{userID}, typ, data)
}

// wsSendUsers sends a message to every tab of each user.
// A user with no open tab is skipped.
func wsSendUsers(userIDs []int64, typ string, data any) {
	msg, err := wsEncode(typ, data)
	if err != nil {
		log.Printf("websocket send: %v", err)
		return
	}

	for _, c := range wsTabs(func(c *wsClient) bool {
		for _, id := range userIDs {
			if c.userID == id {
				return true
			}
		}
		return false
	}) {
		c.queue(msg)
	}
}

// wsCloseUser closes every tab of the user with code 4001.
// #8 calls it when an account is deleted.
func wsCloseUser(userID int64) {
	for _, c := range wsTabs(func(c *wsClient) bool { return c.userID == userID }) {
		c.stop(wsCloseLogout, "Logged out.")
	}
}

// wsCloseSession closes every tab of one session (one browser) with code 4001.
// #7 calls it on logout, #8 when other sessions are deleted.
func wsCloseSession(token string) {
	if token == "" {
		return
	}
	for _, c := range wsTabs(func(c *wsClient) bool { return c.token == token }) {
		c.stop(wsCloseLogout, "Logged out.")
	}
}

// wsTabs returns the open tabs that match. It copies them under the lock,
// so callers send without holding it.
func wsTabs(match func(*wsClient) bool) []*wsClient {
	wsMu.Lock()
	defer wsMu.Unlock()
	var tabs []*wsClient
	for _, userTabs := range wsClients {
		for c := range userTabs {
			if match(c) {
				tabs = append(tabs, c)
			}
		}
	}
	return tabs
}

// notification is a row of notifications, as the browser gets it.
type notification struct {
	ID         int64  `json:"id"`
	Type       string `json:"type"`
	FromUserID int64  `json:"from_user_id"`
	RefID      int64  `json:"ref_id"`
	Read       bool   `json:"read"`
	CreatedAt  string `json:"created_at"`
}

// notify saves a notification for userID and sends it live as
// notification.new. Use 0 as refID when there is nothing to point to.
// An older identical row is deleted first: one open item per pair.
// It does nothing when userID equals fromID.
//
// Call it after your own transaction is committed: SQLite has one writer,
// so a notify inside an open transaction would wait for it.
// A failure is only logged: the action itself has already succeeded.
func notify(userID int64, typ string, fromID, refID int64) {
	if userID == fromID {
		return
	}

	n, err := notifySave(userID, typ, fromID, refID)
	if err != nil {
		log.Printf("notify %s to user %d: %v", typ, userID, err)
		return
	}

	wsSendUser(userID, "notification.new", n)
}

func notifySave(userID int64, typ string, fromID, refID int64) (notification, error) {
	n := notification{Type: typ, FromUserID: fromID, RefID: refID}

	tx, err := db.Begin()
	if err != nil {
		return n, err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
		DELETE FROM notifications
		WHERE user_id = ? AND type = ? AND from_user_id = ? AND ref_id = ?`,
		userID, typ, fromID, refID)
	if err != nil {
		return n, err
	}

	err = tx.QueryRow(`
		INSERT INTO notifications (user_id, type, from_user_id, ref_id)
		VALUES (?, ?, ?, ?)
		RETURNING id, created_at`,
		userID, typ, fromID, refID).Scan(&n.ID, &n.CreatedAt)
	if err != nil {
		return n, err
	}

	return n, tx.Commit()
}

// notifyRemove deletes the matching notifications of userID, e.g. when a
// request is accepted, declined or cancelled. A fromID of 0 matches every sender.
func notifyRemove(userID int64, typ string, fromID, refID int64) {
	res, err := db.Exec(`
		DELETE FROM notifications
		WHERE user_id = ? AND type = ? AND ref_id = ?
		AND (? = 0 OR from_user_id = ?)`,
		userID, typ, refID, fromID, fromID)
	if err != nil {
		log.Printf("notifyRemove %s of user %d: %v", typ, userID, err)
		return
	}
	// Each tab of the user loads the bell again.
	if n, _ := res.RowsAffected(); n > 0 {
		wsSendUser(userID, "notifications.changed", nil)
	}
}
