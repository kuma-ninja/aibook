package core

import (
	"context"
	"fmt"
	"log"
	"runtime/debug"
	"strings"
	"time"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/repository"
)

// sendWithNextButton sends a prompt with a "▶️ Próximo" button so the reader can
// continue to the next chunk with a tap instead of typing. On platforms without
// interactive buttons the button is dropped and only the text is sent.
func (b *BotOrchestrator) sendWithNextButton(ctx context.Context, chatID, text string) {
	b.sendMessageWithButtons(ctx, chatID, text, text, []adapters.ReplyButton{
		{ID: actionNext, Title: msgBtnNextChunk},
	})
}

func (b *BotOrchestrator) cmdStartReading(ctx context.Context, user *repository.User, chatID string, book *repository.Book) {
	bookID := book.ID

	// Check if user already has a reading session for this book
	existingProgress, err := b.progressRepo.GetByUserAndBook(ctx, user.ID, bookID)
	if err != nil && !strings.Contains(err.Error(), "not found") {
		// Real database error - not just "not found"
		b.sendError(ctx, chatID, msgErrDBCheckProgress)
		log.Printf("❌ DB error in cmdStartReading: %v", err)
		return
	}
	bookAlreadyExists := (err == nil && existingProgress != nil)

	// Autopause other books when starting/resuming this one
	pausedCount, err := b.bookSender.PauseAllUserReadingsExcept(ctx, user.ID, bookID)
	if err != nil {
		log.Printf("⚠️ Failed to autopause other readings: %v", err)
	}

	if bookAlreadyExists {
		// Book already exists - resume it if paused
		if existingProgress.IsPaused {
			if err := b.bookSender.ResumeReading(ctx, user.ID, bookID); err != nil {
				b.sendError(ctx, chatID, fmt.Sprintf(msgErrResumeReadingF, err))
				return
			}

			percentage := 0
			if book.TotalChunks > 0 {
				percentage = existingProgress.CurrentChunk * 100 / book.TotalChunks
			}
			response := fmt.Sprintf(msgResumedF,
				book.Title, existingProgress.CurrentChunk, book.TotalChunks, percentage)

			if pausedCount > 0 {
				response += fmt.Sprintf(msgAutoPausedSuffixF, pausedCount)
			}

			b.sendWithNextButton(ctx, chatID, response)
			return
		} else {
			// Already active
			if pausedCount > 0 {
				b.sendMessage(ctx, chatID, fmt.Sprintf(msgNowActiveBookF, book.Title, pausedCount))
			} else {
				b.sendMessage(ctx, chatID, msgAlreadyReading)
			}
			return
		}
	}

	// Book doesn't exist - create new reading session
	if err := b.bookSender.StartReading(ctx, user.ID, bookID); err != nil {
		b.sendError(ctx, chatID, fmt.Sprintf(msgErrStartReadingF, err))
		return
	}

	chunk, err := b.bookManager.GetChunk(ctx, bookID, 0)
	if err != nil {
		b.sendError(ctx, chatID, msgErrGetFirstChunk)
		return
	}

	if err := b.bookSender.SendNextChunk(ctx, user.ID, bookID, chatID, chunk.Text, 0); err != nil {
		b.sendError(ctx, chatID, msgErrSendChunk)
		return
	}

	response := fmt.Sprintf(msgStartedReadingF, book.Title, book.TotalChunks)

	// Add autopause notification if any books were paused
	if pausedCount > 0 {
		response += fmt.Sprintf(msgAutoPausedSuffixF, pausedCount)
	}

	b.sendWithNextButton(ctx, chatID, response)
}

func (b *BotOrchestrator) cmdNextChunk(ctx context.Context, user *repository.User, chatID string) {
	// Get active reading sessions for this user
	activeReadings, err := b.progressRepo.GetActiveReadingsByUser(ctx, user.ID)
	if err != nil {
		b.sendError(ctx, chatID, msgErrGetProgress)
		return
	}

	var userProgress *repository.ReadingProgress
	if len(activeReadings) > 0 {
		userProgress = activeReadings[0]
	}

	if userProgress == nil {
		b.sendMessage(ctx, chatID, msgNotReadingStart)
		return
	}

	// Get the book
	book, err := b.bookManager.GetBook(ctx, userProgress.BookID)
	if err != nil {
		b.sendError(ctx, chatID, msgErrGetBookInfo)
		return
	}

	// Check if finished
	if userProgress.CurrentChunk >= book.TotalChunks {
		b.sendMessage(ctx, chatID, fmt.Sprintf(msgCongratulationsF, book.Title))
		return
	}

	// Send multiple chunks based on reading speed
	chunksToSend := userProgress.ReadingSpeed
	chunksSent := 0

	// Send first chunk synchronously for immediate feedback
	firstChunkIndex := userProgress.CurrentChunk
	if firstChunkIndex >= book.TotalChunks {
		b.sendMessage(ctx, chatID, fmt.Sprintf(msgCongratulationsF, book.Title))
		return
	}

	chunk, err := b.bookManager.GetChunk(ctx, userProgress.BookID, firstChunkIndex)
	if err != nil {
		b.sendError(ctx, chatID, fmt.Sprintf(msgErrGetChunkF, err))
		return
	}

	if err := b.bookSender.SendNextChunk(ctx, user.ID, userProgress.BookID, chatID, chunk.Text, firstChunkIndex); err != nil {
		b.sendError(ctx, chatID, msgErrSendChunk)
		return
	}
	chunksSent++

	// Single-chunk request: send progress synchronously and return (no goroutine needed)
	if chunksToSend <= 1 {
		b.sendChunkProgress(ctx, user.ID, userProgress.BookID, chatID, chunksSent, book)
		return
	}

	// Remaining chunks sent in background (PERF-02, D-04)
	remainingChunks := chunksToSend - 1
	b.sendMessage(ctx, chatID, fmt.Sprintf(msgSendingMoreChunksF, remainingChunks))

	// Capture values for goroutine closure
	startIndex := firstChunkIndex + 1
	userID := user.ID
	bookID := userProgress.BookID
	totalChunks := book.TotalChunks

	go func() {
		// Goroutine-level panic recovery — handleMessage's recover does NOT cover goroutines (D-05)
		defer func() {
			if r := recover(); r != nil {
				log.Printf("🔥 PANIC in chunk delivery goroutine: %v\n%s", r, debug.Stack())
			}
		}()

		// Use parent context for cancellation support
		sent := 0

		for i := 0; i < remainingChunks; i++ {
			// Check if context was cancelled (shutdown signal)
			select {
			case <-ctx.Done():
				log.Printf("⚠️ Chunk delivery cancelled (sent %d/%d chunks)", sent, remainingChunks)
				return
			default:
			}

			currentChunkIndex := startIndex + i
			if currentChunkIndex >= totalChunks {
				break
			}

			// Typing indicator + delay between chunks
			if err := b.messagingClient.SendTyping(ctx, chatID); err != nil {
				log.Printf("⚠️ Failed to send typing indicator: %v", err)
			}
			time.Sleep(2 * time.Second)

			chunk, err := b.bookManager.GetChunk(ctx, bookID, currentChunkIndex)
			if err != nil {
				log.Printf("❌ Background chunk delivery failed (get chunk %d): %v", currentChunkIndex, err)
				b.sendMessage(ctx, chatID, fmt.Sprintf(msgFailedGetChunkRetryF, currentChunkIndex+1))
				return
			}

			if err := b.bookSender.SendNextChunk(ctx, userID, bookID, chatID, chunk.Text, currentChunkIndex); err != nil {
				log.Printf("❌ Background chunk delivery failed (send chunk %d): %v", currentChunkIndex, err)
				b.sendMessage(ctx, chatID, msgFailedSendChunkRetry)
				return
			}
			sent++
		}

		// Send progress update after background delivery completes
		b.sendChunkProgress(ctx, userID, bookID, chatID, sent+1, book)
	}()
}

// sendChunkProgress refreshes reading progress and sends a status update to the user.
func (b *BotOrchestrator) sendChunkProgress(ctx context.Context, userID, bookID, chatID string, chunksSent int, book *repository.Book) {
	userProgress, err := b.progressRepo.GetByUserAndBook(ctx, userID, bookID)
	if err != nil {
		log.Printf("⚠️ Failed to refresh progress: %v", err)
		return
	}

	percentage := 0
	if book.TotalChunks > 0 {
		percentage = userProgress.CurrentChunk * 100 / book.TotalChunks
	}
	if userProgress.CurrentChunk >= book.TotalChunks {
		b.sendMessage(ctx, chatID, fmt.Sprintf(msgCongratulationsF, book.Title))
	} else {
		progress := fmt.Sprintf(msgChunkProgressF,
			chunksSent,
			userProgress.CurrentChunk,
			book.TotalChunks,
			percentage)
		b.sendWithNextButton(ctx, chatID, progress)
	}
}

func (b *BotOrchestrator) cmdPauseReading(ctx context.Context, user *repository.User, chatID string) {
	// Get active reading sessions for this user
	activeReadings, err := b.progressRepo.GetActiveReadingsByUser(ctx, user.ID)
	if err != nil {
		b.sendError(ctx, chatID, msgErrGetProgress)
		return
	}

	var userProgress *repository.ReadingProgress
	if len(activeReadings) > 0 {
		userProgress = activeReadings[0]
	}

	if userProgress == nil {
		b.sendMessage(ctx, chatID, msgNotReadingShort)
		return
	}

	// Get book name
	book, _ := b.bookManager.GetBook(ctx, userProgress.BookID)
	bookTitle := msgDefaultBookTitle
	if book != nil {
		bookTitle = book.Title
	}

	// Pause it
	if err := b.bookSender.PauseReading(ctx, user.ID, userProgress.BookID); err != nil {
		b.sendError(ctx, chatID, fmt.Sprintf(msgErrPauseF, err))
		return
	}

	b.sendMessage(ctx, chatID, fmt.Sprintf(msgPausedF, bookTitle))
}

func (b *BotOrchestrator) cmdResumeReading(ctx context.Context, user *repository.User, chatID string) {
	// Get all paused readings for this user
	pausedReadings, err := b.progressRepo.GetPausedReadingsByUser(ctx, user.ID)
	if err != nil {
		b.sendError(ctx, chatID, msgErrGetPausedReadings)
		return
	}

	if len(pausedReadings) == 0 {
		b.sendMessage(ctx, chatID, msgNoPausedBooks)
		return
	}

	// If there's only one paused book, resume it automatically
	if len(pausedReadings) == 1 {
		progress := pausedReadings[0]

		// Get book info
		book, err := b.bookManager.GetBook(ctx, progress.BookID)
		if err != nil {
			b.sendError(ctx, chatID, msgErrGetBookInfo)
			return
		}

		// Pause all other books and resume this one
		_, err = b.bookSender.PauseAllUserReadingsExcept(ctx, user.ID, progress.BookID)
		if err != nil {
			log.Printf("⚠️ Failed to autopause other readings: %v", err)
		}

		// Resume the book
		if err := b.bookSender.ResumeReading(ctx, user.ID, progress.BookID); err != nil {
			b.sendError(ctx, chatID, fmt.Sprintf(msgErrResumeF, err))
			return
		}

		percentage := 0
		if book.TotalChunks > 0 {
			percentage = progress.CurrentChunk * 100 / book.TotalChunks
		}
		b.sendWithNextButton(ctx, chatID, fmt.Sprintf(msgResumedF,
			book.Title, progress.CurrentChunk, book.TotalChunks, percentage))
		return
	}

	// If there are multiple paused books, show a list
	var response strings.Builder
	response.WriteString(msgPausedBooksHeader)
	response.WriteString(msgPausedBooksIntro)

	for i, progress := range pausedReadings {
		book, err := b.bookManager.GetBook(ctx, progress.BookID)
		if err != nil {
			continue
		}

		percentage := 0
		if book.TotalChunks > 0 {
			percentage = progress.CurrentChunk * 100 / book.TotalChunks
		}
		fmt.Fprintf(&response, msgPausedBookItemF, i+1, book.Title)
		fmt.Fprintf(&response, msgPausedBookProgressF, progress.CurrentChunk, book.TotalChunks, percentage)
	}

	b.sendMessage(ctx, chatID, response.String())
}

func (b *BotOrchestrator) cmdSetSpeed(ctx context.Context, user *repository.User, chatID string, speed int) {
	const maxSpeed = 10
	if speed < 1 {
		b.sendMessage(ctx, chatID, msgSpeedAtLeast1)
		return
	}
	
	if speed > maxSpeed {
		b.sendMessage(ctx, chatID, fmt.Sprintf(msgSpeedAtMostF, maxSpeed, maxSpeed))
		return
	}

	// Get active reading sessions for this user
	activeReadings, err := b.progressRepo.GetActiveReadingsByUser(ctx, user.ID)
	if err != nil {
		b.sendError(ctx, chatID, msgErrGetProgress)
		return
	}

	var userProgress *repository.ReadingProgress
	if len(activeReadings) > 0 {
		userProgress = activeReadings[0]
	}

	if userProgress == nil {
		b.sendMessage(ctx, chatID, msgNotReadingStart)
		return
	}

	// Get book name
	book, _ := b.bookManager.GetBook(ctx, userProgress.BookID)
	bookTitle := msgDefaultBookTitle
	if book != nil {
		bookTitle = book.Title
	}

	// Set the speed
	if err := b.bookSender.SetReadingSpeed(ctx, user.ID, userProgress.BookID, speed); err != nil {
		b.sendError(ctx, chatID, fmt.Sprintf(msgErrSetSpeedF, err))
		return
	}

	b.sendMessage(ctx, chatID, fmt.Sprintf(msgSpeedUpdatedF, bookTitle, speed))
}
