-- Bonus (#7): link a GitHub account by its durable user id, never by the email.
-- NULL means no GitHub link. SQLite allows many NULLs in a UNIQUE index.
ALTER TABLE users ADD COLUMN github_id INTEGER;

CREATE UNIQUE INDEX idx_users_github_id ON users(github_id);
