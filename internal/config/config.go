package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all application configuration
type Config struct {
	// Discord configuration
	DiscordBotToken string

	// Telegram configuration
	TelegramBotToken string

	// Ollama configuration
	OllamaHost  string
	OllamaModel string

	// Database configuration
	DatabasePath string

	// Application configuration
	Environment string
	LogLevel    string

	// Book reading configuration
	DefaultChunkSize      int // Characters per chunk
	DefaultReadingSpeed   int // Messages per minute
	MaxConcurrentReadings int // Max users reading simultaneously
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	cfg := &Config{
		DiscordBotToken:       getEnv("DISCORD_BOT_TOKEN", ""),
		TelegramBotToken:      getEnv("TELEGRAM_BOT_TOKEN", ""),
		OllamaHost:            getEnv("OLLAMA_HOST", "http://localhost:11434"),
		OllamaModel:           getEnv("OLLAMA_MODEL", "llama3.2:3b"),
		DatabasePath:          getEnv("DATABASE_PATH", "./data/aibook.db"),
		Environment:           getEnv("ENVIRONMENT", "development"),
		LogLevel:              getEnv("LOG_LEVEL", "info"),
		DefaultChunkSize:      getEnvAsInt("DEFAULT_CHUNK_SIZE", 500),
		DefaultReadingSpeed:   getEnvAsInt("DEFAULT_READING_SPEED", 1),
		MaxConcurrentReadings: getEnvAsInt("MAX_CONCURRENT_READINGS", 100),
	}

	// Validate required fields
	if cfg.DiscordBotToken == "" {
		return nil, fmt.Errorf("DISCORD_BOT_TOKEN is required")
	}

	// Validate required fields
	if cfg.TelegramBotToken == "" {
		return nil, fmt.Errorf("TELEGRAM_BOT_TOKEN is required")
	}

	return cfg, nil
}

// getEnv gets an environment variable with a fallback default
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt gets an environment variable as int with a fallback default
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
