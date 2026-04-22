package core

import (
	"context"
	"testing"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// sanitizeTitle (pure function — no mocks needed)
// ---------------------------------------------------------------------------

func TestSanitizeTitle(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		maxLen int
		want   string
	}{
		{
			name:   "basic title",
			input:  "My Book",
			maxLen: 200,
			want:   "My Book",
		},
		{
			name:   "markdown escaped",
			input:  "Hello *world*",
			maxLen: 200,
			want:   "Hello \\*world\\*",
		},
		{
			name:   "truncated",
			input:  "A very long title here",
			maxLen: 5,
			want:   "A ver",
		},
		{
			name:   "control chars stripped",
			input:  "Hello\x00World",
			maxLen: 200,
			want:   "HelloWorld",
		},
		{
			name:   "emoji preserved",
			input:  "📚 My Book",
			maxLen: 200,
			want:   "📚 My Book",
		},
		{
			name:   "empty string",
			input:  "",
			maxLen: 200,
			want:   "",
		},
		{
			name:   "all special chars",
			input:  "*_`~|>",
			maxLen: 200,
			want:   "\\*\\_\\`\\~\\|\\>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizeTitle(tt.input, tt.maxLen)
			assert.Equal(t, tt.want, got)
		})
	}
}

// ---------------------------------------------------------------------------
// handleFileUpload — SSRF blocking
// ---------------------------------------------------------------------------

func TestHandleFileUpload_BlockedHost(t *testing.T) {
	orch, mc, ur, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "testuser"}
	ur.Users[user.ID] = user

	msg := adapters.IncomingMessage{
		ChatID:   "chat1",
		UserID:   "u1",
		Username: "testuser",
		Platform: adapters.PlatformDiscord,
		FileUpload: &adapters.FileUpload{
			Filename: "book.pdf",
			URL:      "https://evil.com/book.pdf",
			MimeType: "application/pdf",
			Size:     1000,
		},
	}

	orch.handleFileUpload(ctx, user, msg)

	require.NotEmpty(t, mc.SentMessages)
	assert.Contains(t, mc.SentMessages[0].Text, "blocked",
		"expected SSRF blocked message")
}

// ---------------------------------------------------------------------------
// cmdHelp
// ---------------------------------------------------------------------------

func TestCmdHelp(t *testing.T) {
	orch, mc, _, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	orch.cmdHelp(ctx, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	helpText := mc.SentMessages[0].Text
	assert.Contains(t, helpText, "AIBook Bot Commands")
	assert.Contains(t, helpText, "!books")
	assert.Contains(t, helpText, "!start")
	assert.Contains(t, helpText, "!next")
}

// ---------------------------------------------------------------------------
// cmdListBooks
// ---------------------------------------------------------------------------

func TestCmdListBooks_Empty(t *testing.T) {
	orch, mc, _, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	orch.cmdListBooks(ctx, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	assert.Contains(t, mc.SentMessages[0].Text, "No books available")
}

func TestCmdListBooks_WithBooks(t *testing.T) {
	orch, mc, _, br, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	br.Books["b1"] = &repository.Book{ID: "b1", Title: "First Book", Author: "Author A", TotalChunks: 10}
	br.Books["b2"] = &repository.Book{ID: "b2", Title: "Second Book", Author: "Author B", TotalChunks: 20}

	orch.cmdListBooks(ctx, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	response := mc.SentMessages[0].Text
	assert.Contains(t, response, "Available Books")
	assert.Contains(t, response, "First Book")
	assert.Contains(t, response, "Second Book")
}
