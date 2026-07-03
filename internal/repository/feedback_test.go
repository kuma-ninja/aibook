package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupFeedbackTestDB(t *testing.T) (*PostgresFeedbackRepository, *PostgresUserRepository, *sql.DB) {
	db := setupTestDatabase(t)
	return NewFeedbackRepository(db), NewUserRepository(db), db
}

// readAllFeedback reads feedback rows directly. The repository intentionally
// has no List method (unused by the app), so tests verify persistence with a
// plain query.
func readAllFeedback(t *testing.T, db *sql.DB) []*Feedback {
	t.Helper()
	rows, err := db.Query(`SELECT id, COALESCE(user_id, ''), platform, username, message, created_at FROM feedback ORDER BY created_at DESC`)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()

	var out []*Feedback
	for rows.Next() {
		fb := &Feedback{}
		require.NoError(t, rows.Scan(&fb.ID, &fb.UserID, &fb.Platform, &fb.Username, &fb.Message, &fb.CreatedAt))
		out = append(out, fb)
	}
	require.NoError(t, rows.Err())
	return out
}

func TestFeedbackRepository_Create(t *testing.T) {
	fbRepo, userRepo, _ := setupFeedbackTestDB(t)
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
	fbRepo, _, db := setupFeedbackTestDB(t)
	ctx := context.Background()

	// Empty UserID must be stored as NULL (no FK violation).
	fb := &Feedback{
		Platform: "discord",
		Username: "Anon",
		Message:  "sugestão sem usuário",
	}
	require.NoError(t, fbRepo.Create(ctx, fb))

	got := readAllFeedback(t, db)
	require.Len(t, got, 1)
	assert.Empty(t, got[0].UserID)
	assert.Equal(t, "sugestão sem usuário", got[0].Message)
}

func TestFeedbackRepository_UserDeletion_SetsNull(t *testing.T) {
	fbRepo, userRepo, db := setupFeedbackTestDB(t)
	ctx := context.Background()

	user := &User{ChatID: "fb-chat4", Platform: "discord", Username: "FbUser4"}
	require.NoError(t, userRepo.Create(ctx, user))
	require.NoError(t, fbRepo.Create(ctx, &Feedback{
		UserID: user.ID, Platform: "discord", Username: "FbUser4", Message: "keep me",
	}))

	// Deleting the author must not delete the feedback (ON DELETE SET NULL).
	require.NoError(t, userRepo.Delete(ctx, user.ID))

	got := readAllFeedback(t, db)
	require.Len(t, got, 1)
	assert.Empty(t, got[0].UserID)
	assert.Equal(t, "keep me", got[0].Message)
}
