package repository

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupChunkTestDB(t *testing.T) (*PostgresChunkRepository, *PostgresBookRepository) {
	db := setupTestDatabase(t)
	return NewChunkRepository(db), NewBookRepository(db)
}

func createTestBook(t *testing.T, bookRepo *PostgresBookRepository) *Book {
	book := &Book{Title: "Test Book", Author: "Author", TotalChunks: 3}
	require.NoError(t, bookRepo.Create(context.Background(), book))
	return book
}

func createTestChunks(t *testing.T, chunkRepo *PostgresChunkRepository, bookID string, count int) []*BookChunk {
	chunks := make([]*BookChunk, count)
	for i := 0; i < count; i++ {
		chunks[i] = &BookChunk{
			BookID:      bookID,
			ChunkNumber: i,
			Text:        fmt.Sprintf("Chunk %d text content", i),
		}
	}
	require.NoError(t, chunkRepo.CreateBatch(context.Background(), chunks))
	return chunks
}

func TestChunkRepository_CreateBatch(t *testing.T) {
	chunkRepo, bookRepo := setupChunkTestDB(t)
	ctx := context.Background()

	book := createTestBook(t, bookRepo)
	chunks := []*BookChunk{
		{BookID: book.ID, ChunkNumber: 0, Text: "Chapter 1"},
		{BookID: book.ID, ChunkNumber: 1, Text: "Chapter 2"},
		{BookID: book.ID, ChunkNumber: 2, Text: "Chapter 3"},
	}

	err := chunkRepo.CreateBatch(ctx, chunks)
	require.NoError(t, err)

	count, err := chunkRepo.CountByBook(ctx, book.ID)
	require.NoError(t, err)
	assert.Equal(t, 3, count)
}

func TestChunkRepository_CreateBatch_OnConflict(t *testing.T) {
	chunkRepo, bookRepo := setupChunkTestDB(t)
	ctx := context.Background()

	book := createTestBook(t, bookRepo)
	chunks := []*BookChunk{
		{BookID: book.ID, ChunkNumber: 0, Text: "Chapter 1"},
		{BookID: book.ID, ChunkNumber: 1, Text: "Chapter 2"},
		{BookID: book.ID, ChunkNumber: 2, Text: "Chapter 3"},
	}

	// First insert
	require.NoError(t, chunkRepo.CreateBatch(ctx, chunks))

	// Second insert — ON CONFLICT DO NOTHING should not error
	dupChunks := []*BookChunk{
		{BookID: book.ID, ChunkNumber: 0, Text: "Duplicate Chapter 1"},
		{BookID: book.ID, ChunkNumber: 1, Text: "Duplicate Chapter 2"},
		{BookID: book.ID, ChunkNumber: 2, Text: "Duplicate Chapter 3"},
	}
	err := chunkRepo.CreateBatch(ctx, dupChunks)
	require.NoError(t, err)

	// Count should still be 3 (ON CONFLICT DO NOTHING)
	count, err := chunkRepo.CountByBook(ctx, book.ID)
	require.NoError(t, err)
	assert.Equal(t, 3, count)
}

func TestChunkRepository_GetByBookAndNumber(t *testing.T) {
	chunkRepo, bookRepo := setupChunkTestDB(t)
	ctx := context.Background()

	book := createTestBook(t, bookRepo)
	createTestChunks(t, chunkRepo, book.ID, 3)

	chunk, err := chunkRepo.GetByBookAndNumber(ctx, book.ID, 1)
	require.NoError(t, err)
	assert.Equal(t, 1, chunk.ChunkNumber)
	assert.Equal(t, book.ID, chunk.BookID)
	assert.Equal(t, "Chunk 1 text content", chunk.Text)
}

func TestChunkRepository_GetByBookAndNumber_NotFound(t *testing.T) {
	chunkRepo, bookRepo := setupChunkTestDB(t)
	ctx := context.Background()

	book := createTestBook(t, bookRepo)

	_, err := chunkRepo.GetByBookAndNumber(ctx, book.ID, 99)
	assert.Error(t, err)
}

func TestChunkRepository_GetByBookAndNumbers(t *testing.T) {
	chunkRepo, bookRepo := setupChunkTestDB(t)
	ctx := context.Background()

	book := createTestBook(t, bookRepo)
	createTestChunks(t, chunkRepo, book.ID, 3)

	chunks, err := chunkRepo.GetByBookAndNumbers(ctx, book.ID, []int{0, 2})
	require.NoError(t, err)
	assert.Len(t, chunks, 2)
	// Should be ordered by chunk_number ASC
	assert.Equal(t, 0, chunks[0].ChunkNumber)
	assert.Equal(t, 2, chunks[1].ChunkNumber)
}

func TestChunkRepository_CountByBook(t *testing.T) {
	chunkRepo, bookRepo := setupChunkTestDB(t)
	ctx := context.Background()

	book := createTestBook(t, bookRepo)
	createTestChunks(t, chunkRepo, book.ID, 3)

	count, err := chunkRepo.CountByBook(ctx, book.ID)
	require.NoError(t, err)
	assert.Equal(t, 3, count)
}

func TestChunkRepository_CountByBook_Empty(t *testing.T) {
	chunkRepo, bookRepo := setupChunkTestDB(t)
	ctx := context.Background()

	book := createTestBook(t, bookRepo)

	count, err := chunkRepo.CountByBook(ctx, book.ID)
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}
