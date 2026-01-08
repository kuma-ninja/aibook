package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("🤖 AIBook Bot Starting...")

	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  No .env file found, using environment variables")
	}

	// Verify essential config
	discordToken := os.Getenv("DISCORD_BOT_TOKEN")
	if discordToken == "" {
		log.Fatal("❌ DISCORD_BOT_TOKEN not set in .env")
	}

	ollamaHost := os.Getenv("OLLAMA_HOST")
	if ollamaHost == "" {
		ollamaHost = "http://localhost:11434"
	}

	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "./data/aibook.db"
	}

	fmt.Println("✅ Configuration loaded")
	fmt.Printf("  📍 Ollama: %s\n", ollamaHost)
	fmt.Printf("  💾 Database: %s\n", dbPath)
	fmt.Println("  🔐 Discord token: [HIDDEN]")

	// TODO: Initialize components
	// - Database
	// - Discord adapter
	// - Bot orchestrator
	// - Services

	log.Println("🎯 Ready! (TODO: Actually start the bot)")
}
