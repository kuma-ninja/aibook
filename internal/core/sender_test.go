package core

import (
	"context"
	"fmt"
	"testing"

	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// SendNextChunk
// ---------------------------------------------------------------------------

func TestSendNextChunk_HappyPath(t *testing.T) {
	sender, mc, br, pr, mr := newTestSender(t)
	ctx := context.Background()

	// Setup: book and existing progress record
	br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", TotalChunks: 10}
	pr.Progresses["u1:b1"] = &repository.ReadingProgress{
		ID: "p1", UserID: "u1", BookID: "b1", CurrentChunk: 0,
	}

	err := sender.SendNextChunk(ctx, "u1", "b1", "chat1", "Chapter 1 text", 0)
	require.NoError(t, err)

	// Message was sent via messaging client
	require.Len(t, mc.SentMessages, 1)
	assert.Equal(t, "Chapter 1 text", mc.SentMessages[0].Text)

	// Message was recorded in message repo
	require.Len(t, mr.Messages, 1)
	assert.Equal(t, 0, mr.Messages[0].ChunkNumber)

	// Progress was updated
	progress := pr.Progresses["u1:b1"]
	assert.Equal(t, 1, progress.CurrentChunk)
	assert.False(t, progress.LastSentAt.IsZero(), "LastSentAt should be set")
	assert.Nil(t, progress.CompletedAt, "CompletedAt should be nil (book not finished)")
}

func TestSendNextChunk_SendError(t *testing.T) {
	sender, mc, _, _, mr := newTestSender(t)
	ctx := context.Background()

	mc.SendErr = fmt.Errorf("connection lost")

	err := sender.SendNextChunk(ctx, "u1", "b1", "chat1", "Chapter 1 text", 0)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to send message")

	// Message should NOT have been recorded after send failure
	assert.Empty(t, mr.Messages)
}

func TestSendNextChunk_MessageRecordError(t *testing.T) {
	sender, mc, br, pr, mr := newTestSender(t)
	ctx := context.Background()

	mr.CreateErr = fmt.Errorf("db error")
	br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", TotalChunks: 10}
	pr.Progresses["u1:b1"] = &repository.ReadingProgress{
		ID: "p1", UserID: "u1", BookID: "b1", CurrentChunk: 0,
	}

	err := sender.SendNextChunk(ctx, "u1", "b1", "chat1", "Chapter 1 text", 0)
	// Message record failure is non-fatal (sender.go line 55-58)
	require.NoError(t, err)

	// Send succeeded
	require.Len(t, mc.SentMessages, 1)

	// Progress was still updated
	progress := pr.Progresses["u1:b1"]
	assert.Equal(t, 1, progress.CurrentChunk)
}

func TestSendNextChunk_ProgressGetError(t *testing.T) {
	sender, _, br, pr, _ := newTestSender(t)
	ctx := context.Background()

	// Set up book for the increment call
	br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", TotalChunks: 10}
	
	// Mock IncrementChunk to fail
	pr.IncrementErr = fmt.Errorf("db error during increment")

	err := sender.SendNextChunk(ctx, "u1", "b1", "chat1", "Chapter 1 text", 0)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to update progress")
}

func TestSendNextChunk_BookCompleted(t *testing.T) {
	sender, mc, br, pr, mr := newTestSender(t)
	ctx := context.Background()

	// Setup: book with 10 chunks, user at chunk 9 (last chunk is index 9)
	br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", TotalChunks: 10}
	pr.Progresses["u1:b1"] = &repository.ReadingProgress{
		ID: "p1", UserID: "u1", BookID: "b1", CurrentChunk: 9,
	}

	// Send the final chunk (index 9)
	err := sender.SendNextChunk(ctx, "u1", "b1", "chat1", "Final chapter text", 9)
	require.NoError(t, err)

	// Message was sent
	require.Len(t, mc.SentMessages, 1)
	require.Len(t, mr.Messages, 1)

	// Progress was updated with completion
	progress := pr.Progresses["u1:b1"]
	assert.Equal(t, 10, progress.CurrentChunk, "CurrentChunk should be 10 (finished)")
	assert.False(t, progress.LastSentAt.IsZero(), "LastSentAt should be set")
	assert.NotNil(t, progress.CompletedAt, "CompletedAt should be set")
	assert.False(t, progress.CompletedAt.IsZero(), "CompletedAt should have a valid timestamp")
}

// ---------------------------------------------------------------------------
// StartReading
// ---------------------------------------------------------------------------

func TestStartReading_HappyPath(t *testing.T) {
	sender, _, _, pr, _ := newTestSender(t)
	ctx := context.Background()

	// Empty progresses — no existing session
	err := sender.StartReading(ctx, "u1", "b1")
	require.NoError(t, err)

	progress, ok := pr.Progresses["u1:b1"]
	require.True(t, ok, "progress record should exist")
	assert.Equal(t, "u1", progress.UserID)
	assert.Equal(t, "b1", progress.BookID)
	assert.Equal(t, 0, progress.CurrentChunk)
	assert.Equal(t, 1, progress.ReadingSpeed)
	assert.False(t, progress.IsPaused)
}

func TestStartReading_AlreadyExists(t *testing.T) {
	sender, _, _, pr, _ := newTestSender(t)
	ctx := context.Background()

	// Pre-add existing progress
	pr.Progresses["u1:b1"] = &repository.ReadingProgress{
		ID: "p1", UserID: "u1", BookID: "b1", CurrentChunk: 3,
	}

	err := sender.StartReading(ctx, "u1", "b1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

// ---------------------------------------------------------------------------
// PauseReading
// ---------------------------------------------------------------------------

func TestPauseReading_HappyPath(t *testing.T) {
	sender, _, _, pr, _ := newTestSender(t)
	ctx := context.Background()

	pr.Progresses["u1:b1"] = &repository.ReadingProgress{
		ID: "p1", UserID: "u1", BookID: "b1", IsPaused: false,
	}

	err := sender.PauseReading(ctx, "u1", "b1")
	require.NoError(t, err)
	assert.True(t, pr.Progresses["u1:b1"].IsPaused)
}

func TestPauseReading_NotFound(t *testing.T) {
	sender, _, _, pr, _ := newTestSender(t)
	ctx := context.Background()

	pr.GetErr = fmt.Errorf("not found")

	err := sender.PauseReading(ctx, "u1", "b1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

// ---------------------------------------------------------------------------
// ResumeReading
// ---------------------------------------------------------------------------

func TestResumeReading_HappyPath(t *testing.T) {
	sender, _, _, pr, _ := newTestSender(t)
	ctx := context.Background()

	pr.Progresses["u1:b1"] = &repository.ReadingProgress{
		ID: "p1", UserID: "u1", BookID: "b1", IsPaused: true,
	}

	err := sender.ResumeReading(ctx, "u1", "b1")
	require.NoError(t, err)
	assert.False(t, pr.Progresses["u1:b1"].IsPaused)
}

// ---------------------------------------------------------------------------
// SetReadingSpeed
// ---------------------------------------------------------------------------

func TestSetReadingSpeed_HappyPath(t *testing.T) {
	sender, _, _, pr, _ := newTestSender(t)
	ctx := context.Background()

	pr.Progresses["u1:b1"] = &repository.ReadingProgress{
		ID: "p1", UserID: "u1", BookID: "b1", ReadingSpeed: 1,
	}

	err := sender.SetReadingSpeed(ctx, "u1", "b1", 3)
	require.NoError(t, err)
	assert.Equal(t, 3, pr.Progresses["u1:b1"].ReadingSpeed)
}

func TestSetReadingSpeed_TooLow(t *testing.T) {
	sender, _, _, _, _ := newTestSender(t)
	ctx := context.Background()

	err := sender.SetReadingSpeed(ctx, "u1", "b1", 0)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "at least 1")
}

func TestSetReadingSpeed_TooHigh(t *testing.T) {
	sender, _, _, _, _ := newTestSender(t)
	ctx := context.Background()

	err := sender.SetReadingSpeed(ctx, "u1", "b1", 100)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "at most")
}

// ---------------------------------------------------------------------------
// PauseAllUserReadingsExcept
// ---------------------------------------------------------------------------

func TestPauseAllUserReadingsExcept(t *testing.T) {
	sender, _, _, pr, _ := newTestSender(t)
	ctx := context.Background()

	// Three active readings: b1, b2, b3
	b1 := &repository.ReadingProgress{ID: "p1", UserID: "u1", BookID: "b1", IsPaused: false}
	b2 := &repository.ReadingProgress{ID: "p2", UserID: "u1", BookID: "b2", IsPaused: false}
	b3 := &repository.ReadingProgress{ID: "p3", UserID: "u1", BookID: "b3", IsPaused: false}

	pr.Progresses["u1:b1"] = b1
	pr.Progresses["u1:b2"] = b2
	pr.Progresses["u1:b3"] = b3
	pr.ActiveByUser = []*repository.ReadingProgress{b1, b2, b3}

	pausedCount, err := sender.PauseAllUserReadingsExcept(ctx, "u1", "b2")
	require.NoError(t, err)
	assert.Equal(t, 2, pausedCount)

	// b1 and b3 should be paused, b2 should remain active
	assert.True(t, pr.Progresses["u1:b1"].IsPaused, "b1 should be paused")
	assert.False(t, pr.Progresses["u1:b2"].IsPaused, "b2 should remain active")
	assert.True(t, pr.Progresses["u1:b3"].IsPaused, "b3 should be paused")
}
