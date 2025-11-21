-- Safe: Add column with static default value (safe in PG 11+)
ALTER TABLE users ADD COLUMN is_active boolean DEFAULT true;
