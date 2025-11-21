-- Safe: Add foreign key with NOT VALID
ALTER TABLE orders ADD CONSTRAINT fk_user_safe FOREIGN KEY (user_id) REFERENCES users(id) NOT VALID;
