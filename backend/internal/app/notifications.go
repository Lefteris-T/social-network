package app

import (
	"database/sql"
	"net/http"
)

// notificationReference is a group or event shown by the notification bell.
type notificationReference struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

// notificationItem contains everything the bell needs to render one row.
type notificationItem struct {
	ID          int64                  `json:"id"`
	Type        string                 `json:"type"`
	Sender      userSummary            `json:"sender"`
	RefID       int64                  `json:"ref_id"`
	Group       *notificationReference `json:"group"`
	Event       *notificationReference `json:"event"`
	Read        bool                   `json:"read"`
	UnreadCount int64                  `json:"unread_count"`
	CreatedAt   string                 `json:"created_at"`
}

// notificationsList handles GET /api/notifications, newest first.
func notificationsList(w http.ResponseWriter, r *http.Request) {
	before, limit, ok := readPage(w, r, 20)
	if !ok {
		return
	}

	rows, err := db.QueryContext(r.Context(), `
		SELECT n.id, n.type,
			u.id, u.first_name, u.last_name, COALESCE(u.nickname, ''), COALESCE(u.avatar, ''),
			n.ref_id,
			COALESCE(g.id, eg.id), COALESCE(g.title, eg.title),
			e.id, e.title, n.read,
			SUM(CASE WHEN n.read = 0 THEN 1 ELSE 0 END) OVER (),
			strftime('%Y-%m-%dT%H:%M:%SZ', n.created_at)
		FROM notifications n
		JOIN users u ON u.id = n.from_user_id
		LEFT JOIN groups g
			ON n.type IN ('group_invite', 'group_request',
				'group_invite_accepted', 'group_request_accepted')
			AND g.id = n.ref_id
		LEFT JOIN events e ON n.type = 'group_event' AND e.id = n.ref_id
		LEFT JOIN groups eg ON eg.id = e.group_id
		WHERE n.user_id = ? AND (? = 0 OR n.id < ?)
		AND (
			n.type IN ('follow_request', 'follow_accepted')
			OR g.id IS NOT NULL
			OR (e.id IS NOT NULL AND eg.id IS NOT NULL)
		)
		ORDER BY n.id DESC
		LIMIT ?`, sessionUserID(r), before, before, limit)
	if err != nil {
		dbErrorOperation(w, err, "list notifications")
		return
	}
	defer rows.Close()

	items := []notificationItem{}
	for rows.Next() {
		var item notificationItem
		var groupID, eventID sql.NullInt64
		var groupTitle, eventTitle sql.NullString

		if err := rows.Scan(&item.ID, &item.Type,
			&item.Sender.ID, &item.Sender.FirstName, &item.Sender.LastName,
			&item.Sender.Nickname, &item.Sender.Avatar, &item.RefID,
			&groupID, &groupTitle, &eventID, &eventTitle,
			&item.Read, &item.UnreadCount, &item.CreatedAt); err != nil {
			dbErrorOperation(w, err, "scan notification")
			return
		}

		if groupID.Valid && groupTitle.Valid {
			item.Group = &notificationReference{ID: groupID.Int64, Title: groupTitle.String}
		}
		if eventID.Valid && eventTitle.Valid {
			item.Event = &notificationReference{ID: eventID.Int64, Title: eventTitle.String}
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		dbErrorOperation(w, err, "read notifications")
		return
	}

	writeJSON(w, http.StatusOK, items)
}

// notificationsRead handles POST /api/notifications/read and synchronizes all
// tabs even when there were no unread rows.
func notificationsRead(w http.ResponseWriter, r *http.Request) {
	userID := sessionUserID(r)
	if _, err := db.ExecContext(r.Context(), `
		UPDATE notifications SET read = 1
		WHERE user_id = ? AND read = 0`, userID); err != nil {
		dbErrorOperation(w, err, "mark notifications read")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "read"})
	wsSendUser(userID, "notifications.read", nil)
}
