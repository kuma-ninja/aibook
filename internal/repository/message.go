package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// PostgresMessageRepository implements MessageRepository using PostgreSQL
type PostgresMessageRepository struct {
	db *sql.DB
}

// NewMessageRepository creates a new message repository
func NewMessageRepository(db *sql.DB) *PostgresMessageRepository {
	return &PostgresMessageRepository{db: db}
}

// Create records a sent message
func (r *PostgresMessageRepository) Create(ctx context.Context, msg *SentMessage) error {
	if msg.ID == "" {
		msg.ID = uuid.New().String()
	}

	msg.SentAt = time.Now()

	query := `
		INSERT INTO sent_messages (id, user_id, book_id, chunk_number, message_text, sent_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.ExecContext(ctx, query,
		msg.ID,
		msg.UserID,
		msg.BookID,
		msg.ChunkNumber,
		msg.MessageText,
		msg.SentAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create message: %w", err)
	}

	return nil
}

// GetByUserAndBook retrieves message history for a user's book
func (r *PostgresMessageRepository) GetByUserAndBook(ctx context.Context, userID, bookID string, limit int) ([]*SentMessage, error) {
	if limit <= 0 {
		limit = 100
	}

	query := `
		SELECT id, user_id, book_id, chunk_number, message_text, sent_at
		FROM sent_messages
		WHERE user_id = $1 AND book_id = $2
		ORDER BY chunk_number DESC
		LIMIT $3
	`

	rows, err := r.db.QueryContext(ctx, query, userID, bookID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get messages: %w", err)
	}
	defer func() { _ = rows.Close() }()

	messages := []*SentMessage{}
	for rows.Next() {
		msg := &SentMessage{}
		err := rows.Scan(
			&msg.ID,
			&msg.UserID,
			&msg.BookID,
			&msg.ChunkNumber,
			&msg.MessageText,
			&msg.SentAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan message: %w", err)
		}
		messages = append(messages, msg)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating messages: %w", err)
	}

	return messages, nil
}

// GetChunksReadByUser retrieves all chunk numbers that have been sent to a user for a book
func (r *PostgresMessageRepository) GetChunksReadByUser(ctx context.Context, userID, bookID string) ([]int, error) {
	query := `
		SELECT DISTINCT chunk_number
		FROM sent_messages
		WHERE user_id = $1 AND book_id = $2
		ORDER BY chunk_number ASC
	`

	rows, err := r.db.QueryContext(ctx, query, userID, bookID)
	if err != nil {
		return nil, fmt.Errorf("failed to get chunk numbers: %w", err)
	}
	defer func() { _ = rows.Close() }()

	chunks := []int{}
	for rows.Next() {
		var chunkNum int
		if err := rows.Scan(&chunkNum); err != nil {
			return nil, fmt.Errorf("failed to scan chunk number: %w", err)
		}
		chunks = append(chunks, chunkNum)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating chunks: %w", err)
	}

	return chunks, nil
}
