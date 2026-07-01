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

// ListVisibleToUserPaginated returns a page of books visible to the user,
// optionally filtered by category. Returns books and total count.
func (bm *BookManager) ListVisibleToUserPaginated(ctx context.Context, userID, category string, page, pageSize int) ([]*repository.Book, int, error) {
	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}
	return bm.bookRepo.ListVisibleToUserPaginated(ctx, userID, category, offset, pageSize)
}

// SearchVisibleToUser searches books by title, author, or category.
func (bm *BookManager) SearchVisibleToUser(ctx context.Context, userID, query string, limit int) ([]*repository.Book, error) {
	return bm.bookRepo.SearchVisibleToUser(ctx, userID, query, limit)
}

// ListCategoriesVisibleToUser returns the distinct categories of books visible
// to the user, sorted alphabetically.
func (bm *BookManager) ListCategoriesVisibleToUser(ctx context.Context, userID string) ([]string, error) {
	return bm.bookRepo.ListCategoriesVisibleToUser(ctx, userID)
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
