package core

import (
	"context"
	"fmt"
	"log"
	"runtime/debug"
	"strings"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/kuma-ninja/aibook/internal/service"
)

// BotOrchestrator coordinates all bot operations
type BotOrchestrator struct {
	messagingClient adapters.MessagingClient
	userRepo        repository.UserRepository
	bookRepo        repository.BookRepository
	progressRepo    repository.ProgressRepository
	queryHandler    *QueryHandler
	bookSender      *BookSender
	bookManager     *service.BookManager
	ctx             context.Context
	cancel          context.CancelFunc
}

// NewBotOrchestrator creates a new bot orchestrator
func NewBotOrchestrator(
	client adapters.MessagingClient,
	userRepo repository.UserRepository,
	bookRepo repository.BookRepository,
	progressRepo repository.ProgressRepository,
	queryHandler *QueryHandler,
	bookSender *BookSender,
	bookManager *service.BookManager,
) *BotOrchestrator {
	return &BotOrchestrator{
		messagingClient: client,
		userRepo:        userRepo,
		bookRepo:        bookRepo,
		progressRepo:    progressRepo,
		queryHandler:    queryHandler,
		bookSender:      bookSender,
		bookManager:     bookManager,
	}
}

// Start starts the bot
func (b *BotOrchestrator) Start(ctx context.Context) error {
	// Create cancelable context for the bot lifecycle
	b.ctx, b.cancel = context.WithCancel(ctx)

	// Connect to messaging platform
	if err := b.messagingClient.Connect(b.ctx); err != nil {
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
	
	// Cancel the bot context to stop all background work
	if b.cancel != nil {
		b.cancel()
	}
	
	return b.messagingClient.Disconnect(ctx)
}

// handleMessage processes incoming messages
func (b *BotOrchestrator) handleMessage(msg adapters.IncomingMessage) {
	// Use bot's cancelable context
	ctx := b.ctx

	defer func() {
		if r := recover(); r != nil {
			log.Printf("🔥 PANIC in handleMessage: %v\n%s", r, debug.Stack())
			b.sendError(ctx, msg.ChatID, "Sorry, something went wrong. Please try again.")
		}
	}()

	log.Printf("📨 Received message from %s (%s): %s", msg.Username, msg.UserID, msg.Text)

	// Ensure user exists in database
	user, err := b.getOrCreateUser(ctx, msg)
	if err != nil {
		log.Printf("❌ Failed to get/create user: %v", err)
		b.sendError(ctx, msg.ChatID, "Sorry, I encountered an error. Please try again.")
		return
	}

	// Handle file uploads
	if msg.FileUpload != nil {
		b.handleFileUpload(ctx, user, msg)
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

	// Check if it's a real DB error (not just "not found")
	if !strings.Contains(err.Error(), "not found") {
		return nil, fmt.Errorf("database error while looking up user: %w", err)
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
	text := strings.TrimPrefix(strings.TrimPrefix(msg.Text, "!"), "/")
	parts := strings.Fields(text)

	if len(parts) == 0 {
		return
	}

	command := strings.ToLower(parts[0])

	switch command {
	case "help":
		b.cmdHelp(ctx, msg.ChatID)
	case "books":
		b.cmdListBooks(ctx, msg.ChatID)
	case "start":
		b.cmdStartReading(ctx, user, msg.ChatID, parts)
	case "pause":
		b.cmdPauseReading(ctx, user, msg.ChatID)
	case "resume":
		b.cmdResumeReading(ctx, user, msg.ChatID)
	case "status":
		b.cmdStatus(ctx, user, msg.ChatID)
	case "next":
		b.cmdNextChunk(ctx, user, msg.ChatID)
	case "speed":
		b.cmdSetSpeed(ctx, user, msg.ChatID, parts)
	default:
		b.sendMessage(ctx, msg.ChatID, fmt.Sprintf("❓ Unknown command: `%s`\n\nType `!help` for available commands.", command))
	}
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
