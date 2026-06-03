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
-- WARNING: This migration contains data migration that runs on EVERY startup
-- It is idempotent and safe because:
--   1. Column operations check for existence via information_schema
--   2. UPDATE only affects rows where blob_url is empty
--   3. Once migrated, subsequent runs become no-ops

-- Add blob_url column (safe: uses IF NOT EXISTS)
ALTER TABLE books ADD COLUMN IF NOT EXISTS blob_url TEXT NOT NULL DEFAULT '';

-- Copy existing pdf_path to blob_url (idempotent: only if blob_url is empty and pdf_path exists)
DO $$
BEGIN
    -- Check if pdf_path column still exists
    IF EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'books' AND column_name = 'pdf_path'
    ) THEN
        -- Copy data from pdf_path to blob_url where blob_url is still empty
        UPDATE books 
        SET blob_url = pdf_path 
        WHERE blob_url = '' AND pdf_path IS NOT NULL;
        
        -- Drop pdf_path column now that data is copied
        ALTER TABLE books DROP COLUMN pdf_path;
    END IF;
END $$;
