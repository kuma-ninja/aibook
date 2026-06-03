package repository

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIncrementChunk_Concurrent verifies that concurrent !next commands
// don't corrupt progress due to optimistic locking
func TestIncrementChunk_Concurrent(t *testing.T) {
	db := setupTestDatabase(t)
	defer func() { _ = db.Close() }()

	bookRepo := NewBookRepository(db)
	userRepo := NewUserRepository(db)
	progressRepo := NewProgressRepository(db)
	ctx := context.Background()

	// Create user first
	user := &User{
		ID:       "concurrent-user",
		ChatID:   "chat-concurrent",
		Platform: "discord",
		Username: "ConcurrentTester",
	}
	require.NoError(t, userRepo.Create(ctx, user))

	// Create book with 100 chunks
	book := &Book{
		ID:          "concurrent-book",
		Title:       "Concurrent Test Book",
		Author:      "Test Author",
		TotalChunks: 100,
	}
	require.NoError(t, bookRepo.Create(ctx, book))

	// Create initial progress
	progress := &ReadingProgress{
		UserID:       "concurrent-user",
		BookID:       book.ID,
		CurrentChunk: 0,
		ReadingSpeed: 1,
		IsPaused:     false,
	}
	require.NoError(t, progressRepo.Create(ctx, progress))

	// Simulate 10 concurrent !next commands: every caller has read the same
	// current state (chunk 0) and races to increment from it. The DB's
	// `WHERE current_chunk = 0` clause must let exactly one winner through.
	concurrency := 10
	var wg sync.WaitGroup
	successCount := 0
	var mu sync.Mutex
	errors := []error{}
	start := make(chan struct{})

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start

			_, err := progressRepo.IncrementChunk(ctx, "concurrent-user", book.ID, 0, book.TotalChunks)

			mu.Lock()
			if err == nil {
				successCount++
			} else {
				errors = append(errors, err)
			}
			mu.Unlock()
		}()
	}

	close(start)
	wg.Wait()

	// Only ONE goroutine should succeed (the one with expectedChunk=0)
	// All others should fail due to optimistic locking
	assert.Equal(t, 1, successCount, "Only one concurrent increment should succeed")
	assert.Equal(t, concurrency-1, len(errors), "All other increments should fail")

	// Verify final state
	finalProgress, err := progressRepo.GetByUserAndBook(ctx, "concurrent-user", book.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, finalProgress.CurrentChunk, "Progress should be incremented exactly once")
}

// TestIncrementChunk_Serial verifies that sequential increments work correctly
func TestIncrementChunk_Serial(t *testing.T) {
	db := setupTestDatabase(t)
	defer func() { _ = db.Close() }()

	bookRepo := NewBookRepository(db)
	userRepo := NewUserRepository(db)
	progressRepo := NewProgressRepository(db)
	ctx := context.Background()

	// Create user first
	user := &User{
		ID:       "serial-user",
		ChatID:   "chat-serial",
		Platform: "discord",
		Username: "SerialTester",
	}
	require.NoError(t, userRepo.Create(ctx, user))

	// Create book with 10 chunks
	book := &Book{
		ID:          "serial-book",
		Title:       "Serial Test Book",
		Author:      "Test Author",
		TotalChunks: 10,
	}
	require.NoError(t, bookRepo.Create(ctx, book))

	// Create initial progress
	progress := &ReadingProgress{
		UserID:       "serial-user",
		BookID:       book.ID,
		CurrentChunk: 0,
		ReadingSpeed: 1,
		IsPaused:     false,
	}
	require.NoError(t, progressRepo.Create(ctx, progress))

	// Sequentially increment 5 times
	for i := 0; i < 5; i++ {
		result, err := progressRepo.IncrementChunk(ctx, "serial-user", book.ID, i, book.TotalChunks)
		require.NoError(t, err)
		assert.Equal(t, i+1, result.CurrentChunk)
		assert.Nil(t, result.CompletedAt, "Not completed yet")
	}

	// Verify final state
	finalProgress, err := progressRepo.GetByUserAndBook(ctx, "serial-user", book.ID)
	require.NoError(t, err)
	assert.Equal(t, 5, finalProgress.CurrentChunk)
}

// TestIncrementChunk_Completion verifies completion is marked correctly
func TestIncrementChunk_Completion(t *testing.T) {
	db := setupTestDatabase(t)
	defer func() { _ = db.Close() }()

	bookRepo := NewBookRepository(db)
	userRepo := NewUserRepository(db)
	progressRepo := NewProgressRepository(db)
	ctx := context.Background()

	// Create user first
	user := &User{
		ID:       "completion-user",
		ChatID:   "chat-completion",
		Platform: "discord",
		Username: "CompletionTester",
	}
	require.NoError(t, userRepo.Create(ctx, user))

	// Create book with 3 chunks
	book := &Book{
		ID:          "completion-book",
		Title:       "Completion Test Book",
		Author:      "Test Author",
		TotalChunks: 3,
	}
	require.NoError(t, bookRepo.Create(ctx, book))

	// Create progress at chunk 2 (last chunk before completion)
	progress := &ReadingProgress{
		UserID:       "completion-user",
		BookID:       book.ID,
		CurrentChunk: 2,
		ReadingSpeed: 1,
		IsPaused:     false,
	}
	require.NoError(t, progressRepo.Create(ctx, progress))

	// Increment to chunk 3 (completion)
	result, err := progressRepo.IncrementChunk(ctx, "completion-user", book.ID, 2, book.TotalChunks)
	require.NoError(t, err)
	
	assert.Equal(t, 3, result.CurrentChunk)
	assert.NotNil(t, result.CompletedAt, "Should be marked as completed")
}

// TestIncrementChunk_OptimisticLockFailure verifies optimistic locking works
func TestIncrementChunk_OptimisticLockFailure(t *testing.T) {
	db := setupTestDatabase(t)
	defer func() { _ = db.Close() }()

	bookRepo := NewBookRepository(db)
	userRepo := NewUserRepository(db)
	progressRepo := NewProgressRepository(db)
	ctx := context.Background()

	// Create user first
	user := &User{
		ID:       "lock-user",
		ChatID:   "chat-lock",
		Platform: "discord",
		Username: "LockTester",
	}
	require.NoError(t, userRepo.Create(ctx, user))

	// Create book
	book := &Book{
		ID:          "lock-book",
		Title:       "Lock Test Book",
		Author:      "Test Author",
		TotalChunks: 10,
	}
	require.NoError(t, bookRepo.Create(ctx, book))

	// Create progress at chunk 5
	progress := &ReadingProgress{
		UserID:       "lock-user",
		BookID:       book.ID,
		CurrentChunk: 5,
		ReadingSpeed: 1,
		IsPaused:     false,
	}
	require.NoError(t, progressRepo.Create(ctx, progress))

	// Try to increment with wrong expected chunk (3 instead of 5)
	_, err := progressRepo.IncrementChunk(ctx, "lock-user", book.ID, 3, book.TotalChunks)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "chunk mismatch")

	// Verify progress wasn't changed
	finalProgress, err := progressRepo.GetByUserAndBook(ctx, "lock-user", book.ID)
	require.NoError(t, err)
	assert.Equal(t, 5, finalProgress.CurrentChunk, "Progress should be unchanged")
}
