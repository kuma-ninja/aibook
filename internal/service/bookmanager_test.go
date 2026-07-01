package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Local mock repos ---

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

func (m *mockBookRepoForBM) ListVisibleToUser(ctx context.Context, userID string) ([]*repository.Book, error) {
	var result []*repository.Book
	for _, b := range m.books {
		if b.OwnerUserID == nil || *b.OwnerUserID == userID {
			result = append(result, b)
		}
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

func (m *mockBookRepoForBM) ListVisibleToUserPaginated(_ context.Context, userID, category string, offset, limit int) ([]*repository.Book, int, error) {
	all, _ := m.ListVisibleToUser(context.Background(), userID)
	if category != "" {
		var filtered []*repository.Book
		for _, b := range all {
			if b.Category == category {
				filtered = append(filtered, b)
			}
		}
		all = filtered
	}
	total := len(all)
	if offset >= total {
		return nil, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return all[offset:end], total, nil
}

func (m *mockBookRepoForBM) SearchVisibleToUser(_ context.Context, userID, query string, limit int) ([]*repository.Book, error) {
	all, _ := m.ListVisibleToUser(context.Background(), userID)
	q := strings.ToLower(query)
	var results []*repository.Book
	for _, b := range all {
		if strings.Contains(strings.ToLower(b.Title), q) ||
			strings.Contains(strings.ToLower(b.Author), q) ||
			strings.Contains(strings.ToLower(b.Category), q) {
			results = append(results, b)
			if len(results) >= limit {
				break
			}
		}
	}
	return results, nil
}

func (m *mockBookRepoForBM) ListCategoriesVisibleToUser(_ context.Context, userID string) ([]string, error) {
	all, _ := m.ListVisibleToUser(context.Background(), userID)
	seen := make(map[string]struct{})
	var categories []string
	for _, b := range all {
		if b.Category == "" {
			continue
		}
		if _, ok := seen[b.Category]; ok {
			continue
		}
		seen[b.Category] = struct{}{}
		categories = append(categories, b.Category)
	}
	sort.Strings(categories)
	return categories, nil
}

type mockChunkRepoForBM struct {
	chunks []*repository.BookChunk
}

var _ repository.ChunkRepository = (*mockChunkRepoForBM)(nil)

func (m *mockChunkRepoForBM) CreateBatch(ctx context.Context, chunks []*repository.BookChunk) error {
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

func newTestBookManager(t *testing.T) (*BookManager, *mockBookRepoForBM, *mockChunkRepoForBM) {
	t.Helper()
	br := &mockBookRepoForBM{books: map[string]*repository.Book{}}
	cr := &mockChunkRepoForBM{}
	return NewBookManager(br, cr), br, cr
}

// --- Tests ---

func TestGetChunk_HappyPath(t *testing.T) {
	bm, br, cr := newTestBookManager(t)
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
	bm, _, _ := newTestBookManager(t)
	ctx := context.Background()

	_, err := bm.GetChunk(ctx, "nonexistent", 0)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "book not found")
}

func TestListBooks(t *testing.T) {
	bm, br, _ := newTestBookManager(t)
	ctx := context.Background()

	br.books["b1"] = &repository.Book{ID: "b1", Title: "Book 1"}
	br.books["b2"] = &repository.Book{ID: "b2", Title: "Book 2"}

	books, err := bm.ListBooks(ctx)

	require.NoError(t, err)
	assert.Len(t, books, 2)
}

func TestDeleteBook(t *testing.T) {
	bm, br, _ := newTestBookManager(t)
	ctx := context.Background()

	br.books["b1"] = &repository.Book{ID: "b1", Title: "Book 1"}

	err := bm.DeleteBook(ctx, "b1")

	require.NoError(t, err)
	assert.Len(t, br.books, 0)
}

func TestGetBook(t *testing.T) {
	bm, br, _ := newTestBookManager(t)
	ctx := context.Background()

	br.books["b1"] = &repository.Book{ID: "b1", Title: "Book 1"}

	got, err := bm.GetBook(ctx, "b1")
	require.NoError(t, err)
	assert.Equal(t, "Book 1", got.Title)
}
