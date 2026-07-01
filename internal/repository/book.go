package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
	"unicode"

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
		INSERT INTO books (id, title, author, category, blob_url, total_chunks, owner_user_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.ExecContext(ctx, query,
		book.ID,
		book.Title,
		book.Author,
		nullIfEmpty(book.Category),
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
		SELECT id, title, author, category, blob_url, total_chunks, owner_user_id, created_at
		FROM books
		WHERE id = $1
	`

	book := &Book{}
	var owner sql.NullString
	var category sql.NullString
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&category,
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
	book.Category = nullToEmpty(category)
	return book, nil
}

// List retrieves all books (public + every user's private).
func (r *PostgresBookRepository) List(ctx context.Context) ([]*Book, error) {
	const query = `
		SELECT id, title, author, category, blob_url, total_chunks, owner_user_id, created_at
		FROM books
		ORDER BY title ASC
	`
	return r.queryBooks(ctx, query)
}

// ListVisibleToUser returns public books + books privately owned by userID.
func (r *PostgresBookRepository) ListVisibleToUser(ctx context.Context, userID string) ([]*Book, error) {
	const query = `
		SELECT id, title, author, category, blob_url, total_chunks, owner_user_id, created_at
		FROM books
		WHERE owner_user_id IS NULL OR owner_user_id = $1
		ORDER BY title ASC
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
		var category sql.NullString
		if err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.Author,
			&category,
			&book.BlobURL,
			&book.TotalChunks,
			&owner,
			&book.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan book: %w", err)
		}
		book.OwnerUserID = nullStringPtr(owner)
		book.Category = nullToEmpty(category)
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
		SET title = $1, author = $2, category = $3, blob_url = $4, total_chunks = $5
		WHERE id = $6
	`

	result, err := r.db.ExecContext(ctx, query,
		book.Title,
		book.Author,
		nullIfEmpty(book.Category),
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

// nullToEmpty converts a sql.NullString to a plain string (empty if NULL).
func nullToEmpty(n sql.NullString) string {
	if !n.Valid {
		return ""
	}
	return n.String
}

// nullIfEmpty returns nil for empty strings so they are stored as SQL NULL.
func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// ListVisibleToUserPaginated returns a page of books visible to the user,
// optionally filtered by category. Results are sorted by title.
func (r *PostgresBookRepository) ListVisibleToUserPaginated(ctx context.Context, userID, category string, offset, limit int) ([]*Book, int, error) {
	var countQuery, dataQuery string
	var args []any

	if category == "" {
		countQuery = `SELECT COUNT(*) FROM books WHERE owner_user_id IS NULL OR owner_user_id = $1`
		dataQuery = `
			SELECT id, title, author, category, blob_url, total_chunks, owner_user_id, created_at
			FROM books
			WHERE owner_user_id IS NULL OR owner_user_id = $1
			ORDER BY title ASC
			LIMIT $2 OFFSET $3
		`
		args = []any{userID, limit, offset}
	} else {
		countQuery = `SELECT COUNT(*) FROM books WHERE (owner_user_id IS NULL OR owner_user_id = $1) AND category = $2`
		dataQuery = `
			SELECT id, title, author, category, blob_url, total_chunks, owner_user_id, created_at
			FROM books
			WHERE (owner_user_id IS NULL OR owner_user_id = $1) AND category = $2
			ORDER BY title ASC
			LIMIT $3 OFFSET $4
		`
		args = []any{userID, category, limit, offset}
	}

	var total int
	countArgs := args[:1]
	if category != "" {
		countArgs = args[:2]
	}
	if err := r.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count books: %w", err)
	}

	books, err := r.queryBooks(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}

	return books, total, nil
}

// SearchVisibleToUser searches books by title, author, or category using
// case-insensitive matching. The query is split into words on any non-letter/
// non-digit separator (whitespace, hyphens, etc.), and every word must match
// (as a substring) at least one of title/author/category. This makes the search
// symmetric across separators, so "divina comedia" and "divina-comedia" each
// match a book titled either way. Results sorted by title, capped at limit.
func (r *PostgresBookRepository) SearchVisibleToUser(ctx context.Context, userID, query string, limit int) ([]*Book, error) {
	words := strings.FieldsFunc(query, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if len(words) == 0 {
		return []*Book{}, nil
	}

	args := []any{userID}
	conditions := []string{"(owner_user_id IS NULL OR owner_user_id = $1)"}
	for _, w := range words {
		args = append(args, "%"+w+"%")
		p := fmt.Sprintf("$%d", len(args))
		conditions = append(conditions,
			fmt.Sprintf("(title ILIKE %[1]s OR author ILIKE %[1]s OR category ILIKE %[1]s)", p))
	}
	args = append(args, limit)

	sqlQuery := fmt.Sprintf(`
		SELECT id, title, author, category, blob_url, total_chunks, owner_user_id, created_at
		FROM books
		WHERE %s
		ORDER BY title ASC
		LIMIT $%d
	`, strings.Join(conditions, " AND "), len(args))

	return r.queryBooks(ctx, sqlQuery, args...)
}

// ListCategoriesVisibleToUser returns the distinct, non-empty categories across
// books visible to the user (public + their own), sorted alphabetically.
func (r *PostgresBookRepository) ListCategoriesVisibleToUser(ctx context.Context, userID string) ([]string, error) {
	const query = `
		SELECT DISTINCT category
		FROM books
		WHERE category IS NOT NULL AND category <> ''
		  AND (owner_user_id IS NULL OR owner_user_id = $1)
		ORDER BY category ASC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list categories: %w", err)
	}
	defer func() { _ = rows.Close() }()

	categories := []string{}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, fmt.Errorf("failed to scan category: %w", err)
		}
		categories = append(categories, c)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating categories: %w", err)
	}

	return categories, nil
}
