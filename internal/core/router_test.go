package core

import (
	"context"
	"fmt"
	"testing"

	"github.com/kuma-ninja/aibook/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntentRouter_PassesThroughToolCall(t *testing.T) {
	want := &service.ToolCall{
		Name:      IntentStart,
		Arguments: map[string]any{"book_title": "Dune"},
	}
	client := &mockFoundryClient{Response: &service.AgentResponse{ToolCall: want}}
	r := NewIntentRouter(client, "Router", "1")

	got, err := r.Route(context.Background(), "read dune")
	require.NoError(t, err)
	assert.Equal(t, want, got)

	// Confirm the router actually invoked the right agent reference.
	require.Len(t, client.Calls, 1)
	assert.Equal(t, "Router", client.Calls[0].Name)
	assert.Equal(t, "1", client.Calls[0].Version)
	assert.Equal(t, "read dune", client.Calls[0].Input)
}

func TestIntentRouter_FallsBackToQuestionOnNilToolCall(t *testing.T) {
	client := &mockFoundryClient{Response: &service.AgentResponse{Text: "agent replied in text"}}
	r := NewIntentRouter(client, "Router", "1")

	got, err := r.Route(context.Background(), "what's going on?")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, IntentAskQuestion, got.Name)
	assert.Equal(t, "what's going on?", got.Arguments["question"])
}

func TestIntentRouter_PropagatesClientError(t *testing.T) {
	client := &mockFoundryClient{Err: fmt.Errorf("boom")}
	r := NewIntentRouter(client, "Router", "1")

	_, err := r.Route(context.Background(), "anything")
	assert.Error(t, err)
}
