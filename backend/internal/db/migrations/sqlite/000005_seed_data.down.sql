-- The cascade removes every row that belongs to these users.
DELETE FROM users WHERE id IN (1, 2, 3);
