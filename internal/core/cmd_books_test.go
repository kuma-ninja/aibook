package core

import (
	"context"
	"os"
	"strings"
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

func TestHandleFileUpload_LocalFilePath(t *testing.T) {
	orch, mc, ur, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "whatsapp", Username: "testuser"}
	ur.Users[user.ID] = user

	// Create a temp file simulating WhatsApp adapter's downloaded media
	tmpFile, err := os.CreateTemp("", "test-upload-*.pdf")
	require.NoError(t, err)
	_, err = tmpFile.Write([]byte("%PDF-1.4 test content"))
	require.NoError(t, err)
	tmpPath := tmpFile.Name()
	_ = tmpFile.Close()
	defer func() { _ = os.Remove(tmpPath) }()

	msg := adapters.IncomingMessage{
		ChatID:   "chat1",
		UserID:   "u1",
		Username: "testuser",
		Platform: adapters.PlatformWhatsApp,
		FileUpload: &adapters.FileUpload{
			Filename: "my-book.pdf",
			URL:      tmpPath, // LOCAL FILE PATH — not a URL
			MimeType: "application/pdf",
			Size:     1000,
		},
	}

	orch.handleFileUpload(ctx, user, msg)

	// The key assertion: we should NOT see "blocked" or "URL domain" messages
	// which would indicate the allowedUploadHosts check rejected the local path.
	// With test mocks, BookManager will fail ("PDF contains no text" from mock parser)
	// but the first message should be "Processing..." proving we entered the local path branch.
	require.NotEmpty(t, mc.SentMessages)
	firstMsg := mc.SentMessages[0].Text
	assert.Contains(t, firstMsg, "Processing my-book.pdf",
		"should enter local file path branch and send Processing message")

	// Verify NO message contains the block text
	for _, sent := range mc.SentMessages {
		assert.NotContains(t, sent.Text, "blocked",
			"local file path should NOT be blocked by allowedUploadHosts")
		assert.NotContains(t, sent.Text, "URL domain",
			"local file path should NOT be checked against URL allowlist")
	}
}

func TestHandleFileUpload_LocalFilePath_NotFound(t *testing.T) {
	orch, mc, ur, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "whatsapp", Username: "testuser"}
	ur.Users[user.ID] = user

	msg := adapters.IncomingMessage{
		ChatID:   "chat1",
		UserID:   "u1",
		Username: "testuser",
		Platform: adapters.PlatformWhatsApp,
		FileUpload: &adapters.FileUpload{
			Filename: "ghost.pdf",
			URL:      "/tmp/nonexistent-file-that-does-not-exist-12345.pdf",
			MimeType: "application/pdf",
			Size:     1000,
		},
	}

	orch.handleFileUpload(ctx, user, msg)

	// Should get an error about opening the file, NOT about blocked URL
	require.NotEmpty(t, mc.SentMessages)

	// Find the error message (skip "Processing..." message)
	var errorMsg string
	for _, sent := range mc.SentMessages {
		if strings.Contains(sent.Text, "Failed") || strings.Contains(sent.Text, "failed") {
			errorMsg = sent.Text
			break
		}
	}
	assert.NotEmpty(t, errorMsg, "should have an error message about failed file open")
	assert.Contains(t, errorMsg, "Failed to open uploaded file",
		"error should indicate file open failure")
	assert.NotContains(t, errorMsg, "blocked",
		"should NOT be about URL blocking")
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
