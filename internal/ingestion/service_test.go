package ingestion

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSplitIntoChunks_BasicWindow(t *testing.T) {
	text := "alpha beta gamma delta epsilon zeta eta theta"
	chunks := splitIntoChunks(text, 10)

	require.NotEmpty(t, chunks)
	assert.Equal(t, 0, chunks[0].ChunkNumber)
	for i := 1; i < len(chunks); i++ {
		assert.Equal(t, chunks[i-1].ChunkNumber+1, chunks[i].ChunkNumber,
			"chunk_number must be strictly ascending")
	}

	var joined string
	for _, c := range chunks {
		joined += c.Text
	}
	assert.Contains(t, joined, "alpha")
	assert.Contains(t, joined, "theta")
}

func TestSplitIntoChunks_EmptyInput(t *testing.T) {
	assert.Nil(t, splitIntoChunks("", 100))
	assert.Nil(t, splitIntoChunks("   \n  ", 100))
}

func TestSplitIntoChunks_NeverCutsRune(t *testing.T) {
	// Accented Portuguese text with no spaces forces the cut to land inside
	// a multi-byte rune unless the splitter is rune-aware. Every chunk must
	// remain valid UTF-8 (Postgres rejects anything else).
	text := strings.Repeat("ção", 100) // each "ção" is 5 bytes (ç, ã 2 bytes each)
	for _, c := range splitIntoChunks(text, 8) {
		assert.True(t, utf8.ValidString(c.Text), "chunk must be valid UTF-8: %q", c.Text)
	}
}

func TestSanitizeText_StripsInvalidBytesAndNUL(t *testing.T) {
	// 0xEF 0xBF without a valid third continuation byte is the exact invalid
	// sequence Postgres rejected in production, plus an embedded NUL.
	dirty := "noites\xef\xbfbrancas\x00fim"
	got := sanitizeText(dirty)

	assert.True(t, utf8.ValidString(got), "output must be valid UTF-8")
	assert.NotContains(t, got, "\x00", "NUL bytes must be stripped")
	assert.Contains(t, got, "noites")
	assert.Contains(t, got, "brancas")
	assert.Contains(t, got, "fim")
}

func TestParsePDF_NonexistentFile(t *testing.T) {
	_, err := ParsePDF(context.Background(), "/no/such/file.pdf", 500)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "open pdf")
}

func TestParsePDF_InvalidContent(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "stub.pdf")
	require.NoError(t, os.WriteFile(p, []byte("not a real pdf"), 0o600))

	_, err := ParsePDF(context.Background(), p, 500)
	require.Error(t, err)
}
