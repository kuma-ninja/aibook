package service

import (
	"context"
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Local mock structs (following antispoiler_test.go pattern) ---

// mockPDFParser mocks the PDFParser interface for BookManager tests.
type mockPDFParser struct {
	chunks []BookChunk
	err    error
}

var _ PDFParser = (*mockPDFParser)(nil)

func (m *mockPDFParser) ParsePDF(ctx context.Context, pdfPath string, chunkSize int) ([]BookChunk, error) {
	return m.chunks, m.err
}

// mockBlobStorage mocks the BlobStorage interface for BookManager tests.
type mockBlobStorage struct {
	url string
	err error
}

var _ BlobStorage = (*mockBlobStorage)(nil)

func (m *mockBlobStorage) Upload(ctx context.Context, blobName string, reader io.Reader) (string, error) {
	return m.url, m.err
}

// mockBookRepoForBM mocks the BookRepository interface for BookManager tests.
type mockBookRepoForBM struct {
	books      map[string]*repository.Book
	createErr  error
	getByIDErr error
	deleteErr  error
}

var _ repository.BookRepository = (*mockBookRepoForBM)(nil)

func (m *mockBookRepoForBM) Create(ctx context.Context, book *repository.Book) error {
	if m.createErr != nil {
		return m.createErr
	}
	if book.ID == "" {
		book.ID = "test-book-id"
	}
	m.books[book.ID] = book
	return nil
}

func (m *mockBookRepoForBM) GetByID(ctx context.Context, id string) (*repository.Book, error) {
	if m.getByIDErr != nil {
		return nil, m.getByIDErr
	}
	b, ok := m.books[id]
	if !ok {
		return nil, fmt.Errorf("book not found: %s", id)
	}
	return b, nil
}

func (m *mockBookRepoForBM) List(ctx context.Context) ([]*repository.Book, error) {
	var result []*repository.Book
	for _, b := range m.books {
		result = append(result, b)
	}
	return result, nil
}

func (m *mockBookRepoForBM) Update(ctx context.Context, book *repository.Book) error {
	m.books[book.ID] = book
	return nil
}

func (m *mockBookRepoForBM) Delete(ctx context.Context, id string) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	delete(m.books, id)
	return nil
}

// mockChunkRepoForBM mocks the ChunkRepository interface for BookManager tests.
type mockChunkRepoForBM struct {
	chunks         []*repository.BookChunk
	createBatchErr error
}

var _ repository.ChunkRepository = (*mockChunkRepoForBM)(nil)

func (m *mockChunkRepoForBM) CreateBatch(ctx context.Context, chunks []*repository.BookChunk) error {
	if m.createBatchErr != nil {
		return m.createBatchErr
	}
	m.chunks = append(m.chunks, chunks...)
	return nil
}

func (m *mockChunkRepoForBM) GetByBookAndNumber(ctx context.Context, bookID string, chunkNumber int) (*repository.BookChunk, error) {
	for _, c := range m.chunks {
		if c.BookID == bookID && c.ChunkNumber == chunkNumber {
			return c, nil
		}
	}
	return nil, fmt.Errorf("chunk not found: book=%s chunk=%d", bookID, chunkNumber)
}

func (m *mockChunkRepoForBM) GetByBookAndNumbers(ctx context.Context, bookID string, chunkNumbers []int) ([]*repository.BookChunk, error) {
	numSet := make(map[int]bool)
	for _, n := range chunkNumbers {
		numSet[n] = true
	}
	var result []*repository.BookChunk
	for _, c := range m.chunks {
		if c.BookID == bookID && numSet[c.ChunkNumber] {
			result = append(result, c)
		}
	}
	return result, nil
}

func (m *mockChunkRepoForBM) CountByBook(ctx context.Context, bookID string) (int, error) {
	count := 0
	for _, c := range m.chunks {
		if c.BookID == bookID {
			count++
		}
	}
	return count, nil
}

// --- Helper ---

func newTestBookManager(t *testing.T) (*BookManager, *mockPDFParser, *mockBookRepoForBM, *mockChunkRepoForBM, *mockBlobStorage) {
	t.Helper()
	pdf := &mockPDFParser{}
	br := &mockBookRepoForBM{books: map[string]*repository.Book{}}
	cr := &mockChunkRepoForBM{}
	blob := &mockBlobStorage{}
	bm := NewBookManager(pdf, br, cr, blob, t.TempDir())
	return bm, pdf, br, cr, blob
}

func createTempPDF(t *testing.T) string {
	t.Helper()
	f, err := os.CreateTemp("", "test-*.pdf")
	require.NoError(t, err)
	_, err = f.Write([]byte("fake pdf content"))
	require.NoError(t, err)
	require.NoError(t, f.Close())
	t.Cleanup(func() { _ = os.Remove(f.Name()) })
	return f.Name()
}

// --- Tests ---

func TestProcessBook_HappyPath(t *testing.T) {
	bm, pdf, br, cr, _ := newTestBookManager(t)
	ctx := context.Background()

	pdf.chunks = []BookChunk{
		{ChunkNumber: 0, Text: "Chunk 0"},
		{ChunkNumber: 1, Text: "Chunk 1"},
		{ChunkNumber: 2, Text: "Chunk 2"},
	}

	tmpFile := createTempPDF(t)
	book, err := bm.processBook(ctx, tmpFile, "book.pdf", "Test Book", "Author", 500)

	require.NoError(t, err)
	assert.Equal(t, "Test Book", book.Title)
	assert.Equal(t, "Author", book.Author)
	assert.Equal(t, 3, book.TotalChunks)
	assert.Len(t, br.books, 1)
	assert.Len(t, cr.chunks, 3)
	for _, c := range cr.chunks {
		assert.Equal(t, "test-book-id", c.BookID)
	}
}

func TestProcessBook_EmptyPDF(t *testing.T) {
	bm, pdf, _, _, _ := newTestBookManager(t)
	ctx := context.Background()

	pdf.chunks = []BookChunk{}

	tmpFile := createTempPDF(t)
	_, err := bm.processBook(ctx, tmpFile, "book.pdf", "Empty", "Author", 500)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "no text")
}

func TestProcessBook_NoBlobStorage(t *testing.T) {
	pdf := &mockPDFParser{}
	br := &mockBookRepoForBM{books: map[string]*repository.Book{}}
	cr := &mockChunkRepoForBM{}
	bm := NewBookManager(pdf, br, cr, nil, t.TempDir())
	ctx := context.Background()

	pdf.chunks = []BookChunk{
		{ChunkNumber: 0, Text: "Chunk 0"},
		{ChunkNumber: 1, Text: "Chunk 1"},
	}

	tmpFile := createTempPDF(t)
	book, err := bm.processBook(ctx, tmpFile, "book.pdf", "Local Book", "Author", 500)

	require.NoError(t, err)
	assert.Equal(t, tmpFile, book.BlobURL, "should use local path when blobStorage is nil")
}

func TestProcessBook_WithBlobStorage(t *testing.T) {
	bm, pdf, _, _, blob := newTestBookManager(t)
	ctx := context.Background()

	blob.url = "https://blob.example.com/book.pdf"
	pdf.chunks = []BookChunk{
		{ChunkNumber: 0, Text: "Chunk 0"},
		{ChunkNumber: 1, Text: "Chunk 1"},
	}

	tmpFile := createTempPDF(t)
	book, err := bm.processBook(ctx, tmpFile, "book.pdf", "Blob Book", "Author", 500)

	require.NoError(t, err)
	assert.Equal(t, "https://blob.example.com/book.pdf", book.BlobURL)
}

func TestProcessBook_ChunkStoreError(t *testing.T) {
	bm, pdf, br, cr, _ := newTestBookManager(t)
	ctx := context.Background()

	cr.createBatchErr = fmt.Errorf("db error")
	pdf.chunks = []BookChunk{
		{ChunkNumber: 0, Text: "Chunk 0"},
		{ChunkNumber: 1, Text: "Chunk 1"},
	}

	tmpFile := createTempPDF(t)
	book, err := bm.processBook(ctx, tmpFile, "book.pdf", "Error Book", "Author", 500)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to store chunks")
	assert.Nil(t, book, "book should be nil on chunk storage failure")
	
	// Verify the book was rolled back (deleted) after chunk failure
	assert.Empty(t, br.books, "book record should have been deleted after chunk storage failure")
}

func TestProcessBook_BookCreateError(t *testing.T) {
	bm, pdf, br, _, _ := newTestBookManager(t)
	ctx := context.Background()

	br.createErr = fmt.Errorf("db error")
	pdf.chunks = []BookChunk{
		{ChunkNumber: 0, Text: "Chunk 0"},
		{ChunkNumber: 1, Text: "Chunk 1"},
	}

	tmpFile := createTempPDF(t)
	_, err := bm.processBook(ctx, tmpFile, "book.pdf", "Error Book", "Author", 500)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create book")
}

func TestProcessBook_ChunkStoreErrorWithRollbackFailure(t *testing.T) {
	bm, pdf, br, cr, _ := newTestBookManager(t)
	ctx := context.Background()

	// Chunk creation fails
	cr.createBatchErr = fmt.Errorf("chunk storage failed")
	
	// And Delete will fail too (simulating cascade of errors)
	br.deleteErr = fmt.Errorf("delete failed")
	
	pdf.chunks = []BookChunk{
		{ChunkNumber: 0, Text: "Chunk 0"},
	}

	tmpFile := createTempPDF(t)
	book, err := bm.processBook(ctx, tmpFile, "book.pdf", "Error Book", "Author", 500)

	// Should still return the chunk storage error
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to store chunks")
	assert.Nil(t, book)
	
	// Book attempted rollback but failed (logged, not propagated)
	// The orphaned book remains in mock storage due to failed rollback
	assert.Len(t, br.books, 1, "book remains due to failed rollback")
}

func TestGetChunk_HappyPath(t *testing.T) {
	bm, _, br, cr, _ := newTestBookManager(t)
	ctx := context.Background()

	br.books["b1"] = &repository.Book{ID: "b1", Title: "Test", TotalChunks: 3}
	cr.chunks = []*repository.BookChunk{
		{BookID: "b1", ChunkNumber: 1, Text: "Content of chunk 1"},
	}

	chunk, err := bm.GetChunk(ctx, "b1", 1)

	require.NoError(t, err)
	assert.Equal(t, "Content of chunk 1", chunk.Text)
	assert.Equal(t, 3, chunk.TotalChunks)
	assert.Equal(t, "b1", chunk.BookID)
	assert.Equal(t, 1, chunk.ChunkNumber)
}

func TestGetChunk_BookNotFound(t *testing.T) {
	bm, _, _, _, _ := newTestBookManager(t)
	ctx := context.Background()

	_, err := bm.GetChunk(ctx, "nonexistent", 0)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "book not found")
}

func TestListBooks(t *testing.T) {
	bm, _, br, _, _ := newTestBookManager(t)
	ctx := context.Background()

	br.books["b1"] = &repository.Book{ID: "b1", Title: "Book 1"}
	br.books["b2"] = &repository.Book{ID: "b2", Title: "Book 2"}

	books, err := bm.ListBooks(ctx)

	require.NoError(t, err)
	assert.Len(t, books, 2)
}

func TestDeleteBook(t *testing.T) {
	bm, _, br, _, _ := newTestBookManager(t)
	ctx := context.Background()

	br.books["b1"] = &repository.Book{ID: "b1", Title: "Book 1"}

	err := bm.DeleteBook(ctx, "b1")

	require.NoError(t, err)
	assert.Len(t, br.books, 0)
}
