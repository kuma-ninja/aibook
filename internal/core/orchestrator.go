package core

import (
	"context"
	"fmt"
	"log"

	"github.com/kuma-ninja/aibook/internal/adapters"
)

// BotOrchestrator coordinates all bot operations
type BotOrchestrator struct {
	messagingClient adapters.MessagingClient
}

// NewBotOrchestrator creates a new bot orchestrator
func NewBotOrchestrator(client adapters.MessagingClient) *BotOrchestrator {
	return &BotOrchestrator{
		messagingClient: client,
	}
}

// Start starts the bot
func (b *BotOrchestrator) Start(ctx context.Context) error {
	// Connect to messaging platform
	if err := b.messagingClient.Connect(ctx); err != nil {
		return fmt.Errorf("failed to connect messaging client: %w", err)
	}

	log.Printf("✅ Connected to %s", b.messagingClient.GetPlatform())

	// Register message handler
	b.messagingClient.OnMessage(b.handleMessage)

	log.Println("🎯 Bot is running and listening for messages...")

	return nil
}

// Stop stops the bot
func (b *BotOrchestrator) Stop(ctx context.Context) error {
	log.Println("🛑 Stopping bot...")
	return b.messagingClient.Disconnect(ctx)
}

// handleMessage processes incoming messages
func (b *BotOrchestrator) handleMessage(msg adapters.IncomingMessage) {
	log.Printf("📨 Received message from %s (%s): %s", msg.Username, msg.UserID, msg.Text)

	// TODO: Implement actual message handling logic
	// For now, just echo back
	response := adapters.OutgoingMessage{
		ChatID: msg.ChatID,
		Text:   fmt.Sprintf("👋 Hello %s! You said: %s", msg.Username, msg.Text),
	}

	if err := b.messagingClient.SendMessage(context.Background(), response); err != nil {
		log.Printf("❌ Failed to send message: %v", err)
	}
}
