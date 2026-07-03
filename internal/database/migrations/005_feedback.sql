-- User feedback about the bot/service (not about a specific book).
-- user_id uses ON DELETE SET NULL so feedback survives even if the user is
-- later removed; platform + username are denormalized so admins can read
-- feedback without joining back to users.
CREATE TABLE IF NOT EXISTS feedback (
    id TEXT PRIMARY KEY,
    user_id TEXT REFERENCES users(id) ON DELETE SET NULL,
    platform TEXT NOT NULL,
    username TEXT NOT NULL,
    message TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Index speeds up "most recent feedback first" admin reads.
CREATE INDEX IF NOT EXISTS idx_feedback_created_at ON feedback(created_at DESC);
