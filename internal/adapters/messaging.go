package adapters

import "context"

// MessagingClient is the interface that all messaging platform adapters must implement.
// This allows our core business logic to be completely platform-agnostic.
type MessagingClient interface {
	// SendMessage sends a text message to the specified chat
	SendMessage(ctx context.Context, msg OutgoingMessage) error

	// SendTyping sends a typing indicator to the specified chat
	SendTyping(ctx context.Context, chatID string) error

	// OnMessage registers a handler for incoming messages
	// The handler will be called for each message received
	OnMessage(handler func(msg IncomingMessage))

	// Connect establishes connection to the messaging platform
	Connect(ctx context.Context) error

	// Disconnect gracefully closes the connection
	Disconnect(ctx context.Context) error

	// GetPlatform returns which platform this client represents
	GetPlatform() Platform
}
