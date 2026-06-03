package core

import (
	"context"
	"fmt"
	"log"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/repository"
)

// BookSender handles sending book chunks to users
type BookSender struct {
	messagingClient adapters.MessagingClient
	bookRepo        repository.BookRepository
	progressRepo    repository.ProgressRepository
	messageRepo     repository.MessageRepository
}

// NewBookSender creates a new book sender
func NewBookSender(
	client adapters.MessagingClient,
	bookRepo repository.BookRepository,
	progressRepo repository.ProgressRepository,
	messageRepo repository.MessageRepository,
) *BookSender {
	return &BookSender{
		messagingClient: client,
		bookRepo:        bookRepo,
		progressRepo:    progressRepo,
		messageRepo:     messageRepo,
	}
}

// SendNextChunk sends the next chunk of a book to a user
func (s *BookSender) SendNextChunk(ctx context.Context, userID, bookID, chatID string, chunkText string, chunkNumber int) error {
	// Send the message
	msg := adapters.OutgoingMessage{
		ChatID: chatID,
		Text:   chunkText,
	}

	if err := s.messagingClient.SendMessage(ctx, msg); err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	// Record the sent message
	sentMsg := &repository.SentMessage{
		UserID:      userID,
		BookID:      bookID,
		ChunkNumber: chunkNumber,
		MessageText: chunkText,
	}

	if err := s.messageRepo.Create(ctx, sentMsg); err != nil {
		log.Printf("⚠️ Failed to record sent message: %v", err)
		// Don't fail the whole operation if we can't record
	}

	// Get total chunks for completion check
	book, err := s.bookRepo.GetByID(ctx, bookID)
	if err != nil {
		return fmt.Errorf("failed to get book info: %w", err)
	}

	// Atomically increment progress with optimistic locking
	// This prevents race conditions when multiple !next commands run concurrently
	_, err = s.progressRepo.IncrementChunk(ctx, userID, bookID, chunkNumber, book.TotalChunks)
	if err != nil {
		return fmt.Errorf("failed to update progress: %w", err)
	}

	return nil
}

// StartReading initializes a new reading session
func (s *BookSender) StartReading(ctx context.Context, userID, bookID string) error {
	// Check if progress already exists
	_, err := s.progressRepo.GetByUserAndBook(ctx, userID, bookID)
	if err == nil {
		return fmt.Errorf("reading session already exists")
	}

	// Create new progress record
	progress := &repository.ReadingProgress{
		UserID:       userID,
		BookID:       bookID,
		CurrentChunk: 0,
		ReadingSpeed: 1, // Default: 1 message at a time
		IsPaused:     false,
	}

	if err := s.progressRepo.Create(ctx, progress); err != nil {
		return fmt.Errorf("failed to create progress: %w", err)
	}

	return nil
}

// PauseReading pauses a reading session
func (s *BookSender) PauseReading(ctx context.Context, userID, bookID string) error {
	progress, err := s.progressRepo.GetByUserAndBook(ctx, userID, bookID)
	if err != nil {
		return fmt.Errorf("reading session not found: %w", err)
	}

	progress.IsPaused = true

	if err := s.progressRepo.Update(ctx, progress); err != nil {
		return fmt.Errorf("failed to pause reading: %w", err)
	}

	return nil
}

// ResumeReading resumes a paused reading session
func (s *BookSender) ResumeReading(ctx context.Context, userID, bookID string) error {
	progress, err := s.progressRepo.GetByUserAndBook(ctx, userID, bookID)
	if err != nil {
		return fmt.Errorf("reading session not found: %w", err)
	}

	progress.IsPaused = false

	if err := s.progressRepo.Update(ctx, progress); err != nil {
		return fmt.Errorf("failed to resume reading: %w", err)
	}

	return nil
}

// SetReadingSpeed changes the reading speed for a reading session
func (s *BookSender) SetReadingSpeed(ctx context.Context, userID, bookID string, speed int) error {
	if speed < 1 {
		return fmt.Errorf("speed must be at least 1")
	}
	
	const maxSpeed = 10
	if speed > maxSpeed {
		return fmt.Errorf("speed must be at most %d (to prevent API spam)", maxSpeed)
	}

	progress, err := s.progressRepo.GetByUserAndBook(ctx, userID, bookID)
	if err != nil {
		return fmt.Errorf("reading session not found: %w", err)
	}

	progress.ReadingSpeed = speed

	if err := s.progressRepo.Update(ctx, progress); err != nil {
		return fmt.Errorf("failed to update reading speed: %w", err)
	}

	return nil
}

// PauseAllUserReadingsExcept pauses all active reading sessions for a user except the specified book
func (s *BookSender) PauseAllUserReadingsExcept(ctx context.Context, userID, exceptBookID string) (int, error) {
	// Get all active readings for this user
	activeReadings, err := s.progressRepo.GetActiveReadingsByUser(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("failed to get active readings: %w", err)
	}

	pausedCount := 0
	for _, progress := range activeReadings {
		// Skip the book we want to keep active
		if progress.BookID == exceptBookID {
			continue
		}

		// Pause this reading session
		progress.IsPaused = true
		if err := s.progressRepo.Update(ctx, progress); err != nil {
			log.Printf("⚠️ Failed to pause reading for book %s: %v", progress.BookID, err)
			continue
		}

		pausedCount++
	}

	return pausedCount, nil
}
