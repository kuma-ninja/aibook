package service

import (
	"context"
	"fmt"
	"strings"
)

// MessageRepoForAntiSpoiler interface for AntiSpoilerGuard
type MessageRepoForAntiSpoiler interface {
	GetChunksReadByUser(ctx context.Context, userID, bookID string) ([]int, error)
}

// AntiSpoilerService implements AntiSpoilerGuard interface
type AntiSpoilerService struct {
	messageRepo MessageRepoForAntiSpoiler
}

// NewAntiSpoilerGuard creates a new anti-spoiler guard
func NewAntiSpoilerGuard(msgRepo MessageRepoForAntiSpoiler) *AntiSpoilerService {
	return &AntiSpoilerService{
		messageRepo: msgRepo,
	}
}

// FilterContext removes any content that comes after the user's current position
func (a *AntiSpoilerService) FilterContext(ctx context.Context, userID, bookID string, fullBookText string) (string, error) {
	// Get chunks the user has read
	chunksRead, err := a.messageRepo.GetChunksReadByUser(ctx, userID, bookID)
	if err != nil {
		return "", fmt.Errorf("failed to get chunks read: %w", err)
	}

	if len(chunksRead) == 0 {
		return "", nil // User hasn't read anything yet
	}

	// For now, we'll implement a simple version
	// In a real implementation, we'd need to store chunk boundaries
	// and reconstruct only the read portions
	
	// TODO: Implement proper chunk-based filtering
	// For now, return a placeholder
	return fullBookText, nil
}

// IsQuestionAboutFuture detects if a question is trying to get spoilers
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
