-- Safe: Create table with unique constraint (New table = safe)
CREATE TABLE items (
    id serial PRIMARY KEY,
    code text UNIQUE
);
