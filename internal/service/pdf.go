package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/ledongthuc/pdf"
)

// PDFParserService implements PDFParser interface
type PDFParserService struct {
	defaultChunkSize int
}

// NewPDFParser creates a new PDF parser
func NewPDFParser(chunkSize int) *PDFParserService {
	if chunkSize <= 0 {
		chunkSize = 500 // Default chunk size
	}
	return &PDFParserService{
		defaultChunkSize: chunkSize,
	}
}

// ParsePDF extracts text from a PDF and splits it into chunks
func (p *PDFParserService) ParsePDF(ctx context.Context, pdfPath string, chunkSize int) ([]BookChunk, error) {
	if chunkSize <= 0 {
		chunkSize = p.defaultChunkSize
	}

	// Open PDF file
	f, r, err := pdf.Open(pdfPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open PDF: %w", err)
	}
	defer f.Close()

	// Extract all text
	var fullText strings.Builder
	totalPages := r.NumPage()

	for pageNum := 1; pageNum <= totalPages; pageNum++ {
		page := r.Page(pageNum)
		if page.V.IsNull() {
			continue
		}

		text, err := page.GetPlainText(nil)
		if err != nil {
			return nil, fmt.Errorf("failed to extract text from page %d: %w", pageNum, err)
		}

		fullText.WriteString(text)
		fullText.WriteString("\n\n") // Add spacing between pages
	}

	// Split into chunks
	chunks := p.splitIntoChunks(fullText.String(), chunkSize)

	return chunks, nil
}

// GetChunk retrieves a specific chunk (for now, we'll implement this later with caching)
func (p *PDFParserService) GetChunk(ctx context.Context, bookID string, chunkNumber int) (*BookChunk, error) {
	// TODO: Implement chunk retrieval with caching
	return nil, fmt.Errorf("not implemented yet")
}

// splitIntoChunks splits text into chunks of approximately equal size
func (p *PDFParserService) splitIntoChunks(text string, chunkSize int) []BookChunk {
	// Clean up text
	text = strings.TrimSpace(text)
	if text == "" {
		return []BookChunk{}
	}

	var chunks []BookChunk
	sentences := splitIntoSentences(text)
	
	var currentChunk strings.Builder
	chunkNumber := 0

	for _, sentence := range sentences {
		// If adding this sentence would exceed chunk size and we have content, save chunk
		if currentChunk.Len() > 0 && currentChunk.Len()+len(sentence) > chunkSize {
			chunks = append(chunks, BookChunk{
				ChunkNumber: chunkNumber,
				Text:        strings.TrimSpace(currentChunk.String()),
			})
			chunkNumber++
			currentChunk.Reset()
		}

		currentChunk.WriteString(sentence)
		currentChunk.WriteString(" ")
	}

	// Add final chunk if there's remaining text
	if currentChunk.Len() > 0 {
		chunks = append(chunks, BookChunk{
			ChunkNumber: chunkNumber,
			Text:        strings.TrimSpace(currentChunk.String()),
		})
	}

	// Set total chunks for all chunks
	totalChunks := len(chunks)
	for i := range chunks {
		chunks[i].TotalChunks = totalChunks
	}

	return chunks
}

// splitIntoSentences splits text into sentences (simple implementation)
func splitIntoSentences(text string) []string {
	// Simple sentence splitting on common punctuation
	text = strings.ReplaceAll(text, "\n", " ")
	text = strings.ReplaceAll(text, "\r", " ")
	
	// Split on sentence endings
	sentences := []string{}
	currentSentence := strings.Builder{}
	
	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		currentSentence.WriteRune(runes[i])
		
		// Check for sentence endings
		if runes[i] == '.' || runes[i] == '!' || runes[i] == '?' {
			// Look ahead to see if this is really the end of a sentence
			if i+1 < len(runes) && (runes[i+1] == ' ' || runes[i+1] == '\n') {
				sentence := strings.TrimSpace(currentSentence.String())
				if sentence != "" {
					sentences = append(sentences, sentence)
				}
				currentSentence.Reset()
			}
		}
	}
	
	// Add any remaining text
	if currentSentence.Len() > 0 {
		sentence := strings.TrimSpace(currentSentence.String())
		if sentence != "" {
			sentences = append(sentences, sentence)
		}
	}
	
	return sentences
}
