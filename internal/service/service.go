package service

import (
	"context"
	"io"
)

// BookChunk represents a piece of text from a book
type BookChunk struct {
	BookID      string
	ChunkNumber int    // 0-indexed position
	Text        string // The actual text content
	TotalChunks int    // Total number of chunks in the book
}

// PDFParser handles extracting text from PDF files
type PDFParser interface {
	// ParsePDF extracts text from a PDF file and splits it into chunks
	ParsePDF(ctx context.Context, pdfPath string, chunkSize int) ([]BookChunk, error)
}

// BlobStorage handles uploading and retrieving files from cloud storage
type BlobStorage interface {
	// Upload stores a file and returns its URL
	Upload(ctx context.Context, blobName string, reader io.Reader) (string, error)
}

// AntiSpoilerGuard ensures the AI doesn't reveal future content
type AntiSpoilerGuard interface {
	// FilterContext removes any content that comes after the user's current position
	FilterContext(ctx context.Context, userID, bookID string, fullBookText string) (string, error)
	
	// IsQuestionAboutFuture detects if a question is trying to get spoilers
	IsQuestionAboutFuture(ctx context.Context, question string, readSoFar string) (bool, error)
}

// ContextBuilder prepares context for the AI based on what the user has read
type ContextBuilder interface {
	// BuildContext creates the context string to send to the AI
	// It includes only the chunks the user has already read
	BuildContext(ctx context.Context, userID, bookID string) (string, error)
}

// OllamaClient communicates with the local Ollama AI service
type OllamaClient interface {
	// Generate sends a prompt to Ollama and gets a response
	Generate(ctx context.Context, systemPrompt, userPrompt string) (string, error)
	
	// Chat sends a conversation to Ollama (supports multi-turn conversations)
	Chat(ctx context.Context, messages []ChatMessage) (string, error)
	
	// IsAvailable checks if Ollama is running and accessible
	IsAvailable(ctx context.Context) (bool, error)
}

// ChatMessage represents a message in a conversation with the AI
type ChatMessage struct {
	Role    string // "system", "user", or "assistant"
	Content string
}
