ALTER TABLE categories DROP CONSTRAINT IF EXISTS categories_name_key;

CREATE UNIQUE INDEX IF NOT EXISTS idx_categories_user_name_unique
ON categories (user_id, name)
WHERE user_id IS NOT NULL AND deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_categories_global_name_unique
ON categories (name)
WHERE user_id IS NULL AND deleted_at IS NULL;
