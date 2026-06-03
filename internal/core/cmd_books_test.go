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
	assert.Contains(t, helpText, "AIBook Bot")
	assert.Contains(t, helpText, "next")
	assert.Contains(t, helpText, "list books")
	assert.Contains(t, helpText, "start")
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
