package core

import (
	"context"
	"fmt"
	"log"
	"runtime/debug"
	"strings"
	"time"

	"github.com/kuma-ninja/aibook/internal/repository"
)

func (b *BotOrchestrator) cmdStartReading(ctx context.Context, user *repository.User, chatID string, parts []string) {
	if len(parts) < 2 {
		b.sendMessage(ctx, chatID, "❌ Usage: `!start <book-id>`\n\nUse `!books` to see available books.")
		return
	}

	bookID := parts[1]

	book, err := b.bookManager.GetBook(ctx, bookID)
	if err != nil {
		b.sendError(ctx, chatID, "Book not found. Use `!books` to see available books.")
		return
	}

	// Check if user already has a reading session for this book
	existingProgress, err := b.progressRepo.GetByUserAndBook(ctx, user.ID, bookID)
	if err != nil && !strings.Contains(err.Error(), "not found") {
		// Real database error - not just "not found"
		b.sendError(ctx, chatID, "Database error while checking reading progress")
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
				b.sendError(ctx, chatID, fmt.Sprintf("Failed to resume reading: %v", err))
				return
			}

			percentage := 0
			if book.TotalChunks > 0 {
				percentage = existingProgress.CurrentChunk * 100 / book.TotalChunks
			}
			response := fmt.Sprintf("▶️ **Resumed: %s**\n\nProgress: %d/%d chunks (%d%%)\n\nUse `!next` to continue reading.",
				book.Title, existingProgress.CurrentChunk, book.TotalChunks, percentage)

			if pausedCount > 0 {
				response += fmt.Sprintf("\n\n⏸️ Auto-paused %d other book(s).", pausedCount)
			}

			b.sendMessage(ctx, chatID, response)
			return
		} else {
			// Already active
			if pausedCount > 0 {
				b.sendMessage(ctx, chatID, fmt.Sprintf("📖 **%s** is now your active book.\n\n⏸️ Paused %d other book(s). Use `!next` to continue.", book.Title, pausedCount))
			} else {
				b.sendMessage(ctx, chatID, "📖 You're already reading this book! Use `!next` to continue.")
			}
			return
		}
	}

	// Book doesn't exist - create new reading session
	if err := b.bookSender.StartReading(ctx, user.ID, bookID); err != nil {
		b.sendError(ctx, chatID, fmt.Sprintf("Failed to start reading: %v", err))
		return
	}

	chunk, err := b.bookManager.GetChunk(ctx, bookID, 0)
	if err != nil {
		b.sendError(ctx, chatID, "Failed to get first chunk")
		return
	}

	if err := b.bookSender.SendNextChunk(ctx, user.ID, bookID, chatID, chunk.Text, 0); err != nil {
		b.sendError(ctx, chatID, "Failed to send chunk")
		return
	}

	response := fmt.Sprintf(`📖 **Started Reading: %s**

Chunk 1/%d sent!

Use \"!next\" for the next chunk.
Ask me questions about what you've read!`, book.Title, book.TotalChunks)

	// Add autopause notification if any books were paused
	if pausedCount > 0 {
		response += fmt.Sprintf("\n\n⏸️ Auto-paused %d other book(s).", pausedCount)
	}

	b.sendMessage(ctx, chatID, response)
}

func (b *BotOrchestrator) cmdNextChunk(ctx context.Context, user *repository.User, chatID string) {
	// Get active reading sessions for this user
	activeReadings, err := b.progressRepo.GetActiveReadingsByUser(ctx, user.ID)
	if err != nil {
		b.sendError(ctx, chatID, "Failed to get reading progress")
		return
	}

	var userProgress *repository.ReadingProgress
	if len(activeReadings) > 0 {
		userProgress = activeReadings[0]
	}

	if userProgress == nil {
		b.sendMessage(ctx, chatID, "📚 You're not currently reading any book.\n\nUse `!start <book-id>` to begin!")
		return
	}

	// Get the book
	book, err := b.bookManager.GetBook(ctx, userProgress.BookID)
	if err != nil {
		b.sendError(ctx, chatID, "Failed to get book info")
		return
	}

	// Check if finished
	if userProgress.CurrentChunk >= book.TotalChunks {
		b.sendMessage(ctx, chatID, fmt.Sprintf("🎉 **Congratulations!**\n\nYou've finished reading **%s**!\n\nUse `!books` to see other books.", book.Title))
		return
	}

	// Send multiple chunks based on reading speed
	chunksToSend := userProgress.ReadingSpeed
	chunksSent := 0

	// Send first chunk synchronously for immediate feedback
	firstChunkIndex := userProgress.CurrentChunk
	if firstChunkIndex >= book.TotalChunks {
		b.sendMessage(ctx, chatID, fmt.Sprintf("🎉 **Congratulations!**\n\nYou've finished reading **%s**!\n\nUse `!books` to see other books.", book.Title))
		return
	}

	chunk, err := b.bookManager.GetChunk(ctx, userProgress.BookID, firstChunkIndex)
	if err != nil {
		b.sendError(ctx, chatID, fmt.Sprintf("Failed to get chunk: %v", err))
		return
	}

	if err := b.bookSender.SendNextChunk(ctx, user.ID, userProgress.BookID, chatID, chunk.Text, firstChunkIndex); err != nil {
		b.sendError(ctx, chatID, "Failed to send chunk")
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
	b.sendMessage(ctx, chatID, fmt.Sprintf("📖 Sending %d more chunk(s) in the background...", remainingChunks))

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
				b.sendMessage(ctx, chatID, fmt.Sprintf("❌ Failed to get chunk %d. Use `!next` to retry.", currentChunkIndex+1))
				return
			}

			if err := b.bookSender.SendNextChunk(ctx, userID, bookID, chatID, chunk.Text, currentChunkIndex); err != nil {
				log.Printf("❌ Background chunk delivery failed (send chunk %d): %v", currentChunkIndex, err)
				b.sendMessage(ctx, chatID, "❌ Failed to send chunk. Use `!next` to retry.")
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
		b.sendMessage(ctx, chatID, fmt.Sprintf("🎉 **Congratulations!**\n\nYou've finished reading **%s**!\n\nUse `!books` to see other books.", book.Title))
	} else {
		progress := fmt.Sprintf("📖 Sent %d chunk(s) | Progress: %d/%d (%d%% complete)",
			chunksSent,
			userProgress.CurrentChunk,
			book.TotalChunks,
			percentage)
		b.sendMessage(ctx, chatID, progress)
	}
}

func (b *BotOrchestrator) cmdPauseReading(ctx context.Context, user *repository.User, chatID string) {
	// Get active reading sessions for this user
	activeReadings, err := b.progressRepo.GetActiveReadingsByUser(ctx, user.ID)
	if err != nil {
		b.sendError(ctx, chatID, "Failed to get reading progress")
		return
	}

	var userProgress *repository.ReadingProgress
	if len(activeReadings) > 0 {
		userProgress = activeReadings[0]
	}

	if userProgress == nil {
		b.sendMessage(ctx, chatID, "📚 You're not currently reading any book.")
		return
	}

	// Get book name
	book, _ := b.bookManager.GetBook(ctx, userProgress.BookID)
	bookTitle := "your book"
	if book != nil {
		bookTitle = book.Title
	}

	// Pause it
	if err := b.bookSender.PauseReading(ctx, user.ID, userProgress.BookID); err != nil {
		b.sendError(ctx, chatID, fmt.Sprintf("Failed to pause: %v", err))
		return
	}

	b.sendMessage(ctx, chatID, fmt.Sprintf("⏸️ **Paused**\n\n%s has been paused.\nUse `!resume` to continue.", bookTitle))
}

func (b *BotOrchestrator) cmdResumeReading(ctx context.Context, user *repository.User, chatID string) {
	// Get all paused readings for this user
	pausedReadings, err := b.progressRepo.GetPausedReadingsByUser(ctx, user.ID)
	if err != nil {
		b.sendError(ctx, chatID, "Failed to get paused readings")
		return
	}

	if len(pausedReadings) == 0 {
		b.sendMessage(ctx, chatID, "📚 You don't have any paused books.\n\nUse `!books` to see available books and `!start <book-id>` to begin reading!")
		return
	}

	// If there's only one paused book, resume it automatically
	if len(pausedReadings) == 1 {
		progress := pausedReadings[0]

		// Get book info
		book, err := b.bookManager.GetBook(ctx, progress.BookID)
		if err != nil {
			b.sendError(ctx, chatID, "Failed to get book info")
			return
		}

		// Pause all other books and resume this one
		_, err = b.bookSender.PauseAllUserReadingsExcept(ctx, user.ID, progress.BookID)
		if err != nil {
			log.Printf("⚠️ Failed to autopause other readings: %v", err)
		}

		// Resume the book
		if err := b.bookSender.ResumeReading(ctx, user.ID, progress.BookID); err != nil {
			b.sendError(ctx, chatID, fmt.Sprintf("Failed to resume: %v", err))
			return
		}

		percentage := 0
		if book.TotalChunks > 0 {
			percentage = progress.CurrentChunk * 100 / book.TotalChunks
		}
		b.sendMessage(ctx, chatID, fmt.Sprintf("▶️ **Resumed: %s**\n\nProgress: %d/%d chunks (%d%%)\n\nUse `!next` to continue reading.",
			book.Title, progress.CurrentChunk, book.TotalChunks, percentage))
		return
	}

	// If there are multiple paused books, show a list
	var response strings.Builder
	response.WriteString("📚 **Paused Books**\n\n")
	response.WriteString("You have multiple paused books. Use `!start <book-id>` to resume one:\n\n")

	for i, progress := range pausedReadings {
		book, err := b.bookManager.GetBook(ctx, progress.BookID)
		if err != nil {
			continue
		}

		percentage := 0
		if book.TotalChunks > 0 {
			percentage = progress.CurrentChunk * 100 / book.TotalChunks
		}
		response.WriteString(fmt.Sprintf("%d. **%s**\n", i+1, book.Title))
		response.WriteString(fmt.Sprintf("   ID: `%s`\n", book.ID))
		response.WriteString(fmt.Sprintf("   Progress: %d/%d chunks (%d%%)\n\n", progress.CurrentChunk, book.TotalChunks, percentage))
	}

	b.sendMessage(ctx, chatID, response.String())
}

func (b *BotOrchestrator) cmdSetSpeed(ctx context.Context, user *repository.User, chatID string, parts []string) {
	if len(parts) < 2 {
		b.sendMessage(ctx, chatID, "❌ Usage: `!speed <number>`\n\nExample: `!speed 3` (sends 3 messages at a time)")
		return
	}

	// Parse speed value
	var speed int
	if _, err := fmt.Sscanf(parts[1], "%d", &speed); err != nil {
		b.sendMessage(ctx, chatID, "❌ Invalid speed value. Please provide a number.\n\nExample: `!speed 3`")
		return
	}

	const maxSpeed = 10
	if speed < 1 {
		b.sendMessage(ctx, chatID, "❌ Speed must be at least 1.")
		return
	}
	
	if speed > maxSpeed {
		b.sendMessage(ctx, chatID, fmt.Sprintf("❌ Speed must be at most %d (to prevent API spam).\n\nTry a value between 1 and %d.", maxSpeed, maxSpeed))
		return
	}

	// Get active reading sessions for this user
	activeReadings, err := b.progressRepo.GetActiveReadingsByUser(ctx, user.ID)
	if err != nil {
		b.sendError(ctx, chatID, "Failed to get reading progress")
		return
	}

	var userProgress *repository.ReadingProgress
	if len(activeReadings) > 0 {
		userProgress = activeReadings[0]
	}

	if userProgress == nil {
		b.sendMessage(ctx, chatID, "📚 You're not currently reading any book.\n\nUse `!start <book-id>` to begin!")
		return
	}

	// Get book name
	book, _ := b.bookManager.GetBook(ctx, userProgress.BookID)
	bookTitle := "your book"
	if book != nil {
		bookTitle = book.Title
	}

	// Set the speed
	if err := b.bookSender.SetReadingSpeed(ctx, user.ID, userProgress.BookID, speed); err != nil {
		b.sendError(ctx, chatID, fmt.Sprintf("Failed to set speed: %v", err))
		return
	}

	b.sendMessage(ctx, chatID, fmt.Sprintf("⚡ **Reading Speed Updated**\n\n%s will now send %d message(s) at a time.\nUse `!next` to continue reading.", bookTitle, speed))
}
