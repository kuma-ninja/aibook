package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// PostgresFeedbackRepository implements FeedbackRepository using PostgreSQL
type PostgresFeedbackRepository struct {
	db *sql.DB
}

// NewFeedbackRepository creates a new feedback repository
func NewFeedbackRepository(db *sql.DB) *PostgresFeedbackRepository {
	return &PostgresFeedbackRepository{db: db}
}

// Create records a piece of user feedback
func (r *PostgresFeedbackRepository) Create(ctx context.Context, fb *Feedback) error {
	if fb.ID == "" {
		fb.ID = uuid.New().String()
	}
	fb.CreatedAt = time.Now()

	// user_id is a nullable FK: store NULL rather than an empty string so the
	// ON DELETE SET NULL reference stays valid.
	var userID any
	if fb.UserID != "" {
		userID = fb.UserID
	}

	query := `
		INSERT INTO feedback (id, user_id, platform, username, message, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.ExecContext(ctx, query,
		fb.ID,
		userID,
		fb.Platform,
		fb.Username,
		fb.Message,
		fb.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create feedback: %w", err)
	}

	return nil
}
