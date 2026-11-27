-- Demo data for the team and the audit.
-- All three users have the password "password123".
INSERT INTO users (
    id, email, password_hash, first_name, last_name,
    date_of_birth, is_public, nickname, about_me
) VALUES
    (
        1, 'helen@test.com',
        '$2b$10$0CO7enn7cfsqcRTUKAeBnecZ5GMbR2XoHKETXGPyVX9eE3cikjspO',
        'Helen', 'Papadaki', '1995-03-14', 1,
        'hel', 'I study Go.'
    ),
    (
        2, 'kostas@test.com',
        '$2b$10$0CO7enn7cfsqcRTUKAeBnecZ5GMbR2XoHKETXGPyVX9eE3cikjspO',
        'Kostas', 'Georgiou', '1993-07-02', 0,
        'kos', 'I study Vue.'
    ),
    (
        3, 'lefteris@test.com',
        '$2b$10$0CO7enn7cfsqcRTUKAeBnecZ5GMbR2XoHKETXGPyVX9eE3cikjspO',
        'Lefteris', 'Nikolaou', '1998-11-21', 0,
        'lef', 'I like databases.'
    );

-- helen and kostas follow each other.
-- No follow connects helen and lefteris.
INSERT INTO follows (follower_id, followed_id, status) VALUES
    (1, 2, 'accepted'),
    (2, 1, 'accepted'),
    (2, 3, 'pending');

INSERT INTO groups (id, creator_id, title, description) VALUES
    (1, 1, 'Go study', 'We learn Go together.'),
    (2, 2, 'Vue study', 'We learn Vue together.');

-- helen has an open invitation to "Vue study".
INSERT INTO group_members (group_id, user_id, status) VALUES
    (1, 1, 'member'),
    (1, 2, 'member'),
    (1, 3, 'member'),
    (2, 2, 'member'),
    (2, 1, 'invited');

-- The event starts one week after the first start of the app.
-- lefteris has not answered.
INSERT INTO events (id, group_id, title, description, starts_at) VALUES
    (1, 1, 'Go meetup', 'We solve exercises together.', datetime('now', '+7 days'));

INSERT INTO event_responses (event_id, user_id, response) VALUES
    (1, 1, 'going'),
    (1, 2, 'not_going');

-- Later issues use these post ids.
-- Group posts are always public.
INSERT INTO posts (id, author_id, body, privacy, group_id) VALUES
    (1, 1, 'Hello! This is a public post.', 'public', NULL),
    (2, 2, 'This post is for my followers.', 'almost_private', NULL),
    (3, 1, 'This post is only for Kostas.', 'private', NULL),
    (4, 3, 'Who is ready for the Go meetup?', 'public', 1),
    (5, 2, 'Welcome to Vue study.', 'public', 2);

-- kostas is the only chosen viewer of post 3.
INSERT INTO post_viewers (post_id, user_id) VALUES
    (3, 2);

-- 25 more posts, so the feed has more than one page.
WITH RECURSIVE counter(n) AS (
    SELECT 1
    UNION ALL
    SELECT n + 1 FROM counter WHERE n < 25
)
INSERT INTO posts (author_id, body, privacy)
SELECT 1, 'Demo post ' || n, 'public' FROM counter;

-- One comment on each named post.
-- Each comment author can see the post.
INSERT INTO comments (post_id, author_id, body) VALUES
    (1, 2, 'Nice post!'),
    (2, 1, 'Good to know.'),
    (3, 2, 'Thank you for sharing.'),
    (4, 2, 'I am ready.'),
    (5, 2, 'Ask your questions here.');

-- 14 more comments, so post 1 has more than one page.
WITH RECURSIVE counter(n) AS (
    SELECT 1
    UNION ALL
    SELECT n + 1 FROM counter WHERE n < 14
)
INSERT INTO comments (post_id, author_id, body)
SELECT 1, 2, 'Demo comment ' || n FROM counter;

-- 15 private messages between helen and kostas.
-- helen sends the odd numbers.
WITH RECURSIVE counter(n) AS (
    SELECT 1
    UNION ALL
    SELECT n + 1 FROM counter WHERE n < 15
)
INSERT INTO messages (sender_id, recipient_id, body)
SELECT
    CASE WHEN n % 2 = 1 THEN 1 ELSE 2 END,
    CASE WHEN n % 2 = 1 THEN 2 ELSE 1 END,
    'Demo message ' || n
FROM counter;

-- The "Go study" chat.
INSERT INTO messages (sender_id, group_id, body) VALUES
    (1, 1, 'Hi all!'),
    (2, 1, 'Hello!'),
    (3, 1, 'Hey!');

-- ref_id is the group id or the event id.
-- A follow request has ref_id 0.
INSERT INTO notifications (user_id, type, from_user_id, ref_id) VALUES
    (3, 'follow_request', 2, 0),
    (1, 'group_invite', 2, 2),
    (2, 'group_event', 1, 1),
    (3, 'group_event', 1, 1);
