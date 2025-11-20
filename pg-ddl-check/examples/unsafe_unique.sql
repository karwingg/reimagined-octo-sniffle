-- Example of UNSAFE unique constraint
-- This will be flagged by the custom check

ALTER TABLE users 
ADD CONSTRAINT unique_email 
UNIQUE (email);
