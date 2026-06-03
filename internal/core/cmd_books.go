package core

import (
	"context"
	"fmt"
	"strings"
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

func (b *BotOrchestrator) cmdListBooks(ctx context.Context, chatID string) {
	books, err := b.bookManager.ListBooks(ctx)
	if err != nil {
		b.sendError(ctx, chatID, "Failed to list books")
		return
	}

	if len(books) == 0 {
		b.sendMessage(ctx, chatID, "📚 No books available yet.\n\nCheck back later — new books are added through a separate ingestion service.")
		return
	}

	var response strings.Builder
	response.WriteString("📚 **Available Books:**\n\n")

	for i, book := range books {
		response.WriteString(fmt.Sprintf("%d. **%s** by %s\n", i+1, book.Title, book.Author))
		response.WriteString(fmt.Sprintf("   Chunks: %d\n\n", book.TotalChunks))
	}

	response.WriteString("Just say \"start <book title>\" to begin reading.")

	b.sendMessage(ctx, chatID, response.String())
}
