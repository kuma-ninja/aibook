package repository

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupProgressTestDB(t *testing.T) (*PostgresProgressRepository, *PostgresUserRepository, *PostgresBookRepository) {
	db := setupTestDatabase(t)
	return NewProgressRepository(db), NewUserRepository(db), NewBookRepository(db)
}

func createProgressUserAndBook(t *testing.T, userRepo *PostgresUserRepository, bookRepo *PostgresBookRepository, chatID string) (*User, *Book) {
	ctx := context.Background()
	user := &User{ChatID: chatID, Platform: "discord", Username: "ProgressUser"}
	require.NoError(t, userRepo.Create(ctx, user))
	book := &Book{Title: "Progress Test Book", Author: "Author", TotalChunks: 20}
	require.NoError(t, bookRepo.Create(ctx, book))
	return user, book
}

func TestProgressRepository_Create(t *testing.T) {
	progressRepo, userRepo, bookRepo := setupProgressTestDB(t)
	ctx := context.Background()

	user, book := createProgressUserAndBook(t, userRepo, bookRepo, "prog-create-chat")

	progress := &ReadingProgress{
		UserID:       user.ID,
		BookID:       book.ID,
		CurrentChunk: 0,
		ReadingSpeed: 1,
		IsPaused:     false,
	}

	err := progressRepo.Create(ctx, progress)
	require.NoError(t, err)
	assert.NotEmpty(t, progress.ID)
}

func TestProgressRepository_GetByUserAndBook(t *testing.T) {
	progressRepo, userRepo, bookRepo := setupProgressTestDB(t)
	ctx := context.Background()

	user, book := createProgressUserAndBook(t, userRepo, bookRepo, "prog-get-chat")

	progress := &ReadingProgress{
		UserID:       user.ID,
		BookID:       book.ID,
		CurrentChunk: 3,
		ReadingSpeed: 2,
		IsPaused:     false,
	}
	require.NoError(t, progressRepo.Create(ctx, progress))

	retrieved, err := progressRepo.GetByUserAndBook(ctx, user.ID, book.ID)
	require.NoError(t, err)
	assert.Equal(t, user.ID, retrieved.UserID)
	assert.Equal(t, book.ID, retrieved.BookID)
	assert.Equal(t, 3, retrieved.CurrentChunk)
}

func TestProgressRepository_GetByUserAndBook_NotFound(t *testing.T) {
	progressRepo, _, _ := setupProgressTestDB(t)
	ctx := context.Background()

	_, err := progressRepo.GetByUserAndBook(ctx, "nonexistent-user", "nonexistent-book")
	assert.Error(t, err)
}

func TestProgressRepository_Update(t *testing.T) {
	progressRepo, userRepo, bookRepo := setupProgressTestDB(t)
	ctx := context.Background()

	user, book := createProgressUserAndBook(t, userRepo, bookRepo, "prog-update-chat")

	progress := &ReadingProgress{
		UserID:       user.ID,
		BookID:       book.ID,
		CurrentChunk: 0,
		ReadingSpeed: 1,
		IsPaused:     false,
	}
	require.NoError(t, progressRepo.Create(ctx, progress))

	progress.CurrentChunk = 5
	progress.IsPaused = true
	err := progressRepo.Update(ctx, progress)
	require.NoError(t, err)

	retrieved, err := progressRepo.GetByUserAndBook(ctx, user.ID, book.ID)
	require.NoError(t, err)
	assert.Equal(t, 5, retrieved.CurrentChunk)
	assert.True(t, retrieved.IsPaused)
}

func TestProgressRepository_GetActiveReadingsByUser(t *testing.T) {
	progressRepo, userRepo, bookRepo := setupProgressTestDB(t)
	ctx := context.Background()

	user, book1 := createProgressUserAndBook(t, userRepo, bookRepo, "prog-active-chat")

	// Create second book for the same user
	book2 := &Book{Title: "Second Book", Author: "Author2", TotalChunks: 15}
	require.NoError(t, bookRepo.Create(ctx, book2))

	// Active reading (not paused, not completed)
	activeProgress := &ReadingProgress{
		UserID:       user.ID,
		BookID:       book1.ID,
		CurrentChunk: 2,
		ReadingSpeed: 1,
		IsPaused:     false,
	}
	require.NoError(t, progressRepo.Create(ctx, activeProgress))

	// Paused reading
	pausedProgress := &ReadingProgress{
		UserID:       user.ID,
		BookID:       book2.ID,
		CurrentChunk: 5,
		ReadingSpeed: 1,
		IsPaused:     true,
	}
	require.NoError(t, progressRepo.Create(ctx, pausedProgress))

	active, err := progressRepo.GetActiveReadingsByUser(ctx, user.ID)
	require.NoError(t, err)
	assert.Len(t, active, 1)
	assert.Equal(t, book1.ID, active[0].BookID)
}

func TestProgressRepository_GetPausedReadingsByUser(t *testing.T) {
	progressRepo, userRepo, bookRepo := setupProgressTestDB(t)
	ctx := context.Background()

	user, book1 := createProgressUserAndBook(t, userRepo, bookRepo, "prog-paused-chat")

	book2 := &Book{Title: "Second Book", Author: "Author2", TotalChunks: 15}
	require.NoError(t, bookRepo.Create(ctx, book2))

	// Active reading
	activeProgress := &ReadingProgress{
		UserID:       user.ID,
		BookID:       book1.ID,
		CurrentChunk: 2,
		ReadingSpeed: 1,
		IsPaused:     false,
	}
	require.NoError(t, progressRepo.Create(ctx, activeProgress))

	// Paused reading
	pausedProgress := &ReadingProgress{
		UserID:       user.ID,
		BookID:       book2.ID,
		CurrentChunk: 5,
		ReadingSpeed: 1,
		IsPaused:     true,
	}
	require.NoError(t, progressRepo.Create(ctx, pausedProgress))

	paused, err := progressRepo.GetPausedReadingsByUser(ctx, user.ID)
	require.NoError(t, err)
	assert.Len(t, paused, 1)
	assert.Equal(t, book2.ID, paused[0].BookID)
}

func TestProgressRepository_GetActiveReadingsByUser_ExcludesCompleted(t *testing.T) {
	progressRepo, userRepo, bookRepo := setupProgressTestDB(t)
	ctx := context.Background()

	user, book := createProgressUserAndBook(t, userRepo, bookRepo, "prog-completed-chat")

	now := time.Now()
	completedProgress := &ReadingProgress{
		UserID:       user.ID,
		BookID:       book.ID,
		CurrentChunk: 20,
		ReadingSpeed: 1,
		IsPaused:     false,
		CompletedAt:  &now,
	}
	require.NoError(t, progressRepo.Create(ctx, completedProgress))

	// Completed readings should NOT appear in active
	active, err := progressRepo.GetActiveReadingsByUser(ctx, user.ID)
	require.NoError(t, err)
	assert.Len(t, active, 0)
}

func TestProgressRepository_Delete(t *testing.T) {
	progressRepo, userRepo, bookRepo := setupProgressTestDB(t)
	ctx := context.Background()

	user, book := createProgressUserAndBook(t, userRepo, bookRepo, "prog-delete-chat")

	progress := &ReadingProgress{
		UserID:       user.ID,
		BookID:       book.ID,
		CurrentChunk: 0,
		ReadingSpeed: 1,
		IsPaused:     false,
	}
	require.NoError(t, progressRepo.Create(ctx, progress))

	err := progressRepo.Delete(ctx, progress.ID)
	require.NoError(t, err)

	_, err = progressRepo.GetByUserAndBook(ctx, user.ID, book.ID)
	assert.Error(t, err)
}
