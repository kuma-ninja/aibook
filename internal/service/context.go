package service

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// MessageRepo interface for ContextBuilder
type MessageRepo interface {
	GetByUserAndBook(ctx context.Context, userID, bookID string, limit int) ([]*SentMessage, error)
	GetChunksReadByUser(ctx context.Context, userID, bookID string) ([]int, error)
}

// SentMessage represents a sent message (duplicated here to avoid circular dependency)
type SentMessage struct {
	ID          string
	UserID      string
	BookID      string
	ChunkNumber int
	MessageText string
	SentAt      time.Time
}

// ContextBuilderService implements ContextBuilder interface
type ContextBuilderService struct {
	messageRepo MessageRepo
	pdfParser   PDFParser
}

// NewContextBuilder creates a new context builder
func NewContextBuilder(messageRepo MessageRepo, pdfParser PDFParser) *ContextBuilderService {
	return &ContextBuilderService{
		messageRepo: messageRepo,
		pdfParser:   pdfParser,
	}
}

// BuildContext creates the context string to send to the AI
// It includes only the chunks the user has already read
func (c *ContextBuilderService) BuildContext(ctx context.Context, userID, bookID string) (string, error) {
	// Get all messages sent to the user for this book
	messages, err := c.messageRepo.GetByUserAndBook(ctx, userID, bookID, 1000)
	if err != nil {
		return "", fmt.Errorf("failed to get user messages: %w", err)
	}

	if len(messages) == 0 {
		return "", nil // User hasn't read anything yet
	}

	// Build context from messages
	// Messages are ordered by chunk_number DESC, so we need to reverse
	var contextBuilder strings.Builder
	
	// Reverse the messages to get chronological order
	for i := len(messages) - 1; i >= 0; i-- {
		msg := messages[i]
		contextBuilder.WriteString(msg.MessageText)
		contextBuilder.WriteString("\n\n")
	}

	return strings.TrimSpace(contextBuilder.String()), nil
}
