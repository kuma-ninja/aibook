package core

import (
	"context"
	"fmt"

	"github.com/kuma-ninja/aibook/internal/service"
)

// Intent names returned by the Foundry router agent.
// These must match the function tool names configured on the Router agent
// in Azure AI Foundry.
const (
	IntentNext        = "next"
	IntentStart       = "start_reading"
	IntentPause       = "pause"
	IntentResume      = "resume"
	IntentListBooks   = "list_books"
	IntentSearchBooks = "search_books"
	IntentStatus      = "status"
	IntentSetSpeed    = "set_speed"
	IntentHelp        = "help"
	IntentAskQuestion = "ask_book_question"
	IntentFeedback    = "send_feedback"
	IntentOutOfScope  = "out_of_scope"
)

// IntentRouter classifies free-form user text by invoking the Foundry router agent.
// The agent's system prompt and tool schemas live in Foundry; this code just
// forwards the user message and reads back the chosen tool call.
type IntentRouter struct {
	client       service.FoundryClient
	agentName    string
	agentVersion string
}

// NewIntentRouter creates a router that invokes the named Foundry agent.
// agentVersion may be empty to let Foundry pick the latest published version.
func NewIntentRouter(client service.FoundryClient, agentName, agentVersion string) *IntentRouter {
	return &IntentRouter{
		client:       client,
		agentName:    agentName,
		agentVersion: agentVersion,
	}
}

// Route classifies the user's message into one of the known intents.
// If the agent answers in text instead of calling a tool, we fall back to
// ask_book_question so the Q&A agent gets a chance to handle it.
func (r *IntentRouter) Route(ctx context.Context, userText string) (*service.ToolCall, error) {
	resp, err := r.client.InvokeAgent(ctx, r.agentName, r.agentVersion, userText)
	if err != nil {
		return nil, fmt.Errorf("router: %w", err)
	}

	if resp.ToolCall != nil {
		return resp.ToolCall, nil
	}

	return &service.ToolCall{
		Name:      IntentAskQuestion,
		Arguments: map[string]any{"question": userText},
	}, nil
}
