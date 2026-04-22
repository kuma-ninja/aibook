# Codebase Structure

**Analysis Date:** 2025-07-14

## Directory Layout

```
aibook/
├── cmd/
│   └── bot/
│       └── main.go              # Application entry point, DI wiring
├── internal/
│   ├── adapters/                # Platform messaging adapters
│   │   ├── messaging.go         # MessagingClient interface
│   │   ├── types.go             # IncomingMessage, OutgoingMessage, Platform
│   │   ├── discord.go           # Discord adapter implementation
│   │   ├── telegram.go          # Telegram adapter implementation
│   │   ├── discord_test.go      # Discord adapter tests
│   │   ├── messaging_test.go    # Messaging interface tests
│   │   └── telegram_test.go     # Telegram adapter tests
│   ├── core/                    # Business orchestration
│   │   ├── orchestrator.go      # Central command router (678 lines)
│   │   ├── query.go             # AI query handler (book + general)
│   │   └── sender.go            # Chunk delivery & reading session mgmt
│   ├── service/                 # Domain services
│   │   ├── service.go           # Service interfaces (PDFParser, OllamaClient, etc.)
│   │   ├── ollama.go            # Ollama AI client
│   │   ├── azure_openai.go      # Azure OpenAI AI client
│   │   ├── pdf.go               # PDF parser & chunker
│   │   ├── antispoiler.go       # Anti-spoiler guard
│   │   ├── context.go           # AI context builder from sent history
│   │   ├── bookmanager.go       # Book loading pipeline (parse → blob → DB)
│   │   ├── blob_storage.go      # Azure Blob Storage client
│   │   ├── repository_adapter.go # Type bridge between repo ↔ service layers
│   │   ├── antispoiler_test.go  # Anti-spoiler tests
│   │   ├── context_test.go      # Context builder tests
│   │   └── pdf_test.go          # PDF parser tests
│   ├── repository/              # Data access layer
│   │   ├── repository.go        # Repository interfaces & domain types
│   │   ├── user.go              # User CRUD (PostgreSQL)
│   │   ├── book.go              # Book CRUD (PostgreSQL)
│   │   ├── chunk.go             # BookChunk CRUD with batch insert
│   │   ├── progress.go          # ReadingProgress CRUD
│   │   ├── message.go           # SentMessage CRUD
│   │   ├── test_helper.go       # Test DB setup helper
│   │   └── user_test.go         # User repository tests
│   ├── database/                # Database connection & migrations
│   │   ├── db.go                # PostgreSQL connection, migration runner
│   │   ├── db_test.go           # Database connection tests
│   │   └── migrations/
│   │       ├── 001_initial.sql  # Core schema (users, books, progress, messages)
│   │       └── 002_chunks.sql   # book_chunks table, blob_url migration
│   └── config/
│       └── config.go            # Environment-based configuration
├── books/                       # PDF files directory (runtime data)
├── data/                        # SQLite database file (legacy, now using PostgreSQL)
│   └── aibook.db
├── bin/                         # Build output
│   └── bot                      # Compiled binary
├── bot                          # Compiled binary (root-level copy)
├── tests/
│   └── fixtures/                # Test fixture files (currently empty)
├── deploy/                      # Azure deployment
│   ├── deploy.sh                # Full Azure deployment script
│   ├── main.bicep               # Azure infrastructure-as-code (Container Apps, PostgreSQL, Blob, ACR)
│   ├── .env                     # Deployment secrets (gitignored)
│   └── .env.example             # Deployment env template
├── Dockerfile                   # Multi-stage build (golang:1.24 → debian:bookworm-slim)
├── docker-compose.yml           # Local development compose
├── Makefile                     # Build, test, lint, dev commands
├── go.mod                       # Go module definition (github.com/kuma-ninja/aibook)
├── go.sum                       # Dependency checksums
├── .env                         # Local environment variables (gitignored)
├── .env.example                 # Environment variable template
├── PROJECT_CONTEXT.md           # Detailed project documentation
├── QUICKSTART.md                # Getting started guide
└── README.md                    # Project readme
```

## Directory Purposes

**`cmd/bot/`:**
- Purpose: Application entry point and dependency injection wiring
- Contains: Single `main.go` file
- Key file: `cmd/bot/main.go` — loads config, creates DB, wires all components, starts bot(s)

**`internal/adapters/`:**
- Purpose: Platform-specific messaging integrations behind a common interface
- Contains: Interface definition, platform implementations, message types, tests
- Key files: `messaging.go` (interface), `types.go` (shared types), `discord.go`, `telegram.go`

**`internal/core/`:**
- Purpose: Bot business logic orchestration — command routing, AI querying, chunk sending
- Contains: Orchestrator (main coordinator), query handler, book sender
- Key file: `orchestrator.go` — all command handlers live here (~678 lines)

**`internal/service/`:**
- Purpose: Domain services with interface definitions and implementations
- Contains: PDF parsing, AI clients (Ollama + Azure), anti-spoiler logic, context building, book management, blob storage
- Key file: `service.go` — all service interfaces defined here

**`internal/repository/`:**
- Purpose: Database CRUD operations for all entities
- Contains: Interface definitions, PostgreSQL implementations, domain structs, test helpers
- Key file: `repository.go` — all interfaces + domain types defined here

**`internal/database/`:**
- Purpose: Database connection management and schema migrations
- Contains: Connection wrapper, embedded SQL migration files
- Key files: `db.go`, `migrations/001_initial.sql`, `migrations/002_chunks.sql`

**`internal/config/`:**
- Purpose: Centralized configuration from environment variables
- Contains: Single `config.go` with `Config` struct and `LoadConfig()` function

**`books/`:**
- Purpose: Local directory for PDF files to be loaded into the bot
- Contains: PDF files (runtime data, gitignored)
- Generated: No (user-supplied)
- Committed: No (contains user data)

**`data/`:**
- Purpose: Legacy SQLite database location (project now uses PostgreSQL)
- Contains: `aibook.db` file
- Committed: No

**`deploy/`:**
- Purpose: Azure deployment infrastructure
- Contains: Bicep IaC template, deployment shell script, env config
- Key files: `deploy.sh` (deployment automation), `main.bicep` (Azure resources)

**`tests/fixtures/`:**
- Purpose: Test fixture files
- Contains: Currently empty
- Committed: Yes (directory tracked)

## Key File Locations

**Entry Points:**
- `cmd/bot/main.go`: Application startup and DI wiring

**Configuration:**
- `internal/config/config.go`: All env var loading and validation
- `.env`: Local environment variables (existence noted — never read contents)
- `deploy/.env`: Deployment-specific environment variables

**Core Logic:**
- `internal/core/orchestrator.go`: Central command router, message handler, all `!command` implementations
- `internal/core/query.go`: AI question handling (book context + general)
- `internal/core/sender.go`: Reading session management, chunk delivery

**Service Logic:**
- `internal/service/bookmanager.go`: Book loading pipeline (most complex service)
- `internal/service/pdf.go`: PDF text extraction and chunking
- `internal/service/ollama.go`: Local AI client
- `internal/service/azure_openai.go`: Cloud AI client

**Data Access:**
- `internal/repository/repository.go`: All interfaces and domain types
- `internal/repository/user.go`, `book.go`, `chunk.go`, `progress.go`, `message.go`: PostgreSQL implementations

**Database Schema:**
- `internal/database/migrations/001_initial.sql`: Core tables (users, books, reading_progress, sent_messages)
- `internal/database/migrations/002_chunks.sql`: book_chunks table, blob_url column

**Testing:**
- `internal/repository/test_helper.go`: PostgreSQL test database setup
- `internal/adapters/*_test.go`: Adapter tests
- `internal/service/*_test.go`: Service tests
- `internal/database/db_test.go`: Database connection tests
- `internal/repository/user_test.go`: User repository tests

**Deployment:**
- `Dockerfile`: Multi-stage Docker build
- `docker-compose.yml`: Local development setup
- `deploy/main.bicep`: Azure Container Apps, PostgreSQL, Blob Storage, ACR
- `deploy/deploy.sh`: Automated Azure deployment
- `Makefile`: Build/test/lint/dev commands

## Naming Conventions

**Files:**
- Lowercase, single-word names: `orchestrator.go`, `query.go`, `sender.go`
- Multi-word with underscore for compound names: `test_helper.go`, `repository_adapter.go`, `blob_storage.go`, `azure_openai.go`
- Test files: `*_test.go` (Go convention)
- SQL migrations: `NNN_description.sql` (e.g., `001_initial.sql`, `002_chunks.sql`)

**Packages:**
- Lowercase, single-word: `adapters`, `core`, `service`, `repository`, `database`, `config`
- Follow Go standard `internal/` convention for private packages

**Types:**
- PascalCase structs: `BotOrchestrator`, `BookSender`, `QueryHandler`, `PDFParserService`
- PascalCase interfaces: `MessagingClient`, `UserRepository`, `OllamaClient`, `PDFParser`
- Repository impl names use legacy `SQLite` prefix despite being PostgreSQL: `SQLiteUserRepository`, `SQLiteBookRepository`
- Newer repos use correct prefix: `PostgresChunkRepository`

**Functions:**
- PascalCase for exported: `NewBotOrchestrator()`, `HandleQuery()`, `ParsePDF()`
- camelCase for unexported: `handleMessage()`, `getOrCreateUser()`, `cmdStartReading()`
- Constructor pattern: `New<Type>()` returns pointer to struct

**Variables:**
- camelCase: `userRepo`, `bookManager`, `chatID`, `chunkSize`
- Acronyms capitalized when exported: `ID`, `ChatID`, `URL`; lowercase when unexported part: `bookID`

**Constants:**
- PascalCase with prefix: `PlatformDiscord`, `PlatformTelegram`, `PlatformWhatsApp`

## Import Organization

**Order (observed pattern):**
1. Standard library (`context`, `fmt`, `log`, `strings`, `time`, etc.)
2. External dependencies (`github.com/bwmarrin/discordgo`, etc.)
3. Internal packages (`github.com/kuma-ninja/aibook/internal/...`)

**Path aliases:**
- `tgbotapi` for `github.com/go-telegram-bot-api/telegram-bot-api/v5` (in `internal/adapters/telegram.go`)

**Module path:** `github.com/kuma-ninja/aibook`

## Where to Add New Code

**New Bot Command:**
1. Add command case in `internal/core/orchestrator.go` → `handleCommand()` switch (line ~134)
2. Implement `cmd<Name>()` method on `BotOrchestrator` in same file
3. Update help text in `cmdHelp()` (line ~234)

**New Messaging Platform (e.g., WhatsApp):**
1. Create `internal/adapters/whatsapp.go` implementing `MessagingClient` interface
2. Add platform constant in `internal/adapters/types.go` (already has `PlatformWhatsApp`)
3. Add adapter creation in `cmd/bot/main.go` → `createAdapters()`
4. Add config field in `internal/config/config.go`

**New AI Backend:**
1. Create `internal/service/<provider>.go` implementing `OllamaClient` interface
2. Add selection logic in `cmd/bot/main.go` → `createAIClient()`
3. Add config fields in `internal/config/config.go`

**New Database Table:**
1. Create `internal/database/migrations/003_<name>.sql`
2. Add `//go:embed` directive and `Exec()` call in `internal/database/db.go`
3. Add domain struct and interface in `internal/repository/repository.go`
4. Create `internal/repository/<entity>.go` with PostgreSQL implementation
5. Wire repository in `cmd/bot/main.go`

**New Service:**
1. Define interface in `internal/service/service.go`
2. Create `internal/service/<name>.go` with implementation
3. Wire in `cmd/bot/main.go`
4. Tests: `internal/service/<name>_test.go`

**New Repository:**
1. Define interface in `internal/repository/repository.go`
2. Create `internal/repository/<entity>.go` with PostgreSQL implementation
3. Add test table setup in `internal/repository/test_helper.go` if needed
4. Tests: `internal/repository/<entity>_test.go`

## Special Directories

**`internal/`:**
- Purpose: Go visibility boundary — prevents external imports
- Generated: No
- Committed: Yes

**`bin/`:**
- Purpose: Build output directory
- Generated: Yes (`make build` outputs here)
- Committed: No (gitignored)

**`books/`:**
- Purpose: PDF file storage for book loading
- Generated: No (user-supplied at runtime)
- Committed: No (contains large binary files)

**`data/`:**
- Purpose: Legacy SQLite database location
- Generated: Yes (at runtime)
- Committed: No

**`deploy/`:**
- Purpose: Azure deployment infrastructure (Bicep, shell script, env)
- Generated: No
- Committed: Yes (except `.env`)

**`internal/database/migrations/`:**
- Purpose: SQL migration files, embedded at compile time via `//go:embed`
- Generated: No
- Committed: Yes

---

*Structure analysis: 2025-07-14*
