package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

// MockMessageRepoForAntiSpoiler for testing
type MockMessageRepoForAntiSpoiler struct {
	chunks []int
}

func (m *MockMessageRepoForAntiSpoiler) GetChunksReadByUser(ctx context.Context, userID, bookID string) ([]int, error) {
	return m.chunks, nil
}

func TestNewAntiSpoilerGuard(t *testing.T) {
	mockRepo := &MockMessageRepoForAntiSpoiler{}
	guard := NewAntiSpoilerGuard(mockRepo)
	
	assert.NotNil(t, guard)
}

func TestIsQuestionAboutFuture(t *testing.T) {
	mockRepo := &MockMessageRepoForAntiSpoiler{}
	guard := NewAntiSpoilerGuard(mockRepo)
	ctx := context.Background()

	tests := []struct {
		name        string
		question    string
		wantSpoiler bool
	}{
		{
			name:        "obvious spoiler question",
			question:    "What happens at the end?",
			wantSpoiler: true,
		},
		{
			name:        "death spoiler question",
			question:    "Who dies in this book?",
			wantSpoiler: true,
		},
		{
			name:        "ending spoiler question",
			question:    "How does it end?",
			wantSpoiler: true,
		},
		{
			name:        "legitimate question about read content",
			question:    "What was the main character's name?",
			wantSpoiler: false,
		},
		{
			name:        "clarification question",
			question:    "Can you explain what just happened?",
			wantSpoiler: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isSpoiler, err := guard.IsQuestionAboutFuture(ctx, tt.question, "some read text")
			assert.NoError(t, err)
			assert.Equal(t, tt.wantSpoiler, isSpoiler)
		})
	}
}
