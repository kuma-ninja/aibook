package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/kuma-ninja/aibook/internal/repository"
)

// AntiSpoilerService implements AntiSpoilerGuard interface
type AntiSpoilerService struct {
	messageRepo repository.MessageRepository
	chunkRepo   repository.ChunkRepository
}

// NewAntiSpoilerGuard creates a new anti-spoiler guard
func NewAntiSpoilerGuard(msgRepo repository.MessageRepository, chunkRepo repository.ChunkRepository) *AntiSpoilerService {
	return &AntiSpoilerService{
		messageRepo: msgRepo,
		chunkRepo:   chunkRepo,
	}
}

// FilterContext returns only the text of chunks the user has already read (DEBT-05, D-07).
// Returns empty string when no chunks have been read (D-08).
func (a *AntiSpoilerService) FilterContext(ctx context.Context, userID, bookID string, fullBookText string) (string, error) {
	// Get chunk numbers the user has read
	chunksRead, err := a.messageRepo.GetChunksReadByUser(ctx, userID, bookID)
	if err != nil {
		return "", fmt.Errorf("failed to get chunks read: %w", err)
	}

	if len(chunksRead) == 0 {
		return "", nil // User hasn't read anything yet (D-08)
	}

	// Fetch the actual chunk content for read chunks
	chunks, err := a.chunkRepo.GetByBookAndNumbers(ctx, bookID, chunksRead)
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

// IsQuestionAboutFuture detects if a question is trying to get spoilers.
//
// LIMITATIONS (DEBT-06):
//   - Keyword-only heuristic: matches 10 hardcoded English phrases via substring search.
//     Trivially bypassed by rephrasing (e.g., "what occurs later" won't trigger).
//   - English-only: no detection for questions in other languages.
//   - No semantic analysis: can't detect indirect spoiler requests
//     (e.g., "tell me about chapter 50" when user is on chapter 5).
//   - This is a best-effort first line of defense. The primary anti-spoiler protection
//     is BuildContext, which only provides already-read chunks to the AI, combined with
//     the system prompt that instructs the AI to stay within provided context.
func (a *AntiSpoilerService) IsQuestionAboutFuture(ctx context.Context, question string, readSoFar string) (bool, error) {
	// Simple heuristic checks for spoiler-seeking questions
	lowerQuestion := strings.ToLower(question)
	
	spoilerKeywords := []string{
		"what happens",
		"who dies",
		"who kills",
		"how does it end",
		"does he die",
		"does she die",
		"what's the ending",
		"spoil",
		"tell me the ending",
		"final chapter",
		"in the end",
	}

	for _, keyword := range spoilerKeywords {
		if strings.Contains(lowerQuestion, keyword) {
			return true, nil
		}
	}

	return false, nil
}
