package core

import (
	"context"
	"testing"

	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// cmdHelp
// ---------------------------------------------------------------------------

func TestCmdHelp(t *testing.T) {
	orch, mc, _, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	orch.cmdHelp(ctx, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	helpText := mc.SentMessages[0].Text
	assert.Contains(t, helpText, "Urso Leitor")
	assert.Contains(t, helpText, "próximo")
	assert.Contains(t, helpText, "listar livros")
	assert.Contains(t, helpText, "começar")
}

// ---------------------------------------------------------------------------
// cmdListBooks
// ---------------------------------------------------------------------------

func TestCmdListBooks_Empty(t *testing.T) {
	orch, mc, _, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}

	orch.cmdListBooks(ctx, user, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	assert.Contains(t, mc.SentMessages[0].Text, "não há livros disponíveis")
}

func TestCmdListBooks_WithBooks(t *testing.T) {
	orch, mc, _, br, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	otherUser := "u2"

	br.Books["b1"] = &repository.Book{ID: "b1", Title: "First Book", Author: "Author A", TotalChunks: 10}
	br.Books["b2"] = &repository.Book{ID: "b2", Title: "Second Book", Author: "Author B", TotalChunks: 20}
	br.Books["b3"] = &repository.Book{ID: "b3", Title: "User's Private", Author: "Author C", TotalChunks: 5, OwnerUserID: &user.ID}
	br.Books["b4"] = &repository.Book{ID: "b4", Title: "Other User's Private", Author: "Author D", TotalChunks: 7, OwnerUserID: &otherUser}

	orch.cmdListBooks(ctx, user, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	response := mc.SentMessages[0].Text
	assert.Contains(t, response, "Livros Disponíveis")
	assert.Contains(t, response, "First Book")
	assert.Contains(t, response, "Second Book")
	assert.Contains(t, response, "User's Private")
	assert.NotContains(t, response, "Other User's Private",
		"private books from other users must not leak into the list")
}
