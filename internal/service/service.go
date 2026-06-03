package service

import "context"

// BookChunk represents a piece of text from a book
type BookChunk struct {
	BookID      string
	ChunkNumber int    // 0-indexed position
	Text        string // The actual text content
	TotalChunks int    // Total number of chunks in the book
}

// AntiSpoilerGuard ensures the AI doesn't reveal future content
type AntiSpoilerGuard interface {
	// FilterContext removes any content that comes after the user's current position
	FilterContext(ctx context.Context, userID, bookID string, fullBookText string) (string, error)

	// IsQuestionAboutFuture detects if a question is trying to get spoilers
	IsQuestionAboutFuture(ctx context.Context, question string, readSoFar string) (bool, error)
}

// ContextBuilder prepares context for the AI based on what the user has read
type ContextBuilder interface {
	// BuildContext creates the context string to send to the AI
	// It includes only the chunks the user has already read
	BuildContext(ctx context.Context, userID, bookID string) (string, error)
}

// FoundryClient invokes a Foundry agent (router or Q&A) by name + version and
// returns either the agent's text reply or its chosen tool call.
type FoundryClient interface {
	InvokeAgent(ctx context.Context, agentName, agentVersion, userInput string) (*AgentResponse, error)
	IsAvailable(ctx context.Context) (bool, error)
}

// ToolCall is the model's chosen tool invocation.
// Arguments is the raw JSON object the model returned for the tool's parameters.
type ToolCall struct {
	Name      string
	Arguments map[string]any
}
