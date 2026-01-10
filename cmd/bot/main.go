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

	// Initialize database
	db, err := database.New(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("❌ Failed to initialize database: %v", err)
	}
	defer db.Close()

	fmt.Println("✅ Database initialized")

	// Create Discord adapter
	discordAdapter, err := adapters.NewDiscordAdapter(cfg.DiscordBotToken)
	if err != nil {
		log.Fatalf("❌ Failed to create Discord adapter: %v", err)
	}

	// Create bot orchestrator
	bot := core.NewBotOrchestrator(discordAdapter)

	// Start bot
	ctx := context.Background()
	if err := bot.Start(ctx); err != nil {
		log.Fatalf("❌ Failed to start bot: %v", err)
	}

	// Wait for interrupt signal
	fmt.Println("✅ Bot is running! Press Ctrl+C to stop.")
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	// Graceful shutdown
	fmt.Println("\n🛑 Shutting down...")
	if err := bot.Stop(ctx); err != nil {
		log.Printf("⚠️  Error during shutdown: %v", err)
	}

	fmt.Println("👋 Goodbye!")
}
