-- canSeeImage looks up an image name in these three columns.
-- An index makes each lookup fast, without a scan of the whole table.
CREATE INDEX idx_users_avatar ON users(avatar);
CREATE INDEX idx_posts_image ON posts(image);
CREATE INDEX idx_comments_image ON comments(image);
