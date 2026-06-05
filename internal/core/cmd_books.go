package core

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/kuma-ninja/aibook/internal/service"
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

// handleFileUpload forwards a WhatsApp-delivered PDF to the ingestion service
// and replies to the user with success or failure.
//
// The adapter has already downloaded the file to msg.FileUpload.URL (a local
// temp path); we own its lifetime from here and remove it when done.
func (b *BotOrchestrator) handleFileUpload(ctx context.Context, user *repository.User, msg adapters.IncomingMessage) {
	fu := msg.FileUpload
	defer func() {
		// Adapter contract: temp file path is the caller's to clean up.
		if fu.URL != "" {
			_ = os.Remove(fu.URL)
		}
	}()

	log.Printf("📎 Upload from %s (%s): %s (%d bytes, %s)",
		user.Username, user.ID, fu.Filename, fu.Size, fu.MimeType)

	if b.ingestion == nil {
		b.sendMessage(ctx, msg.ChatID, "📎 PDF uploads aren't enabled on this server. Reach out to the admin.")
		return
	}

	if !isPDFUpload(fu) {
		b.sendMessage(ctx, msg.ChatID, "📎 I can only ingest PDF files right now. Please send a .pdf attachment.")
		return
	}

	b.sendMessage(ctx, msg.ChatID, fmt.Sprintf("📥 Adding **%s** to your library... this can take a moment.", titleFromFilename(fu.Filename)))

	ownerID := user.ID
	result, err := b.ingestion.Ingest(ctx, service.IngestRequest{
		PDFPath:     fu.URL,
		Filename:    fu.Filename,
		Title:       titleFromFilename(fu.Filename),
		Author:      "",
		OwnerUserID: &ownerID,
	})
	if err != nil {
		log.Printf("❌ Ingestion failed for %s/%s: %v", user.ID, fu.Filename, err)
		b.sendError(ctx, msg.ChatID, "Sorry, I couldn't process that PDF. Please try a different file.")
		return
	}

	b.sendMessage(ctx, msg.ChatID, fmt.Sprintf(
		"✅ **%s** added to your library (%d chunks).\n\nSay \"start %s\" to begin reading.",
		result.Title, result.Chunks, result.Title,
	))
}

// isPDFUpload returns true when the file looks like a PDF — by MIME type or
// extension. Messaging platforms vary in what they populate.
func isPDFUpload(fu *adapters.FileUpload) bool {
	if fu == nil {
		return false
	}
	if strings.EqualFold(fu.MimeType, "application/pdf") {
		return true
	}
	return strings.HasSuffix(strings.ToLower(fu.Filename), ".pdf")
}

// titleFromFilename strips a trailing .pdf and trims whitespace.
func titleFromFilename(filename string) string {
	name := strings.TrimSpace(filename)
	if i := strings.LastIndex(name, "."); i > 0 {
		name = name[:i]
	}
	if name == "" {
		name = "Untitled"
	}
	return name
}
