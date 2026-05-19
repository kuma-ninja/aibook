package core

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/repository"
)

// handleQuestion processes user questions using the query handler
func (b *BotOrchestrator) handleQuestion(ctx context.Context, user *repository.User, msg adapters.IncomingMessage) {
	log.Printf("🤔 Processing question from %s: %s", user.Username, msg.Text)

	// Check if user is currently reading a book
	activeReadings, err := b.progressRepo.GetActiveReadingsByUser(ctx, user.ID)
	if err == nil && len(activeReadings) > 0 {
		p := activeReadings[0]
		// User is reading a book - use book context!
		log.Printf("📚 User is reading book %s, using book context", p.BookID)

		response, err := b.queryHandler.HandleQuery(ctx, user.ID, p.BookID, msg.Text)
		if err != nil {
			log.Printf("❌ AI Error with book context: %v", err)
			b.sendError(ctx, msg.ChatID, "Failed to process question with book context")
			return
		}

		b.sendMessage(ctx, msg.ChatID, "📚 "+response)
		return
	}

	// No active reading - use general AI
	log.Printf("💬 No active reading, using general AI")
	response, err := b.queryHandler.HandleQueryGeneral(ctx, msg.Text)
	if err != nil {
		log.Printf("❌ AI Error: %v", err)

		errorMsg := fmt.Sprintf(`❌ **AI Error**

I couldn't process your question. Make sure Ollama is running!

Error: %v

Type \"!help\" for available commands.`, err)

		b.sendMessage(ctx, msg.ChatID, errorMsg)
		return
	}

	b.sendMessage(ctx, msg.ChatID, "🤖 "+response)
}

func (b *BotOrchestrator) cmdStatus(ctx context.Context, user *repository.User, chatID string) {

	// Get ALL reading sessions for this user (both active and paused)
	activeReadings, err := b.progressRepo.GetActiveReadingsByUser(ctx, user.ID)
	if err != nil {
		b.sendError(ctx, chatID, "Failed to get reading progress")
		return
	}

	pausedReadings, err := b.progressRepo.GetPausedReadingsByUser(ctx, user.ID)
	if err != nil {
		b.sendError(ctx, chatID, "Failed to get reading progress")
		return
	}

	// Merge both lists
	userReadings := append(activeReadings, pausedReadings...)

	if len(userReadings) == 0 {
		b.sendMessage(ctx, chatID, "📊 **No Active Reading Sessions**\n\nYou're not currently reading any books.\nUse `!books` to see available books and `!start <book-id>` to begin!")
		return
	}

	// Build status message
	var response strings.Builder
	response.WriteString("📊 **Your Reading Progress**\n\n")

	for _, progress := range userReadings {
		book, err := b.bookManager.GetBook(ctx, progress.BookID)
		if err != nil {
			continue
		}

		percentage := 0
		if book.TotalChunks > 0 {
			percentage = progress.CurrentChunk * 100 / book.TotalChunks
		}
		status := "▶️ Active"
		if progress.IsPaused {
			status = "⏸️ Paused"
		}

		response.WriteString(fmt.Sprintf("**%s**\n", book.Title))
		response.WriteString(fmt.Sprintf("  Status: %s\n", status))
		response.WriteString(fmt.Sprintf("  Progress: %d/%d chunks (%d%%)\n", progress.CurrentChunk, book.TotalChunks, percentage))
		response.WriteString(fmt.Sprintf("  Speed: %d message(s) at a time\n\n", progress.ReadingSpeed))
	}

	response.WriteString("Use `!next` to continue reading!")

	b.sendMessage(ctx, chatID, response.String())
}
