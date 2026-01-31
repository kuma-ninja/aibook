package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/config"
	"github.com/kuma-ninja/aibook/internal/core"
	"github.com/kuma-ninja/aibook/internal/database"
	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/kuma-ninja/aibook/internal/service"
)

func main() {
	fmt.Println("🤖 AIBook Bot Starting...")

	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  No .env file found, using environment variables")
	}

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("❌ Failed to load config: %v", err)
	}

	fmt.Println("✅ Configuration loaded")
	fmt.Printf("  📍 Ollama: %s\n", cfg.OllamaHost)
	fmt.Printf("  💾 Database: %s\n", cfg.DatabasePath)
	fmt.Println("  🔐 Discord token: [HIDDEN]")
	fmt.Println("  🔐 Telegram token: [HIDDEN]")

	// Initialize database
	db, err := database.New(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("❌ Failed to initialize database: %v", err)
	}
	defer db.Close()

	fmt.Println("✅ Database initialized")

	// Initialize repositories
	userRepo := repository.NewUserRepository(db.DB)
	bookRepo := repository.NewBookRepository(db.DB)
	progressRepo := repository.NewProgressRepository(db.DB)
	messageRepo := repository.NewMessageRepository(db.DB)

	// Create adapter for message repository
	messageRepoAdapter := service.NewMessageRepoAdapter(messageRepo)

	// Initialize services
	pdfParser := service.NewPDFParser(cfg.DefaultChunkSize)
	ollamaClient := service.NewOllamaClient(cfg.OllamaHost, cfg.OllamaModel)
	antiSpoiler := service.NewAntiSpoilerGuard(messageRepoAdapter)
	contextBuilder := service.NewContextBuilder(messageRepoAdapter, pdfParser)
	bookManager := service.NewBookManager(pdfParser, bookRepo, "./books")

	// Initialize core components
	queryHandler := core.NewQueryHandler(ollamaClient, contextBuilder, antiSpoiler)

	fmt.Println("✅ Services initialized")

	// Check Ollama availability
	ctx := context.Background()
	available, err := ollamaClient.IsAvailable(ctx)
	if err != nil || !available {
		log.Printf("⚠️  Ollama may not be available: %v", err)
		log.Println("   Make sure Ollama is running: ollama serve")
	} else {
		fmt.Println("✅ Ollama is available")
	}

	// Create messaging adapter
	adapter, err := createAdapter(cfg)
	if err != nil {
		log.Fatalf("❌ Failed to create adapter: %v", err)
	}

	fmt.Printf("✅ %s adapter created\n", adapter.GetPlatform())

	// Create book sender (for future use)
	bookSender := core.NewBookSender(adapter, bookRepo, progressRepo, messageRepo)

	// Create bot orchestrator
	bot := core.NewBotOrchestrator(
		adapter,
		userRepo,
		bookRepo,
		progressRepo,
		queryHandler,
		bookSender,
		bookManager,
	)

	// Start bot
	if err := bot.Start(ctx); err != nil {
		log.Fatalf("❌ Failed to start bot: %v", err)
	}

	// Wait for interrupt signal
	fmt.Println("✅ Bot is running! Press Ctrl+C to stop.")
	fmt.Println(" Place PDF files in ./books/ folder")
	fmt.Println("   Try sending a message in Discord!")
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	// Graceful shutdown
	fmt.Println("\n🛑 Shutting down...")
	if err := bot.Stop(ctx); err != nil {
		log.Printf("⚠️  Error during shutdown: %v", err)
	}

	fmt.Println("👋 Goodbye!")

	// Suppress unused variable warnings for now
	_ = bookSender
}

func createAdapter(cfg *config.Config) (adapters.MessagingClient, error) {
	if cfg.TelegramBotToken != "" {
		return adapters.NewTelegramAdapter(cfg.TelegramBotToken)
	}
	if cfg.DiscordBotToken != "" {
		return adapters.NewDiscordAdapter(cfg.DiscordBotToken)
	}
	return nil, fmt.Errorf("no bot token configured")
}
