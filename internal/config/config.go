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

	// Ollama configuration (used when AZURE_OPENAI_ENDPOINT is not set)
	OllamaHost  string
	OllamaModel string

	// Azure AI Foundry / Azure OpenAI configuration (takes priority over Ollama)
	AzureOpenAIEndpoint   string
	AzureOpenAIKey        string
	AzureOpenAIDeployment string
	AzureOpenAIAPIVersion string

	// Database configuration (PostgreSQL)
	DatabaseURL string

	// Azure Blob Storage (optional — skipped if empty)
	AzureStorageConnectionString string
	AzureStorageContainer        string

	// Application configuration
	Environment string
	LogLevel    string

	// Book reading configuration
	DefaultChunkSize      int // Characters per chunk
	DefaultReadingSpeed   int // Messages per minute
	MaxConcurrentReadings int // Max users reading simultaneously
	ContextWindowChunks   int // Max chunks to include in AI context window
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	cfg := &Config{
		DiscordBotToken:       getEnv("DISCORD_BOT_TOKEN", ""),
		TelegramBotToken:      getEnv("TELEGRAM_BOT_TOKEN", ""),
		OllamaHost:            getEnv("OLLAMA_HOST", "http://localhost:11434"),
		OllamaModel:           getEnv("OLLAMA_MODEL", "llama3.2:3b"),
		AzureOpenAIEndpoint:   getEnv("AZURE_OPENAI_ENDPOINT", ""),
		AzureOpenAIKey:        getEnv("AZURE_OPENAI_KEY", ""),
		AzureOpenAIDeployment: getEnv("AZURE_OPENAI_DEPLOYMENT", "gpt-4o-mini"),
		AzureOpenAIAPIVersion: getEnv("AZURE_OPENAI_API_VERSION", "2024-02-01"),
		DatabaseURL:                  getEnv("DATABASE_URL", ""),
		AzureStorageConnectionString: getEnv("AZURE_STORAGE_CONNECTION_STRING", ""),
		AzureStorageContainer:        getEnv("AZURE_STORAGE_CONTAINER", "books"),
		Environment:           getEnv("ENVIRONMENT", "development"),
		LogLevel:              getEnv("LOG_LEVEL", "info"),
		DefaultChunkSize:      getEnvAsInt("DEFAULT_CHUNK_SIZE", 500),
		DefaultReadingSpeed:   getEnvAsInt("DEFAULT_READING_SPEED", 1),
		MaxConcurrentReadings: getEnvAsInt("MAX_CONCURRENT_READINGS", 100),
		ContextWindowChunks:   getEnvAsInt("CONTEXT_WINDOW_CHUNKS", 50),
	}

	if cfg.DiscordBotToken == "" && cfg.TelegramBotToken == "" {
		return nil, fmt.Errorf("at least one bot token is required (DISCORD_BOT_TOKEN or TELEGRAM_BOT_TOKEN)")
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	if cfg.AzureOpenAIEndpoint == "" && cfg.OllamaHost == "" {
		return nil, fmt.Errorf("either AZURE_OPENAI_ENDPOINT or OLLAMA_HOST must be set")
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
