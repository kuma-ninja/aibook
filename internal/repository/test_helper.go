package repository

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/lib/pq"
)

// setupInMemoryDB creates a PostgreSQL database connection for testing.
// It reads TEST_DATABASE_URL from the environment, defaulting to a local
// docker-compose compatible URL.
func setupInMemoryDB() (*sql.DB, error) {
	connStr := os.Getenv("TEST_DATABASE_URL")
	if connStr == "" {
		connStr = "postgres://aibook:aibook@localhost:5432/aibook?sslmode=disable"
	}

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		chat_id TEXT NOT NULL,
		platform TEXT NOT NULL,
		username TEXT NOT NULL,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(chat_id, platform)
	);

	CREATE TABLE IF NOT EXISTS books (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		author TEXT NOT NULL,
		category TEXT,
		blob_url TEXT NOT NULL DEFAULT '',
		total_chunks INTEGER NOT NULL,
		owner_user_id TEXT REFERENCES users(id) ON DELETE CASCADE,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS book_chunks (
		id TEXT PRIMARY KEY,
		book_id TEXT NOT NULL,
		chunk_number INTEGER NOT NULL,
		text TEXT NOT NULL,
		FOREIGN KEY (book_id) REFERENCES books(id) ON DELETE CASCADE,
		UNIQUE(book_id, chunk_number)
	);

	CREATE TABLE IF NOT EXISTS reading_progress (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		book_id TEXT NOT NULL,
		current_chunk INTEGER NOT NULL DEFAULT 0,
		last_sent_at TIMESTAMP,
		completed_at TIMESTAMP,
		reading_speed INTEGER NOT NULL DEFAULT 1,
		is_paused BOOLEAN NOT NULL DEFAULT FALSE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (book_id) REFERENCES books(id) ON DELETE CASCADE,
		UNIQUE(user_id, book_id)
	);

	CREATE TABLE IF NOT EXISTS sent_messages (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		book_id TEXT NOT NULL,
		chunk_number INTEGER NOT NULL,
		message_text TEXT NOT NULL,
		sent_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (book_id) REFERENCES books(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS feedback (
		id TEXT PRIMARY KEY,
		user_id TEXT REFERENCES users(id) ON DELETE SET NULL,
		platform TEXT NOT NULL,
		username TEXT NOT NULL,
		message TEXT NOT NULL,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	`

	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}

// cleanupTestDB truncates all tables in reverse-FK order for test isolation.
// Call at the start of each test setup to ensure clean state.
func cleanupTestDB(db *sql.DB) error {
	tables := []string{"feedback", "sent_messages", "reading_progress", "book_chunks", "books", "users"}
	for _, table := range tables {
		if _, err := db.Exec("DELETE FROM " + table); err != nil {
			return err
		}
	}
	return nil
}

// setupTestDatabase is the standard test DB setup with graceful skip.
// It connects to PostgreSQL, runs schema creation, and cleans all tables.
// Skips the test if PostgreSQL is not reachable.
func setupTestDatabase(t *testing.T) *sql.DB {
	t.Helper()
	db, err := setupInMemoryDB()
	if err != nil {
		t.Skipf("Skipping: PostgreSQL not available: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Skipf("Skipping: PostgreSQL not reachable: %v", err)
	}
	if err := cleanupTestDB(db); err != nil {
		t.Fatalf("Failed to clean test DB: %v", err)
	}
	return db
}
