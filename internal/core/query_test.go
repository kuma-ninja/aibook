package core

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// HandleQuery
// ---------------------------------------------------------------------------

func TestHandleQuery_HappyPath(t *testing.T) {
	qh, ollama, ctxBuilder, antiSpoiler := newTestQueryHandler(t)
	ctx := context.Background()

	ctxBuilder.Context = "chapter 1 text"
	antiSpoiler.IsSpoiler = false
	ollama.Response = "The character is named Alice"

	response, err := qh.HandleQuery(ctx, "u1", "b1", "What is the character's name?")
	require.NoError(t, err)
	assert.Equal(t, "The character is named Alice", response)
}

func TestHandleQuery_EmptyContext(t *testing.T) {
	qh, _, ctxBuilder, _ := newTestQueryHandler(t)
	ctx := context.Background()

	ctxBuilder.Context = ""

	response, err := qh.HandleQuery(ctx, "u1", "b1", "What is the character's name?")
	require.NoError(t, err)
	assert.Contains(t, response, "haven't started reading")
}

func TestHandleQuery_SpoilerDetected(t *testing.T) {
	qh, _, ctxBuilder, antiSpoiler := newTestQueryHandler(t)
	ctx := context.Background()

	ctxBuilder.Context = "some context"
	antiSpoiler.IsSpoiler = true

	response, err := qh.HandleQuery(ctx, "u1", "b1", "Does the hero die at the end?")
	require.NoError(t, err)

	// Verify response is one of the 4 canned anti-spoiler responses
	validResponses := []string{
		"can't answer",
		"No spoilers",
		"didn't get there",
		"sounds like it might be ahead",
	}
	found := false
	for _, v := range validResponses {
		if assert.ObjectsAreEqual(true, containsStr(response, v)) {
			found = true
			break
		}
	}
	assert.True(t, found, "expected response to contain one of the anti-spoiler phrases, got: %s", response)
}

func TestHandleQuery_ContextBuildError(t *testing.T) {
	qh, _, ctxBuilder, _ := newTestQueryHandler(t)
	ctx := context.Background()

	ctxBuilder.Err = fmt.Errorf("db error")

	_, err := qh.HandleQuery(ctx, "u1", "b1", "question")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to build context")
}

func TestHandleQuery_AIError(t *testing.T) {
	qh, ollama, ctxBuilder, antiSpoiler := newTestQueryHandler(t)
	ctx := context.Background()

	ctxBuilder.Context = "some context"
	antiSpoiler.IsSpoiler = false
	ollama.Err = fmt.Errorf("timeout")

	_, err := qh.HandleQuery(ctx, "u1", "b1", "question")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get AI response")
}

// ---------------------------------------------------------------------------
// HandleQueryGeneral
// ---------------------------------------------------------------------------

func TestHandleQueryGeneral_HappyPath(t *testing.T) {
	qh, ollama, _, _ := newTestQueryHandler(t)
	ctx := context.Background()

	ollama.Response = "42 is the answer"

	response, err := qh.HandleQueryGeneral(ctx, "What is the meaning of life?")
	require.NoError(t, err)
	assert.Equal(t, "42 is the answer", response)
}

func TestHandleQueryGeneral_AIError(t *testing.T) {
	qh, ollama, _, _ := newTestQueryHandler(t)
	ctx := context.Background()

	ollama.Err = fmt.Errorf("offline")

	_, err := qh.HandleQueryGeneral(ctx, "question")
	require.Error(t, err)
}

// ---------------------------------------------------------------------------
// Helper
// ---------------------------------------------------------------------------

func containsStr(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
