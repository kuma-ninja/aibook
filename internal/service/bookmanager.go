package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kuma-ninja/aibook/internal/repository"
)

// BookManager handles book loading and management
type BookManager struct {
	pdfParser PDFParser
	bookRepo  repository.BookRepository
	booksDir  string
}

// NewBookManager creates a new book manager
func NewBookManager(parser PDFParser, bookRepo repository.BookRepository, booksDir string) *BookManager {
	return &BookManager{
		pdfParser: parser,
		bookRepo:  bookRepo,
		booksDir:  booksDir,
	}
}

// LoadBook loads a PDF from the books directory and parses it
func (bm *BookManager) LoadBook(ctx context.Context, filename, title, author string, chunkSize int) (*repository.Book, error) {
	// Build full path
	pdfPath := filepath.Join(bm.booksDir, filename)

	// Check if file exists
	if _, err := os.Stat(pdfPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("PDF file not found: %s", filename)
	}

	// Parse the PDF
	chunks, err := bm.pdfParser.ParsePDF(ctx, pdfPath, chunkSize)
	if err != nil {
		return nil, fmt.Errorf("failed to parse PDF: %w", err)
	}

	if len(chunks) == 0 {
		return nil, fmt.Errorf("PDF contains no text")
	}

	// Create book record
	book := &repository.Book{
		Title:       title,
		Author:      author,
		PDFPath:     pdfPath,
		TotalChunks: len(chunks),
	}

	if err := bm.bookRepo.Create(ctx, book); err != nil {
		return nil, fmt.Errorf("failed to create book record: %w", err)
	}

	return book, nil
}

// GetBook retrieves a book by ID
func (bm *BookManager) GetBook(ctx context.Context, bookID string) (*repository.Book, error) {
	return bm.bookRepo.GetByID(ctx, bookID)
}

// ListBooks returns all available books
func (bm *BookManager) ListBooks(ctx context.Context) ([]*repository.Book, error) {
	return bm.bookRepo.List(ctx)
}

// DeleteBook removes a book
func (bm *BookManager) DeleteBook(ctx context.Context, bookID string) error {
	return bm.bookRepo.Delete(ctx, bookID)
}

// GetChunk retrieves a specific chunk from a book
func (bm *BookManager) GetChunk(ctx context.Context, bookID string, chunkNumber int) (*BookChunk, error) {
	// Get the book
	book, err := bm.bookRepo.GetByID(ctx, bookID)
	if err != nil {
		return nil, fmt.Errorf("book not found: %w", err)
	}

	// Parse the PDF to get the chunk
	// Note: In production, we'd cache these chunks in the database
	chunks, err := bm.pdfParser.ParsePDF(ctx, book.PDFPath, 500) // Use default chunk size
	if err != nil {
		return nil, fmt.Errorf("failed to parse PDF: %w", err)
	}

	if chunkNumber < 0 || chunkNumber >= len(chunks) {
		return nil, fmt.Errorf("chunk number out of range: %d (max: %d)", chunkNumber, len(chunks)-1)
	}

	chunk := chunks[chunkNumber]
	chunk.BookID = bookID

	return &chunk, nil
}
