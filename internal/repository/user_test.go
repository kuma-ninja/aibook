package repository

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) *PostgresUserRepository {
	// Use in-memory database for tests
	db, err := setupInMemoryDB()
	require.NoError(t, err)
	
	return NewUserRepository(db)
}

func TestUserRepository_Create(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	user := &User{
		ChatID:   "test-chat-123",
		Platform: "discord",
		Username: "TestUser",
	}

	err := repo.Create(ctx, user)
	require.NoError(t, err)
	assert.NotEmpty(t, user.ID)
	assert.NotZero(t, user.CreatedAt)
	assert.NotZero(t, user.UpdatedAt)
}

func TestUserRepository_GetByID(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	// Create a user
	user := &User{
		ChatID:   "test-chat-456",
		Platform: "discord",
		Username: "AnotherUser",
	}
	err := repo.Create(ctx, user)
	require.NoError(t, err)

	// Retrieve the user
	retrieved, err := repo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, user.ID, retrieved.ID)
	assert.Equal(t, user.ChatID, retrieved.ChatID)
	assert.Equal(t, user.Username, retrieved.Username)
}

func TestUserRepository_GetByChatID(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	user := &User{
		ChatID:   "test-chat-789",
		Platform: "discord",
		Username: "ChatUser",
	}
	err := repo.Create(ctx, user)
	require.NoError(t, err)

	// Retrieve by chat ID
	retrieved, err := repo.GetByChatID(ctx, "test-chat-789", "discord")
	require.NoError(t, err)
	assert.Equal(t, user.ID, retrieved.ID)
}

func TestUserRepository_Update(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	user := &User{
		ChatID:   "test-chat-update",
		Platform: "discord",
		Username: "OldName",
	}
	err := repo.Create(ctx, user)
	require.NoError(t, err)

	// Update username
	user.Username = "NewName"
	err = repo.Update(ctx, user)
	require.NoError(t, err)

	// Verify update
	retrieved, err := repo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, "NewName", retrieved.Username)
}

func TestUserRepository_Delete(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	user := &User{
		ChatID:   "test-chat-delete",
		Platform: "discord",
		Username: "ToDelete",
	}
	err := repo.Create(ctx, user)
	require.NoError(t, err)

	// Delete the user
	err = repo.Delete(ctx, user.ID)
	require.NoError(t, err)

	// Verify deletion
	_, err = repo.GetByID(ctx, user.ID)
	assert.Error(t, err)
}
