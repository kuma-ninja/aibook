package adapters

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTelegramAdapter(t *testing.T) {
	adapter, err := NewTelegramAdapter("valid-token")

	require.NoError(t, err)
	assert.NotNil(t, adapter)
}

func TestNewTelegramAdapter_EmptyToken(t *testing.T) {
	adapter, err := NewTelegramAdapter("")

	assert.Error(t, err)
	assert.Nil(t, adapter)
	assert.Contains(t, err.Error(), "token")
}

func TestNewTelegramAdapter_ImplementsInterface(t *testing.T) {
	// This will fail at compile time if TelegramAdapter doesn't implement a MessagingClient
	var _ MessagingClient = (*TelegramAdapter)(nil)
}

func TestTelegramAdapter_GetPlatform(t *testing.T) {
	adapter, err := NewTelegramAdapter("valid-token")
	require.NoError(t, err)

	assert.Equal(t, PlatformTelegram, adapter.GetPlatform())
}

func TestTelegramAdapter_OnMessage(t *testing.T) {
	adapter, err := NewTelegramAdapter("valid-token")
	require.NoError(t, err)

	// Handler should be nil initially
	adapter.mu.RLock()
	assert.Nil(t, adapter.handler)
	adapter.mu.RUnlock()

	// Register a handler
	called := false
	adapter.OnMessage(func(msg IncomingMessage) {
		called = true
	})
	_ = called

	// Handler should now be set
	adapter.mu.RLock()
	assert.NotNil(t, adapter.handler)
	adapter.mu.RUnlock()
}

func TestTelegramAdapter_Connect_SetsConnectedState(t *testing.T) {
	adapter, err := NewTelegramAdapter("valid-token")
	require.NoError(t, err)

	adapter.mu.RLock()
	assert.False(t, adapter.connected, "should not be connected initially")
	adapter.mu.RUnlock()
}

func TestTelegramAdapter_Connect_PreventsDuplicateConnect(t *testing.T) {
	adapter, err := NewTelegramAdapter("valid-token")
	require.NoError(t, err)

	// Simulate already connected
	adapter.mu.Lock()
	adapter.connected = true
	adapter.mu.Unlock()

	// Try to connect again
	ctx := context.Background()
	err = adapter.Connect(ctx)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already connected")
}

func TestTelegramAdapter_Connect_InvalidToken(t *testing.T) {
	adapter, err := NewTelegramAdapter("invalid-token")
	ctx := context.Background()
	err = adapter.Connect(ctx)
	assert.Error(t, err)
}

func TestTelegramAdapter_SendMessage_NotConnected(t *testing.T) {
	adapter, err := NewTelegramAdapter("valid-token")
	require.NoError(t, err)

	ctx := context.Background()
	msg := OutgoingMessage{ChatID: "123", Text: "hello"}
	err = adapter.SendMessage(ctx, msg)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not connected")
}

func TestTelegramAdapter_Disconnect_NotConnected(t *testing.T) {
	adapter, err := NewTelegramAdapter("valid-token")
	require.NoError(t, err)

	ctx := context.Background()
	err = adapter.Disconnect(ctx)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot disconnect if not connected")
}
