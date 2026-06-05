package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// PostgresBookRepository implements BookRepository using PostgreSQL
type PostgresBookRepository struct {
	db *sql.DB
}

// NewBookRepository creates a new book repository
func NewBookRepository(db *sql.DB) *PostgresBookRepository {
	return &PostgresBookRepository{db: db}
}

// Create creates a new book record. If book.OwnerUserID is nil the book is
// public; otherwise it is private to that user.
func (r *PostgresBookRepository) Create(ctx context.Context, book *Book) error {
	if book.ID == "" {
		book.ID = uuid.New().String()
	}

	book.CreatedAt = time.Now()

	query := `
		INSERT INTO books (id, title, author, blob_url, total_chunks, owner_user_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.db.ExecContext(ctx, query,
		book.ID,
		book.Title,
		book.Author,
		book.BlobURL,
		book.TotalChunks,
		ownerArg(book.OwnerUserID),
		book.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create book: %w", err)
	}

	return nil
}

// GetByID retrieves a book by ID
func (r *PostgresBookRepository) GetByID(ctx context.Context, id string) (*Book, error) {
	query := `
		SELECT id, title, author, blob_url, total_chunks, owner_user_id, created_at
		FROM books
		WHERE id = $1
	`

	book := &Book{}
	var owner sql.NullString
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&book.BlobURL,
		&book.TotalChunks,
		&owner,
		&book.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("book not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get book: %w", err)
	}

	book.OwnerUserID = nullStringPtr(owner)
	return book, nil
}

// List retrieves all books (public + every user's private).
func (r *PostgresBookRepository) List(ctx context.Context) ([]*Book, error) {
	const query = `
		SELECT id, title, author, blob_url, total_chunks, owner_user_id, created_at
		FROM books
		ORDER BY created_at DESC
	`
	return r.queryBooks(ctx, query)
}

// ListVisibleToUser returns public books + books privately owned by userID.
func (r *PostgresBookRepository) ListVisibleToUser(ctx context.Context, userID string) ([]*Book, error) {
	const query = `
		SELECT id, title, author, blob_url, total_chunks, owner_user_id, created_at
		FROM books
		WHERE owner_user_id IS NULL OR owner_user_id = $1
		ORDER BY created_at DESC
	`
	return r.queryBooks(ctx, query, userID)
}

// queryBooks runs a SELECT * FROM books query and decodes the rows.
func (r *PostgresBookRepository) queryBooks(ctx context.Context, query string, args ...any) ([]*Book, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list books: %w", err)
	}
	defer func() { _ = rows.Close() }()

	books := []*Book{}
	for rows.Next() {
		book := &Book{}
		var owner sql.NullString
		if err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.Author,
			&book.BlobURL,
			&book.TotalChunks,
			&owner,
			&book.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan book: %w", err)
		}
		book.OwnerUserID = nullStringPtr(owner)
		books = append(books, book)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating books: %w", err)
	}

	return books, nil
}

// Update updates an existing book (does not change ownership).
func (r *PostgresBookRepository) Update(ctx context.Context, book *Book) error {
	query := `
		UPDATE books
		SET title = $1, author = $2, blob_url = $3, total_chunks = $4
		WHERE id = $5
	`

	result, err := r.db.ExecContext(ctx, query,
		book.Title,
		book.Author,
		book.BlobURL,
		book.TotalChunks,
		book.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update book: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("book not found: %s", book.ID)
	}

	return nil
}

// Delete removes a book
func (r *PostgresBookRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM books WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete book: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("book not found: %s", id)
	}

	return nil
}

// ownerArg returns a value suitable for the owner_user_id INSERT parameter.
// nil pointer → SQL NULL.
func ownerArg(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}

// nullStringPtr converts a sql.NullString into *string (nil if invalid).
func nullStringPtr(n sql.NullString) *string {
	if !n.Valid {
		return nil
	}
	v := n.String
	return &v
}
