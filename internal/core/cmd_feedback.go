package core

import (
	"context"
	"log"
	"strings"

	"github.com/kuma-ninja/aibook/internal/repository"
)

// maxFeedbackLen caps stored feedback so a single submission can't be used to
// dump megabytes into the table.
const maxFeedbackLen = 2000

// cmdFeedback records a piece of user feedback and thanks the user. An empty
// body prompts the user to include their message instead of storing a blank row.
func (b *BotOrchestrator) cmdFeedback(ctx context.Context, user *repository.User, chatID, message string) {
	message = strings.TrimSpace(message)
	if message == "" {
		b.sendMessage(ctx, chatID, msgFeedbackEmpty)
		return
	}
	if len(message) > maxFeedbackLen {
		message = message[:maxFeedbackLen]
	}

	if b.feedbackRepo == nil {
		log.Printf("⚠️ Feedback received but no feedback repository configured")
		b.sendError(ctx, chatID, msgErrGeneric)
		return
	}

	fb := &repository.Feedback{
		UserID:   user.ID,
		Platform: user.Platform,
		Username: user.Username,
		Message:  message,
	}

	if err := b.feedbackRepo.Create(ctx, fb); err != nil {
		log.Printf("❌ Failed to save feedback from %s: %v", user.ID, err)
		b.sendError(ctx, chatID, msgErrGeneric)
		return
	}

	log.Printf("💌 Feedback from %s (%s): %s", user.Username, user.Platform, message)
	b.sendMessage(ctx, chatID, msgFeedbackThanks)
}
