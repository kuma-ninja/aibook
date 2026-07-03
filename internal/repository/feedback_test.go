package repository

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupFeedbackTestDB(t *testing.T) (*PostgresFeedbackRepository, *PostgresUserRepository) {
	db := setupTestDatabase(t)
	return NewFeedbackRepository(db), NewUserRepository(db)
}

func TestFeedbackRepository_Create(t *testing.T) {
	fbRepo, userRepo := setupFeedbackTestDB(t)
	ctx := context.Background()

	user := &User{ChatID: "fb-chat", Platform: "telegram", Username: "FbUser"}
	require.NoError(t, userRepo.Create(ctx, user))

	fb := &Feedback{
		UserID:   user.ID,
		Platform: "telegram",
		Username: "FbUser",
		Message:  "adorei o app",
	}
	require.NoError(t, fbRepo.Create(ctx, fb))
	assert.NotEmpty(t, fb.ID)
	assert.NotZero(t, fb.CreatedAt)
}

func TestFeedbackRepository_Create_NoUser(t *testing.T) {
	fbRepo, _ := setupFeedbackTestDB(t)
	ctx := context.Background()

	// Empty UserID must be stored as NULL (no FK violation).
	fb := &Feedback{
		Platform: "discord",
		Username: "Anon",
		Message:  "sugestão sem usuário",
	}
	require.NoError(t, fbRepo.Create(ctx, fb))

	got, err := fbRepo.List(ctx, 10)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Empty(t, got[0].UserID)
	assert.Equal(t, "sugestão sem usuário", got[0].Message)
}

func TestFeedbackRepository_List_MostRecentFirst(t *testing.T) {
	fbRepo, userRepo := setupFeedbackTestDB(t)
	ctx := context.Background()

	user := &User{ChatID: "fb-chat2", Platform: "discord", Username: "FbUser2"}
	require.NoError(t, userRepo.Create(ctx, user))

	for _, m := range []string{"first", "second", "third"} {
		require.NoError(t, fbRepo.Create(ctx, &Feedback{
			UserID: user.ID, Platform: "discord", Username: "FbUser2", Message: m,
		}))
	}

	got, err := fbRepo.List(ctx, 10)
	require.NoError(t, err)
	require.Len(t, got, 3)
	// created_at DESC — most recent insert first.
	assert.Equal(t, "third", got[0].Message)
	assert.Equal(t, "first", got[2].Message)
}

func TestFeedbackRepository_List_RespectsLimit(t *testing.T) {
	fbRepo, userRepo := setupFeedbackTestDB(t)
	ctx := context.Background()

	user := &User{ChatID: "fb-chat3", Platform: "discord", Username: "FbUser3"}
	require.NoError(t, userRepo.Create(ctx, user))

	for i := 0; i < 5; i++ {
		require.NoError(t, fbRepo.Create(ctx, &Feedback{
			UserID: user.ID, Platform: "discord", Username: "FbUser3", Message: "m",
		}))
	}

	got, err := fbRepo.List(ctx, 2)
	require.NoError(t, err)
	assert.Len(t, got, 2)
}

func TestFeedbackRepository_UserDeletion_SetsNull(t *testing.T) {
	fbRepo, userRepo := setupFeedbackTestDB(t)
	ctx := context.Background()

	user := &User{ChatID: "fb-chat4", Platform: "discord", Username: "FbUser4"}
	require.NoError(t, userRepo.Create(ctx, user))
	require.NoError(t, fbRepo.Create(ctx, &Feedback{
		UserID: user.ID, Platform: "discord", Username: "FbUser4", Message: "keep me",
	}))

	// Deleting the author must not delete the feedback (ON DELETE SET NULL).
	require.NoError(t, userRepo.Delete(ctx, user.ID))

	got, err := fbRepo.List(ctx, 10)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Empty(t, got[0].UserID)
	assert.Equal(t, "keep me", got[0].Message)
}
