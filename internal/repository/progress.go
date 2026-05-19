package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// PostgresProgressRepository implements ProgressRepository using PostgreSQL
type PostgresProgressRepository struct {
	db *sql.DB
}

// NewProgressRepository creates a new progress repository
func NewProgressRepository(db *sql.DB) *PostgresProgressRepository {
	return &PostgresProgressRepository{db: db}
}

// Create creates a new reading progress record
func (r *PostgresProgressRepository) Create(ctx context.Context, progress *ReadingProgress) error {
	if progress.ID == "" {
		progress.ID = uuid.New().String()
	}

	query := `
		INSERT INTO reading_progress
		(id, user_id, book_id, current_chunk, last_sent_at, completed_at, reading_speed, is_paused)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.ExecContext(ctx, query,
		progress.ID,
		progress.UserID,
		progress.BookID,
		progress.CurrentChunk,
		timeToNullTime(progress.LastSentAt),
		timePtrToNullTime(progress.CompletedAt),
		progress.ReadingSpeed,
		progress.IsPaused,
	)

	if err != nil {
		return fmt.Errorf("failed to create progress: %w", err)
	}

	return nil
}

// GetByUserAndBook retrieves progress for a specific user and book
func (r *PostgresProgressRepository) GetByUserAndBook(ctx context.Context, userID, bookID string) (*ReadingProgress, error) {
	query := `
		SELECT id, user_id, book_id, current_chunk, last_sent_at, completed_at, reading_speed, is_paused
		FROM reading_progress
		WHERE user_id = $1 AND book_id = $2
	`

	progress := &ReadingProgress{}
	var lastSentAt, completedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, userID, bookID).Scan(
		&progress.ID,
		&progress.UserID,
		&progress.BookID,
		&progress.CurrentChunk,
		&lastSentAt,
		&completedAt,
		&progress.ReadingSpeed,
		&progress.IsPaused,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("progress not found for user %s and book %s", userID, bookID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get progress: %w", err)
	}

	if lastSentAt.Valid {
		progress.LastSentAt = lastSentAt.Time
	}
	if completedAt.Valid {
		progress.CompletedAt = &completedAt.Time
	}

	return progress, nil
}

// Update updates reading progress
func (r *PostgresProgressRepository) Update(ctx context.Context, progress *ReadingProgress) error {
	query := `
		UPDATE reading_progress
		SET current_chunk = $1, last_sent_at = $2, completed_at = $3, reading_speed = $4, is_paused = $5
		WHERE id = $6
	`

	result, err := r.db.ExecContext(ctx, query,
		progress.CurrentChunk,
		timeToNullTime(progress.LastSentAt),
		timePtrToNullTime(progress.CompletedAt),
		progress.ReadingSpeed,
		progress.IsPaused,
		progress.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update progress: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("progress not found: %s", progress.ID)
	}

	return nil
}

// IncrementChunk atomically increments the current chunk with optimistic locking
func (r *PostgresProgressRepository) IncrementChunk(ctx context.Context, userID, bookID string, expectedChunk int, totalChunks int) (*ReadingProgress, error) {
	now := time.Now()
	
	// Atomic UPDATE with WHERE condition for optimistic locking
	// This ensures only one concurrent request can increment from the same chunk number
	query := `
		UPDATE reading_progress
		SET 
			current_chunk = current_chunk + 1,
			last_sent_at = $1,
			completed_at = CASE 
				WHEN current_chunk + 1 >= $2 THEN $3
				ELSE completed_at
			END
		WHERE user_id = $4 AND book_id = $5 AND current_chunk = $6
		RETURNING id, user_id, book_id, current_chunk, last_sent_at, completed_at, reading_speed, is_paused
	`
	
	progress := &ReadingProgress{}
	var lastSentAt, completedAt sql.NullTime
	
	err := r.db.QueryRowContext(ctx, query,
		now,              // $1: last_sent_at
		totalChunks,      // $2: total chunks for completion check
		now,              // $3: completed_at if done
		userID,           // $4
		bookID,           // $5
		expectedChunk,    // $6: WHERE current_chunk = expected (optimistic lock)
	).Scan(
		&progress.ID,
		&progress.UserID,
		&progress.BookID,
		&progress.CurrentChunk,
		&lastSentAt,
		&completedAt,
		&progress.ReadingSpeed,
		&progress.IsPaused,
	)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("progress update failed: chunk mismatch (expected %d) or record not found", expectedChunk)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to increment chunk: %w", err)
	}
	
	if lastSentAt.Valid {
		progress.LastSentAt = lastSentAt.Time
	}
	if completedAt.Valid {
		progress.CompletedAt = &completedAt.Time
	}
	
	return progress, nil
}

// GetActiveReadings retrieves all non-paused, non-completed reading sessions
func (r *PostgresProgressRepository) GetActiveReadings(ctx context.Context) ([]*ReadingProgress, error) {
	query := `
		SELECT id, user_id, book_id, current_chunk, last_sent_at, completed_at, reading_speed, is_paused
		FROM reading_progress
		WHERE is_paused = FALSE AND completed_at IS NULL
		ORDER BY last_sent_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get active readings: %w", err)
	}
	defer func() { _ = rows.Close() }()

	return scanProgressRows(rows)
}

// GetActiveReadingsByUser retrieves all active reading sessions for a specific user
func (r *PostgresProgressRepository) GetActiveReadingsByUser(ctx context.Context, userID string) ([]*ReadingProgress, error) {
	query := `
		SELECT id, user_id, book_id, current_chunk, last_sent_at, completed_at, reading_speed, is_paused
		FROM reading_progress
		WHERE user_id = $1 AND is_paused = FALSE AND completed_at IS NULL
		ORDER BY last_sent_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active readings by user: %w", err)
	}
	defer func() { _ = rows.Close() }()

	return scanProgressRows(rows)
}

// GetPausedReadingsByUser retrieves all paused reading sessions for a specific user
func (r *PostgresProgressRepository) GetPausedReadingsByUser(ctx context.Context, userID string) ([]*ReadingProgress, error) {
	query := `
		SELECT id, user_id, book_id, current_chunk, last_sent_at, completed_at, reading_speed, is_paused
		FROM reading_progress
		WHERE user_id = $1 AND is_paused = TRUE AND completed_at IS NULL
		ORDER BY last_sent_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get paused readings by user: %w", err)
	}
	defer func() { _ = rows.Close() }()

	return scanProgressRows(rows)
}

// Delete removes a progress record
func (r *PostgresProgressRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM reading_progress WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete progress: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("progress not found: %s", id)
	}

	return nil
}

func scanProgressRows(rows *sql.Rows) ([]*ReadingProgress, error) {
	progressList := []*ReadingProgress{}
	for rows.Next() {
		progress := &ReadingProgress{}
		var lastSentAt, completedAt sql.NullTime

		err := rows.Scan(
			&progress.ID,
			&progress.UserID,
			&progress.BookID,
			&progress.CurrentChunk,
			&lastSentAt,
			&completedAt,
			&progress.ReadingSpeed,
			&progress.IsPaused,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan progress: %w", err)
		}

		if lastSentAt.Valid {
			progress.LastSentAt = lastSentAt.Time
		}
		if completedAt.Valid {
			progress.CompletedAt = &completedAt.Time
		}

		progressList = append(progressList, progress)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating progress: %w", err)
	}

	return progressList, nil
}

// timeToNullTime converts time.Time to sql.NullTime
func timeToNullTime(t time.Time) sql.NullTime {
	if t.IsZero() {
		return sql.NullTime{Valid: false}
	}
	return sql.NullTime{Time: t, Valid: true}
}

// timePtrToNullTime converts *time.Time to sql.NullTime
func timePtrToNullTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{Valid: false}
	}
	return sql.NullTime{Time: *t, Valid: true}
}
