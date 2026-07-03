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

// Book represents a book in the system.
//
// OwnerUserID controls visibility:
//   - nil       → public library, visible to every user
//   - non-nil   → private to that user
type Book struct {
	ID          string
	Title       string
	Author      string
	Category    string  // e.g. "literatura-brasileira"; empty = uncategorized
	BlobURL     string  // URL of the PDF in Azure Blob Storage
	TotalChunks int     // Total number of text chunks
	OwnerUserID *string
	CreatedAt   time.Time
}

// BookChunk represents a pre-processed text chunk stored in the database
type BookChunk struct {
	ID          string
	BookID      string
	ChunkNumber int
	Text        string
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

// Feedback is a piece of feedback a user left about the bot/service (not a
// question about a book). UserID is denormalized alongside Platform/Username so
// the record stays readable even if the user is later deleted.
type Feedback struct {
	ID        string
	UserID    string // may be empty if the author was later deleted
	Platform  string
	Username  string
	Message   string
	CreatedAt time.Time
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

	// GetByID retrieves a book by ID. Returns the book regardless of ownership;
	// callers are responsible for enforcing access if needed.
	GetByID(ctx context.Context, id string) (*Book, error)

	// List retrieves every book in the catalog (public + every user's private).
	// Use ListVisibleToUser for per-user filtered reads.
	List(ctx context.Context) ([]*Book, error)

	// ListVisibleToUser returns public books (owner_user_id IS NULL) plus
	// books privately owned by the given user.
	ListVisibleToUser(ctx context.Context, userID string) ([]*Book, error)

	// ListVisibleToUserPaginated returns a page of books visible to the user,
	// optionally filtered by category. Results are sorted by title.
	// Returns the books and total count (for pagination).
	ListVisibleToUserPaginated(ctx context.Context, userID, category string, offset, limit int) ([]*Book, int, error)

	// SearchVisibleToUser searches books by title, author, or category using
	// case-insensitive substring matching. Results sorted by title, capped at limit.
	SearchVisibleToUser(ctx context.Context, userID, query string, limit int) ([]*Book, error)

	// ListCategoriesVisibleToUser returns the distinct, non-empty categories of
	// books visible to the user (public + their own), sorted alphabetically.
	ListCategoriesVisibleToUser(ctx context.Context, userID string) ([]string, error)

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

	// IncrementChunk atomically increments the current chunk for a user/book with optimistic locking.
	// Returns the new progress state after increment, or error if the expected chunk doesn't match.
	// This prevents race conditions when multiple !next commands run concurrently.
	IncrementChunk(ctx context.Context, userID, bookID string, expectedChunk int, totalChunks int) (*ReadingProgress, error)

	// GetActiveReadings retrieves all non-paused, non-completed reading sessions
	GetActiveReadings(ctx context.Context) ([]*ReadingProgress, error)

	// GetActiveReadingsByUser retrieves all active reading sessions for a specific user
	GetActiveReadingsByUser(ctx context.Context, userID string) ([]*ReadingProgress, error)

	// GetPausedReadingsByUser retrieves all paused reading sessions for a specific user
	GetPausedReadingsByUser(ctx context.Context, userID string) ([]*ReadingProgress, error)

	// Delete removes a progress record
	Delete(ctx context.Context, id string) error
}

// ChunkRepository handles pre-processed book chunk persistence
type ChunkRepository interface {
	// CreateBatch inserts all chunks for a book in a single transaction
	CreateBatch(ctx context.Context, chunks []*BookChunk) error

	// GetByBookAndNumber retrieves a specific chunk
	GetByBookAndNumber(ctx context.Context, bookID string, chunkNumber int) (*BookChunk, error)

	// GetByBookAndNumbers retrieves multiple chunks by their numbers, ordered by chunk_number ASC
	GetByBookAndNumbers(ctx context.Context, bookID string, chunkNumbers []int) ([]*BookChunk, error)

	// CountByBook returns the total number of chunks stored for a book
	CountByBook(ctx context.Context, bookID string) (int, error)
}

// FeedbackRepository handles user feedback persistence
type FeedbackRepository interface {
	// Create records a piece of user feedback
	Create(ctx context.Context, fb *Feedback) error

	// List returns feedback, most recent first, capped at limit
	List(ctx context.Context, limit int) ([]*Feedback, error)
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
