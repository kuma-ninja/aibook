package core

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/kuma-ninja/aibook/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCmdFeedback_StoresAndThanks(t *testing.T) {
	orch, mc, _, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()
	fr, _ := orch.feedbackRepo.(*testutil.MockFeedbackRepo)

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "rafa"}

	orch.cmdFeedback(ctx, user, "chat1", "queria mais livros de ficção")

	require.Len(t, fr.Feedback, 1)
	assert.Equal(t, "queria mais livros de ficção", fr.Feedback[0].Message)
	assert.Equal(t, "u1", fr.Feedback[0].UserID)
	assert.Equal(t, "discord", fr.Feedback[0].Platform)
	assert.Equal(t, "rafa", fr.Feedback[0].Username)

	require.NotEmpty(t, mc.SentMessages)
	assert.Equal(t, msgFeedbackThanks, mc.SentMessages[0].Text)
}

func TestCmdFeedback_EmptyBodyPrompts(t *testing.T) {
	orch, mc, _, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()
	fr, _ := orch.feedbackRepo.(*testutil.MockFeedbackRepo)

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "rafa"}

	orch.cmdFeedback(ctx, user, "chat1", "   ")

	assert.Empty(t, fr.Feedback, "blank feedback should not be stored")
	require.NotEmpty(t, mc.SentMessages)
	assert.Equal(t, msgFeedbackEmpty, mc.SentMessages[0].Text)
}

func TestCmdFeedback_TruncatesLongMessage(t *testing.T) {
	orch, _, _, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()
	fr, _ := orch.feedbackRepo.(*testutil.MockFeedbackRepo)

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "rafa"}
	long := strings.Repeat("a", maxFeedbackLen+500)

	orch.cmdFeedback(ctx, user, "chat1", long)

	require.Len(t, fr.Feedback, 1)
	assert.Len(t, fr.Feedback[0].Message, maxFeedbackLen)
}

func TestCmdFeedback_RepoErrorSurfacesError(t *testing.T) {
	orch, mc, _, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()
	fr, _ := orch.feedbackRepo.(*testutil.MockFeedbackRepo)
	fr.CreateErr = fmt.Errorf("db down")

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "discord", Username: "rafa"}

	orch.cmdFeedback(ctx, user, "chat1", "algo")

	require.NotEmpty(t, mc.SentMessages)
	assert.Contains(t, mc.SentMessages[0].Text, "❌")
}
