package repository

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupBookTestDB(t *testing.T) *PostgresBookRepository {
	db := setupTestDatabase(t)
	return NewBookRepository(db)
}

func TestBookRepository_Create(t *testing.T) {
	repo := setupBookTestDB(t)
	ctx := context.Background()

	book := &Book{
		Title:       "Test Book",
		Author:      "Author",
		TotalChunks: 10,
	}

	err := repo.Create(ctx, book)
	require.NoError(t, err)
	assert.NotEmpty(t, book.ID)
	assert.NotZero(t, book.CreatedAt)
}

func TestBookRepository_GetByID(t *testing.T) {
	repo := setupBookTestDB(t)
	ctx := context.Background()

	book := &Book{
		Title:       "Get By ID Book",
		Author:      "Author2",
		TotalChunks: 5,
	}
	require.NoError(t, repo.Create(ctx, book))

	retrieved, err := repo.GetByID(ctx, book.ID)
	require.NoError(t, err)
	assert.Equal(t, book.Title, retrieved.Title)
	assert.Equal(t, book.Author, retrieved.Author)
	assert.Equal(t, book.TotalChunks, retrieved.TotalChunks)
}

func TestBookRepository_GetByID_NotFound(t *testing.T) {
	repo := setupBookTestDB(t)
	ctx := context.Background()

	_, err := repo.GetByID(ctx, "nonexistent")
	assert.Error(t, err)
}

func TestBookRepository_List_Empty(t *testing.T) {
	repo := setupBookTestDB(t)
	ctx := context.Background()

	books, err := repo.List(ctx)
	require.NoError(t, err)
	assert.Empty(t, books)
}

func TestBookRepository_List_Multiple(t *testing.T) {
	repo := setupBookTestDB(t)
	ctx := context.Background()

	book1 := &Book{Title: "Book One", Author: "Author A", TotalChunks: 3}
	book2 := &Book{Title: "Book Two", Author: "Author B", TotalChunks: 7}
	require.NoError(t, repo.Create(ctx, book1))
	require.NoError(t, repo.Create(ctx, book2))

	books, err := repo.List(ctx)
	require.NoError(t, err)
	assert.Len(t, books, 2)

	titles := map[string]bool{}
	for _, b := range books {
		titles[b.Title] = true
	}
	assert.True(t, titles["Book One"])
	assert.True(t, titles["Book Two"])
}

func TestBookRepository_Update(t *testing.T) {
	repo := setupBookTestDB(t)
	ctx := context.Background()

	book := &Book{Title: "Original Title", Author: "Author", TotalChunks: 5}
	require.NoError(t, repo.Create(ctx, book))

	book.Title = "Updated Title"
	err := repo.Update(ctx, book)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, book.ID)
	require.NoError(t, err)
	assert.Equal(t, "Updated Title", retrieved.Title)
}

func TestBookRepository_Delete(t *testing.T) {
	repo := setupBookTestDB(t)
	ctx := context.Background()

	book := &Book{Title: "To Delete", Author: "Author", TotalChunks: 1}
	require.NoError(t, repo.Create(ctx, book))

	err := repo.Delete(ctx, book.ID)
	require.NoError(t, err)

	_, err = repo.GetByID(ctx, book.ID)
	assert.Error(t, err)
}
