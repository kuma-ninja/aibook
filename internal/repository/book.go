package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// SQLiteBookRepository implements BookRepository using SQLite
type SQLiteBookRepository struct {
	db *sql.DB
}

// NewBookRepository creates a new book repository
func NewBookRepository(db *sql.DB) *SQLiteBookRepository {
	return &SQLiteBookRepository{db: db}
}

// Create creates a new book record
func (r *SQLiteBookRepository) Create(ctx context.Context, book *Book) error {
	if book.ID == "" {
		book.ID = uuid.New().String()
	}
	
	book.CreatedAt = time.Now()

	query := `
		INSERT INTO books (id, title, author, pdf_path, total_chunks, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.ExecContext(ctx, query,
		book.ID,
		book.Title,
		book.Author,
		book.PDFPath,
		book.TotalChunks,
		book.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create book: %w", err)
	}

	return nil
}

// GetByID retrieves a book by ID
func (r *SQLiteBookRepository) GetByID(ctx context.Context, id string) (*Book, error) {
	query := `
		SELECT id, title, author, pdf_path, total_chunks, created_at
		FROM books
		WHERE id = ?
	`

	book := &Book{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&book.PDFPath,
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
func (r *SQLiteBookRepository) List(ctx context.Context) ([]*Book, error) {
	query := `
		SELECT id, title, author, pdf_path, total_chunks, created_at
		FROM books
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list books: %w", err)
	}
	defer rows.Close()

	books := []*Book{}
	for rows.Next() {
		book := &Book{}
		err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.Author,
			&book.PDFPath,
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
func (r *SQLiteBookRepository) Update(ctx context.Context, book *Book) error {
	query := `
		UPDATE books
		SET title = ?, author = ?, pdf_path = ?, total_chunks = ?
		WHERE id = ?
	`

	result, err := r.db.ExecContext(ctx, query,
		book.Title,
		book.Author,
		book.PDFPath,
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
func (r *SQLiteBookRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM books WHERE id = ?`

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
