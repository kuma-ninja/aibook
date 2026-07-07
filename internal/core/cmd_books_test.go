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
// cmdHelp
// ---------------------------------------------------------------------------

func TestCmdHelp(t *testing.T) {
	orch, mc, _, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	orch.cmdHelp(ctx, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	helpText := mc.SentMessages[0].Text
	assert.Contains(t, helpText, "Seu Companheiro de Leitura")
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
	sent := mc.SentMessages[0]
	response := sent.Text
	assert.Contains(t, response, "Livros Disponíveis")
	assert.Contains(t, response, "First Book")
	assert.Contains(t, response, "Second Book")
	assert.Contains(t, response, "User's Private")
	assert.NotContains(t, response, "Other User's Private",
		"private books from other users must not leak into the list")
	assert.NotContains(t, response, "Trechos", "chunk count should no longer appear in the list")

	// Single page → only the Categorias button (no prev/next).
	require.Len(t, sent.Buttons, 1)
	assert.Equal(t, actionCategories, sent.Buttons[0].ID)
	assert.Equal(t, msgBtnCategories, sent.Buttons[0].Title)
}

func TestCmdListBooks_ButtonSendFailsDegradesToText(t *testing.T) {
	orch, mc, _, br, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	br.Books["b1"] = &repository.Book{ID: "b1", Title: "First Book", Author: "Author A"}
	mc.FailButtons = true // simulate WhatsApp rejecting the interactive message

	orch.cmdListBooks(ctx, user, "chat1")

	// The interactive send failed, but the user still gets the list as plain
	// text (no buttons) instead of silence.
	require.NotEmpty(t, mc.SentMessages)
	last := mc.SentMessages[len(mc.SentMessages)-1]
	assert.Empty(t, last.Buttons, "fallback message must not carry buttons")
	assert.Contains(t, last.Text, "First Book")
	assert.NotContains(t, last.Text, "instabilidade", "content should reach the user, not a maintenance notice")
}

func TestCmdListBooks_PaginationButtons(t *testing.T) {
	orch, mc, _, br, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	for i := 0; i < 15; i++ {
		id := "b" + string(rune('a'+i))
		br.Books[id] = &repository.Book{ID: id, Title: "Book " + id, Author: "Author"}
	}

	// Page 1: Próxima + Categorias, no Anterior.
	orch.cmdListBooksPaginated(ctx, user, "chat1", "", 1)
	require.NotEmpty(t, mc.SentMessages)
	p1 := mc.SentMessages[len(mc.SentMessages)-1].Buttons
	ids1 := buttonIDs(p1)
	assert.Contains(t, ids1, "books::2")
	assert.Contains(t, ids1, actionCategories)
	assert.NotContains(t, ids1, "books::0")

	// Page 2: Anterior + Categorias, no Próxima (15 books, 10/page → 2 pages).
	orch.cmdListBooksPaginated(ctx, user, "chat1", "", 2)
	p2 := mc.SentMessages[len(mc.SentMessages)-1].Buttons
	ids2 := buttonIDs(p2)
	assert.Contains(t, ids2, "books::1")
	assert.Contains(t, ids2, actionCategories)
	assert.NotContains(t, ids2, "books::3")
}

func buttonIDs(buttons []adapters.ReplyButton) []string {
	ids := make([]string, 0, len(buttons))
	for _, b := range buttons {
		ids = append(ids, b.ID)
	}
	return ids
}

func TestCmdListCategories(t *testing.T) {
	orch, mc, _, br, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	br.Books["b1"] = &repository.Book{ID: "b1", Title: "A", Author: "X", Category: "romance"}
	br.Books["b2"] = &repository.Book{ID: "b2", Title: "B", Author: "Y", Category: "ficcao"}
	br.Books["b3"] = &repository.Book{ID: "b3", Title: "C", Author: "Z", Category: "romance"}

	orch.cmdListCategories(ctx, user, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	response := mc.SentMessages[0].Text
	assert.Contains(t, response, "Categorias disponíveis")
	assert.Contains(t, response, "romance")
	assert.Contains(t, response, "ficcao")
}

func TestCmdListCategories_Empty(t *testing.T) {
	orch, mc, _, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord"}
	orch.cmdListCategories(ctx, user, "chat1")

	require.NotEmpty(t, mc.SentMessages)
	assert.Contains(t, mc.SentMessages[0].Text, "não há categorias")
}
