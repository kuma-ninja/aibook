package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewPDFParser(t *testing.T) {
	parser := NewPDFParser(500)
	assert.NotNil(t, parser)
	assert.Equal(t, 500, parser.defaultChunkSize)
}

func TestNewPDFParser_DefaultChunkSize(t *testing.T) {
	parser := NewPDFParser(0)
	assert.Equal(t, 500, parser.defaultChunkSize)
}

func TestSplitIntoSentences(t *testing.T) {
	text := "This is sentence one. This is sentence two! And this is sentence three?"
	sentences := splitIntoSentences(text)
	
	assert.Len(t, sentences, 3)
	assert.Equal(t, "This is sentence one.", sentences[0])
	assert.Equal(t, "This is sentence two!", sentences[1])
	assert.Equal(t, "And this is sentence three?", sentences[2])
}

func TestSplitIntoChunks(t *testing.T) {
	parser := NewPDFParser(50)
	
	text := "First sentence. Second sentence. Third sentence. Fourth sentence. Fifth sentence."
	chunks := parser.splitIntoChunks(text, 50)
	
	assert.NotEmpty(t, chunks)
	
	// Each chunk should have chunk number and total chunks set
	for i, chunk := range chunks {
		assert.Equal(t, i, chunk.ChunkNumber)
		assert.Equal(t, len(chunks), chunk.TotalChunks)
		assert.NotEmpty(t, chunk.Text)
	}
}

func TestSplitIntoChunks_EmptyText(t *testing.T) {
	parser := NewPDFParser(100)
	chunks := parser.splitIntoChunks("", 100)
	assert.Empty(t, chunks)
}

func TestPDFParser_GetChunk_NotImplemented(t *testing.T) {
	parser := NewPDFParser(100)
	ctx := context.Background()
	
	chunk, err := parser.GetChunk(ctx, "book-123", 0)
	assert.Error(t, err)
	assert.Nil(t, chunk)
	assert.Contains(t, err.Error(), "not implemented")
}
