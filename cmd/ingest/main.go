// Command ingest is the HTTP service that turns uploaded PDFs into rows in the
// `books` + `book_chunks` tables and stores the original PDFs in blob storage.
//
// Two callers:
//   - The bot, forwarding a private upload from WhatsApp.
//   - Admin scripts/curl, ingesting public books.
//
// Both authenticate via X-API-Key for now. Entra ID JWT validation lands in
// Phase 4 alongside the bot's Managed Identity.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/kuma-ninja/aibook/internal/database"
	"github.com/kuma-ninja/aibook/internal/ingestion"
	"github.com/kuma-ninja/aibook/internal/repository"
)

func main() {
	fmt.Println("📚 AIBook Ingestion Service Starting...")

	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  No .env file found, using environment variables")
	}

	cfg, err := loadConfig()
	if err != nil {
		log.Fatalf("❌ Config error: %v", err)
	}

	db, err := database.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("❌ Failed to initialize database: %v", err)
	}
	defer func() { _ = db.Close() }()
	fmt.Println("✅ Database initialized")

	uploader, err := ingestion.NewBlobUploader(cfg.StorageConnectionString, cfg.StorageContainer)
	if err != nil {
		log.Fatalf("❌ Failed to initialize blob storage: %v", err)
	}
	fmt.Printf("✅ Blob uploader ready (container=%s)\n", cfg.StorageContainer)

	bookRepo := repository.NewBookRepository(db.DB)
	chunkRepo := repository.NewChunkRepository(db.DB)

	svc := ingestion.NewService(uploader, bookRepo, chunkRepo)

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	apiKeyMiddleware := ingestion.APIKeyAuth(cfg.APIKey)
	mux.Handle("/ingest", apiKeyMiddleware(ingestion.NewIngestHandler(svc)))

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		fmt.Printf("✅ Ingestion server listening on :%s\n", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	fmt.Println("\n🛑 Shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("⚠️  Shutdown error: %v", err)
	}
	fmt.Println("👋 Goodbye!")
}

type config struct {
	DatabaseURL             string
	StorageConnectionString string
	StorageContainer        string
	APIKey                  string
	Port                    string
}

func loadConfig() (*config, error) {
	cfg := &config{
		DatabaseURL:             os.Getenv("DATABASE_URL"),
		StorageConnectionString: os.Getenv("AZURE_STORAGE_CONNECTION_STRING"),
		StorageContainer:        getEnv("AZURE_STORAGE_CONTAINER", "books-pdfs"),
		APIKey:                  os.Getenv("INGESTION_API_KEY"),
		Port:                    getEnv("PORT", "8081"),
	}
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.StorageConnectionString == "" {
		return nil, fmt.Errorf("AZURE_STORAGE_CONNECTION_STRING is required")
	}
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("INGESTION_API_KEY is required")
	}
	if _, err := strconv.Atoi(cfg.Port); err != nil {
		return nil, fmt.Errorf("PORT must be numeric, got %q", cfg.Port)
	}
	return cfg, nil
}

func getEnv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
