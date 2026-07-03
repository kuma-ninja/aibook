package database

import (
	"database/sql"
	_ "embed"
	"fmt"

	_ "github.com/lib/pq"
)

// Embed migration files at compile time
//go:embed migrations/001_initial.sql
var migration001 string

//go:embed migrations/002_chunks.sql
var migration002 string

//go:embed migrations/003_book_ownership.sql
var migration003 string

//go:embed migrations/004_book_category.sql
var migration004 string

//go:embed migrations/005_feedback.sql
var migration005 string

// DB wraps the sql.DB connection
type DB struct {
	*sql.DB
}

// New creates a new PostgreSQL database connection and runs migrations
func New(connStr string) (*DB, error) {
	sqlDB, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)

	db := &DB{DB: sqlDB}

	if err := db.migrate(); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return db, nil
}

// migrate runs database migrations using embedded SQL files.
//
// LIMITATIONS (STAB-03):
// The migration system is simple and has no version tracking (no schema_migrations table).
// Each migration file is executed on every application startup. This is safe because:
//   - All statements use IF NOT EXISTS / IF EXISTS guards
//   - Migrations are additive-only (CREATE TABLE, ADD COLUMN, CREATE INDEX)
//   - Destructive migrations use PL/pgSQL blocks that check column existence first
//
// SAFE MODIFICATIONS:
//   - Adding new tables: CREATE TABLE IF NOT EXISTS in a new 00N_name.sql file
//   - Adding new columns: ALTER TABLE ADD COLUMN IF NOT EXISTS
//   - Adding new indexes: CREATE INDEX IF NOT EXISTS
//   - Dropping columns: Use DO $$ block checking information_schema.columns first
//   - Remember to embed the new file and add it to the migrate() function
//
// UNSAFE MODIFICATIONS (require migration system upgrade first):
//   - Complex data transformations that cannot be made idempotent
//   - Multi-step migrations with ordering dependencies between app deployments
//   - If such migrations are needed, add a schema_migrations table with version tracking
func (db *DB) migrate() error {
	if _, err := db.Exec(migration001); err != nil {
		return fmt.Errorf("failed to execute migration 001: %w", err)
	}
	if _, err := db.Exec(migration002); err != nil {
		return fmt.Errorf("failed to execute migration 002: %w", err)
	}
	if _, err := db.Exec(migration003); err != nil {
		return fmt.Errorf("failed to execute migration 003: %w", err)
	}
	if _, err := db.Exec(migration004); err != nil {
		return fmt.Errorf("failed to execute migration 004: %w", err)
	}
	if _, err := db.Exec(migration005); err != nil {
		return fmt.Errorf("failed to execute migration 005: %w", err)
	}
	return nil
}

// Close closes the database connection
func (db *DB) Close() error {
	return db.DB.Close()
}

// Ping verifies the database connection is alive
func (db *DB) Ping() error {
	return db.DB.Ping()
}
