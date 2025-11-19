-- Example of UNSAFE foreign key addition
-- This will be flagged by the custom check

ALTER TABLE orders 
ADD CONSTRAINT fk_customer 
FOREIGN KEY (customer_id) REFERENCES customers(id);
