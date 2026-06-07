-- Book category for filtering and search improvement.
-- NULL means uncategorized (legacy books ingested before this migration).
ALTER TABLE books ADD COLUMN IF NOT EXISTS category TEXT;

-- Index speeds up category-based filtering in list queries.
CREATE INDEX IF NOT EXISTS idx_books_category ON books(category);
