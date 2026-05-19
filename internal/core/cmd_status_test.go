package core

import (
	"context"
	"fmt"
	"testing"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/kuma-ninja/aibook/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// handleQuestion
// ---------------------------------------------------------------------------

func TestHandleQuestion_WithActiveReading(t *testing.T) {
	orch, mc, ur, br, pr, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "testuser"}
	ur.Users[user.ID] = user
	ur.GetByChatIDUser = user

	br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", Author: "Author", TotalChunks: 10}
	pr.ActiveByUser = []*repository.ReadingProgress{
		{ID: "p1", BookID: "b1", UserID: "u1", CurrentChunk: 3, ReadingSpeed: 1},
	}

	msg := adapters.IncomingMessage{
		ChatID:   "chat1",
		UserID:   "u1",
		Username: "testuser",
		Text:     "What happened?",
		Platform: adapters.PlatformDiscord,
	}

	orch.handleQuestion(ctx, user, msg)

	require.NotEmpty(t, mc.SentMessages)
	// Book-context responses are prefixed with "📚"
	assert.Contains(t, mc.SentMessages[0].Text, "📚",
		"expected book-context prefix")
}

func TestHandleQuestion_NoActiveReading(t *testing.T) {
	orch, mc, ur, _, pr, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "testuser"}
	ur.Users[user.ID] = user
	ur.GetByChatIDUser = user
	pr.ActiveByUser = nil

	msg := adapters.IncomingMessage{
		ChatID:   "chat1",
		UserID:   "u1",
		Username: "testuser",
		Text:     "Hello AI",
		Platform: adapters.PlatformDiscord,
	}

	orch.handleQuestion(ctx, user, msg)

	require.NotEmpty(t, mc.SentMessages)
	// General AI responses are prefixed with "🤖"
	assert.Contains(t, mc.SentMessages[0].Text, "🤖",
		"expected general AI prefix")
}

func TestHandleQuestion_AIErrorWithBookContext(t *testing.T) {
	orch, mc, ur, br, pr, _ := newTestOrchestrator(t)
	ctx := context.Background()

	// Override queryHandler with error-producing ollama mock
	errOllama := &mockOllamaClient{Err: fmt.Errorf("connection refused")}
	orch.queryHandler = NewQueryHandler(errOllama, &mockContextBuilder{Context: "text"}, &mockAntiSpoiler{})

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "testuser"}
	ur.Users[user.ID] = user
	ur.GetByChatIDUser = user

	br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", Author: "Author", TotalChunks: 10}
	pr.ActiveByUser = []*repository.ReadingProgress{
		{ID: "p1", BookID: "b1", UserID: "u1", CurrentChunk: 3, ReadingSpeed: 1},
	}

	msg := adapters.IncomingMessage{
		ChatID:   "chat1",
		UserID:   "u1",
		Username: "testuser",
		Text:     "What happened?",
		Platform: adapters.PlatformDiscord,
	}

	orch.handleQuestion(ctx, user, msg)

	require.NotEmpty(t, mc.SentMessages)
	assert.Contains(t, mc.SentMessages[0].Text, "Failed to process question",
		"expected error message about failed question processing")
}

// ---------------------------------------------------------------------------
// cmdStatus
// ---------------------------------------------------------------------------

func TestCmdStatus_NoSessions(t *testing.T) {
	orch, mc, ur, _, pr, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "testuser"}
	ur.Users[user.ID] = user
	pr.ActiveByUser = nil
	pr.PausedByUser = nil

	orch.cmdStatus(ctx, user, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	assert.Contains(t, mc.SentMessages[0].Text, "No Active Reading Sessions")
}

func TestCmdStatus_SingleActiveSession(t *testing.T) {
	orch, mc, ur, br, pr, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "testuser"}
	ur.Users[user.ID] = user

	br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", Author: "Author", TotalChunks: 10}
	pr.ActiveByUser = []*repository.ReadingProgress{
		{ID: "p1", BookID: "b1", UserID: "u1", CurrentChunk: 5, ReadingSpeed: 1, IsPaused: false},
	}
	pr.PausedByUser = nil

	orch.cmdStatus(ctx, user, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	response := mc.SentMessages[0].Text
	assert.Contains(t, response, "Test Book")
	assert.Contains(t, response, "50%")
	assert.Contains(t, response, "5/10")
	assert.Contains(t, response, "Active")
}

func TestCmdStatus_MixedSessions(t *testing.T) {
	orch, mc, ur, br, pr, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "testuser"}
	ur.Users[user.ID] = user

	br.Books["b1"] = &repository.Book{ID: "b1", Title: "Active Book", Author: "Author A", TotalChunks: 20}
	br.Books["b2"] = &repository.Book{ID: "b2", Title: "Paused Book", Author: "Author B", TotalChunks: 10}
	
	// Separate active and paused readings
	pr.ActiveByUser = []*repository.ReadingProgress{
		{ID: "p1", BookID: "b1", UserID: "u1", CurrentChunk: 10, ReadingSpeed: 1, IsPaused: false},
	}
	pr.PausedByUser = []*repository.ReadingProgress{
		{ID: "p2", BookID: "b2", UserID: "u1", CurrentChunk: 3, ReadingSpeed: 2, IsPaused: true},
	}

	orch.cmdStatus(ctx, user, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	response := mc.SentMessages[0].Text
	assert.Contains(t, response, "Active Book")
	assert.Contains(t, response, "Paused Book")
	assert.Contains(t, response, "Active")
	assert.Contains(t, response, "Paused")
}

func TestCmdStatus_OnlyPausedSessions(t *testing.T) {
	orch, mc, ur, br, pr, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "testuser"}
	ur.Users[user.ID] = user

	br.Books["b1"] = &repository.Book{ID: "b1", Title: "Paused Book", Author: "Author", TotalChunks: 10}
	pr.ActiveByUser = nil
	pr.PausedByUser = []*repository.ReadingProgress{
		{ID: "p1", BookID: "b1", UserID: "u1", CurrentChunk: 3, ReadingSpeed: 1, IsPaused: true},
	}

	orch.cmdStatus(ctx, user, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	response := mc.SentMessages[0].Text
	assert.Contains(t, response, "Paused Book")
	assert.Contains(t, response, "30%")
	assert.Contains(t, response, "3/10")
	assert.Contains(t, response, "Paused")
}

// Ensure service import is consumed. The mockOllamaClient type in test_helpers_test.go
// already has a compile-time interface check; this blank reference keeps the import valid.
var _ service.OllamaClient = (*mockOllamaClient)(nil)
