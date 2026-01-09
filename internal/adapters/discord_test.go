package adapters

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDiscordAdapter(t *testing.T) {
	t.Run("creates adapter with valid token", func(t *testing.T) {
		adapter, err := NewDiscordAdapter("test-token")
		require.NoError(t, err)
		assert.NotNil(t, adapter)
		assert.Equal(t, PlatformDiscord, adapter.GetPlatform())
	})

	t.Run("fails with empty token", func(t *testing.T) {
		adapter, err := NewDiscordAdapter("")
		assert.Error(t, err)
		assert.Nil(t, adapter)
	})
}

func TestDiscordAdapter_GetPlatform(t *testing.T) {
	adapter, _ := NewDiscordAdapter("test-token")
	assert.Equal(t, PlatformDiscord, adapter.GetPlatform())
}

func TestDiscordAdapter_OnMessage(t *testing.T) {
	adapter, _ := NewDiscordAdapter("test-token")
	
	// Handler should be nil before registration
	adapter.mu.RLock()
	assert.Nil(t, adapter.handler)
	adapter.mu.RUnlock()
	
	// Register a handler
	adapter.OnMessage(func(msg IncomingMessage) {
		// Handler registered
	})
	
	// Handler should now be registered
	adapter.mu.RLock()
	assert.NotNil(t, adapter.handler)
	adapter.mu.RUnlock()
}
