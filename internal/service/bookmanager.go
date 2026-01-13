package service

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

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

// AutoloadBooks scans the books directory and loads all PDFs that aren't already in the database
func (bm *BookManager) AutoloadBooks(ctx context.Context, chunkSize int) error {
	log.Printf("📚 Scanning books directory: %s", bm.booksDir)

	// Check if books directory exists
	if _, err := os.Stat(bm.booksDir); os.IsNotExist(err) {
		log.Printf("⚠️ Books directory doesn't exist, creating: %s", bm.booksDir)
		if err := os.MkdirAll(bm.booksDir, 0755); err != nil {
			return fmt.Errorf("failed to create books directory: %w", err)
		}
		return nil
	}

	// Get all existing books from database
	existingBooks, err := bm.bookRepo.List(ctx)
	if err != nil {
		return fmt.Errorf("failed to list existing books: %w", err)
	}

	// Create a map of existing book paths for quick lookup
	existingPaths := make(map[string]bool)
	for _, book := range existingBooks {
		existingPaths[book.PDFPath] = true
	}

	// Scan directory for PDF files
	entries, err := os.ReadDir(bm.booksDir)
	if err != nil {
		return fmt.Errorf("failed to read books directory: %w", err)
	}

	loadedCount := 0
	skippedCount := 0

	for _, entry := range entries {
		// Skip directories and non-PDF files
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".pdf") {
			continue
		}

		pdfPath := filepath.Join(bm.booksDir, entry.Name())

		// Skip if already loaded
		if existingPaths[pdfPath] {
			log.Printf("⏭️ Skipping already loaded: %s", entry.Name())
			skippedCount++
			continue
		}

		// Extract title from filename (remove .pdf extension)
		title := strings.TrimSuffix(entry.Name(), ".pdf")

		log.Printf("📖 Loading new book: %s", title)

		// Load the book
		_, err := bm.LoadBook(ctx, entry.Name(), title, "Unknown Author", chunkSize)
		if err != nil {
			log.Printf("❌ Failed to load %s: %v", entry.Name(), err)
			continue
		}

		log.Printf("✅ Successfully loaded: %s", title)
		loadedCount++
	}

	if loadedCount > 0 {
		log.Printf("📚 Autoload complete: %d new book(s) loaded, %d skipped", loadedCount, skippedCount)
	} else {
		log.Printf("📚 Autoload complete: No new books found (%d already loaded)", skippedCount)
	}

	return nil
}
