-- Unsafe: Add column with NOT NULL and DEFAULT (requires table rewrite/scan)
ALTER TABLE users ADD COLUMN email text NOT NULL DEFAULT 'example@example.com';
