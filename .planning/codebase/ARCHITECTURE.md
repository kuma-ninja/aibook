# Architecture

**Analysis Date:** 2025-07-14

## Pattern Overview

**Overall:** Clean Architecture (Hexagonal / Ports & Adapters)

**Key Characteristics:**
- Strict layer separation: adapters → core → service → repository → database
- Platform-agnostic messaging via the `MessagingClient` interface (Adapter Pattern)
- Repository pattern abstracts all database access behind interfaces
- Constructor-based dependency injection — all wiring happens in `cmd/bot/main.go`
- Interface segregation avoids circular dependencies between service and repository layers
- Multi-platform support — one `BotOrchestrator` instance per messaging adapter

## Layers

**Adapter Layer (Platform I/O):**
- Purpose: Normalize platform-specific messaging into a common interface
- Location: `internal/adapters/`
- Contains: `MessagingClient` interface, platform adapters (Discord, Telegram), message types
- Depends on: External SDKs (`discordgo`, `telegram-bot-api`)
- Used by: Core layer (`BotOrchestrator`, `BookSender`)
- Key files:
  - `internal/adapters/messaging.go` — `MessagingClient` interface definition
  - `internal/adapters/types.go` — `IncomingMessage`, `OutgoingMessage`, `Platform` type, `FileUpload`
  - `internal/adapters/discord.go` — Discord adapter (`DiscordAdapter`)
  - `internal/adapters/telegram.go` — Telegram adapter (`TelegramAdapter`)

**Core Layer (Business Orchestration):**
- Purpose: Coordinate bot operations — command routing, message handling, reading flow
- Location: `internal/core/`
- Contains: `BotOrchestrator` (main coordinator), `QueryHandler` (AI Q&A), `BookSender` (chunk delivery)
- Depends on: Adapter interfaces, repository interfaces, service interfaces/structs
- Used by: `cmd/bot/main.go` (entry point)
- Key files:
  - `internal/core/orchestrator.go` — Central command router and message handler (678 lines). Handles `!help`, `!books`, `!start`, `!next`, `!pause`, `!resume`, `!status`, `!speed`, file uploads, and free-text questions.
  - `internal/core/query.go` — AI query handler with book-context and general modes
  - `internal/core/sender.go` — Chunk delivery, progress tracking, reading session lifecycle

**Service Layer (Business Logic):**
- Purpose: Encapsulate domain services — PDF parsing, AI communication, anti-spoiler logic, book management
- Location: `internal/service/`
- Contains: Interface definitions and implementations for all domain services
- Depends on: Repository interfaces (via own interface copies to avoid circular deps)
- Used by: Core layer
- Key files:
  - `internal/service/service.go` — All service interface definitions (`PDFParser`, `OllamaClient`, `AntiSpoilerGuard`, `ContextBuilder`, `BlobStorage`)
  - `internal/service/ollama.go` — `OllamaService` — Ollama AI client (HTTP, `/api/chat`)
  - `internal/service/azure_openai.go` — `AzureOpenAIService` — Azure OpenAI client (implements same `OllamaClient` interface)
  - `internal/service/pdf.go` — `PDFParserService` — PDF text extraction and sentence-based chunking
  - `internal/service/antispoiler.go` — `AntiSpoilerService` — keyword-based spoiler detection
  - `internal/service/context.go` — `ContextBuilderService` — builds AI context from sent message history
  - `internal/service/bookmanager.go` — `BookManager` — book loading pipeline (parse → blob upload → DB persist)
  - `internal/service/repository_adapter.go` — `MessageRepoAdapter` — type conversion between `repository.SentMessage` and `service.SentMessage`
  - `internal/service/blob_storage.go` — `AzureBlobStorage` — Azure Blob Storage upload client

**Repository Layer (Data Access):**
- Purpose: CRUD operations against PostgreSQL via `database/sql`
- Location: `internal/repository/`
- Contains: Interface definitions and PostgreSQL implementations for all entities
- Depends on: `database/sql`, `github.com/lib/pq`, `github.com/google/uuid`
- Used by: Core layer and Service layer
- Key files:
  - `internal/repository/repository.go` — All repository interface definitions and domain types (`User`, `Book`, `BookChunk`, `ReadingProgress`, `SentMessage`)
  - `internal/repository/user.go` — `SQLiteUserRepository` (despite the name, uses PostgreSQL)
  - `internal/repository/book.go` — `SQLiteBookRepository` (PostgreSQL)
  - `internal/repository/chunk.go` — `PostgresChunkRepository` — batch insert with transactions
  - `internal/repository/progress.go` — `SQLiteProgressRepository` (PostgreSQL)
  - `internal/repository/message.go` — `SQLiteMessageRepository` (PostgreSQL)
  - `internal/repository/test_helper.go` — Test database setup (PostgreSQL with full schema)

**Database Layer (Connection & Migrations):**
- Purpose: Database connection pooling and schema migrations
- Location: `internal/database/`
- Contains: Connection wrapper, embedded SQL migrations
- Depends on: `database/sql`, `github.com/lib/pq`
- Used by: `cmd/bot/main.go`, Repository layer
- Key files:
  - `internal/database/db.go` — `DB` wrapper, connection setup, migration runner
  - `internal/database/migrations/001_initial.sql` — Users, books, reading_progress, sent_messages tables
  - `internal/database/migrations/002_chunks.sql` — book_chunks table, blob_url column migration

**Configuration Layer:**
- Purpose: Load and validate environment-based configuration
- Location: `internal/config/`
- Contains: `Config` struct, env var loading
- Depends on: `os` package
- Used by: `cmd/bot/main.go`
- Key file: `internal/config/config.go`

## Data Flow

**User Sends a Command (`!start <book-id>`):**

1. Platform adapter (Discord/Telegram) receives raw message event
2. Adapter normalizes into `IncomingMessage` struct, calls registered handler
3. `BotOrchestrator.handleMessage()` ensures user exists via `getOrCreateUser()`
4. Detects `IsCommand`, routes to `handleCommand()` → `cmdStartReading()`
5. `BookManager.GetBook()` validates book exists (repository lookup)
6. `BookSender.StartReading()` creates `ReadingProgress` record
7. `BookManager.GetChunk()` fetches first chunk from `book_chunks` table
8. `BookSender.SendNextChunk()` sends chunk via adapter, records in `sent_messages`, updates progress

**User Asks a Question (Free Text):**

1. Message arrives as non-command text
2. `BotOrchestrator.handleQuestion()` checks for active reading via `ProgressRepository.GetActiveReadings()`
3. If reading: `QueryHandler.HandleQuery()` builds context from `sent_messages`, checks for spoilers, sends to AI
4. If not reading: `QueryHandler.HandleQueryGeneral()` sends to AI without book context
5. AI response sent back via messaging adapter

**PDF Upload Flow:**

1. Adapter detects file attachment, sets `IncomingMessage.FileUpload`
2. `BotOrchestrator.handleFileUpload()` downloads PDF from platform CDN URL
3. `BookManager.LoadBookFromReader()` writes to temp file, then runs shared pipeline:
   - `PDFParser.ParsePDF()` extracts text, splits into ~500-char chunks
   - Optionally uploads PDF to Azure Blob Storage
   - Creates `Book` record in database
   - Batch inserts all `BookChunk` records in a transaction
4. Success message sent with book ID for `!start`

**State Management:**
- All state persisted in PostgreSQL (no in-memory caches)
- Reading progress tracked per user per book in `reading_progress` table
- Sent message history in `sent_messages` table (used for AI context building)
- Book chunks pre-processed and stored in `book_chunks` table

## Key Abstractions

**MessagingClient Interface:**
- Purpose: Platform-agnostic messaging. Allows adding new platforms without touching core logic.
- Defined in: `internal/adapters/messaging.go`
- Implementations: `DiscordAdapter` (`internal/adapters/discord.go`), `TelegramAdapter` (`internal/adapters/telegram.go`)
- Pattern: Adapter / Port. Core layer depends only on the interface.

**OllamaClient Interface:**
- Purpose: Abstract AI backend. Allows swapping between Ollama (local) and Azure OpenAI (cloud).
- Defined in: `internal/service/service.go`
- Implementations: `OllamaService` (`internal/service/ollama.go`), `AzureOpenAIService` (`internal/service/azure_openai.go`)
- Selection: `createAIClient()` in `cmd/bot/main.go` picks based on `AZURE_OPENAI_ENDPOINT` env var

**Repository Interfaces:**
- Purpose: Abstract all database access. Enables test doubles and future DB migration.
- Defined in: `internal/repository/repository.go`
- Interfaces: `UserRepository`, `BookRepository`, `ChunkRepository`, `ProgressRepository`, `MessageRepository`
- All implemented with PostgreSQL using `database/sql` + `$1` parameter placeholders

**MessageRepoAdapter (Type Bridge):**
- Purpose: Converts between `repository.SentMessage` and `service.SentMessage` types to avoid circular imports
- Location: `internal/service/repository_adapter.go`
- Implements both `service.MessageRepo` and `service.MessageRepoForAntiSpoiler`
- Pattern: Adapter pattern bridging two parallel type hierarchies

**BlobStorage Interface:**
- Purpose: Optional cloud file storage for uploaded PDFs
- Defined in: `internal/service/service.go`
- Implementation: `AzureBlobStorage` (`internal/service/blob_storage.go`)
- Optional: `nil` means skip blob upload, fall back to local path

## Entry Points

**Application Entry:**
- Location: `cmd/bot/main.go`
- Triggers: `go run cmd/bot/main.go` or binary execution
- Responsibilities:
  1. Load `.env` via `godotenv`
  2. Load and validate `Config`
  3. Initialize database connection and run migrations
  4. Wire all repositories, services, and core components via constructor injection
  5. Create one `BotOrchestrator` per configured platform adapter
  6. Start all orchestrators (connect to platforms, register handlers)
  7. Block on OS signal (SIGINT/SIGTERM) for graceful shutdown

**Message Entry (per platform):**
- Discord: `DiscordAdapter.onDiscordMessage()` in `internal/adapters/discord.go`
- Telegram: `TelegramAdapter.handleTelegramMessage()` in `internal/adapters/telegram.go`
- Both normalize to `IncomingMessage` and call the registered handler (`BotOrchestrator.handleMessage`)

## Error Handling

**Strategy:** Return `error` values up the call chain; log and send user-friendly messages at the orchestrator level.

**Patterns:**
- Repository/service errors wrapped with `fmt.Errorf("context: %w", err)` for stack context
- `BotOrchestrator` catches errors and sends user-facing error messages via `sendError()`
- Non-critical errors logged with `log.Printf("⚠️ ...")` and execution continues (e.g., failing to record a sent message doesn't block chunk delivery)
- `sql.ErrNoRows` checked explicitly in repository layer for "not found" semantics
- No custom error types — all errors are standard `error` interface
- No panic recovery middleware

## Cross-Cutting Concerns

**Logging:** Standard library `log` package with emoji prefixes for visual scanning (📨, ✅, ❌, ⚠️). No structured logging.

**Validation:** Minimal — `Config.LoadConfig()` validates required env vars. Command arguments validated in orchestrator command handlers. No request validation middleware.

**Authentication:** Bot tokens loaded from environment. User identity derived from platform-provided IDs (chat_id + platform unique constraint). No application-level auth beyond platform trust.

**Configuration:** Environment variables loaded via `godotenv` + `os.Getenv()`. All config centralized in `internal/config/config.go`. AI backend selection (`Ollama` vs `Azure OpenAI`) driven by presence of `AZURE_OPENAI_ENDPOINT`.

**Database Migrations:** Embedded at compile time via `//go:embed`. Run automatically on startup in `database.New()`. Two migration files executed sequentially. No migration version tracking table — relies on `IF NOT EXISTS` / `IF NOT EXISTS` idempotency.

**Graceful Shutdown:** `cmd/bot/main.go` listens for SIGINT/SIGTERM, then calls `bot.Stop()` on each orchestrator, which disconnects the messaging client.

---

*Architecture analysis: 2025-07-14*
