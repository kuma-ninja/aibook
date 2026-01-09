package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockMessageRepoForContext for testing
type MockMessageRepoForContext struct {
	messages []*SentMessage
}

func (m *MockMessageRepoForContext) GetByUserAndBook(ctx context.Context, userID, bookID string, limit int) ([]*SentMessage, error) {
	return m.messages, nil
}

func (m *MockMessageRepoForContext) GetChunksReadByUser(ctx context.Context, userID, bookID string) ([]int, error) {
	chunks := []int{}
	for _, msg := range m.messages {
		chunks = append(chunks, msg.ChunkNumber)
	}
	return chunks, nil
}

func TestNewContextBuilder(t *testing.T) {
	mockRepo := &MockMessageRepoForContext{}
	mockParser := NewPDFParser(500)
	
	builder := NewContextBuilder(mockRepo, mockParser)
	assert.NotNil(t, builder)
}

func TestBuildContext_NoMessages(t *testing.T) {
	mockRepo := &MockMessageRepoForContext{
		messages: []*SentMessage{},
	}
	mockParser := NewPDFParser(500)
	builder := NewContextBuilder(mockRepo, mockParser)
	
	ctx := context.Background()
	content, err := builder.BuildContext(ctx, "user-1", "book-1")
	
	require.NoError(t, err)
	assert.Empty(t, content)
}

func TestBuildContext_WithMessages(t *testing.T) {
	now := time.Now()
	mockRepo := &MockMessageRepoForContext{
		messages: []*SentMessage{
			{
				ID:          "msg-3",
				UserID:      "user-1",
				BookID:      "book-1",
				ChunkNumber: 2,
				MessageText: "Third chunk of text.",
				SentAt:      now,
			},
			{
				ID:          "msg-2",
				UserID:      "user-1",
				BookID:      "book-1",
				ChunkNumber: 1,
				MessageText: "Second chunk of text.",
				SentAt:      now,
			},
			{
				ID:          "msg-1",
				UserID:      "user-1",
				BookID:      "book-1",
				ChunkNumber: 0,
				MessageText: "First chunk of text.",
				SentAt:      now,
			},
		},
	}
	mockParser := NewPDFParser(500)
	builder := NewContextBuilder(mockRepo, mockParser)
	
	ctx := context.Background()
	content, err := builder.BuildContext(ctx, "user-1", "book-1")
	
	require.NoError(t, err)
	assert.NotEmpty(t, content)
	assert.Contains(t, content, "First chunk")
	assert.Contains(t, content, "Second chunk")
	assert.Contains(t, content, "Third chunk")
}
