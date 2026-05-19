package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockProgressRepoForContext for testing the new ContextBuilder
type MockProgressRepoForContext struct {
	progress *repository.ReadingProgress
	err      error
}

func (m *MockProgressRepoForContext) Create(ctx context.Context, progress *repository.ReadingProgress) error {
	return nil
}
func (m *MockProgressRepoForContext) GetByUserAndBook(ctx context.Context, userID, bookID string) (*repository.ReadingProgress, error) {
	return m.progress, m.err
}
func (m *MockProgressRepoForContext) Update(ctx context.Context, progress *repository.ReadingProgress) error {
	return nil
}
func (m *MockProgressRepoForContext) GetActiveReadings(ctx context.Context) ([]*repository.ReadingProgress, error) {
	return nil, nil
}
func (m *MockProgressRepoForContext) GetActiveReadingsByUser(ctx context.Context, userID string) ([]*repository.ReadingProgress, error) {
	return nil, nil
}
func (m *MockProgressRepoForContext) GetPausedReadingsByUser(ctx context.Context, userID string) ([]*repository.ReadingProgress, error) {
	return nil, nil
}
func (m *MockProgressRepoForContext) Delete(ctx context.Context, id string) error {
	return nil
}
func (m *MockProgressRepoForContext) IncrementChunk(ctx context.Context, userID, bookID string, expectedChunk int, totalChunks int) (*repository.ReadingProgress, error) {
	return nil, nil
}

// MockChunkRepoForContext for testing the new ContextBuilder
type MockChunkRepoForContext struct {
	chunks []*repository.BookChunk
}

func (m *MockChunkRepoForContext) CreateBatch(ctx context.Context, chunks []*repository.BookChunk) error {
	return nil
}
func (m *MockChunkRepoForContext) GetByBookAndNumber(ctx context.Context, bookID string, chunkNumber int) (*repository.BookChunk, error) {
	return nil, nil
}
func (m *MockChunkRepoForContext) GetByBookAndNumbers(ctx context.Context, bookID string, chunkNumbers []int) ([]*repository.BookChunk, error) {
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
func (m *MockChunkRepoForContext) CountByBook(ctx context.Context, bookID string) (int, error) {
	return len(m.chunks), nil
}

func TestNewContextBuilder(t *testing.T) {
	mockProgress := &MockProgressRepoForContext{}
	mockChunk := &MockChunkRepoForContext{}

	builder := NewContextBuilder(mockProgress, mockChunk, 50)
	assert.NotNil(t, builder)
}

func TestBuildContext_NoProgress(t *testing.T) {
	mockProgress := &MockProgressRepoForContext{
		progress: nil,
		err:      fmt.Errorf("not found"),
	}
	mockChunk := &MockChunkRepoForContext{}
	builder := NewContextBuilder(mockProgress, mockChunk, 50)

	ctx := context.Background()
	content, err := builder.BuildContext(ctx, "user-1", "book-1")

	require.NoError(t, err)
	assert.Empty(t, content)
}

func TestBuildContext_ChunkZero(t *testing.T) {
	mockProgress := &MockProgressRepoForContext{
		progress: &repository.ReadingProgress{
			ID:           "rp-1",
			UserID:       "user-1",
			BookID:       "book-1",
			CurrentChunk: 0,
			LastSentAt:   time.Now(),
		},
	}
	mockChunk := &MockChunkRepoForContext{}
	builder := NewContextBuilder(mockProgress, mockChunk, 50)

	ctx := context.Background()
	content, err := builder.BuildContext(ctx, "user-1", "book-1")

	require.NoError(t, err)
	assert.Empty(t, content)
}

func TestBuildContext_SmallPosition(t *testing.T) {
	// currentChunk=3, windowSize=50 → should fetch chunks [0,1,2]
	mockProgress := &MockProgressRepoForContext{
		progress: &repository.ReadingProgress{
			ID:           "rp-1",
			UserID:       "user-1",
			BookID:       "book-1",
			CurrentChunk: 3,
			LastSentAt:   time.Now(),
		},
	}
	// Mock has chunks 0-9
	var allChunks []*repository.BookChunk
	for i := 0; i < 10; i++ {
		allChunks = append(allChunks, &repository.BookChunk{
			ID:          fmt.Sprintf("chunk-%d", i),
			BookID:      "book-1",
			ChunkNumber: i,
			Text:        fmt.Sprintf("Chunk %d text.", i),
		})
	}
	mockChunk := &MockChunkRepoForContext{chunks: allChunks}
	builder := NewContextBuilder(mockProgress, mockChunk, 50)

	ctx := context.Background()
	content, err := builder.BuildContext(ctx, "user-1", "book-1")

	require.NoError(t, err)
	assert.Contains(t, content, "Chunk 0 text.")
	assert.Contains(t, content, "Chunk 1 text.")
	assert.Contains(t, content, "Chunk 2 text.")
	assert.NotContains(t, content, "Chunk 3 text.")
}

func TestBuildContext_SlidingWindow(t *testing.T) {
	// currentChunk=100, windowSize=50 → should fetch chunks [50..99]
	mockProgress := &MockProgressRepoForContext{
		progress: &repository.ReadingProgress{
			ID:           "rp-1",
			UserID:       "user-1",
			BookID:       "book-1",
			CurrentChunk: 100,
			LastSentAt:   time.Now(),
		},
	}
	// Mock has chunks 0-150
	var allChunks []*repository.BookChunk
	for i := 0; i <= 150; i++ {
		allChunks = append(allChunks, &repository.BookChunk{
			ID:          fmt.Sprintf("chunk-%d", i),
			BookID:      "book-1",
			ChunkNumber: i,
			Text:        fmt.Sprintf("Chunk %d text.", i),
		})
	}
	mockChunk := &MockChunkRepoForContext{chunks: allChunks}
	builder := NewContextBuilder(mockProgress, mockChunk, 50)

	ctx := context.Background()
	content, err := builder.BuildContext(ctx, "user-1", "book-1")

	require.NoError(t, err)
	// Should include chunks 50-99
	assert.Contains(t, content, "Chunk 50 text.")
	assert.Contains(t, content, "Chunk 99 text.")
	// Should NOT include chunks outside the window
	assert.NotContains(t, content, "Chunk 49 text.")
	assert.NotContains(t, content, "Chunk 100 text.")
}

func TestBuildContext_ExactWindow(t *testing.T) {
	// currentChunk=5, windowSize=5 → should fetch chunks [0,1,2,3,4]
	mockProgress := &MockProgressRepoForContext{
		progress: &repository.ReadingProgress{
			ID:           "rp-1",
			UserID:       "user-1",
			BookID:       "book-1",
			CurrentChunk: 5,
			LastSentAt:   time.Now(),
		},
	}
	var allChunks []*repository.BookChunk
	for i := 0; i < 10; i++ {
		allChunks = append(allChunks, &repository.BookChunk{
			ID:          fmt.Sprintf("chunk-%d", i),
			BookID:      "book-1",
			ChunkNumber: i,
			Text:        fmt.Sprintf("Chunk %d text.", i),
		})
	}
	mockChunk := &MockChunkRepoForContext{chunks: allChunks}
	builder := NewContextBuilder(mockProgress, mockChunk, 5)

	ctx := context.Background()
	content, err := builder.BuildContext(ctx, "user-1", "book-1")

	require.NoError(t, err)
	assert.Contains(t, content, "Chunk 0 text.")
	assert.Contains(t, content, "Chunk 4 text.")
	assert.NotContains(t, content, "Chunk 5 text.")
	// Verify concatenation with separator
	expected := "Chunk 0 text.\n\nChunk 1 text.\n\nChunk 2 text.\n\nChunk 3 text.\n\nChunk 4 text."
	assert.Equal(t, expected, content)
}
