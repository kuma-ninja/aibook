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
// handleQuestionText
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

	orch.handleQuestionText(ctx, user, "chat1", "What happened?")

	require.NotEmpty(t, mc.SentMessages)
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

	orch.handleQuestionText(ctx, user, "chat1", "Hello AI")

	require.NotEmpty(t, mc.SentMessages)
	assert.Contains(t, mc.SentMessages[0].Text, "🤖",
		"expected general AI prefix")
}

func TestHandleQuestion_AIErrorWithBookContext(t *testing.T) {
	orch, mc, ur, br, pr, _ := newTestOrchestrator(t)
	ctx := context.Background()

	errClient := &mockFoundryClient{Err: fmt.Errorf("connection refused")}
	orch.queryHandler = NewQueryHandler(errClient, "QA", "test", &mockContextBuilder{Context: "text"}, &mockAntiSpoiler{})

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "testuser"}
	ur.Users[user.ID] = user
	ur.GetByChatIDUser = user

	br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", Author: "Author", TotalChunks: 10}
	pr.ActiveByUser = []*repository.ReadingProgress{
		{ID: "p1", BookID: "b1", UserID: "u1", CurrentChunk: 3, ReadingSpeed: 1},
	}

	orch.handleQuestionText(ctx, user, "chat1", "What happened?")

	require.NotEmpty(t, mc.SentMessages)
	assert.Contains(t, mc.SentMessages[0].Text, msgErrProcessQuestionCtx,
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
	assert.Contains(t, mc.SentMessages[0].Text, "Nenhuma Sessão de Leitura Ativa")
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
	assert.Contains(t, response, "Ativo")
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
	assert.Contains(t, response, "Ativo")
	assert.Contains(t, response, "Pausado")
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
	assert.Contains(t, response, "Pausado")
}
