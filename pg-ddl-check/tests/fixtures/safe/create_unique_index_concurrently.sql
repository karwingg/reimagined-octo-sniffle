-- Safe: Create unique index concurrently
CREATE UNIQUE INDEX CONCURRENTLY idx_users_email ON users(email);
