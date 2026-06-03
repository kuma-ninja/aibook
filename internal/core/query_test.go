package core

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/kuma-ninja/aibook/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// HandleQuery
// ---------------------------------------------------------------------------

func TestHandleQuery_HappyPath(t *testing.T) {
	qh, client, ctxBuilder, antiSpoiler := newTestQueryHandler(t)
	ctx := context.Background()

	ctxBuilder.Context = "chapter 1 text"
	antiSpoiler.IsSpoiler = false
	client.Response = &service.AgentResponse{Text: "The character is named Alice"}

	response, err := qh.HandleQuery(ctx, "u1", "b1", "What is the character's name?")
	require.NoError(t, err)
	assert.Equal(t, "The character is named Alice", response)

	// Verify the QA agent was invoked with the read context prefixed into the input.
	require.Len(t, client.Calls, 1)
	assert.Equal(t, "QA", client.Calls[0].Name)
	assert.Contains(t, client.Calls[0].Input, "chapter 1 text")
	assert.Contains(t, client.Calls[0].Input, "What is the character's name?")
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

	validResponses := []string{
		"can't answer",
		"No spoilers",
		"didn't get there",
		"sounds like it might be ahead",
	}
	found := false
	for _, v := range validResponses {
		if strings.Contains(response, v) {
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
	qh, client, ctxBuilder, antiSpoiler := newTestQueryHandler(t)
	ctx := context.Background()

	ctxBuilder.Context = "some context"
	antiSpoiler.IsSpoiler = false
	client.Err = fmt.Errorf("timeout")

	_, err := qh.HandleQuery(ctx, "u1", "b1", "question")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get AI response")
}

// ---------------------------------------------------------------------------
// HandleQueryGeneral
// ---------------------------------------------------------------------------

func TestHandleQueryGeneral_HappyPath(t *testing.T) {
	qh, client, _, _ := newTestQueryHandler(t)
	ctx := context.Background()

	client.Response = &service.AgentResponse{Text: "42 is the answer"}

	response, err := qh.HandleQueryGeneral(ctx, "What is the meaning of life?")
	require.NoError(t, err)
	assert.Equal(t, "42 is the answer", response)
}

func TestHandleQueryGeneral_AIError(t *testing.T) {
	qh, client, _, _ := newTestQueryHandler(t)
	ctx := context.Background()

	client.Err = fmt.Errorf("offline")

	_, err := qh.HandleQueryGeneral(ctx, "question")
	require.Error(t, err)
}
