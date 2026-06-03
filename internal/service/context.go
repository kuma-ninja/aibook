package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/kuma-ninja/aibook/internal/repository"
)

// DefaultContextWindowChunks is the default number of recent chunks to include in AI context.
const DefaultContextWindowChunks = 50

// ContextBuilderService implements ContextBuilder interface.
// Uses reading_progress + book_chunks instead of sent_messages (PERF-01, PERF-03, D-02, D-06).
type ContextBuilderService struct {
	progressRepo repository.ProgressRepository
	chunkRepo    repository.ChunkRepository
	windowSize   int
}

// NewContextBuilder creates a new context builder with sliding window.
// windowSize controls how many recent chunks are included in context (D-03).
func NewContextBuilder(progressRepo repository.ProgressRepository, chunkRepo repository.ChunkRepository, windowSize int) *ContextBuilderService {
	if windowSize <= 0 {
		windowSize = DefaultContextWindowChunks
	}
	return &ContextBuilderService{
		progressRepo: progressRepo,
		chunkRepo:    chunkRepo,
		windowSize:   windowSize,
	}
}

// BuildContext creates the context string for the AI using a sliding window
// over book_chunks. Only the last N chunks (up to windowSize) that the user
// has already read are included (D-01, D-02).
func (c *ContextBuilderService) BuildContext(ctx context.Context, userID, bookID string) (string, error) {
	// Get user's current reading position
	progress, err := c.progressRepo.GetByUserAndBook(ctx, userID, bookID)
	if err != nil {
		// Check if it's a real DB error (not just "not found")
		if !strings.Contains(err.Error(), "not found") {
			return "", fmt.Errorf("database error while getting reading progress: %w", err)
		}
		// No reading progress = user hasn't started this book
		return "", nil
	}

	if progress.CurrentChunk <= 0 {
		return "", nil // User hasn't read any chunks yet
	}

	// Compute sliding window: last N chunks before current position (D-01)
	startChunk := progress.CurrentChunk - c.windowSize
	if startChunk < 0 {
		startChunk = 0
	}
	chunkNumbers := make([]int, 0, progress.CurrentChunk-startChunk)
	for i := startChunk; i < progress.CurrentChunk; i++ {
		chunkNumbers = append(chunkNumbers, i)
	}

	// Fetch chunk content from book_chunks table (D-02, D-06)
	chunks, err := c.chunkRepo.GetByBookAndNumbers(ctx, bookID, chunkNumbers)
	if err != nil {
		return "", fmt.Errorf("failed to get chunk content: %w", err)
	}

	if len(chunks) == 0 {
		return "", nil
	}

	// Concatenate chunk text in order (chunks already sorted by chunk_number ASC)
	var builder strings.Builder
	for _, chunk := range chunks {
		builder.WriteString(chunk.Text)
		builder.WriteString("\n\n")
	}

	return strings.TrimSpace(builder.String()), nil
}
