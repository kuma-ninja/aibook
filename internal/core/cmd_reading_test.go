package core

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// cmdStartReading
// ---------------------------------------------------------------------------

func TestCmdStartReading_NoBookID(t *testing.T) {
	orch, mc, ur, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()
	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	ur.Users[user.ID] = user

	orch.cmdStartReading(ctx, user, "chat1", []string{"start"})

	require.NotEmpty(t, mc.SentMessages)
	assert.Contains(t, mc.SentMessages[0].Text, "Usage")
	assert.Contains(t, mc.SentMessages[0].Text, "!start <book-id>")
}

func TestCmdStartReading_BookNotFound(t *testing.T) {
	orch, mc, ur, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()
	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	ur.Users[user.ID] = user

	// br.Books is empty, so GetBook will fail
	orch.cmdStartReading(ctx, user, "chat1", []string{"start", "nonexistent"})

	require.NotEmpty(t, mc.SentMessages)
	assert.Contains(t, mc.SentMessages[0].Text, "Book not found")
}

func TestCmdStartReading_NewSession(t *testing.T) {
	orch, mc, ur, br, pr, cr := newTestOrchestrator(t)
	ctx := context.Background()
	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	ur.Users[user.ID] = user

	// Add book and chunk
	br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", Author: "Author", TotalChunks: 5}
	cr.Chunks["b1:0"] = &repository.BookChunk{ID: "c1", BookID: "b1", ChunkNumber: 0, Text: "Chapter 1"}

	orch.cmdStartReading(ctx, user, "chat1", []string{"start", "b1"})

	// Verify messages were sent
	require.True(t, len(mc.SentMessages) >= 1, "expected at least one sent message")

	// Check that "Started Reading" and "Test Book" appear somewhere in the messages
	allText := joinMessages(mc.SentMessages)
	assert.Contains(t, allText, "Started Reading")
	assert.Contains(t, allText, "Test Book")
	assert.Contains(t, allText, "Chapter 1")

	// Progress was created
	_, exists := pr.Progresses["u1:b1"]
	assert.True(t, exists, "progress should be created for user+book")
}

func TestCmdStartReading_ResumePaused(t *testing.T) {
	orch, mc, ur, br, pr, _ := newTestOrchestrator(t)
	ctx := context.Background()
	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	ur.Users[user.ID] = user

	br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", Author: "Author", TotalChunks: 10}
	pr.Progresses["u1:b1"] = &repository.ReadingProgress{
		ID: "p1", UserID: "u1", BookID: "b1",
		CurrentChunk: 3, IsPaused: true, ReadingSpeed: 1,
	}

	orch.cmdStartReading(ctx, user, "chat1", []string{"start", "b1"})

	require.NotEmpty(t, mc.SentMessages)
	allText := joinMessages(mc.SentMessages)
	assert.Contains(t, allText, "Resumed")
}

func TestCmdStartReading_AlreadyActive(t *testing.T) {
	orch, mc, ur, br, pr, _ := newTestOrchestrator(t)
	ctx := context.Background()
	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	ur.Users[user.ID] = user

	br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", Author: "Author", TotalChunks: 10}
	pr.Progresses["u1:b1"] = &repository.ReadingProgress{
		ID: "p1", UserID: "u1", BookID: "b1",
		CurrentChunk: 3, IsPaused: false, ReadingSpeed: 1,
	}

	orch.cmdStartReading(ctx, user, "chat1", []string{"start", "b1"})

	require.NotEmpty(t, mc.SentMessages)
	allText := joinMessages(mc.SentMessages)
	assert.Contains(t, allText, "already reading")
}

// ---------------------------------------------------------------------------
// cmdNextChunk
// ---------------------------------------------------------------------------

func TestCmdNextChunk_NoActiveReading(t *testing.T) {
	orch, mc, ur, _, pr, _ := newTestOrchestrator(t)
	ctx := context.Background()
	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	ur.Users[user.ID] = user

	pr.ActiveByUser = nil

	orch.cmdNextChunk(ctx, user, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	assert.Contains(t, mc.SentMessages[0].Text, "not currently reading")
}

func TestCmdNextChunk_BookFinished(t *testing.T) {
	orch, mc, ur, br, pr, _ := newTestOrchestrator(t)
	ctx := context.Background()
	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	ur.Users[user.ID] = user

	br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", Author: "Author", TotalChunks: 5}
	pr.ActiveByUser = []*repository.ReadingProgress{
		{ID: "p1", UserID: "u1", BookID: "b1", CurrentChunk: 5, ReadingSpeed: 1},
	}

	orch.cmdNextChunk(ctx, user, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	allText := joinMessages(mc.SentMessages)
	assert.Contains(t, allText, "Congratulations")
	assert.Contains(t, allText, "finished")
}

func TestCmdNextChunk_SingleChunk(t *testing.T) {
	orch, mc, ur, br, pr, cr := newTestOrchestrator(t)
	ctx := context.Background()
	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	ur.Users[user.ID] = user

	br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", Author: "Author", TotalChunks: 5}
	pr.ActiveByUser = []*repository.ReadingProgress{
		{ID: "p1", UserID: "u1", BookID: "b1", CurrentChunk: 0, ReadingSpeed: 1},
	}
	// Also add progress to Progresses map so SendNextChunk can look it up
	pr.Progresses["u1:b1"] = &repository.ReadingProgress{
		ID: "p1", UserID: "u1", BookID: "b1", CurrentChunk: 0, ReadingSpeed: 1,
	}
	cr.Chunks["b1:0"] = &repository.BookChunk{ID: "c1", BookID: "b1", ChunkNumber: 0, Text: "Content"}

	orch.cmdNextChunk(ctx, user, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	allText := joinMessages(mc.SentMessages)
	assert.Contains(t, allText, "Content")
}

func TestCmdNextChunk_MultiSpeed(t *testing.T) {
	orch, mc, ur, br, pr, cr := newTestOrchestrator(t)
	ctx := context.Background()
	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	ur.Users[user.ID] = user

	br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", Author: "Author", TotalChunks: 5}
	pr.ActiveByUser = []*repository.ReadingProgress{
		{ID: "p1", UserID: "u1", BookID: "b1", CurrentChunk: 0, ReadingSpeed: 2},
	}
	pr.Progresses["u1:b1"] = &repository.ReadingProgress{
		ID: "p1", UserID: "u1", BookID: "b1", CurrentChunk: 0, ReadingSpeed: 2,
	}
	cr.Chunks["b1:0"] = &repository.BookChunk{ID: "c1", BookID: "b1", ChunkNumber: 0, Text: "First chunk"}
	cr.Chunks["b1:1"] = &repository.BookChunk{ID: "c2", BookID: "b1", ChunkNumber: 1, Text: "Second chunk"}

	orch.cmdNextChunk(ctx, user, "chat1")

	// First chunk is sent synchronously. Wait for goroutine to complete (2s delay + margin).
	time.Sleep(4 * time.Second)

	require.True(t, len(mc.SentMessages) >= 3,
		"expected at least 3 messages (first chunk + 'sending more' + second chunk), got %d", len(mc.SentMessages))

	allText := joinMessages(mc.SentMessages)
	assert.Contains(t, allText, "First chunk")
	assert.Contains(t, allText, "Sending")
	assert.Contains(t, allText, "Second chunk")
}

// ---------------------------------------------------------------------------
// cmdPauseReading
// ---------------------------------------------------------------------------

func TestCmdPauseReading_NoActive(t *testing.T) {
	orch, mc, ur, _, pr, _ := newTestOrchestrator(t)
	ctx := context.Background()
	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	ur.Users[user.ID] = user

	pr.ActiveByUser = nil

	orch.cmdPauseReading(ctx, user, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	assert.Contains(t, mc.SentMessages[0].Text, "not currently reading")
}

func TestCmdPauseReading_Success(t *testing.T) {
	orch, mc, ur, br, pr, _ := newTestOrchestrator(t)
	ctx := context.Background()
	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	ur.Users[user.ID] = user

	br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", Author: "Author", TotalChunks: 10}
	pr.ActiveByUser = []*repository.ReadingProgress{
		{ID: "p1", UserID: "u1", BookID: "b1", CurrentChunk: 3},
	}
	// PauseReading needs GetByUserAndBook
	pr.Progresses["u1:b1"] = &repository.ReadingProgress{
		ID: "p1", UserID: "u1", BookID: "b1", CurrentChunk: 3, IsPaused: false,
	}

	orch.cmdPauseReading(ctx, user, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	allText := joinMessages(mc.SentMessages)
	assert.Contains(t, allText, "Paused")
}

// ---------------------------------------------------------------------------
// cmdResumeReading
// ---------------------------------------------------------------------------

func TestCmdResumeReading_NoPaused(t *testing.T) {
	orch, mc, ur, _, pr, _ := newTestOrchestrator(t)
	ctx := context.Background()
	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	ur.Users[user.ID] = user

	pr.PausedByUser = nil

	orch.cmdResumeReading(ctx, user, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	assert.Contains(t, mc.SentMessages[0].Text, "don't have any paused")
}

func TestCmdResumeReading_SinglePaused(t *testing.T) {
	orch, mc, ur, br, pr, _ := newTestOrchestrator(t)
	ctx := context.Background()
	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	ur.Users[user.ID] = user

	br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", Author: "Author", TotalChunks: 10}
	pr.PausedByUser = []*repository.ReadingProgress{
		{ID: "p1", UserID: "u1", BookID: "b1", CurrentChunk: 3, IsPaused: true},
	}
	pr.Progresses["u1:b1"] = &repository.ReadingProgress{
		ID: "p1", UserID: "u1", BookID: "b1", CurrentChunk: 3, IsPaused: true,
	}

	orch.cmdResumeReading(ctx, user, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	allText := joinMessages(mc.SentMessages)
	assert.Contains(t, allText, "Resumed")
}

func TestCmdResumeReading_MultiplePaused(t *testing.T) {
	orch, mc, ur, br, pr, _ := newTestOrchestrator(t)
	ctx := context.Background()
	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	ur.Users[user.ID] = user

	br.Books["b1"] = &repository.Book{ID: "b1", Title: "First Book", Author: "Author", TotalChunks: 10}
	br.Books["b2"] = &repository.Book{ID: "b2", Title: "Second Book", Author: "Author", TotalChunks: 10}
	pr.PausedByUser = []*repository.ReadingProgress{
		{ID: "p1", UserID: "u1", BookID: "b1", CurrentChunk: 3, IsPaused: true},
		{ID: "p2", UserID: "u1", BookID: "b2", CurrentChunk: 5, IsPaused: true},
	}

	orch.cmdResumeReading(ctx, user, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	allText := joinMessages(mc.SentMessages)
	assert.Contains(t, allText, "Paused Books")
	assert.Contains(t, allText, "First Book")
	assert.Contains(t, allText, "Second Book")
}

// ---------------------------------------------------------------------------
// cmdSetSpeed
// ---------------------------------------------------------------------------

func TestCmdSetSpeed(t *testing.T) {
	tests := []struct {
		name         string
		parts        []string
		setupActive  bool
		wantContains string
	}{
		{
			name:         "no arg",
			parts:        []string{"speed"},
			wantContains: "Usage",
		},
		{
			name:         "invalid",
			parts:        []string{"speed", "abc"},
			wantContains: "Invalid speed",
		},
		{
			name:         "zero",
			parts:        []string{"speed", "0"},
			wantContains: "at least 1",
		},
		{
			name:         "no active reading",
			parts:        []string{"speed", "3"},
			setupActive:  false,
			wantContains: "not currently reading",
		},
		{
			name:         "success",
			parts:        []string{"speed", "3"},
			setupActive:  true,
			wantContains: "Speed Updated",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orch, mc, ur, br, pr, _ := newTestOrchestrator(t)
			ctx := context.Background()
			user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
			ur.Users[user.ID] = user

			if tt.setupActive {
				br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", Author: "Author", TotalChunks: 10}
				pr.ActiveByUser = []*repository.ReadingProgress{
					{ID: "p1", UserID: "u1", BookID: "b1", CurrentChunk: 3, ReadingSpeed: 1},
				}
				pr.Progresses["u1:b1"] = &repository.ReadingProgress{
					ID: "p1", UserID: "u1", BookID: "b1", CurrentChunk: 3, ReadingSpeed: 1,
				}
			} else {
				pr.ActiveByUser = nil
			}

			orch.cmdSetSpeed(ctx, user, "chat1", tt.parts)

			require.NotEmpty(t, mc.SentMessages, "expected at least one message")
			allText := joinMessages(mc.SentMessages)
			assert.Contains(t, allText, tt.wantContains)
		})
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// joinMessages concatenates all sent message texts for easier assertion.
func joinMessages(msgs []adapters.OutgoingMessage) string {
	var parts []string
	for _, m := range msgs {
		parts = append(parts, m.Text)
	}
	return strings.Join(parts, "\n")
}
