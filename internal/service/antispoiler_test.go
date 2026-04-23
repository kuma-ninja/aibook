package service

import (
	"context"
	"testing"

	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/stretchr/testify/assert"
)

// MockMessageRepoForAntiSpoiler for testing
type MockMessageRepoForAntiSpoiler struct {
	chunks []int
}

func (m *MockMessageRepoForAntiSpoiler) Create(ctx context.Context, msg *repository.SentMessage) error {
	return nil
}

func (m *MockMessageRepoForAntiSpoiler) GetByUserAndBook(ctx context.Context, userID, bookID string, limit int) ([]*repository.SentMessage, error) {
	return nil, nil
}

func (m *MockMessageRepoForAntiSpoiler) GetChunksReadByUser(ctx context.Context, userID, bookID string) ([]int, error) {
	return m.chunks, nil
}

// MockChunkRepoForAntiSpoiler for testing FilterContext
type MockChunkRepoForAntiSpoiler struct {
	chunks []*repository.BookChunk
}

func (m *MockChunkRepoForAntiSpoiler) CreateBatch(ctx context.Context, chunks []*repository.BookChunk) error {
	return nil
}

func (m *MockChunkRepoForAntiSpoiler) GetByBookAndNumber(ctx context.Context, bookID string, chunkNumber int) (*repository.BookChunk, error) {
	return nil, nil
}

func (m *MockChunkRepoForAntiSpoiler) GetByBookAndNumbers(ctx context.Context, bookID string, chunkNumbers []int) ([]*repository.BookChunk, error) {
	// Return only chunks whose numbers match the request
	var result []*repository.BookChunk
	numSet := make(map[int]bool)
	for _, n := range chunkNumbers {
		numSet[n] = true
	}
	for _, c := range m.chunks {
		if numSet[c.ChunkNumber] {
			result = append(result, c)
		}
	}
	return result, nil
}

func (m *MockChunkRepoForAntiSpoiler) CountByBook(ctx context.Context, bookID string) (int, error) {
	return len(m.chunks), nil
}

func TestNewAntiSpoilerGuard(t *testing.T) {
	mockMsgRepo := &MockMessageRepoForAntiSpoiler{}
	mockChunkRepo := &MockChunkRepoForAntiSpoiler{}
	guard := NewAntiSpoilerGuard(mockMsgRepo, mockChunkRepo)

	assert.NotNil(t, guard)
}

func TestIsQuestionAboutFuture(t *testing.T) {
	mockMsgRepo := &MockMessageRepoForAntiSpoiler{}
	mockChunkRepo := &MockChunkRepoForAntiSpoiler{}
	guard := NewAntiSpoilerGuard(mockMsgRepo, mockChunkRepo)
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

func TestFilterContext(t *testing.T) {
	ctx := context.Background()

	allChunks := []*repository.BookChunk{
		{ID: "c1", BookID: "book1", ChunkNumber: 1, Text: "Chapter 1 content."},
		{ID: "c2", BookID: "book1", ChunkNumber: 2, Text: "Chapter 2 content."},
		{ID: "c3", BookID: "book1", ChunkNumber: 3, Text: "Chapter 3 content."},
	}

	tests := []struct {
		name       string
		chunksRead []int
		wantText   string
		wantEmpty  bool
	}{
		{
			name:       "no chunks read returns empty string",
			chunksRead: []int{},
			wantText:   "",
			wantEmpty:  true,
		},
		{
			name:       "single chunk read",
			chunksRead: []int{1},
			wantText:   "Chapter 1 content.",
			wantEmpty:  false,
		},
		{
			name:       "multiple chunks read in order",
			chunksRead: []int{1, 2},
			wantText:   "Chapter 1 content.\n\nChapter 2 content.",
			wantEmpty:  false,
		},
		{
			name:       "all chunks read",
			chunksRead: []int{1, 2, 3},
			wantText:   "Chapter 1 content.\n\nChapter 2 content.\n\nChapter 3 content.",
			wantEmpty:  false,
		},
		{
			name:       "non-contiguous chunks read",
			chunksRead: []int{1, 3},
			wantText:   "Chapter 1 content.\n\nChapter 3 content.",
			wantEmpty:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockMsgRepo := &MockMessageRepoForAntiSpoiler{chunks: tt.chunksRead}
			mockChunkRepo := &MockChunkRepoForAntiSpoiler{chunks: allChunks}
			guard := NewAntiSpoilerGuard(mockMsgRepo, mockChunkRepo)

			result, err := guard.FilterContext(ctx, "user1", "book1", "full book text ignored")
			assert.NoError(t, err)
			if tt.wantEmpty {
				assert.Empty(t, result)
			} else {
				assert.Equal(t, tt.wantText, result)
			}
		})
	}
}