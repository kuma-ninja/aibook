package core

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/kuma-ninja/aibook/internal/repository"
)

// handleQuestionText processes a user question routed via ask_book_question.
func (b *BotOrchestrator) handleQuestionText(ctx context.Context, user *repository.User, chatID, question string) {
	log.Printf("🤔 Processing question from %s: %s", user.Username, question)

	// Check if user is currently reading a book
	activeReadings, err := b.progressRepo.GetActiveReadingsByUser(ctx, user.ID)
	if err == nil && len(activeReadings) > 0 {
		p := activeReadings[0]
		log.Printf("📚 User is reading book %s, using book context", p.BookID)

		response, err := b.queryHandler.HandleQuery(ctx, user.ID, p.BookID, question)
		if err != nil {
			log.Printf("❌ AI Error with book context: %v", err)
			b.sendError(ctx, chatID, "Failed to process question with book context")
			return
		}

		b.sendMessage(ctx, chatID, "📚 "+response)
		return
	}

	log.Printf("💬 No active reading, using general AI")
	response, err := b.queryHandler.HandleQueryGeneral(ctx, question)
	if err != nil {
		log.Printf("❌ AI Error: %v", err)

		errorMsg := fmt.Sprintf(`❌ **AI Error**

I couldn't process your question right now.

Error: %v

Say "help" to see what I can do.`, err)

		b.sendMessage(ctx, chatID, errorMsg)
		return
	}

	b.sendMessage(ctx, chatID, "🤖 "+response)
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
		b.sendMessage(ctx, chatID, "📊 **No Active Reading Sessions**\n\nYou're not currently reading any books.\nSay \"list books\" to see what's available, then \"start <book title>\".")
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

		fmt.Fprintf(&response, "**%s**\n", book.Title)
		fmt.Fprintf(&response, "  Status: %s\n", status)
		fmt.Fprintf(&response, "  Progress: %d/%d chunks (%d%%)\n", progress.CurrentChunk, book.TotalChunks, percentage)
		fmt.Fprintf(&response, "  Speed: %d message(s) at a time\n\n", progress.ReadingSpeed)
	}

	response.WriteString("Just say \"next\" to continue reading!")

	b.sendMessage(ctx, chatID, response.String())
}
