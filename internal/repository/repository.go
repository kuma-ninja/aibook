package repository

import (
	"context"
	"time"
)

// User represents a bot user
type User struct {
	ID        string    // Platform-specific user ID
	ChatID    string    // Platform-specific chat ID
	Platform  string    // discord, telegram, etc.
	Username  string    // Display name
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Book represents a book in the system
type Book struct {
	ID          string
	Title       string
	Author      string
	PDFPath     string
	TotalChunks int       // Total number of text chunks
	CreatedAt   time.Time
}

// ReadingProgress represents how far a user has read
type ReadingProgress struct {
	ID              string
	UserID          string
	BookID          string
	CurrentChunk    int       // Current position (0-indexed)
	LastSentAt      time.Time // When was the last chunk sent
	CompletedAt     *time.Time // When finished reading (nil if not finished)
	ReadingSpeed    int       // Number of messages to send at once (configurable)
	IsPaused        bool
}

// SentMessage represents a message that was sent (for history)
type SentMessage struct {
	ID          string
	UserID      string
	BookID      string
	ChunkNumber int
	MessageText string
	SentAt      time.Time
}

// UserRepository handles user data persistence
type UserRepository interface {
	// Create creates a new user
	Create(ctx context.Context, user *User) error

	// GetByID retrieves a user by their ID
	GetByID(ctx context.Context, id string) (*User, error)

	// GetByChatID retrieves a user by their chat ID and platform
	GetByChatID(ctx context.Context, chatID, platform string) (*User, error)

	// Update updates an existing user
	Update(ctx context.Context, user *User) error

	// Delete removes a user
	Delete(ctx context.Context, id string) error
}

// BookRepository handles book data persistence
type BookRepository interface {
	// Create creates a new book record
	Create(ctx context.Context, book *Book) error

	// GetByID retrieves a book by ID
	GetByID(ctx context.Context, id string) (*Book, error)

	// List retrieves all books
	List(ctx context.Context) ([]*Book, error)

	// Update updates an existing book
	Update(ctx context.Context, book *Book) error

	// Delete removes a book
	Delete(ctx context.Context, id string) error
}

// ProgressRepository handles reading progress persistence
type ProgressRepository interface {
	// Create creates a new reading progress record
	Create(ctx context.Context, progress *ReadingProgress) error

	// GetByUserAndBook retrieves progress for a specific user and book
	GetByUserAndBook(ctx context.Context, userID, bookID string) (*ReadingProgress, error)

	// Update updates reading progress
	Update(ctx context.Context, progress *ReadingProgress) error

	// GetActiveReadings retrieves all non-paused, non-completed reading sessions
	GetActiveReadings(ctx context.Context) ([]*ReadingProgress, error)

	// GetActiveReadingsByUser retrieves all active reading sessions for a specific user
	GetActiveReadingsByUser(ctx context.Context, userID string) ([]*ReadingProgress, error)

	// GetPausedReadingsByUser retrieves all paused reading sessions for a specific user
	GetPausedReadingsByUser(ctx context.Context, userID string) ([]*ReadingProgress, error)

	// Delete removes a progress record
	Delete(ctx context.Context, id string) error
}

// MessageRepository handles sent message history
type MessageRepository interface {
	// Create records a sent message
	Create(ctx context.Context, msg *SentMessage) error

	// GetByUserAndBook retrieves message history for a user's book
	GetByUserAndBook(ctx context.Context, userID, bookID string, limit int) ([]*SentMessage, error)

	// GetChunksReadByUser retrieves all chunk numbers that have been sent to a user for a book
	GetChunksReadByUser(ctx context.Context, userID, bookID string) ([]int, error)
}
