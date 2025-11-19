-- Example of SAFE foreign key addition
-- Using NOT VALID to avoid locking

-- Step 1: Add constraint without validation
ALTER TABLE orders 
ADD CONSTRAINT fk_customer 
FOREIGN KEY (customer_id) REFERENCES customers(id) 
NOT VALID;

-- Step 2: Validate separately (can be done during low-traffic period)
ALTER TABLE orders 
VALIDATE CONSTRAINT fk_customer;
