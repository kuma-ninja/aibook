package core

import (
	"context"
	"fmt"
	"strings"

	"github.com/kuma-ninja/aibook/internal/service"
)

// QueryHandler handles user questions about the book
type QueryHandler struct {
	ollamaClient    service.OllamaClient
	contextBuilder  service.ContextBuilder
	antiSpoiler     service.AntiSpoilerGuard
}

// NewQueryHandler creates a new query handler
func NewQueryHandler(
	ollama service.OllamaClient,
	contextBuilder service.ContextBuilder,
	antiSpoiler service.AntiSpoilerGuard,
) *QueryHandler {
	return &QueryHandler{
		ollamaClient:   ollama,
		contextBuilder: contextBuilder,
		antiSpoiler:    antiSpoiler,
	}
}

// HandleQuery processes a user's question about the book
func (q *QueryHandler) HandleQuery(ctx context.Context, userID, bookID, question string) (string, error) {
	// Build context from what the user has read
	readContext, err := q.contextBuilder.BuildContext(ctx, userID, bookID)
	if err != nil {
		return "", fmt.Errorf("failed to build context: %w", err)
	}

	if readContext == "" {
		return "You haven't started reading this book yet! Use the start command to begin.", nil
	}

	// Check if the question is seeking spoilers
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
		// Return a random response (for now just return the first)
		return responses[0], nil
	}

	// Prepare system prompt
	systemPrompt := `You are a helpful reading companion. The user is reading a book progressively, 
and you can only answer questions about the parts they have already read. 

Here is what the user has read so far:

` + readContext + `

Important rules:
1. Only answer based on the text provided above
2. If asked about something not in the text above, say you don't know yet
3. Be conversational and friendly
4. Keep responses concise (2-3 sentences)
5. Never reveal information beyond what's been read`

	// Get response from AI
	response, err := q.ollamaClient.Generate(ctx, systemPrompt, question)
	if err != nil {
		return "", fmt.Errorf("failed to get AI response: %w", err)
	}

	return strings.TrimSpace(response), nil
}

func (q *QueryHandler) HandleQueryGeneral(ctx context.Context, question string) (string, error) {
		systemPrompt := `You are a helpful AI assistant. Be friendly, concise and accurate.
		Keep your response brief (2-3 sentences) unless asked for more detail.`

		response, err := q.ollamaClient.Generate(ctx, systemPrompt, question)
	if err != nil {
		return "", fmt.Errorf("failed to get AI response: %w", err)
	}

	return strings.TrimSpace(response), nil
}
