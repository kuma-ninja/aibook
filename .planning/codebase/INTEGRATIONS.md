# External Integrations

**Analysis Date:** 2025-07-15

## APIs & External Services

### AI / LLM Backends (mutually exclusive — Azure takes priority)

**Ollama (local/self-hosted):**
- Purpose: Local AI inference for book Q&A and general questions
- Client: Custom HTTP client in `internal/service/ollama.go` (`OllamaService`)
- Endpoint: `POST {OLLAMA_HOST}/api/chat` (chat completions, stream: false)
- Health check: `GET {OLLAMA_HOST}/api/tags`
- Auth: None (local service)
- Env vars: `OLLAMA_HOST`, `OLLAMA_MODEL`
- Timeout: 60 seconds
- Default model: `llama3.2:3b`
- Interface: `service.OllamaClient` defined in `internal/service/service.go`

**Azure OpenAI (cloud):**
- Purpose: Cloud AI inference, used when `AZURE_OPENAI_ENDPOINT` is set
- Client: Custom HTTP client in `internal/service/azure_openai.go` (`AzureOpenAIService`)
- Endpoint: `POST {endpoint}/openai/deployments/{deployment}/chat/completions?api-version={version}`
- Health check: `GET {endpoint}/openai/deployments?api-version={version}`
- Auth: `api-key` header with `AZURE_OPENAI_KEY`
- Env vars: `AZURE_OPENAI_ENDPOINT`, `AZURE_OPENAI_KEY`, `AZURE_OPENAI_DEPLOYMENT`, `AZURE_OPENAI_API_VERSION`
- Timeout: 60 seconds
- Default deployment: `gpt-4o-mini`
- Default API version: `2024-02-01`
- Selection logic in `cmd/bot/main.go` function `createAIClient()`: if `AZURE_OPENAI_ENDPOINT` is non-empty, use Azure; otherwise use Ollama

### Messaging Platforms

**Discord:**
- Purpose: Chat bot interface for book reading
- SDK: `github.com/bwmarrin/discordgo` v0.29.0
- Adapter: `internal/adapters/discord.go` (`DiscordAdapter`)
- Interface: `adapters.MessagingClient` defined in `internal/adapters/messaging.go`
- Auth: Bot token via `DISCORD_BOT_TOKEN` env var
- Connection: WebSocket (persistent)
- Intents: `IntentsGuildMessages`, `IntentsDirectMessages`, `IntentsMessageContent`
- Features: Text messages, typing indicators, PDF file attachment detection
- Command prefix: `!` or `/`

**Telegram:**
- Purpose: Chat bot interface for book reading
- SDK: `github.com/go-telegram-bot-api/telegram-bot-api/v5` v5.5.1
- Adapter: `internal/adapters/telegram.go` (`TelegramAdapter`)
- Interface: `adapters.MessagingClient` defined in `internal/adapters/messaging.go`
- Auth: Bot token via `TELEGRAM_BOT_TOKEN` env var
- Connection: Long polling (60s timeout)
- Features: Text messages, typing indicators, PDF document uploads (20MB limit)
- File resolution: Custom HTTP call to `https://api.telegram.org/bot{token}/getFile` with 3-retry logic
- File download: `https://api.telegram.org/file/bot{token}/{file_path}`
- Command detection: Uses Telegram's native `IsCommand()` method

**Platform selection logic** in `cmd/bot/main.go` function `createAdapters()`:
- Both platforms can run simultaneously (one orchestrator per adapter)
- At least one token must be configured or startup fails

## Data Storage

### Databases

**PostgreSQL 16:**
- Purpose: Primary data store for users, books, reading progress, messages, chunks
- Driver: `github.com/lib/pq` v1.10.9 via `database/sql`
- Connection: `internal/database/db.go` (`database.New(connStr)`)
- Env var: `DATABASE_URL` (required, e.g. `postgres://aibook:aibook@postgres:5432/aibook?sslmode=disable`)
- Pool: Max 10 open connections, 5 idle connections
- Migrations: Embedded at compile time via `//go:embed` directives in `internal/database/db.go`
  - `internal/database/migrations/001_initial.sql` — users, books, reading_progress, sent_messages tables
  - `internal/database/migrations/002_chunks.sql` — book_chunks table, replaces pdf_path with blob_url
- Migrations run automatically on startup (CREATE IF NOT EXISTS / ADD IF NOT EXISTS pattern)
- Entity IDs: Text (UUID), generated via `github.com/google/uuid` in repository layer

**Schema (5 tables):**
- `users` — Bot users, uniquely identified by (chat_id, platform)
- `books` — Book metadata with blob_url and total_chunks
- `book_chunks` — Pre-processed text chunks, unique by (book_id, chunk_number)
- `reading_progress` — Per-user per-book progress tracking
- `sent_messages` — History of all chunks sent to users

### File/Blob Storage

**Azure Blob Storage:**
- Purpose: PDF file storage (optional, disabled when connection string is empty)
- SDK: `github.com/Azure/azure-sdk-for-go/sdk/storage/azblob` v1.6.4
- Client: `internal/service/blob_storage.go` (`AzureBlobStorage`)
- Interface: `service.BlobStorage` defined in `internal/service/service.go`
- Auth: Connection string via `AZURE_STORAGE_CONNECTION_STRING`
- Container: Configured via `AZURE_STORAGE_CONTAINER` (default: `books`)
- Operations: Upload only (`UploadStream`)
- Fallback: When blob storage is not configured, local file path is stored in `blob_url` column
- Local dev emulator: Azurite on port 10000 (via `docker-compose.yml`)

**Local filesystem:**
- `./books/` directory for PDF files (mounted as volume in Docker)
- Temp files for uploaded PDFs (`os.CreateTemp("", "aibook-upload-*.pdf")`)

### Caching

- None — No caching layer is implemented

## Authentication & Identity

**Auth Provider:**
- Custom per-platform user tracking (no third-party auth)
- Users auto-created on first message
- Identity: Composite key of `(chat_id, platform)` in `users` table
- Repository: `internal/repository/user.go` (`UserRepository`)
- No OAuth, no JWT, no sessions

**Bot Authentication:**
- Discord: Bot token passed to `discordgo.New("Bot " + token)`
- Telegram: Bot token passed to `tgbotapi.NewBotAPI(token)`
- Azure OpenAI: API key passed as `api-key` HTTP header
- Azure Blob Storage: Connection string authentication

## Monitoring & Observability

**Error Tracking:**
- None (no Sentry, Datadog, etc.)

**Logs:**
- Go stdlib `log` package throughout the codebase
- Console output with emoji-prefixed status messages in `cmd/bot/main.go`
- `LOG_LEVEL` env var exists but is not actively used to filter log levels
- Azure Log Analytics workspace provisioned in production (`deploy/main.bicep`) with 30-day retention

## CI/CD & Deployment

**Hosting (Production):**
- Azure Container Apps (single replica, no HTTP ingress — bot uses polling/WebSocket)
- Infrastructure defined in `deploy/main.bicep` (Azure Bicep)
- Deployment script: `deploy/deploy.sh`

**Deployment pipeline:**
- Manual: `deploy/deploy.sh` orchestrates full deployment
  1. Registers Azure resource providers
  2. Creates resource group
  3. Creates Azure Container Registry (Basic)
  4. Builds Docker image (`linux/amd64`) and pushes to ACR
  5. Deploys Bicep template with all parameters

**CI Pipeline:**
- None detected (no GitHub Actions, no Azure Pipelines)

**Container Registry:**
- Azure Container Registry (Basic tier), created by deploy script
- Image tagged with `{appName}:{gitSHA}-{timestamp}`

## Environment Configuration

**Required env vars (application won't start without these):**
- `DATABASE_URL` — PostgreSQL connection string
- At least one of `DISCORD_BOT_TOKEN` or `TELEGRAM_BOT_TOKEN`

**Required for AI (at least one set):**
- `OLLAMA_HOST` (defaults to `http://localhost:11434`)
- OR `AZURE_OPENAI_ENDPOINT` + `AZURE_OPENAI_KEY`

**Optional env vars:**
- `AZURE_STORAGE_CONNECTION_STRING` — Enables blob storage when set
- `AZURE_STORAGE_CONTAINER` — Blob container name (default: `books`)
- `OLLAMA_MODEL` — LLM model name (default: `llama3.2:3b`)
- `AZURE_OPENAI_DEPLOYMENT` — Azure OpenAI model deployment (default: `gpt-4o-mini`)
- `AZURE_OPENAI_API_VERSION` — API version (default: `2024-02-01`)
- `ENVIRONMENT` — `development` or `production` (default: `development`)
- `LOG_LEVEL` — Log level (default: `info`, not actively enforced)
- `DEFAULT_CHUNK_SIZE` — Characters per text chunk (default: `500`)
- `DEFAULT_READING_SPEED` — Messages per burst (default: `1`)
- `MAX_CONCURRENT_READINGS` — Max simultaneous reading sessions (default: `100`)

**Secrets location:**
- Local: `.env` file in project root (gitignored)
- Deploy: `deploy/.env` file (gitignored)
- Production: Azure Container Apps secrets (defined in Bicep template `deploy/main.bicep`)

**Env file documentation:**
- `.env.example` — Local development template
- `deploy/.env.example` — Azure deployment template

## Webhooks & Callbacks

**Incoming:**
- None — Bot uses polling (Telegram long polling) and WebSocket (Discord) instead of webhooks

**Outgoing:**
- None

---

*Integration audit: 2025-07-15*
