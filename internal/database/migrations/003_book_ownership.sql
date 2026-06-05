-- Book ownership: NULL = public library, set = private to that user.
-- ON DELETE CASCADE so private books vanish with their owner if a user is ever deleted.
ALTER TABLE books ADD COLUMN IF NOT EXISTS owner_user_id TEXT REFERENCES users(id) ON DELETE CASCADE;

-- Index speeds up "list books visible to user X" (public + owner = $1) queries.
CREATE INDEX IF NOT EXISTS idx_books_owner ON books(owner_user_id);
