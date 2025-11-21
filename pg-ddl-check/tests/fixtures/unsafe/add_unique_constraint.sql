-- Unsafe: Add unique constraint directly
ALTER TABLE users ADD CONSTRAINT unique_email UNIQUE (email);
