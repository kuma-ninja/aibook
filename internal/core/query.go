package core

import (
	"context"
	"fmt"
	"math/rand"
	"strings"

	"github.com/kuma-ninja/aibook/internal/service"
)

// QueryHandler answers user questions by invoking the Foundry Q&A agent.
// The agent's system prompt + scope guardrails live in Foundry; this code
// is responsible for:
//   - building the per-user "read so far" context
//   - blocking obvious spoiler attempts before they reach the model
//   - prefixing the context into the agent's input
type QueryHandler struct {
	client         service.FoundryClient
	agentName      string
	agentVersion   string
	contextBuilder service.ContextBuilder
	antiSpoiler    service.AntiSpoilerGuard
}

// NewQueryHandler constructs a query handler bound to the named Q&A agent.
func NewQueryHandler(
	client service.FoundryClient,
	agentName, agentVersion string,
	contextBuilder service.ContextBuilder,
	antiSpoiler service.AntiSpoilerGuard,
) *QueryHandler {
	return &QueryHandler{
		client:         client,
		agentName:      agentName,
		agentVersion:   agentVersion,
		contextBuilder: contextBuilder,
		antiSpoiler:    antiSpoiler,
	}
}

// HandleQuery answers a question about a book the user is actively reading.
func (q *QueryHandler) HandleQuery(ctx context.Context, userID, bookID, question string) (string, error) {
	readContext, err := q.contextBuilder.BuildContext(ctx, userID, bookID)
	if err != nil {
		return "", fmt.Errorf("failed to build context: %w", err)
	}

	if readContext == "" {
		return "You haven't started reading this book yet! Just say \"next\" to begin.", nil
	}

	// SECURITY: Prompt injection risk — ACCEPTED.
	// User questions are forwarded to the agent without sanitization. The Q&A
	// agent's Foundry-side instructions enforce scope and refuse off-topic
	// requests; the worst case is leaking book text the user already has.
	isSpoiler, err := q.antiSpoiler.IsQuestionAboutFuture(ctx, question, readContext)
	if err != nil {
		return "", fmt.Errorf("failed to check for spoilers: %w", err)
	}

	if isSpoiler {
		responses := []string{
			"I can't answer that - I haven't read that far yet! 😊",
			"No spoilers! I only know what we've read together so far.",
			"I don't know, I didn't get there yet! Let's keep reading to find out.",
			"That sounds like it might be ahead of where we are. Let's discover it together!",
		}
		return responses[rand.Intn(len(responses))], nil
	}

	input := fmt.Sprintf("What the user has read so far:\n\n%s\n\nUser question: %s",
		readContext, question)

	resp, err := q.client.InvokeAgent(ctx, q.agentName, q.agentVersion, input)
	if err != nil {
		return "", fmt.Errorf("failed to get AI response: %w", err)
	}

	return strings.TrimSpace(resp.Text), nil
}

// HandleQueryGeneral is the path for messages routed as ask_book_question when
// the user isn't currently reading anything. The Foundry QA agent's prompt
// handles the "no read-so-far block" case (greets + suggests starting a book).
func (q *QueryHandler) HandleQueryGeneral(ctx context.Context, question string) (string, error) {
	resp, err := q.client.InvokeAgent(ctx, q.agentName, q.agentVersion, question)
	if err != nil {
		return "", fmt.Errorf("failed to get AI response: %w", err)
	}
	return strings.TrimSpace(resp.Text), nil
}
