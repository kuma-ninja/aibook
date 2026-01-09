package service

import (
	"context"

	"github.com/kuma-ninja/aibook/internal/repository"
)

// MessageRepoAdapter adapts repository.MessageRepository to service.MessageRepo
type MessageRepoAdapter struct {
	repo repository.MessageRepository
}

// NewMessageRepoAdapter creates a new adapter
func NewMessageRepoAdapter(repo repository.MessageRepository) *MessageRepoAdapter {
	return &MessageRepoAdapter{repo: repo}
}

// GetByUserAndBook converts repository.SentMessage to service.SentMessage
func (a *MessageRepoAdapter) GetByUserAndBook(ctx context.Context, userID, bookID string, limit int) ([]*SentMessage, error) {
	repoMessages, err := a.repo.GetByUserAndBook(ctx, userID, bookID, limit)
	if err != nil {
		return nil, err
	}

	// Convert repository.SentMessage to service.SentMessage
	serviceMessages := make([]*SentMessage, len(repoMessages))
	for i, repoMsg := range repoMessages {
		serviceMessages[i] = &SentMessage{
			ID:          repoMsg.ID,
			UserID:      repoMsg.UserID,
			BookID:      repoMsg.BookID,
			ChunkNumber: repoMsg.ChunkNumber,
			MessageText: repoMsg.MessageText,
			SentAt:      repoMsg.SentAt,
		}
	}

	return serviceMessages, nil
}

// GetChunksReadByUser delegates to the underlying repository
func (a *MessageRepoAdapter) GetChunksReadByUser(ctx context.Context, userID, bookID string) ([]int, error) {
	return a.repo.GetChunksReadByUser(ctx, userID, bookID)
}

// Ensure adapter implements both interfaces
var _ MessageRepo = (*MessageRepoAdapter)(nil)
var _ MessageRepoForAntiSpoiler = (*MessageRepoAdapter)(nil)
