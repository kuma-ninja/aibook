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

func TestCmdStartReading_NewSession(t *testing.T) {
	orch, mc, ur, br, pr, cr := newTestOrchestrator(t)
	ctx := context.Background()
	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	ur.Users[user.ID] = user

	book := &repository.Book{ID: "b1", Title: "Test Book", Author: "Author", TotalChunks: 5}
	br.Books["b1"] = book
	cr.Chunks["b1:0"] = &repository.BookChunk{ID: "c1", BookID: "b1", ChunkNumber: 0, Text: "Chapter 1"}

	orch.cmdStartReading(ctx, user, "chat1", book)

	require.True(t, len(mc.SentMessages) >= 1, "expected at least one sent message")

	allText := joinMessages(mc.SentMessages)
	assert.Contains(t, allText, "Leitura iniciada")
	assert.Contains(t, allText, "Test Book")
	assert.Contains(t, allText, "Chapter 1")

	_, exists := pr.Progresses["u1:b1"]
	assert.True(t, exists, "progress should be created for user+book")
}

func TestCmdStartReading_ResumePaused(t *testing.T) {
	orch, mc, ur, br, pr, _ := newTestOrchestrator(t)
	ctx := context.Background()
	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	ur.Users[user.ID] = user

	book := &repository.Book{ID: "b1", Title: "Test Book", Author: "Author", TotalChunks: 10}
	br.Books["b1"] = book
	pr.Progresses["u1:b1"] = &repository.ReadingProgress{
		ID: "p1", UserID: "u1", BookID: "b1",
		CurrentChunk: 3, IsPaused: true, ReadingSpeed: 1,
	}

	orch.cmdStartReading(ctx, user, "chat1", book)

	require.NotEmpty(t, mc.SentMessages)
	allText := joinMessages(mc.SentMessages)
	assert.Contains(t, allText, "Retomado")
}

func TestCmdStartReading_AlreadyActive(t *testing.T) {
	orch, mc, ur, br, pr, _ := newTestOrchestrator(t)
	ctx := context.Background()
	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	ur.Users[user.ID] = user

	book := &repository.Book{ID: "b1", Title: "Test Book", Author: "Author", TotalChunks: 10}
	br.Books["b1"] = book
	pr.Progresses["u1:b1"] = &repository.ReadingProgress{
		ID: "p1", UserID: "u1", BookID: "b1",
		CurrentChunk: 3, IsPaused: false, ReadingSpeed: 1,
	}

	orch.cmdStartReading(ctx, user, "chat1", book)

	require.NotEmpty(t, mc.SentMessages)
	allText := joinMessages(mc.SentMessages)
	assert.Contains(t, allText, "já está lendo")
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
	assert.Contains(t, mc.SentMessages[0].Text, "não está lendo")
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
	assert.Contains(t, allText, "Parabéns")
	assert.Contains(t, allText, "terminou de ler")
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

	// The progress message offers a "▶️ Próximo" button so the reader can
	// continue by tapping instead of typing.
	assert.True(t, hasNextButton(mc.SentMessages), "expected a Próximo button on the progress message")
}

// hasNextButton reports whether any sent message carries the next-chunk button.
func hasNextButton(msgs []adapters.OutgoingMessage) bool {
	for _, m := range msgs {
		for _, btn := range m.Buttons {
			if btn.ID == actionNext {
				return true
			}
		}
	}
	return false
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

	msgs := mc.GetSentMessages()
	require.True(t, len(msgs) >= 3,
		"expected at least 3 messages (first chunk + 'sending more' + second chunk), got %d", len(msgs))

	allText := joinMessages(msgs)
	assert.Contains(t, allText, "First chunk")
	assert.Contains(t, allText, "Enviando")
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
	assert.Contains(t, mc.SentMessages[0].Text, "não está lendo")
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
	assert.Contains(t, allText, "Pausado")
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
	assert.Contains(t, mc.SentMessages[0].Text, "nenhum livro pausado")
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
	assert.Contains(t, allText, "Retomado")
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
	assert.Contains(t, allText, "Livros Pausados")
	assert.Contains(t, allText, "First Book")
	assert.Contains(t, allText, "Second Book")
}

// ---------------------------------------------------------------------------
// cmdSetSpeed
// ---------------------------------------------------------------------------

func TestCmdSetSpeed(t *testing.T) {
	tests := []struct {
		name         string
		speed        int
		setupActive  bool
		wantContains string
	}{
		{
			name:         "zero",
			speed:        0,
			wantContains: "pelo menos 1",
		},
		{
			name:         "no active reading",
			speed:        3,
			setupActive:  false,
			wantContains: "não está lendo",
		},
		{
			name:         "success",
			speed:        3,
			setupActive:  true,
			wantContains: "Velocidade de Leitura Atualizada",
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

			orch.cmdSetSpeed(ctx, user, "chat1", tt.speed)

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
