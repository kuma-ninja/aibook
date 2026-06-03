package database

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func testConnStr() string {
	if v := os.Getenv("TEST_DATABASE_URL"); v != "" {
		return v
	}
	return "postgres://aibook:aibook@localhost:5432/aibook?sslmode=disable"
}

func setupTestDB(t *testing.T) *DB {
	t.Helper()
	db, err := New(testConnStr())
	if err != nil {
		t.Skipf("Skipping: PostgreSQL not available: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Skipf("Skipping: PostgreSQL not reachable: %v", err)
	}
	return db
}

func TestNewDatabase(t *testing.T) {
	db := setupTestDB(t)
	defer func() { _ = db.Close() }()

	err := db.Ping()
	assert.NoError(t, err)
}

func TestDatabaseMigrations(t *testing.T) {
	db := setupTestDB(t)
	defer func() { _ = db.Close() }()

	// Verify tables were created using PostgreSQL information_schema
	tables := []string{"users", "books", "reading_progress", "sent_messages"}
	for _, table := range tables {
		var name string
		err := db.QueryRow(
			"SELECT table_name FROM information_schema.tables WHERE table_schema='public' AND table_name=$1",
			table,
		).Scan(&name)
		assert.NoError(t, err, "table %s should exist", table)
		assert.Equal(t, table, name)
	}
}
