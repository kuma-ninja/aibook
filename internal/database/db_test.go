package database

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testConnStr() string {
	if v := os.Getenv("TEST_DATABASE_URL"); v != "" {
		return v
	}
	return "postgres://aibook:aibook@localhost:5432/aibook?sslmode=disable"
}

func TestNewDatabase(t *testing.T) {
	db, err := New(testConnStr())
	require.NoError(t, err)
	require.NotNil(t, db)
	defer db.Close()

	err = db.Ping()
	assert.NoError(t, err)
}

func TestDatabaseMigrations(t *testing.T) {
	db, err := New(testConnStr())
	require.NoError(t, err)
	defer db.Close()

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
