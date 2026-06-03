"""
Ingest a PDF straight into the books + book_chunks tables.

Usage:
    pip install pypdf psycopg2-binary
    python scripts/ingest_book.py books/conde.pdf
    python scripts/ingest_book.py books/conde.pdf --title "O Conde" --author "Alexandre Dumas"

Reads DATABASE_URL from env (defaults to local postgres on :5432).

Re-running with the same title creates a duplicate row — no dedup yet. Add a
--replace flag later if/when ingestion becomes recurring.
"""

import argparse
import os
import sys
import uuid
from pathlib import Path

import psycopg2
from pypdf import PdfReader

DEFAULT_DB_URL = "postgres://aibook:aibook@localhost:5432/aibook?sslmode=disable"
DEFAULT_CHUNK_SIZE = 500


def parse_pdf(path: Path) -> str:
    reader = PdfReader(str(path))
    parts = []
    for page in reader.pages:
        text = page.extract_text() or ""
        if text.strip():
            parts.append(text)
    return "\n\n".join(parts)


def split_chunks(text: str, chunk_size: int) -> list[str]:
    """Split text into ~chunk_size character chunks at word boundaries when possible."""
    text = text.strip()
    if not text:
        return []
    chunks: list[str] = []
    i, n = 0, len(text)
    while i < n:
        end = min(i + chunk_size, n)
        if end < n:
            split_at = text.rfind(" ", i, end)
            if split_at > i + chunk_size // 2:
                end = split_at
        chunk = text[i:end].strip()
        if chunk:
            chunks.append(chunk)
        i = end
    return chunks


def main() -> None:
    parser = argparse.ArgumentParser(description="Ingest a PDF into postgres for the AIBook bot.")
    parser.add_argument("pdf", type=Path, help="Path to the PDF to ingest.")
    parser.add_argument("--title", help="Book title (defaults to the PDF filename without extension).")
    parser.add_argument("--author", default="Unknown Author")
    parser.add_argument("--chunk-size", type=int, default=DEFAULT_CHUNK_SIZE)
    parser.add_argument("--db-url", default=os.getenv("DATABASE_URL", DEFAULT_DB_URL))
    args = parser.parse_args()

    if not args.pdf.exists():
        sys.exit(f"PDF not found: {args.pdf}")

    title = args.title or args.pdf.stem

    print(f"Parsing {args.pdf}...")
    text = parse_pdf(args.pdf)
    if not text:
        sys.exit("PDF contains no extractable text.")

    chunks = split_chunks(text, args.chunk_size)
    if not chunks:
        sys.exit("No chunks produced.")

    print(f"Parsed {len(text):,} chars → {len(chunks)} chunks")

    book_id = str(uuid.uuid4())
    chunk_rows = [(str(uuid.uuid4()), book_id, i, c) for i, c in enumerate(chunks)]

    with psycopg2.connect(args.db_url) as conn:
        with conn.cursor() as cur:
            cur.execute(
                "INSERT INTO books (id, title, author, total_chunks, blob_url) VALUES (%s, %s, %s, %s, %s)",
                (book_id, title, args.author, len(chunks), ""),
            )
            cur.executemany(
                "INSERT INTO book_chunks (id, book_id, chunk_number, text) VALUES (%s, %s, %s, %s)",
                chunk_rows,
            )
        conn.commit()

    print()
    print(f"✅ Ingested '{title}' by {args.author}")
    print(f"   Book ID: {book_id}")
    print(f"   Chunks:  {len(chunks)}")


if __name__ == "__main__":
    main()
