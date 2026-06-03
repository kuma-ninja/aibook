package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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
	fmt.Printf("  💾 Database: PostgreSQL\n")
	fmt.Println("  🔐 Discord token: [HIDDEN]")
	fmt.Println("  🔐 Telegram token: [HIDDEN]")

	// Initialize database
	db, err := database.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("❌ Failed to initialize database: %v", err)
	}
	defer func() { _ = db.Close() }()

	fmt.Println("✅ Database initialized")

	// Initialize repositories
	userRepo := repository.NewUserRepository(db.DB)
	bookRepo := repository.NewBookRepository(db.DB)
	chunkRepo := repository.NewChunkRepository(db.DB)
	progressRepo := repository.NewProgressRepository(db.DB)
	messageRepo := repository.NewMessageRepository(db.DB)

	// Initialize blob storage (optional — skipped if not configured)
	var blobStorage service.BlobStorage
	if cfg.AzureStorageConnectionString != "" {
		bs, err := service.NewAzureBlobStorage(cfg.AzureStorageConnectionString, cfg.AzureStorageContainer)
		if err != nil {
			log.Fatalf("Failed to initialize blob storage: %v", err)
		}
		blobStorage = bs
		fmt.Println("  Blob storage: Azure Blob Storage")
	} else {
		fmt.Println("  Blob storage: disabled (AZURE_STORAGE_CONNECTION_STRING not set)")
	}

	// Initialize services
	pdfParser := service.NewPDFParser(cfg.DefaultChunkSize)
	aiClient := createAIClient(cfg)
	antiSpoiler := service.NewAntiSpoilerGuard(messageRepo, chunkRepo)
	contextBuilder := service.NewContextBuilder(progressRepo, chunkRepo, cfg.ContextWindowChunks)
	bookManager := service.NewBookManager(pdfParser, bookRepo, chunkRepo, blobStorage, "./books")

	// Initialize core components
	queryHandler := core.NewQueryHandler(aiClient, contextBuilder, antiSpoiler)

	fmt.Println("✅ Services initialized")

	// Check AI backend availability
	ctx := context.Background()
	available, err := aiClient.IsAvailable(ctx)
	if err != nil || !available {
		log.Printf("⚠️  AI backend may not be available: %v", err)
	} else {
		fmt.Println("✅ AI backend is available")
	}

	// Create messaging adapters (one per configured platform)
	platformAdapters, whatsappAdapter, err := createAdapters(cfg)
	if err != nil {
		log.Fatalf("❌ Failed to create adapters: %v", err)
	}

	// Start one orchestrator per adapter
	var bots []*core.BotOrchestrator
	for _, adapter := range platformAdapters {
		fmt.Printf("✅ %s adapter created\n", adapter.GetPlatform())

		bookSender := core.NewBookSender(adapter, bookRepo, progressRepo, messageRepo)
		bot := core.NewBotOrchestrator(
			adapter,
			userRepo,
			bookRepo,
			progressRepo,
			queryHandler,
			bookSender,
			bookManager,
		)

		if err := bot.Start(ctx); err != nil {
			log.Fatalf("❌ Failed to start %s bot: %v", adapter.GetPlatform(), err)
		}

		bots = append(bots, bot)
	}

	fmt.Println("✅ Bot is running! Press Ctrl+C to stop.")
	fmt.Println("   Place PDF files in ./books/ folder")

	// Health check server (per D-01: goroutine in main, per D-02: port 8080)
	healthMux := http.NewServeMux()
	healthMux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := db.PingContext(r.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "error"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	// WhatsApp webhook handlers (per D-01, D-02: on same healthMux as /healthz)
	healthMux.HandleFunc("/webhook", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			// Per WHOOK-02: subscription verification challenge-response
			mode := r.URL.Query().Get("hub.mode")
			token := r.URL.Query().Get("hub.verify_token")
			challenge := r.URL.Query().Get("hub.challenge")

			if mode == "subscribe" && whatsappAdapter != nil && token == whatsappAdapter.GetVerifyToken() {
				w.Header().Set("Content-Type", "text/plain")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(challenge))
				log.Println("✅ WhatsApp webhook subscription verified")
				return
			}

			log.Println("⚠️  Invalid webhook verification request")
			w.WriteHeader(http.StatusForbidden)
			return
		}

		if r.Method == http.MethodPost {
			// Per WHOOK-01, WHOOK-03: validate signature before processing
			if whatsappAdapter == nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}

			signature := r.Header.Get("X-Hub-Signature-256")

			// Read body with 1MB limit (prevents memory exhaustion — T-10-04)
			body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			// Per D-03, D-04: validate signature first, return 403 if invalid
			if !whatsappAdapter.ValidateSignature(body, signature) {
				log.Println("⚠️  Invalid webhook signature")
				w.WriteHeader(http.StatusForbidden)
				return
			}

			// Per WHOOK-05, D-05: respond 200 OK immediately
			w.WriteHeader(http.StatusOK)

			// Per D-06: spawn goroutine for async processing
			go whatsappAdapter.ProcessWebhook(body)
			return
		}

		w.WriteHeader(http.StatusMethodNotAllowed)
	})

	healthServer := &http.Server{Addr: ":8080", Handler: healthMux}
	go func() {
		fmt.Println("✅ Health server listening on :8080")
		if err := healthServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("⚠️  Health server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	fmt.Println("\n🛑 Shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := healthServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("⚠️  Health server shutdown error: %v", err)
	}

	for _, bot := range bots {
		if err := bot.Stop(shutdownCtx); err != nil {
			log.Printf("⚠️  Error during shutdown: %v", err)
		}
	}

	fmt.Println("👋 Goodbye!")
}

// createAIClient picks Azure OpenAI if configured, otherwise falls back to Ollama
func createAIClient(cfg *config.Config) service.OllamaClient {
	if cfg.AzureOpenAIEndpoint != "" {
		fmt.Printf("  🤖 AI: Azure OpenAI (%s)\n", cfg.AzureOpenAIDeployment)
		return service.NewAzureOpenAIClient(
			cfg.AzureOpenAIEndpoint,
			cfg.AzureOpenAIKey,
			cfg.AzureOpenAIDeployment,
			cfg.AzureOpenAIAPIVersion,
		)
	}
	fmt.Printf("  🤖 AI: Ollama (%s @ %s)\n", cfg.OllamaModel, cfg.OllamaHost)
	return service.NewOllamaClient(cfg.OllamaHost, cfg.OllamaModel)
}

func createAdapters(cfg *config.Config) ([]adapters.MessagingClient, *adapters.WhatsAppAdapter, error) {
	var result []adapters.MessagingClient
	var whatsappAdapter *adapters.WhatsAppAdapter

	if cfg.TelegramBotToken != "" {
		a, err := adapters.NewTelegramAdapter(cfg.TelegramBotToken)
		if err != nil {
			return nil, nil, fmt.Errorf("telegram: %w", err)
		}
		result = append(result, a)
	}

	if cfg.DiscordBotToken != "" {
		a, err := adapters.NewDiscordAdapter(cfg.DiscordBotToken)
		if err != nil {
			return nil, nil, fmt.Errorf("discord: %w", err)
		}
		result = append(result, a)
	}

	if cfg.WhatsAppAccessToken != "" {
		a, err := adapters.NewWhatsAppAdapter(
			cfg.WhatsAppAccessToken,
			cfg.WhatsAppPhoneNumberID,
			cfg.WhatsAppVerifyToken,
			cfg.WhatsAppAppSecret,
		)
		if err != nil {
			return nil, nil, fmt.Errorf("whatsapp: %w", err)
		}
		whatsappAdapter = a
		result = append(result, a)
	}

	if len(result) == 0 {
		return nil, nil, fmt.Errorf("no bot token configured")
	}

	return result, whatsappAdapter, nil
}
