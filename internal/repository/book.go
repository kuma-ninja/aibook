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

// Create creates a new book record
func (r *PostgresBookRepository) Create(ctx context.Context, book *Book) error {
	if book.ID == "" {
		book.ID = uuid.New().String()
	}

	book.CreatedAt = time.Now()

	query := `
		INSERT INTO books (id, title, author, blob_url, total_chunks, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.ExecContext(ctx, query,
		book.ID,
		book.Title,
		book.Author,
		book.BlobURL,
		book.TotalChunks,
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
		SELECT id, title, author, blob_url, total_chunks, created_at
		FROM books
		WHERE id = $1
	`

	book := &Book{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&book.BlobURL,
		&book.TotalChunks,
		&book.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("book not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get book: %w", err)
	}

	return book, nil
}

// List retrieves all books
func (r *PostgresBookRepository) List(ctx context.Context) ([]*Book, error) {
	query := `
		SELECT id, title, author, blob_url, total_chunks, created_at
		FROM books
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list books: %w", err)
	}
	defer func() { _ = rows.Close() }()

	books := []*Book{}
	for rows.Next() {
		book := &Book{}
		err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.Author,
			&book.BlobURL,
			&book.TotalChunks,
			&book.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan book: %w", err)
		}
		books = append(books, book)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating books: %w", err)
	}

	return books, nil
}

// Update updates an existing book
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
