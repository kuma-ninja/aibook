package ingestion

import (
	"context"
	"fmt"
	"strings"

	"github.com/ledongthuc/pdf"
)

// Chunk is a single piece of extracted text in ingestion order.
type Chunk struct {
	ChunkNumber int
	Text        string
}

// ParsePDF reads the PDF at pdfPath, extracts text page by page, then splits it
// into ~chunkSize-character chunks at word boundaries when possible.
func ParsePDF(_ context.Context, pdfPath string, chunkSize int) ([]Chunk, error) {
	if chunkSize <= 0 {
		chunkSize = 500
	}

	f, r, err := pdf.Open(pdfPath)
	if err != nil {
		return nil, fmt.Errorf("open pdf: %w", err)
	}
	defer func() { _ = f.Close() }()

	var sb strings.Builder
	for i := 1; i <= r.NumPage(); i++ {
		page := r.Page(i)
		if page.V.IsNull() {
			continue
		}
		txt, err := page.GetPlainText(nil)
		if err != nil {
			continue
		}
		if strings.TrimSpace(txt) == "" {
			continue
		}
		sb.WriteString(txt)
		sb.WriteString("\n\n")
	}

	text := strings.TrimSpace(sb.String())
	if text == "" {
		return nil, fmt.Errorf("pdf contains no extractable text")
	}

	return splitIntoChunks(text, chunkSize), nil
}

// splitIntoChunks slices text into windows of ~chunkSize chars, preferring to
// break at the last whitespace within the window for cleaner cuts.
func splitIntoChunks(text string, chunkSize int) []Chunk {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}

	var chunks []Chunk
	n := len(text)
	for i, num := 0, 0; i < n; num++ {
		end := i + chunkSize
		if end > n {
			end = n
		}
		// Prefer a whitespace break in the back half of the window.
		if end < n {
			if split := strings.LastIndex(text[i:end], " "); split > chunkSize/2 {
				end = i + split
			}
		}
		piece := strings.TrimSpace(text[i:end])
		if piece != "" {
			chunks = append(chunks, Chunk{ChunkNumber: num, Text: piece})
		}
		i = end
	}
	return chunks
}
