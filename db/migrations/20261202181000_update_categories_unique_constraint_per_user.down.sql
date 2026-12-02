DROP INDEX IF EXISTS idx_categories_global_name_unique;
DROP INDEX IF EXISTS idx_categories_user_name_unique;
ALTER TABLE categories ADD CONSTRAINT categories_name_key UNIQUE (name);
