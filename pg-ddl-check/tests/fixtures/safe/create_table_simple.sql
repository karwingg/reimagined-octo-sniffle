-- Safe: Create table without constraints (constraints added later)
CREATE TABLE new_table (
    id serial PRIMARY KEY,
    name text
);
