package service

import (
	"context"
	"fmt"

	"github.com/kuma-ninja/aibook/internal/repository"
)

// BookManager is a thin read-side facade over the book and chunk repositories.
//
// Ingestion (PDF parsing, blob upload, chunk persistence) lives in a separate
// service; this codebase only consumes already-populated rows.
type BookManager struct {
	bookRepo  repository.BookRepository
	chunkRepo repository.ChunkRepository
}

// NewBookManager constructs a read-only BookManager.
func NewBookManager(bookRepo repository.BookRepository, chunkRepo repository.ChunkRepository) *BookManager {
	return &BookManager{
		bookRepo:  bookRepo,
		chunkRepo: chunkRepo,
	}
}

// GetBook retrieves a book by ID.
func (bm *BookManager) GetBook(ctx context.Context, bookID string) (*repository.Book, error) {
	return bm.bookRepo.GetByID(ctx, bookID)
}

// ListBooks returns every book in the catalog (public + every user's private).
// For per-user views, use ListVisibleToUser.
func (bm *BookManager) ListBooks(ctx context.Context) ([]*repository.Book, error) {
	return bm.bookRepo.List(ctx)
}

// ListVisibleToUser returns public books plus those privately owned by userID.
func (bm *BookManager) ListVisibleToUser(ctx context.Context, userID string) ([]*repository.Book, error) {
	return bm.bookRepo.ListVisibleToUser(ctx, userID)
}

// DeleteBook removes a book and all its chunks (via cascade).
func (bm *BookManager) DeleteBook(ctx context.Context, bookID string) error {
	return bm.bookRepo.Delete(ctx, bookID)
}

// GetChunk retrieves a specific chunk from a book, along with the book's total
// chunk count so callers can compute progress.
func (bm *BookManager) GetChunk(ctx context.Context, bookID string, chunkNumber int) (*BookChunk, error) {
	book, err := bm.bookRepo.GetByID(ctx, bookID)
	if err != nil {
		return nil, fmt.Errorf("book not found: %w", err)
	}

	dbChunk, err := bm.chunkRepo.GetByBookAndNumber(ctx, bookID, chunkNumber)
	if err != nil {
		return nil, err
	}

	return &BookChunk{
		BookID:      bookID,
		ChunkNumber: chunkNumber,
		Text:        dbChunk.Text,
		TotalChunks: book.TotalChunks,
	}, nil
}
