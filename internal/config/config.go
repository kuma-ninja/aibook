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

	// WhatsApp configuration (optional — all 4 required if any is set)
	WhatsAppAccessToken   string
	WhatsAppPhoneNumberID string
	WhatsAppVerifyToken   string
	WhatsAppAppSecret     string

	// Azure AI Foundry Agent Service (required)
	AzureAIProjectEndpoint string // e.g. https://<res>.services.ai.azure.com/api/projects/<proj>
	AzureAIKey             string // api-key (or use Entra ID via DefaultAzureCredential — not yet wired)
	AzureRouterAgentName   string
	AzureRouterAgentVersion string // optional; empty means "latest"
	AzureQAAgentName       string
	AzureQAAgentVersion    string // optional; empty means "latest"

	// Database configuration (PostgreSQL)
	DatabaseURL string

	// Ingestion runs in-process. Set AzureStorageConnectionString to enable
	// both the bot's WhatsApp upload path and the public /ingest HTTP endpoint.
	// Without it, uploads are politely rejected and /ingest isn't mounted.
	AzureStorageConnectionString string
	AzureStorageContainer        string
	// Shared secret guarding the public /ingest HTTP endpoint. Required when
	// AzureStorageConnectionString is set.
	IngestionAPIKey string

	// Application configuration
	Environment string
	LogLevel    string

	// Book reading configuration
	DefaultReadingSpeed   int // Messages per minute
	MaxConcurrentReadings int // Max users reading simultaneously
	ContextWindowChunks   int // Max chunks to include in AI context window

	// RateLimitPerMinute caps how many messages a single chat may send per
	// minute before they're throttled (protects the paid AI calls + DB from
	// spam/DoS). 0 disables rate limiting.
	RateLimitPerMinute int
	// RateLimitBurst is the token-bucket capacity: how many messages a chat may
	// send back-to-back before throttling kicks in. Kept small so our limiter
	// trips before WhatsApp's outbound pair rate limit (#131056). 0 falls back
	// to RateLimitPerMinute.
	RateLimitBurst int
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	cfg := &Config{
		DiscordBotToken:         getEnv("DISCORD_BOT_TOKEN", ""),
		TelegramBotToken:        getEnv("TELEGRAM_BOT_TOKEN", ""),
		WhatsAppAccessToken:     getEnv("WHATSAPP_ACCESS_TOKEN", ""),
		WhatsAppPhoneNumberID:   getEnv("WHATSAPP_PHONE_NUMBER_ID", ""),
		WhatsAppVerifyToken:     getEnv("WHATSAPP_VERIFY_TOKEN", ""),
		WhatsAppAppSecret:       getEnv("WHATSAPP_APP_SECRET", ""),
		AzureAIProjectEndpoint:  getEnv("AZURE_AI_PROJECT_ENDPOINT", ""),
		AzureAIKey:              getEnv("AZURE_AI_KEY", getEnv("AZURE_OPENAI_KEY", "")),
		AzureRouterAgentName:    getEnv("AZURE_ROUTER_AGENT_NAME", "Router"),
		AzureRouterAgentVersion: getEnv("AZURE_ROUTER_AGENT_VERSION", ""),
		AzureQAAgentName:        getEnv("AZURE_QA_AGENT_NAME", "QA"),
		AzureQAAgentVersion:     getEnv("AZURE_QA_AGENT_VERSION", ""),
		DatabaseURL:                  getEnv("DATABASE_URL", ""),
		AzureStorageConnectionString: getEnv("AZURE_STORAGE_CONNECTION_STRING", ""),
		AzureStorageContainer:        getEnv("AZURE_STORAGE_CONTAINER", "books"),
		IngestionAPIKey:              getEnv("INGESTION_API_KEY", ""),
		Environment:           getEnv("ENVIRONMENT", "development"),
		LogLevel:              getEnv("LOG_LEVEL", "info"),
		DefaultReadingSpeed:   getEnvAsInt("DEFAULT_READING_SPEED", 1),
		MaxConcurrentReadings: getEnvAsInt("MAX_CONCURRENT_READINGS", 100),
		ContextWindowChunks:   getEnvAsInt("CONTEXT_WINDOW_CHUNKS", 50),
		RateLimitPerMinute:    getEnvAsInt("RATE_LIMIT_PER_MINUTE", 12),
		RateLimitBurst:        getEnvAsInt("RATE_LIMIT_BURST", 5),
	}

	// Per D-13: if any WhatsApp var is set, all 4 must be set
	whatsappVars := []string{
		cfg.WhatsAppAccessToken,
		cfg.WhatsAppPhoneNumberID,
		cfg.WhatsAppVerifyToken,
		cfg.WhatsAppAppSecret,
	}
	anySet := false
	allSet := true
	for _, v := range whatsappVars {
		if v != "" {
			anySet = true
		} else {
			allSet = false
		}
	}
	if anySet && !allSet {
		return nil, fmt.Errorf("partial WhatsApp config: if any WHATSAPP_* env var is set, all 4 are required (WHATSAPP_ACCESS_TOKEN, WHATSAPP_PHONE_NUMBER_ID, WHATSAPP_VERIFY_TOKEN, WHATSAPP_APP_SECRET)")
	}

	if cfg.DiscordBotToken == "" && cfg.TelegramBotToken == "" && cfg.WhatsAppAccessToken == "" {
		return nil, fmt.Errorf("at least one bot token is required (DISCORD_BOT_TOKEN, TELEGRAM_BOT_TOKEN, or WHATSAPP_ACCESS_TOKEN)")
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	if cfg.AzureAIProjectEndpoint == "" {
		return nil, fmt.Errorf("AZURE_AI_PROJECT_ENDPOINT is required (Foundry project endpoint)")
	}
	if cfg.AzureAIKey == "" {
		return nil, fmt.Errorf("AZURE_AI_KEY (or AZURE_OPENAI_KEY) is required")
	}

	// Ingestion is all-or-nothing: storage requires a key to gate the public endpoint.
	if cfg.AzureStorageConnectionString != "" && cfg.IngestionAPIKey == "" {
		return nil, fmt.Errorf("INGESTION_API_KEY is required when AZURE_STORAGE_CONNECTION_STRING is set")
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
