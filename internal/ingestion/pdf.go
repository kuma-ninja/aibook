package ingestion

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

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

	text := strings.TrimSpace(sanitizeText(sb.String()))
	if text == "" {
		return nil, fmt.Errorf("pdf contains no extractable text")
	}

	return splitIntoChunks(text, chunkSize), nil
}

// sanitizeText makes extracted PDF text safe to store in a PostgreSQL text
// column. PDF text extraction can emit invalid UTF-8 byte sequences (and NUL
// bytes), both of which Postgres rejects ("invalid byte sequence for encoding
// UTF8"). Invalid sequences are replaced with the Unicode replacement
// character; NUL bytes are dropped.
func sanitizeText(s string) string {
	s = strings.ToValidUTF8(s, "�")
	s = strings.ReplaceAll(s, "\x00", "")
	return s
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
			} else {
				// No good whitespace break: back up to a rune boundary so we
				// never cut a multi-byte UTF-8 character in half (which would
				// produce an invalid byte sequence at the chunk edge).
				for end > i && !utf8.RuneStart(text[end]) {
					end--
				}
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
