package core

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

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
	case "load":
		b.cmdLoadBook(ctx, user, msg.ChatID, parts)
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

// handleQuestion processes user questions using the query handler
func (b *BotOrchestrator) handleQuestion(ctx context.Context, user *repository.User, msg adapters.IncomingMessage) {
	log.Printf("🤔 Processing question from %s: %s", user.Username, msg.Text)

	// Check if user is currently reading a book
	progressList, err := b.progressRepo.GetActiveReadings(ctx)
	if err == nil {
		// Find this user's active reading
		for _, p := range progressList {
			if p.UserID == user.ID {
				// User is reading a book - use book context!
				log.Printf("📚 User is reading book %s, using book context", p.BookID)

				response, err := b.queryHandler.HandleQuery(ctx, user.ID, p.BookID, msg.Text)
				if err != nil {
					log.Printf("❌ AI Error with book context: %v", err)
					b.sendError(ctx, msg.ChatID, "Failed to process question with book context")
					return
				}

				b.sendMessage(ctx, msg.ChatID, "📚 "+response)
				return
			}
		}
	}

	// No active reading - use general AI
	log.Printf("💬 No active reading, using general AI")
	response, err := b.queryHandler.HandleQueryGeneral(ctx, msg.Text)
	if err != nil {
		log.Printf("❌ AI Error: %v", err)

		errorMsg := fmt.Sprintf(`❌ **AI Error**

I couldn't process your question. Make sure Ollama is running!

Error: %v

Type \"!help\" for available commands.`, err)

		b.sendMessage(ctx, msg.ChatID, errorMsg)
		return
	}

	b.sendMessage(ctx, msg.ChatID, "🤖 "+response)
}

func (b *BotOrchestrator) cmdHelp(ctx context.Context, chatID string) {
	help := `📚 **AIBook Bot Commands**

**Book Management:**
!books - List all loaded books
!load <filename> <title> - Load a PDF from books/ folder
  Example: !load mybook.pdf "The Great Book"

**Reading:**
!start <book-id> - Start reading a book
!next - Get the next chunk manually
!pause - Pause automatic reading
!resume - Resume automatic reading
!status - Check your reading progress
!speed <number> - Set reading speed (messages at a time)
  Example: !speed 3

**Questions:**
Just type any question about what you've read!

**Note:** Place PDF files in the books/ folder before loading.`

	b.sendMessage(ctx, chatID, help)
}

func (b *BotOrchestrator) cmdListBooks(ctx context.Context, chatID string) {
	books, err := b.bookManager.ListBooks(ctx)
	if err != nil {
		b.sendError(ctx, chatID, "Failed to list books")
		return
	}

	if len(books) == 0 {
		b.sendMessage(ctx, chatID, "📚 No books loaded yet.\n\nUse `!load <filename> <title>` to load a book.")
		return
	}

	var response strings.Builder
	response.WriteString("📚 **Available Books:**\n\n")

	for i, book := range books {
		response.WriteString(fmt.Sprintf("%d. **%s** by %s\n", i+1, book.Title, book.Author))
		response.WriteString(fmt.Sprintf("   ID: `%s`\n", book.ID))
		response.WriteString(fmt.Sprintf("   Chunks: %d\n\n", book.TotalChunks))
	}

	b.sendMessage(ctx, chatID, response.String())
}

func (b *BotOrchestrator) cmdLoadBook(ctx context.Context, user *repository.User, chatID string, parts []string) {
	if len(parts) < 3 {
		b.sendMessage(ctx, chatID, "❌ Usage: `!load <filename> <title>`\n\nExample: `!load mybook.pdf \"The Great Book\"`")
		return
	}

	filename := parts[1]
	title := strings.Join(parts[2:], " ")
	title = strings.Trim(title, "\"")

	b.sendMessage(ctx, chatID, fmt.Sprintf("📖 Loading book '%s'...", title))

	book, err := b.bookManager.LoadBook(ctx, filename, title, "Unknown Author", 500)
	if err != nil {
		b.sendError(ctx, chatID, fmt.Sprintf("Failed to load book: %v", err))
		return
	}

	response := fmt.Sprintf(`✅ **Book Loaded Successfully!**

**Title:** %s
**Book ID:** %s
**Total Chunks:** %d

Use \"!start %s\" to begin reading!`, book.Title, book.ID, book.TotalChunks, book.ID)

	b.sendMessage(ctx, chatID, response)
}

func (b *BotOrchestrator) cmdStartReading(ctx context.Context, user *repository.User, chatID string, parts []string) {
	if len(parts) < 2 {
		b.sendMessage(ctx, chatID, "❌ Usage: `!start <book-id>`\n\nUse `!books` to see available books.")
		return
	}

	bookID := parts[1]

	book, err := b.bookManager.GetBook(ctx, bookID)
	if err != nil {
		b.sendError(ctx, chatID, "Book not found. Use `!books` to see available books.")
		return
	}

	if err := b.bookSender.StartReading(ctx, user.ID, bookID); err != nil {
		if strings.Contains(err.Error(), "already exists") {
			b.sendMessage(ctx, chatID, "📖 You're already reading this book! Use `!next` to continue.")
			return
		}
		b.sendError(ctx, chatID, fmt.Sprintf("Failed to start reading: %v", err))
		return
	}

	chunk, err := b.bookManager.GetChunk(ctx, bookID, 0)
	if err != nil {
		b.sendError(ctx, chatID, "Failed to get first chunk")
		return
	}

	if err := b.bookSender.SendNextChunk(ctx, user.ID, bookID, chatID, chunk.Text, 0); err != nil {
		b.sendError(ctx, chatID, "Failed to send chunk")
		return
	}

	response := fmt.Sprintf(`📖 **Started Reading: %s**

Chunk 1/%d sent!

Use \"!next\" for the next chunk.
Ask me questions about what you've read!`, book.Title, book.TotalChunks)

	b.sendMessage(ctx, chatID, response)
}

func (b *BotOrchestrator) cmdNextChunk(ctx context.Context, user *repository.User, chatID string) {
	// Get all active reading sessions for this user
	progressList, err := b.progressRepo.GetActiveReadings(ctx)
	if err != nil {
		b.sendError(ctx, chatID, "Failed to get reading progress")
		return
	}

	// Find this user's active reading
	var userProgress *repository.ReadingProgress
	for _, p := range progressList {
		if p.UserID == user.ID {
			userProgress = p
			break
		}
	}

	if userProgress == nil {
		b.sendMessage(ctx, chatID, "📚 You're not currently reading any book.\n\nUse `!start <book-id>` to begin!")
		return
	}

	// Get the book
	book, err := b.bookManager.GetBook(ctx, userProgress.BookID)
	if err != nil {
		b.sendError(ctx, chatID, "Failed to get book info")
		return
	}

	// Check if finished
	if userProgress.CurrentChunk >= book.TotalChunks {
		b.sendMessage(ctx, chatID, fmt.Sprintf("🎉 **Congratulations!**\n\nYou've finished reading **%s**!\n\nUse `!books` to see other books.", book.Title))
		return
	}

	// Send multiple chunks based on reading speed
	chunksToSend := userProgress.ReadingSpeed
	chunksSent := 0

	for i := 0; i < chunksToSend; i++ {
		currentChunkIndex := userProgress.CurrentChunk + i

		// Check if we've reached the end
		if currentChunkIndex >= book.TotalChunks {
			break
		}

		// Get next chunk
		chunk, err := b.bookManager.GetChunk(ctx, userProgress.BookID, currentChunkIndex)
		if err != nil {
			b.sendError(ctx, chatID, fmt.Sprintf("Failed to get chunk: %v", err))
			return
		}

		// Send the chunk
		if err := b.bookSender.SendNextChunk(ctx, user.ID, userProgress.BookID, chatID, chunk.Text, currentChunkIndex); err != nil {
			b.sendError(ctx, chatID, "Failed to send chunk")
			return
		}

		chunksSent++

		// Add a humanized delay between chunks (except for the last one)
		if i < chunksToSend-1 && currentChunkIndex+1 < book.TotalChunks {
			time.Sleep(2 * time.Second)
		}
	}

	// Refresh progress after sending all chunks
	userProgress, err = b.progressRepo.GetByUserAndBook(ctx, user.ID, userProgress.BookID)
	if err != nil {
		log.Printf("⚠️ Failed to refresh progress: %v", err)
		return
	}

	// Send progress update
	percentage := userProgress.CurrentChunk * 100 / book.TotalChunks
	if userProgress.CurrentChunk >= book.TotalChunks {
		b.sendMessage(ctx, chatID, fmt.Sprintf("🎉 **Congratulations!**\n\nYou've finished reading **%s**!\n\nUse `!books` to see other books.", book.Title))
	} else {
		progress := fmt.Sprintf("📖 Sent %d chunk(s) | Progress: %d/%d (%d%% complete)",
			chunksSent,
			userProgress.CurrentChunk,
			book.TotalChunks,
			percentage)
		b.sendMessage(ctx, chatID, progress)
	}
}

func (b *BotOrchestrator) cmdPauseReading(ctx context.Context, user *repository.User, chatID string) {
	// Get user's active readings
	progressList, err := b.progressRepo.GetActiveReadings(ctx)
	if err != nil {
		b.sendError(ctx, chatID, "Failed to get reading progress")
		return
	}

	// Find this user's reading
	var userProgress *repository.ReadingProgress
	for _, p := range progressList {
		if p.UserID == user.ID {
			userProgress = p
			break
		}
	}

	if userProgress == nil {
		b.sendMessage(ctx, chatID, "📚 You're not currently reading any book.")
		return
	}

	// Get book name
	book, _ := b.bookManager.GetBook(ctx, userProgress.BookID)
	bookTitle := "your book"
	if book != nil {
		bookTitle = book.Title
	}

	// Pause it
	if err := b.bookSender.PauseReading(ctx, user.ID, userProgress.BookID); err != nil {
		b.sendError(ctx, chatID, fmt.Sprintf("Failed to pause: %v", err))
		return
	}

	b.sendMessage(ctx, chatID, fmt.Sprintf("⏸️ **Paused**\n\n%s has been paused.\nUse `!resume` to continue.", bookTitle))
}

func (b *BotOrchestrator) cmdResumeReading(ctx context.Context, user *repository.User, chatID string) {
	b.sendMessage(ctx, chatID, "▶️ **Resume**\n\n(Full implementation coming soon)\n\nUse `!next` to continue reading.")
}

func (b *BotOrchestrator) cmdSetSpeed(ctx context.Context, user *repository.User, chatID string, parts []string) {
	if len(parts) < 2 {
		b.sendMessage(ctx, chatID, "❌ Usage: `!speed <number>`\n\nExample: `!speed 3` (sends 3 messages at a time)")
		return
	}

	// Parse speed value
	var speed int
	if _, err := fmt.Sscanf(parts[1], "%d", &speed); err != nil {
		b.sendMessage(ctx, chatID, "❌ Invalid speed value. Please provide a number.\n\nExample: `!speed 3`")
		return
	}

	if speed < 1 {
		b.sendMessage(ctx, chatID, "❌ Speed must be at least 1.")
		return
	}

	// Get user's active readings
	progressList, err := b.progressRepo.GetActiveReadings(ctx)
	if err != nil {
		b.sendError(ctx, chatID, "Failed to get reading progress")
		return
	}

	// Find this user's reading
	var userProgress *repository.ReadingProgress
	for _, p := range progressList {
		if p.UserID == user.ID {
			userProgress = p
			break
		}
	}

	if userProgress == nil {
		b.sendMessage(ctx, chatID, "📚 You're not currently reading any book.\n\nUse `!start <book-id>` to begin!")
		return
	}

	// Get book name
	book, _ := b.bookManager.GetBook(ctx, userProgress.BookID)
	bookTitle := "your book"
	if book != nil {
		bookTitle = book.Title
	}

	// Set the speed
	if err := b.bookSender.SetReadingSpeed(ctx, user.ID, userProgress.BookID, speed); err != nil {
		b.sendError(ctx, chatID, fmt.Sprintf("Failed to set speed: %v", err))
		return
	}

	b.sendMessage(ctx, chatID, fmt.Sprintf("⚡ **Reading Speed Updated**\n\n%s will now send %d message(s) at a time.\nUse `!next` to continue reading.", bookTitle, speed))
}

func (b *BotOrchestrator) cmdStatus(ctx context.Context, user *repository.User, chatID string) {

	// Get all active reading sessions for this user
	progressList, err := b.progressRepo.GetActiveReadings(ctx)
	if err != nil {
		b.sendError(ctx, chatID, "Failed to get reading progress")
		return
	}

	// Filter for this user
	var userReadings []*repository.ReadingProgress
	for _, p := range progressList {
		if p.UserID == user.ID {
			userReadings = append(userReadings, p)
		}
	}

	if len(userReadings) == 0 {
		b.sendMessage(ctx, chatID, "📊 **No Active Reading Sessions**\n\nYou're not currently reading any books.\nUse `!books` to see available books and `!start <book-id>` to begin!")
		return
	}

	// Build status message
	var response strings.Builder
	response.WriteString("📊 **Your Reading Progress**\n\n")

	for _, progress := range userReadings {
		book, err := b.bookManager.GetBook(ctx, progress.BookID)
		if err != nil {
			continue
		}

		percentage := progress.CurrentChunk * 100 / book.TotalChunks
		status := "▶️ Active"
		if progress.IsPaused {
			status = "⏸️ Paused"
		}

		response.WriteString(fmt.Sprintf("**%s**\n", book.Title))
		response.WriteString(fmt.Sprintf("  Status: %s\n", status))
		response.WriteString(fmt.Sprintf("  Progress: %d/%d chunks (%d%%)\n", progress.CurrentChunk, book.TotalChunks, percentage))
		response.WriteString(fmt.Sprintf("  Speed: %d message(s) at a time\n\n", progress.ReadingSpeed))
	}

	response.WriteString("Use `!next` to continue reading!")

	b.sendMessage(ctx, chatID, response.String())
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
