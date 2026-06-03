package core

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// handleCommand routing
// ---------------------------------------------------------------------------

func TestHandleCommand_Routing(t *testing.T) {
	tests := []struct {
		name         string
		text         string
		setup        func(orch *BotOrchestrator, ur *repository.User, br *repository.Book)
		wantContains string
	}{
		{
			name:         "help",
			text:         "!help",
			wantContains: "AIBook Bot Commands",
		},
		{
			name:         "books empty",
			text:         "!books",
			wantContains: "No books available",
		},
		{
			name: "books with books",
			text: "!books",
			setup: func(_ *BotOrchestrator, _ *repository.User, br *repository.Book) {
				// br will be set up outside via mock
			},
			wantContains: "Test Book",
		},
		{
			name:         "unknown command",
			text:         "!foobar",
			wantContains: "Unknown command",
		},
		{
			name:         "status no readings",
			text:         "!status",
			wantContains: "No Active Reading",
		},
		{
			name:         "speed no arg",
			text:         "!speed",
			wantContains: "Usage",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orch, mc, ur, br, pr, _ := newTestOrchestrator(t)
			ctx := context.Background()

			// Create a test user for commands that need it
			user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "testuser"}
			ur.Users[user.ID] = user
			ur.GetByChatIDUser = user

			// Special setup for "books with books"
			if tt.name == "books with books" {
				br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", Author: "Author", TotalChunks: 10}
			}

			// Make progress repo return empty for status/speed tests
			pr.ActiveByUser = nil

			msg := adapters.IncomingMessage{
				ChatID:    "chat1",
				UserID:    "u1",
				Username:  "testuser",
				Text:      tt.text,
				Platform:  adapters.PlatformDiscord,
				IsCommand: true,
			}

			orch.handleCommand(ctx, user, msg)

			require.NotEmpty(t, mc.SentMessages, "expected at least one sent message")
			assert.Contains(t, mc.SentMessages[0].Text, tt.wantContains,
				"sent message should contain %q", tt.wantContains)
		})
	}
}

// ---------------------------------------------------------------------------
// getOrCreateUser
// ---------------------------------------------------------------------------

func TestGetOrCreateUser_ExistingUser(t *testing.T) {
	orch, _, ur, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	existingUser := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "testuser"}
	ur.GetByChatIDUser = existingUser

	msg := adapters.IncomingMessage{
		ChatID:   "chat1",
		UserID:   "u1",
		Username: "testuser",
		Platform: adapters.PlatformDiscord,
	}

	user, err := orch.getOrCreateUser(ctx, msg)
	require.NoError(t, err)
	assert.Equal(t, existingUser.ID, user.ID)
	// Verify no new user was created (Users map should still be empty since
	// GetByChatID returns the existing user without hitting Create)
	assert.Empty(t, ur.Users, "no user should have been created")
}

func TestGetOrCreateUser_NewUser(t *testing.T) {
	orch, _, ur, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	// GetByChatID will return error → triggers Create path
	ur.GetByChatIDErr = fmt.Errorf("user not found")

	msg := adapters.IncomingMessage{
		ChatID:   "chat1",
		UserID:   "u1",
		Username: "newuser",
		Platform: adapters.PlatformDiscord,
	}

	user, err := orch.getOrCreateUser(ctx, msg)
	require.NoError(t, err)
	assert.Equal(t, "chat1", user.ChatID)
	assert.Equal(t, "discord", user.Platform)
	// Verify the user was added to the mock store via Create
	assert.Len(t, ur.Users, 1, "one user should have been created")
}

func TestGetOrCreateUser_CreateError(t *testing.T) {
	orch, _, ur, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	ur.GetByChatIDErr = fmt.Errorf("user not found")
	ur.CreateErr = fmt.Errorf("database error")

	msg := adapters.IncomingMessage{
		ChatID:   "chat1",
		UserID:   "u1",
		Username: "newuser",
		Platform: adapters.PlatformDiscord,
	}

	_, err := orch.getOrCreateUser(ctx, msg)
	assert.Error(t, err, "expected error when Create fails")
}

func TestGetOrCreateUser_DatabaseError(t *testing.T) {
	orch, _, ur, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	// GetByChatID returns a real DB error (not "not found")
	ur.GetByChatIDErr = fmt.Errorf("connection refused")

	msg := adapters.IncomingMessage{
		ChatID:   "chat789",
		UserID:   "u999",
		Username: "newuser",
		Platform: adapters.PlatformDiscord,
	}

	user, err := orch.getOrCreateUser(ctx, msg)
	require.Error(t, err)
	assert.Nil(t, user)
	assert.Contains(t, err.Error(), "database error while looking up user")
	assert.Contains(t, err.Error(), "connection refused")
}

// ---------------------------------------------------------------------------
// handleMessage routing (command, file upload, question)
// ---------------------------------------------------------------------------

func TestHandleMessage_RoutesToCommand(t *testing.T) {
	orch, mc, ur, _, _, _ := newTestOrchestrator(t)

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "testuser"}
	ur.GetByChatIDUser = user

	msg := adapters.IncomingMessage{
		ChatID:    "chat1",
		UserID:    "u1",
		Username:  "testuser",
		Text:      "!help",
		Platform:  adapters.PlatformDiscord,
		IsCommand: true,
	}

	orch.handleMessage(msg)

	require.NotEmpty(t, mc.SentMessages)
	assert.Contains(t, mc.SentMessages[0].Text, "AIBook Bot Commands")
}

func TestHandleMessage_RoutesToFileUpload(t *testing.T) {
	orch, mc, ur, _, _, _ := newTestOrchestrator(t)

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "testuser"}
	ur.GetByChatIDUser = user

	msg := adapters.IncomingMessage{
		ChatID:   "chat1",
		UserID:   "u1",
		Username: "testuser",
		Text:     "",
		Platform: adapters.PlatformDiscord,
		FileUpload: &adapters.FileUpload{
			Filename: "book.pdf",
			URL:      "https://evil.com/book.pdf",
			MimeType: "application/pdf",
			Size:     1000,
		},
	}

	orch.handleMessage(msg)

	require.NotEmpty(t, mc.SentMessages)
	// The SSRF blocker should reject the evil.com host
	found := false
	for _, m := range mc.SentMessages {
		if strings.Contains(strings.ToLower(m.Text), "blocked") {
			found = true
			break
		}
	}
	assert.True(t, found, "expected 'blocked' in sent messages, got: %v", mc.SentMessages)
}

func TestHandleMessage_RoutesToQuestion(t *testing.T) {
	orch, mc, ur, _, _, _ := newTestOrchestrator(t)

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "testuser"}
	ur.GetByChatIDUser = user

	msg := adapters.IncomingMessage{
		ChatID:   "chat1",
		UserID:   "u1",
		Username: "testuser",
		Text:     "What is this book about?",
		Platform: adapters.PlatformDiscord,
	}

	orch.handleMessage(msg)

	require.NotEmpty(t, mc.SentMessages)
	// Since no active reading, it goes to HandleQueryGeneral and gets "AI response" from mock
	assert.Contains(t, mc.SentMessages[0].Text, "AI response",
		"expected AI response from mock ollama client")
}
