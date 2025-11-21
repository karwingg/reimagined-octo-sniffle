-- Unsafe: Add column with volatile default value (locks table)
ALTER TABLE users ADD COLUMN random_val float DEFAULT random();
