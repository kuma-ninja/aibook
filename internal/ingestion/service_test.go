package ingestion

import (
	"context"
	"os"
	"path/filepath"
	"testing"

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
