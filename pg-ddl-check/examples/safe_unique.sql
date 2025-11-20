-- Example of SAFE unique constraint
-- Using NOT VALID to defer validation

-- Step 1: Add constraint without validation
ALTER TABLE users 
ADD CONSTRAINT unique_email 
UNIQUE (email) 
NOT VALID;

-- Step 2: Validate separately
ALTER TABLE users 
VALIDATE CONSTRAINT unique_email;
