package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// PostgresChunkRepository implements ChunkRepository using PostgreSQL
type PostgresChunkRepository struct {
	db *sql.DB
}

// NewChunkRepository creates a new chunk repository
func NewChunkRepository(db *sql.DB) *PostgresChunkRepository {
	return &PostgresChunkRepository{db: db}
}

// CreateBatch inserts all chunks for a book in a single transaction
func (r *PostgresChunkRepository) CreateBatch(ctx context.Context, chunks []*BookChunk) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // rollback after commit is a no-op

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO book_chunks (id, book_id, chunk_number, text)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (book_id, chunk_number) DO NOTHING
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer func() { _ = stmt.Close() }()

	for _, chunk := range chunks {
		if chunk.ID == "" {
			chunk.ID = uuid.New().String()
		}
		if _, err := stmt.ExecContext(ctx, chunk.ID, chunk.BookID, chunk.ChunkNumber, chunk.Text); err != nil {
			return fmt.Errorf("failed to insert chunk %d: %w", chunk.ChunkNumber, err)
		}
	}

	return tx.Commit()
}

// GetByBookAndNumber retrieves a specific chunk by book ID and chunk number
func (r *PostgresChunkRepository) GetByBookAndNumber(ctx context.Context, bookID string, chunkNumber int) (*BookChunk, error) {
	chunk := &BookChunk{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, book_id, chunk_number, text
		FROM book_chunks
		WHERE book_id = $1 AND chunk_number = $2
	`, bookID, chunkNumber).Scan(&chunk.ID, &chunk.BookID, &chunk.ChunkNumber, &chunk.Text)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("chunk not found: book=%s chunk=%d", bookID, chunkNumber)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get chunk: %w", err)
	}
	return chunk, nil
}

// GetByBookAndNumbers retrieves multiple chunks by their numbers, ordered by chunk_number ASC
func (r *PostgresChunkRepository) GetByBookAndNumbers(ctx context.Context, bookID string, chunkNumbers []int) ([]*BookChunk, error) {
	if len(chunkNumbers) == 0 {
		return []*BookChunk{}, nil
	}

	// Build parameterized IN clause: $1 = bookID, $2..$N+1 = chunk numbers
	placeholders := make([]string, len(chunkNumbers))
	args := make([]interface{}, 0, len(chunkNumbers)+1)
	args = append(args, bookID)
	for i, num := range chunkNumbers {
		placeholders[i] = fmt.Sprintf("$%d", i+2)
		args = append(args, num)
	}

	query := fmt.Sprintf(`
		SELECT id, book_id, chunk_number, text
		FROM book_chunks
		WHERE book_id = $1 AND chunk_number IN (%s)
		ORDER BY chunk_number ASC
	`, strings.Join(placeholders, ", "))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get chunks by numbers: %w", err)
	}
	defer func() { _ = rows.Close() }()

	chunks := []*BookChunk{}
	for rows.Next() {
		chunk := &BookChunk{}
		if err := rows.Scan(&chunk.ID, &chunk.BookID, &chunk.ChunkNumber, &chunk.Text); err != nil {
			return nil, fmt.Errorf("failed to scan chunk: %w", err)
		}
		chunks = append(chunks, chunk)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating chunks: %w", err)
	}

	return chunks, nil
}

// CountByBook returns the total number of chunks stored for a book
func (r *PostgresChunkRepository) CountByBook(ctx context.Context, bookID string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM book_chunks WHERE book_id = $1
	`, bookID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count chunks: %w", err)
	}
	return count, nil
}
