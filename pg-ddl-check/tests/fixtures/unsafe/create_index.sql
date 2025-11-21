-- Unsafe: Create index without CONCURRENTLY (locks table)
CREATE INDEX idx_users_name ON users(name);
