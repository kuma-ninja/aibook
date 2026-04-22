package repository

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupMessageTestDB(t *testing.T) (*PostgresMessageRepository, *PostgresUserRepository, *PostgresBookRepository) {
	db := setupTestDatabase(t)
	return NewMessageRepository(db), NewUserRepository(db), NewBookRepository(db)
}

func createTestUserAndBook(t *testing.T, userRepo *PostgresUserRepository, bookRepo *PostgresBookRepository) (*User, *Book) {
	ctx := context.Background()
	user := &User{ChatID: "msg-test-chat", Platform: "discord", Username: "MsgTestUser"}
	require.NoError(t, userRepo.Create(ctx, user))
	book := &Book{Title: "Msg Test Book", Author: "Author", TotalChunks: 10}
	require.NoError(t, bookRepo.Create(ctx, book))
	return user, book
}

func TestMessageRepository_Create(t *testing.T) {
	msgRepo, userRepo, bookRepo := setupMessageTestDB(t)
	ctx := context.Background()

	user, book := createTestUserAndBook(t, userRepo, bookRepo)

	msg := &SentMessage{
		UserID:      user.ID,
		BookID:      book.ID,
		ChunkNumber: 0,
		MessageText: "Chapter 1",
	}

	err := msgRepo.Create(ctx, msg)
	require.NoError(t, err)
	assert.NotEmpty(t, msg.ID)
	assert.NotZero(t, msg.SentAt)
}

func TestMessageRepository_GetByUserAndBook(t *testing.T) {
	msgRepo, userRepo, bookRepo := setupMessageTestDB(t)
	ctx := context.Background()

	user, book := createTestUserAndBook(t, userRepo, bookRepo)

	// Create 3 messages for different chunks
	for i := 0; i < 3; i++ {
		msg := &SentMessage{
			UserID:      user.ID,
			BookID:      book.ID,
			ChunkNumber: i,
			MessageText: "Content of chunk",
		}
		require.NoError(t, msgRepo.Create(ctx, msg))
	}

	messages, err := msgRepo.GetByUserAndBook(ctx, user.ID, book.ID, 10)
	require.NoError(t, err)
	assert.Len(t, messages, 3)
	// Implementation orders by chunk_number DESC
	assert.Equal(t, 2, messages[0].ChunkNumber)
	assert.Equal(t, 1, messages[1].ChunkNumber)
	assert.Equal(t, 0, messages[2].ChunkNumber)
}

func TestMessageRepository_GetByUserAndBook_WithLimit(t *testing.T) {
	msgRepo, userRepo, bookRepo := setupMessageTestDB(t)
	ctx := context.Background()

	user, book := createTestUserAndBook(t, userRepo, bookRepo)

	// Create 5 messages
	for i := 0; i < 5; i++ {
		msg := &SentMessage{
			UserID:      user.ID,
			BookID:      book.ID,
			ChunkNumber: i,
			MessageText: "Content",
		}
		require.NoError(t, msgRepo.Create(ctx, msg))
	}

	messages, err := msgRepo.GetByUserAndBook(ctx, user.ID, book.ID, 2)
	require.NoError(t, err)
	assert.Len(t, messages, 2)
}

func TestMessageRepository_GetChunksReadByUser(t *testing.T) {
	msgRepo, userRepo, bookRepo := setupMessageTestDB(t)
	ctx := context.Background()

	user, book := createTestUserAndBook(t, userRepo, bookRepo)

	// Create messages for chunks 0, 1, 2 — send chunk 1 twice to test dedup
	for _, chunkNum := range []int{0, 1, 1, 2} {
		msg := &SentMessage{
			UserID:      user.ID,
			BookID:      book.ID,
			ChunkNumber: chunkNum,
			MessageText: "Content",
		}
		require.NoError(t, msgRepo.Create(ctx, msg))
	}

	chunks, err := msgRepo.GetChunksReadByUser(ctx, user.ID, book.ID)
	require.NoError(t, err)
	// Should return distinct, ordered ASC: [0, 1, 2]
	assert.Equal(t, []int{0, 1, 2}, chunks)
}

func TestMessageRepository_GetChunksReadByUser_NoMessages(t *testing.T) {
	msgRepo, userRepo, bookRepo := setupMessageTestDB(t)
	ctx := context.Background()

	user, book := createTestUserAndBook(t, userRepo, bookRepo)

	chunks, err := msgRepo.GetChunksReadByUser(ctx, user.ID, book.ID)
	require.NoError(t, err)
	assert.Empty(t, chunks)
}
