-- Unsafe: Set column NOT NULL (requires table scan)
ALTER TABLE users ALTER COLUMN email SET NOT NULL;
