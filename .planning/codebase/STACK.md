# Technology Stack

**Analysis Date:** 2025-07-15

## Languages

**Primary:**
- Go 1.24.3 - All application code (`cmd/`, `internal/`)

**Secondary:**
- SQL - Database migrations (`internal/database/migrations/*.sql`)
- Bicep - Azure infrastructure-as-code (`deploy/main.bicep`)
- Bash - Deployment script (`deploy/deploy.sh`)

## Runtime

**Environment:**
- Go 1.24.3 (Darwin/arm64 on dev machine, Linux/amd64 in Docker)
- Docker multi-stage build: `golang:1.24-bookworm` (builder) → `debian:bookworm-slim` (runtime)

**Package Manager:**
- Go modules (`go mod`)
- Lockfile: `go.sum` present

## Frameworks

**Core:**
- `github.com/bwmarrin/discordgo` v0.29.0 - Discord bot WebSocket client
- `github.com/go-telegram-bot-api/telegram-bot-api/v5` v5.5.1 - Telegram Bot API client
- `database/sql` (stdlib) - Database access layer

**Testing:**
- `testing` (stdlib) - Test runner
- `github.com/stretchr/testify` v1.11.1 - Assertions and test utilities

**Build/Dev:**
- `Makefile` - Build orchestration (`make build`, `make run`, `make test`)
- `cosmtrek/air` - Hot reload for development (installed via `make install-tools`)
- `golangci-lint` - Linting (installed via `make install-tools`)
- Docker + Docker Compose - Local development environment

## Key Dependencies

**Critical (Direct):**
- `github.com/bwmarrin/discordgo` v0.29.0 - Discord platform adapter
- `github.com/go-telegram-bot-api/telegram-bot-api/v5` v5.5.1 - Telegram platform adapter
- `github.com/lib/pq` v1.10.9 - PostgreSQL driver for `database/sql`
- `github.com/ledongthuc/pdf` v0.0.0 - PDF text extraction
- `github.com/google/uuid` v1.6.0 - UUID generation for entity IDs
- `github.com/joho/godotenv` v1.5.1 - `.env` file loading

**Infrastructure (Indirect):**
- `github.com/Azure/azure-sdk-for-go/sdk/storage/azblob` v1.6.4 - Azure Blob Storage SDK
- `github.com/Azure/azure-sdk-for-go/sdk/azcore` v1.20.0 - Azure SDK core
- `github.com/gorilla/websocket` v1.4.2 - WebSocket transport (used by discordgo)
- `golang.org/x/crypto` v0.45.0 - Cryptographic primitives (transitive)

**Testing:**
- `github.com/stretchr/testify` v1.11.1 - Test assertions (`require`, `assert`)
- `github.com/davecgh/go-spew` v1.1.1 - Debug pretty printing (testify dependency)

## Configuration

**Environment Variables (loaded from `.env` via godotenv):**
- Configuration struct defined in `internal/config/config.go`
- All config loaded from env vars with `os.Getenv()` + defaults
- `.env.example` at project root documents required vars
- `deploy/.env.example` documents production deployment vars

**Required env vars:**
- `DATABASE_URL` - PostgreSQL connection string (no default, required)
- At least one of: `DISCORD_BOT_TOKEN` or `TELEGRAM_BOT_TOKEN`

**Optional env vars with defaults:**
- `OLLAMA_HOST` (default: `http://localhost:11434`)
- `OLLAMA_MODEL` (default: `llama3.2:3b`)
- `AZURE_OPENAI_ENDPOINT` (default: empty; when set, overrides Ollama)
- `AZURE_OPENAI_KEY` (default: empty)
- `AZURE_OPENAI_DEPLOYMENT` (default: `gpt-4o-mini`)
- `AZURE_OPENAI_API_VERSION` (default: `2024-02-01`)
- `AZURE_STORAGE_CONNECTION_STRING` (default: empty; blob storage disabled when empty)
- `AZURE_STORAGE_CONTAINER` (default: `books`)
- `ENVIRONMENT` (default: `development`)
- `LOG_LEVEL` (default: `info`)
- `DEFAULT_CHUNK_SIZE` (default: `500`)
- `DEFAULT_READING_SPEED` (default: `1`)
- `MAX_CONCURRENT_READINGS` (default: `100`)

**Build:**
- `Makefile` - Primary build orchestration
- `Dockerfile` - Multi-stage Docker build, CGO disabled (`CGO_ENABLED=0`)
- Binary output: `bin/bot` (local) or `/app/bot` (container)
- Build flags: `-ldflags="-s -w"` for production (strip debug info)

## Platform Requirements

**Development:**
- Go 1.24+ installed
- Docker + Docker Compose (for PostgreSQL, Ollama, Azurite)
- At least one bot token (Discord or Telegram)
- PDF files placed in `./books/` directory

**Production (Azure):**
- Azure Container Apps (single replica, 0.25 CPU / 0.5Gi RAM)
- Azure PostgreSQL Flexible Server (Burstable B1ms, 32GB storage, v16)
- Azure Blob Storage (Standard_LRS, StorageV2)
- Azure Container Registry (Basic tier)
- Azure OpenAI (gpt-4o-mini deployment)
- Azure Log Analytics workspace

**Local Docker Compose stack (`docker-compose.yml`):**
- Azurite (Azure Storage emulator) on port 10000
- Ollama (local LLM) with 4GB memory limit, auto-pulls `llama3.2:3b`
- PostgreSQL 16 Alpine on default port 5432
- Bot container with all services wired together

---

*Stack analysis: 2025-07-15*
