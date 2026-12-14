-- SQLite cannot change a CHECK, so the table is built again.
-- Every column, default and foreign key stays as in 000002.
CREATE TABLE notifications_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    type TEXT NOT NULL CHECK (type IN (
        'follow_request',
        'follow_accepted',
        'group_invite',
        'group_request',
        'group_event',
        'group_invite_accepted',
        'group_request_accepted'
    )),
    from_user_id INTEGER NOT NULL,
    ref_id INTEGER,
    read INTEGER NOT NULL DEFAULT 0 CHECK (read IN (0, 1)),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (from_user_id) REFERENCES users(id) ON DELETE CASCADE
);

INSERT INTO notifications_new (id, user_id, type, from_user_id, ref_id, read, created_at)
SELECT id, user_id, type, from_user_id, ref_id, read, created_at FROM notifications;

DROP TABLE notifications;

ALTER TABLE notifications_new RENAME TO notifications;
