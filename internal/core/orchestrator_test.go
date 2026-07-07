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
// dispatchIntent routing
// ---------------------------------------------------------------------------

func TestDispatchIntent_Routing(t *testing.T) {
	tests := []struct {
		name         string
		intent       *service.ToolCall
		seedBooks    bool
		wantContains string
	}{
		{
			name:         "help",
			intent:       &service.ToolCall{Name: IntentHelp},
			wantContains: "Seu Companheiro de Leitura",
		},
		{
			name:         "list books empty",
			intent:       &service.ToolCall{Name: IntentListBooks},
			wantContains: "não há livros disponíveis",
		},
		{
			name:         "list books with books",
			intent:       &service.ToolCall{Name: IntentListBooks},
			seedBooks:    true,
			wantContains: "Test Book",
		},
		{
			name:         "status no readings",
			intent:       &service.ToolCall{Name: IntentStatus},
			wantContains: "Nenhuma Sessão de Leitura Ativa",
		},
		{
			name: "start no title",
			intent: &service.ToolCall{
				Name:      IntentStart,
				Arguments: map[string]any{"book_title": ""},
			},
			wantContains: "Qual livro",
		},
		{
			name: "start unknown title",
			intent: &service.ToolCall{
				Name:      IntentStart,
				Arguments: map[string]any{"book_title": "nonexistent"},
			},
			wantContains: "Não encontrei nenhum livro",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orch, mc, ur, br, _, _ := newTestOrchestrator(t)
			ctx := context.Background()

			user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "testuser"}
			ur.Users[user.ID] = user
			ur.GetByChatIDUser = user

			if tt.seedBooks {
				br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", Author: "Author", TotalChunks: 10}
			}

			orch.dispatchIntent(ctx, user, "chat1", tt.intent)

			require.NotEmpty(t, mc.SentMessages, "expected at least one sent message")
			assert.Contains(t, mc.SentMessages[0].Text, tt.wantContains)
		})
	}
}

// ---------------------------------------------------------------------------
// handleAction (interactive button taps)
// ---------------------------------------------------------------------------

func TestHandleAction(t *testing.T) {
	tests := []struct {
		name         string
		action       string
		wantContains string
	}{
		{"categories", actionCategories, "Categorias disponíveis"},
		{"books page nav", "books::2", "Livros Disponíveis"},
		{"books category+page", "books:romance:1", "Livros — romance"},
		{"next chunk with no active reading", actionNext, "não está lendo"},
		{"unknown action is a no-op", "bogus", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orch, mc, ur, br, _, _ := newTestOrchestrator(t)
			ctx := context.Background()

			user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
			ur.Users[user.ID] = user
			br.Books["b1"] = &repository.Book{ID: "b1", Title: "Test Book", Author: "Author", Category: "romance"}

			orch.handleAction(ctx, user, "chat1", tt.action)

			if tt.wantContains == "" {
				assert.Empty(t, mc.SentMessages, "unknown action should send nothing")
				return
			}
			require.NotEmpty(t, mc.SentMessages)
			assert.Contains(t, mc.SentMessages[0].Text, tt.wantContains)
		})
	}
}

// ---------------------------------------------------------------------------
// handleStartIntent fuzzy matching
// ---------------------------------------------------------------------------

func TestHandleStartIntent_AmbiguousMatch(t *testing.T) {
	orch, mc, ur, br, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "testuser"}
	ur.Users[user.ID] = user

	br.Books["b1"] = &repository.Book{ID: "b1", Title: "The Hobbit", Author: "Tolkien", TotalChunks: 5}
	br.Books["b2"] = &repository.Book{ID: "b2", Title: "The Lord of the Rings", Author: "Tolkien", TotalChunks: 50}

	orch.handleStartIntent(ctx, user, "chat1", "the")

	require.NotEmpty(t, mc.SentMessages)
	text := mc.SentMessages[0].Text
	assert.Contains(t, text, "Vários livros correspondem")
	assert.Contains(t, text, "The Hobbit")
	assert.Contains(t, text, "The Lord of the Rings")
}

// ---------------------------------------------------------------------------
// matchBooks
// ---------------------------------------------------------------------------

func TestMatchBooks(t *testing.T) {
	books := []*repository.Book{
		{ID: "b1", Title: "Harry Potter and the Philosopher's Stone"},
		{ID: "b2", Title: "Harry Potter and the Chamber of Secrets"},
		{ID: "b3", Title: "Dune"},
	}

	t.Run("substring matches multiple", func(t *testing.T) {
		got := matchBooks(books, "harry")
		assert.Len(t, got, 2)
	})

	t.Run("exact match wins over substring", func(t *testing.T) {
		got := matchBooks(books, "dune")
		require.Len(t, got, 1)
		assert.Equal(t, "b3", got[0].ID)
	})

	t.Run("empty query returns nothing", func(t *testing.T) {
		assert.Nil(t, matchBooks(books, ""))
	})

	t.Run("no match returns nothing", func(t *testing.T) {
		assert.Empty(t, matchBooks(books, "moby dick"))
	})

	t.Run("separator-insensitive matching", func(t *testing.T) {
		hyphenated := []*repository.Book{
			{ID: "b1", Title: "a-divina-comedia-inferno"},
			{ID: "b2", Title: "a-divina-comedia-purgatorio"},
			{ID: "b3", Title: "a-divina-comedia-paraiso"},
		}

		// Spaces in the query match hyphens in the title.
		assert.Len(t, matchBooks(hyphenated, "a divina comedia"), 3)
		// Hyphens in the query match hyphens in the title.
		assert.Len(t, matchBooks(hyphenated, "divina-comedia"), 3)
		// Out-of-order words still match via the word-subset tier.
		assert.Len(t, matchBooks(hyphenated, "inferno comedia"), 1)
	})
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
	assert.Empty(t, ur.Users, "no user should have been created")
}

func TestGetOrCreateUser_NewUser(t *testing.T) {
	orch, _, ur, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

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
// handleMessage end-to-end via mock router
// ---------------------------------------------------------------------------

func TestHandleMessage_RoutesViaRouter(t *testing.T) {
	orch, mc, ur, _, _, _ := newTestOrchestrator(t)

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "testuser"}
	ur.GetByChatIDUser = user

	setRouter(orch, &service.ToolCall{Name: IntentHelp})

	orch.handleMessage(adapters.IncomingMessage{
		ChatID:   "chat1",
		UserID:   "u1",
		Username: "testuser",
		Text:     "what can you do?",
		Platform: adapters.PlatformDiscord,
	})

	require.NotEmpty(t, mc.SentMessages)
	assert.Contains(t, mc.SentMessages[0].Text, "Seu Companheiro de Leitura")
}

func TestHandleMessage_FallsBackToQuestionOnNilCall(t *testing.T) {
	orch, mc, ur, _, pr, _ := newTestOrchestrator(t)

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "testuser"}
	ur.GetByChatIDUser = user
	pr.ActiveByUser = nil

	// Router returns nil → orchestrator should treat the message as a question.
	setRouter(orch, nil)

	orch.handleMessage(adapters.IncomingMessage{
		ChatID:   "chat1",
		UserID:   "u1",
		Username: "testuser",
		Text:     "tell me a joke",
		Platform: adapters.PlatformDiscord,
	})

	require.NotEmpty(t, mc.SentMessages)
	assert.Contains(t, mc.SentMessages[0].Text, "AI response")
}

func TestHandleMessage_EmptyTextIgnored(t *testing.T) {
	orch, mc, ur, _, _, _ := newTestOrchestrator(t)

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "testuser"}
	ur.GetByChatIDUser = user

	orch.handleMessage(adapters.IncomingMessage{
		ChatID:   "chat1",
		UserID:   "u1",
		Username: "testuser",
		Text:     "   ",
		Platform: adapters.PlatformDiscord,
	})

	assert.Empty(t, mc.SentMessages, "empty text should produce no messages")
}
