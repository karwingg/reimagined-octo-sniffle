-- Safe: Create table with foreign key (New table = safe)
CREATE TABLE order_items (
    id serial PRIMARY KEY,
    order_id int REFERENCES orders(id)
);
