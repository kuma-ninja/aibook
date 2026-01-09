package core

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/repository"
)

// BotOrchestrator coordinates all bot operations
type BotOrchestrator struct {
	messagingClient adapters.MessagingClient
	userRepo        repository.UserRepository
	queryHandler    *QueryHandler
}

// NewBotOrchestrator creates a new bot orchestrator
func NewBotOrchestrator(
	client adapters.MessagingClient,
	userRepo repository.UserRepository,
	queryHandler *QueryHandler,
) *BotOrchestrator {
	return &BotOrchestrator{
		messagingClient: client,
		userRepo:        userRepo,
		queryHandler:    queryHandler,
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
	ctx := context.Background()
	
	log.Printf("📨 Received message from %s (%s): %s", msg.Username, msg.UserID, msg.Text)

	// Ensure user exists in database
	user, err := b.getOrCreateUser(ctx, msg)
	if err != nil {
		log.Printf("❌ Failed to get/create user: %v", err)
		b.sendError(ctx, msg.ChatID, "Sorry, I encountered an error. Please try again.")
		return
	}

	// Handle commands
	if msg.IsCommand || strings.HasPrefix(msg.Text, "!") {
		b.handleCommand(ctx, user, msg)
		return
	}

	// Handle regular messages as questions
	b.handleQuestion(ctx, user, msg)
}

// getOrCreateUser gets an existing user or creates a new one
func (b *BotOrchestrator) getOrCreateUser(ctx context.Context, msg adapters.IncomingMessage) (*repository.User, error) {
	// Try to get existing user
	user, err := b.userRepo.GetByChatID(ctx, msg.ChatID, string(msg.Platform))
	if err == nil {
		return user, nil
	}

	// User doesn't exist, create new one
	newUser := &repository.User{
		ChatID:   msg.ChatID,
		Platform: string(msg.Platform),
		Username: msg.Username,
	}

	if err := b.userRepo.Create(ctx, newUser); err != nil {
		return nil, err
	}

	return newUser, nil
}

// handleCommand processes bot commands
func (b *BotOrchestrator) handleCommand(ctx context.Context, user *repository.User, msg adapters.IncomingMessage) {
	command := strings.TrimPrefix(strings.TrimPrefix(msg.Text, "!"), "/")
	command = strings.ToLower(strings.Fields(command)[0])

	var response string

	switch command {
	case "help":
		response = `📚 **AIBook Bot Commands**

!help - Show this help message
!start <book> - Start reading a book
!pause - Pause current reading
!resume - Resume reading
!status - Check reading progress

Just ask me questions about what you've read!`

	case "status":
		response = "📊 Status feature coming soon!"

	case "start":
		response = "📖 Book loading feature coming soon! For now, I'm in test mode."

	case "pause":
		response = "⏸️ Reading paused."

	case "resume":
		response = "▶️ Reading resumed."

	default:
		response = fmt.Sprintf("Unknown command: %s\nType !help for available commands.", command)
	}

	b.sendMessage(ctx, msg.ChatID, response)
}

// handleQuestion processes user questions using the query handler
func (b *BotOrchestrator) handleQuestion(ctx context.Context, user *repository.User, msg adapters.IncomingMessage) {
	// For now, just echo with a friendly message
	// TODO: Wire up actual query handler when we have a book being read
	
	response := fmt.Sprintf("👋 Hi %s! I received your message: \"%s\"\n\nI'm ready to answer questions about books you're reading! Use !start to begin.", 
		msg.Username, msg.Text)
	
	b.sendMessage(ctx, msg.ChatID, response)
}

// sendMessage sends a message to a chat
func (b *BotOrchestrator) sendMessage(ctx context.Context, chatID, text string) {
	msg := adapters.OutgoingMessage{
		ChatID: chatID,
		Text:   text,
	}

	if err := b.messagingClient.SendMessage(ctx, msg); err != nil {
		log.Printf("❌ Failed to send message: %v", err)
	}
}

// sendError sends an error message to a chat
func (b *BotOrchestrator) sendError(ctx context.Context, chatID, errorMsg string) {
	b.sendMessage(ctx, chatID, "❌ "+errorMsg)
}
