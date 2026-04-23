package adapters_test

import (
	"context"
	"testing"
	"time"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/stretchr/testify/assert"
)

// MockMessagingClient is a mock implementation for testing
type MockMessagingClient struct {
	sentMessages []adapters.OutgoingMessage
	platform     adapters.Platform
}

func (m *MockMessagingClient) SendMessage(ctx context.Context, msg adapters.OutgoingMessage) error {
	m.sentMessages = append(m.sentMessages, msg)
	return nil
}

func (m *MockMessagingClient) OnMessage(handler func(msg adapters.IncomingMessage)) {
	// Simulate receiving a message
	handler(adapters.IncomingMessage{
		ChatID:    "test-chat",
		UserID:    "test-user",
		Username:  "TestUser",
		Text:      "Hello bot!",
		Timestamp: time.Now(),
		Platform:  m.platform,
		IsCommand: false,
	})
}

func (m *MockMessagingClient) SendTyping(ctx context.Context, chatID string) error {
	return nil
}

func (m *MockMessagingClient) Connect(ctx context.Context) error {
	return nil
}

func (m *MockMessagingClient) Disconnect(ctx context.Context) error {
	return nil
}

func (m *MockMessagingClient) GetPlatform() adapters.Platform {
	return m.platform
}

func TestMessagingClientInterface(t *testing.T) {
	// Verify our mock implements the interface
	var _ adapters.MessagingClient = (*MockMessagingClient)(nil)
	
	mock := &MockMessagingClient{
		platform: adapters.PlatformDiscord,
	}
	
	// Test sending a message
	ctx := context.Background()
	err := mock.SendMessage(ctx, adapters.OutgoingMessage{
		ChatID: "test-chat",
		Text:   "Test message",
	})
	
	assert.NoError(t, err)
	assert.Len(t, mock.sentMessages, 1)
	assert.Equal(t, "Test message", mock.sentMessages[0].Text)
	
	// Test platform
	assert.Equal(t, adapters.PlatformDiscord, mock.GetPlatform())
}

func TestIncomingMessageStructure(t *testing.T) {
	msg := adapters.IncomingMessage{
		ChatID:    "chat-123",
		UserID:    "user-456",
		Username:  "JohnDoe",
		Text:      "What happened in chapter 3?",
		Timestamp: time.Now(),
		Platform:  adapters.PlatformDiscord,
		IsCommand: false,
	}
	
	assert.Equal(t, "chat-123", msg.ChatID)
	assert.Equal(t, "user-456", msg.UserID)
	assert.Equal(t, adapters.PlatformDiscord, msg.Platform)
	assert.False(t, msg.IsCommand)
}
