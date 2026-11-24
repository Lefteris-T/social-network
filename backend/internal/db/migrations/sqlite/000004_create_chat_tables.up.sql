CREATE TABLE messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    sender_id INTEGER NOT NULL,
    recipient_id INTEGER,
    group_id INTEGER,
    body TEXT NOT NULL,
    edited_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CHECK (
        (recipient_id IS NOT NULL AND group_id IS NULL)
        OR
        (recipient_id IS NULL AND group_id IS NOT NULL)
    ),

    FOREIGN KEY (sender_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (recipient_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE
);

CREATE INDEX idx_messages_private
ON messages(sender_id, recipient_id, id);

CREATE INDEX idx_messages_group
ON messages(group_id, id);


CREATE TABLE chat_reads (
    user_id INTEGER NOT NULL,
    peer_id INTEGER,
    group_id INTEGER,
    last_read_id INTEGER NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CHECK (
        (peer_id IS NOT NULL AND group_id IS NULL)
        OR
        (peer_id IS NULL AND group_id IS NOT NULL)
    ),

    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (peer_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX idx_chat_reads_private
ON chat_reads(user_id, peer_id)
WHERE peer_id IS NOT NULL;

CREATE UNIQUE INDEX idx_chat_reads_group
ON chat_reads(user_id, group_id)
WHERE group_id IS NOT NULL;