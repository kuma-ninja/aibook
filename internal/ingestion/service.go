package ingestion

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/kuma-ninja/aibook/internal/repository"
)

// Uploader is anything that can store a blob and return its URL.
// In production this is BlobUploader; in tests it can be a no-op stub.
type Uploader interface {
	Upload(ctx context.Context, blobName string, body io.Reader) (string, error)
}

// Service ingests a PDF: parse → upload original to blob → write books + book_chunks.
type Service struct {
	uploader  Uploader
	bookRepo  repository.BookRepository
	chunkRepo repository.ChunkRepository

	// DefaultChunkSize is used when a request doesn't specify one.
	DefaultChunkSize int
}

// NewService constructs the ingestion service.
func NewService(uploader Uploader, bookRepo repository.BookRepository, chunkRepo repository.ChunkRepository) *Service {
	return &Service{
		uploader:         uploader,
		bookRepo:         bookRepo,
		chunkRepo:        chunkRepo,
		DefaultChunkSize: 500,
	}
}

// Request describes one PDF to ingest.
type Request struct {
	PDFPath     string  // path to the PDF on local disk
	BlobName    string  // name to use when uploading to blob storage
	Title       string  // book title
	Author      string  // book author (defaults to "Unknown Author" if empty)
	Category    string  // e.g. "literatura-brasileira"; empty = uncategorized
	OwnerUserID *string // nil = public, set = private to that user
	ChunkSize   int     // 0 = use DefaultChunkSize
}

// Result is what the caller gets back after a successful ingestion.
type Result struct {
	BookID      string  `json:"book_id"`
	Title       string  `json:"title"`
	Category    string  `json:"category,omitempty"`
	Chunks      int     `json:"chunks"`
	BlobURL     string  `json:"blob_url"`
	OwnerUserID *string `json:"owner_user_id"`
}

// Ingest performs the full pipeline. The caller is responsible for cleaning up
// the PDF at req.PDFPath after this returns.
//
// On chunk-storage failure we roll back the book row so we never leave behind
// an empty book.
func (s *Service) Ingest(ctx context.Context, req Request) (*Result, error) {
	chunkSize := req.ChunkSize
	if chunkSize <= 0 {
		chunkSize = s.DefaultChunkSize
	}
	author := req.Author
	if author == "" {
		author = "Unknown Author"
	}

	chunks, err := ParsePDF(ctx, req.PDFPath, chunkSize)
	if err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}
	if len(chunks) == 0 {
		return nil, fmt.Errorf("pdf produced no chunks")
	}

	blobURL := ""
	if s.uploader != nil {
		f, err := os.Open(req.PDFPath)
		if err != nil {
			return nil, fmt.Errorf("open pdf for upload: %w", err)
		}
		blobURL, err = s.uploader.Upload(ctx, req.BlobName, f)
		_ = f.Close()
		if err != nil {
			return nil, fmt.Errorf("blob upload: %w", err)
		}
	}

	book := &repository.Book{
		Title:       req.Title,
		Author:      author,
		Category:    req.Category,
		BlobURL:     blobURL,
		TotalChunks: len(chunks),
		OwnerUserID: req.OwnerUserID,
	}
	if err := s.bookRepo.Create(ctx, book); err != nil {
		return nil, fmt.Errorf("create book: %w", err)
	}

	repoChunks := make([]*repository.BookChunk, len(chunks))
	for i, c := range chunks {
		repoChunks[i] = &repository.BookChunk{
			BookID:      book.ID,
			ChunkNumber: c.ChunkNumber,
			Text:        c.Text,
		}
	}

	if err := s.chunkRepo.CreateBatch(ctx, repoChunks); err != nil {
		// Roll back the book row so we don't leave an empty record around.
		if rbErr := s.bookRepo.Delete(ctx, book.ID); rbErr != nil {
			log.Printf("⚠️ failed to roll back book %s after chunk failure: %v", book.ID, rbErr)
		}
		return nil, fmt.Errorf("store chunks: %w", err)
	}

	return &Result{
		BookID:      book.ID,
		Title:       book.Title,
		Category:    req.Category,
		Chunks:      len(chunks),
		BlobURL:     blobURL,
		OwnerUserID: req.OwnerUserID,
	}, nil
}
