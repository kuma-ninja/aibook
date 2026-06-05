package core

import (
	"context"
	"fmt"
	"strings"

	"github.com/kuma-ninja/aibook/internal/repository"
)

func (b *BotOrchestrator) cmdHelp(ctx context.Context, chatID string) {
	help := `📚 **AIBook Bot**

Just tell me what you want to do — no commands needed.

Try things like:
• "next" or "keep going" — send the next part of your book
• "start Harry Potter" — begin (or switch to) a book by name
• "pause" / "resume" — control your reading session
• "list books" — see what's available
• "where am I?" — check your progress
• "send 3 at a time" — change the chunk speed

Or just ask me a question about what you've read!`

	b.sendMessage(ctx, chatID, help)
}

func (b *BotOrchestrator) cmdListBooks(ctx context.Context, user *repository.User, chatID string) {
	books, err := b.bookManager.ListVisibleToUser(ctx, user.ID)
	if err != nil {
		b.sendError(ctx, chatID, "Failed to list books")
		return
	}

	if len(books) == 0 {
		b.sendMessage(ctx, chatID, "📚 No books available yet.\n\nSend a PDF to add one to your private library, or wait for new public books to be added.")
		return
	}

	var response strings.Builder
	response.WriteString("📚 **Available Books:**\n\n")

	for i, book := range books {
		tag := ""
		if book.OwnerUserID != nil {
			tag = " 🔒"
		}
		fmt.Fprintf(&response, "%d. **%s**%s by %s\n", i+1, book.Title, tag, book.Author)
		fmt.Fprintf(&response, "   Chunks: %d\n\n", book.TotalChunks)
	}

	response.WriteString("Just say \"start <book title>\" to begin reading. 🔒 marks your private uploads.")

	b.sendMessage(ctx, chatID, response.String())
}
