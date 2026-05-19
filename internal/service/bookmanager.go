package service

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/kuma-ninja/aibook/internal/repository"
)

// BookManager handles book loading and management
type BookManager struct {
	pdfParser   PDFParser
	bookRepo    repository.BookRepository
	chunkRepo   repository.ChunkRepository
	blobStorage BlobStorage // optional — nil means skip blob upload
	booksDir    string
}

// NewBookManager creates a new book manager
func NewBookManager(
	parser PDFParser,
	bookRepo repository.BookRepository,
	chunkRepo repository.ChunkRepository,
	blobStorage BlobStorage,
	booksDir string,
) *BookManager {
	return &BookManager{
		pdfParser:   parser,
		bookRepo:    bookRepo,
		chunkRepo:   chunkRepo,
		blobStorage: blobStorage,
		booksDir:    booksDir,
	}
}

// LoadBook parses a PDF from booksDir, uploads it to blob storage, and persists chunks.
func (bm *BookManager) LoadBook(ctx context.Context, filename, title, author string, chunkSize int) (*repository.Book, error) {
	pdfPath := filepath.Join(bm.booksDir, filename)

	if _, err := os.Stat(pdfPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("PDF file not found: %s", filename)
	}

	return bm.processBook(ctx, pdfPath, filename, title, author, chunkSize)
}

// LoadBookFromReader parses a PDF from a reader (e.g. a Telegram/Discord upload),
// uploads it to blob storage, and persists chunks.
func (bm *BookManager) LoadBookFromReader(ctx context.Context, reader io.Reader, filename, title, author string, chunkSize int) (*repository.Book, error) {
	tmp, err := os.CreateTemp("", "aibook-upload-*.pdf")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	if _, err := io.Copy(tmp, reader); err != nil {
		_ = tmp.Close()
		return nil, fmt.Errorf("failed to write temp file: %w", err)
	}
	_ = tmp.Close()

	return bm.processBook(ctx, tmpPath, filename, title, author, chunkSize)
}

// processBook is the shared pipeline: parse → upload blob → store book + chunks.
// Book creation and chunk insertion are atomic: if chunk storage fails, the book
// record is rolled back to prevent orphaned/incomplete books.
func (bm *BookManager) processBook(ctx context.Context, pdfPath, blobName, title, author string, chunkSize int) (*repository.Book, error) {
	chunks, err := bm.pdfParser.ParsePDF(ctx, pdfPath, chunkSize)
	if err != nil {
		return nil, fmt.Errorf("failed to parse PDF: %w", err)
	}
	if len(chunks) == 0 {
		return nil, fmt.Errorf("PDF contains no text")
	}

	blobURL := pdfPath // fallback: local path
	if bm.blobStorage != nil {
		f, err := os.Open(pdfPath)
		if err != nil {
			return nil, fmt.Errorf("failed to open PDF for upload: %w", err)
		}
		defer func() { _ = f.Close() }()

		blobURL, err = bm.blobStorage.Upload(ctx, blobName, f)
		if err != nil {
			return nil, fmt.Errorf("failed to upload PDF to blob: %w", err)
		}
	}

	book := &repository.Book{
		Title:       title,
		Author:      author,
		BlobURL:     blobURL,
		TotalChunks: len(chunks),
	}
	if err := bm.bookRepo.Create(ctx, book); err != nil {
		return nil, fmt.Errorf("failed to create book record: %w", err)
	}

	repoChunks := make([]*repository.BookChunk, len(chunks))
	for i, c := range chunks {
		repoChunks[i] = &repository.BookChunk{
			BookID:      book.ID,
			ChunkNumber: c.ChunkNumber,
			Text:        c.Text,
		}
	}
	
	// Atomic guarantee: if chunk storage fails, delete the book record
	if err := bm.chunkRepo.CreateBatch(ctx, repoChunks); err != nil {
		// Rollback: delete the orphaned book record
		if deleteErr := bm.bookRepo.Delete(ctx, book.ID); deleteErr != nil {
			log.Printf("⚠️ Failed to rollback book after chunk error: %v", deleteErr)
		}
		return nil, fmt.Errorf("failed to store chunks: %w", err)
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

// DeleteBook removes a book and all its chunks (via cascade)
func (bm *BookManager) DeleteBook(ctx context.Context, bookID string) error {
	return bm.bookRepo.Delete(ctx, bookID)
}

// GetChunk retrieves a specific chunk from the database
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

// AutoloadBooks scans booksDir and loads any PDFs not already in the database
func (bm *BookManager) AutoloadBooks(ctx context.Context, chunkSize int) error {
	log.Printf("Scanning books directory: %s", bm.booksDir)

	if _, err := os.Stat(bm.booksDir); os.IsNotExist(err) {
		log.Printf("Books directory does not exist, creating: %s", bm.booksDir)
		if err := os.MkdirAll(bm.booksDir, 0755); err != nil {
			return fmt.Errorf("failed to create books directory: %w", err)
		}
		return nil
	}

	existingBooks, err := bm.bookRepo.List(ctx)
	if err != nil {
		return fmt.Errorf("failed to list existing books: %w", err)
	}

	existingNames := make(map[string]bool)
	for _, book := range existingBooks {
		existingNames[filepath.Base(book.BlobURL)] = true
	}

	entries, err := os.ReadDir(bm.booksDir)
	if err != nil {
		return fmt.Errorf("failed to read books directory: %w", err)
	}

	loaded, skipped := 0, 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".pdf") {
			continue
		}

		if existingNames[entry.Name()] {
			log.Printf("Skipping already loaded: %s", entry.Name())
			skipped++
			continue
		}

		title := strings.TrimSuffix(entry.Name(), ".pdf")
		log.Printf("Loading new book: %s", title)

		if _, err := bm.LoadBook(ctx, entry.Name(), title, "Unknown Author", chunkSize); err != nil {
			log.Printf("Failed to load %s: %v", entry.Name(), err)
			continue
		}

		log.Printf("Successfully loaded: %s", title)
		loaded++
	}

	log.Printf("Autoload complete: %d new book(s) loaded, %d skipped", loaded, skipped)
	return nil
}
