DROP INDEX IF EXISTS idx_users_github_id;

ALTER TABLE users DROP COLUMN github_id;
