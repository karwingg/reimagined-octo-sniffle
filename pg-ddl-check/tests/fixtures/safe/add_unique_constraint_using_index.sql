-- Safe: Add unique constraint using existing index
ALTER TABLE users ADD CONSTRAINT unique_email_idx UNIQUE USING INDEX idx_users_email;
