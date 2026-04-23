-- Pre-processed book chunks (parse once, serve forever)
CREATE TABLE IF NOT EXISTS book_chunks (
    id           TEXT    PRIMARY KEY,
    book_id      TEXT    NOT NULL,
    chunk_number INTEGER NOT NULL,
    text         TEXT    NOT NULL,
    FOREIGN KEY (book_id) REFERENCES books(id) ON DELETE CASCADE,
    UNIQUE(book_id, chunk_number)
);

CREATE INDEX IF NOT EXISTS idx_chunks_book ON book_chunks(book_id, chunk_number);

-- Replace local file path with blob storage URL
ALTER TABLE books ADD COLUMN IF NOT EXISTS blob_url TEXT NOT NULL DEFAULT '';
ALTER TABLE books DROP COLUMN IF EXISTS pdf_path;
