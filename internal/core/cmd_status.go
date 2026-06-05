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
			b.sendError(ctx, chatID, msgErrProcessQuestionCtx)
			return
		}

		b.sendMessage(ctx, chatID, msgBookAnswerPrefix+response)
		return
	}

	log.Printf("💬 No active reading, using general AI")
	response, err := b.queryHandler.HandleQueryGeneral(ctx, question)
	if err != nil {
		log.Printf("❌ AI Error: %v", err)

		b.sendMessage(ctx, chatID, fmt.Sprintf(msgAIErrorF, err))
		return
	}

	b.sendMessage(ctx, chatID, msgGeneralAnswerPrefix+response)
}

func (b *BotOrchestrator) cmdStatus(ctx context.Context, user *repository.User, chatID string) {

	// Get ALL reading sessions for this user (both active and paused)
	activeReadings, err := b.progressRepo.GetActiveReadingsByUser(ctx, user.ID)
	if err != nil {
		b.sendError(ctx, chatID, msgErrGetProgress)
		return
	}

	pausedReadings, err := b.progressRepo.GetPausedReadingsByUser(ctx, user.ID)
	if err != nil {
		b.sendError(ctx, chatID, msgErrGetProgress)
		return
	}

	// Merge both lists
	userReadings := append(activeReadings, pausedReadings...)

	if len(userReadings) == 0 {
		b.sendMessage(ctx, chatID, msgNoActiveSessions)
		return
	}

	// Build status message
	var response strings.Builder
	response.WriteString(msgStatusHeader)

	for _, progress := range userReadings {
		book, err := b.bookManager.GetBook(ctx, progress.BookID)
		if err != nil {
			continue
		}

		percentage := 0
		if book.TotalChunks > 0 {
			percentage = progress.CurrentChunk * 100 / book.TotalChunks
		}
		status := msgStatusActive
		if progress.IsPaused {
			status = msgStatusPaused
		}

		fmt.Fprintf(&response, msgStatusTitleF, book.Title)
		fmt.Fprintf(&response, msgStatusStatusF, status)
		fmt.Fprintf(&response, msgStatusProgressF, progress.CurrentChunk, book.TotalChunks, percentage)
		fmt.Fprintf(&response, msgStatusSpeedF, progress.ReadingSpeed)
	}

	response.WriteString(msgStatusFooter)

	b.sendMessage(ctx, chatID, response.String())
}
