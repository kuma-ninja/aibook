# AIBook - Discord Book Reading Bot

## Project Overview

A Discord/Telegram bot that progressively sends book content to users and answers questions using AI (Azure OpenAI or local Ollama), with built-in anti-spoiler protection.

## Tech Stack

- **Language:** Go 1.21+
- **Platform:** Discord (via discordgo)
- **Database:** PostgreSQL 16
- **AI:** Azure OpenAI (gpt-4o-mini) or Ollama (Llama 3.2:3b)
- **PDF:** ledongthuc/pdf
- **Testing:** Go's built-in testing + testify

## Architecture

Clean architecture with clear layer separation:

- `cmd/bot/` - Entry point
- `internal/adapters/` - Platform-specific code (Discord, Telegram, WhatsApp)
- `internal/core/` - Business logic (orchestrator, query handler, book sender)
- `internal/service/` - Services (PDF parser, Ollama client, anti-spoiler, book manager)
- `internal/repository/` - Data access layer
- `internal/database/` - Database setup and migrations
- `internal/config/` - Configuration management

## Key Design Patterns

1. **Adapter Pattern:** Platform-agnostic messaging via `IMessagingClient` interface
2. **Repository Pattern:** Data access abstraction
3. **Dependency Injection:** Components injected via constructors
4. **Interface Segregation:** Service layer defines minimal interfaces to avoid circular dependencies

## Core Features (All Working ✅)

### Book Management

- `!books` - List all loaded books
- `!load <filename> <title>` - Load PDF from books/ folder
- Book parsing into configurable chunks (~500 chars)
- Metadata storage (title, author, total chunks)

### Reading Session

- `!start <book-id>` - Start reading a book
- `!next` - Get next chunk manually
- `!pause` - Pause reading
- `!status` - Show progress (chunks read, percentage, speed)
- Progress tracking per user per book
- Completion detection

### AI Integration

- Questions answered with book context when reading
- Falls back to general AI when not reading
- Context builder assembles only read chunks
- Anti-spoiler guard prevents future content leaks
- Uses Ollama `/api/chat` endpoint

### User Management

- Automatic user creation on first message
- Per-user reading progress
- Multi-user support
- Platform-specific user tracking (Discord, Telegram, etc.)

## Database Schema

```sql
-- Users table
users (id, chat_id, platform, username, created_at, updated_at)
UNIQUE(chat_id, platform)

-- Books table
books (id, title, author, blob_url, total_chunks, created_at)

-- Reading progress table
reading_progress (id, user_id, book_id, current_chunk, last_sent_at,
                  completed_at, reading_speed, is_paused)
UNIQUE(user_id, book_id)

-- Sent messages table (history)
sent_messages (id, user_id, book_id, chunk_number, message_text, sent_at)
```

## Configuration (.env)

```env
# Bot Tokens (at least one required)
DISCORD_BOT_TOKEN=your_token_here
TELEGRAM_BOT_TOKEN=your_token_here

# AI Backend (Azure OpenAI takes priority if endpoint is set)
AZURE_OPENAI_ENDPOINT=
AZURE_OPENAI_KEY=
AZURE_OPENAI_DEPLOYMENT=gpt-4o-mini
AZURE_OPENAI_API_VERSION=2024-02-01

# Ollama fallback
OLLAMA_HOST=http://localhost:11434
OLLAMA_MODEL=llama3.2:3b

# Database (required)
DATABASE_URL=postgres://aibook:aibook@localhost:5432/aibook?sslmode=disable

# Azure Blob Storage (optional)
AZURE_STORAGE_CONNECTION_STRING=
AZURE_STORAGE_CONTAINER=books

# Application
ENVIRONMENT=development
LOG_LEVEL=info
DEFAULT_CHUNK_SIZE=500
DEFAULT_READING_SPEED=1
MAX_CONCURRENT_READINGS=100
```

## File Structure

```
aibook/
├── cmd/bot/main.go                    # Entry point
├── internal/
│   ├── adapters/
│   │   ├── messaging.go               # MessagingClient interface
│   │   ├── types.go                   # IncomingMessage, OutgoingMessage
│   │   ├── discord.go                 # Discord implementation
│   │   ├── telegram.go                # Telegram implementation
│   │   └── *_test.go
│   ├── core/
│   │   ├── orchestrator.go            # Main bot coordinator
│   │   ├── query.go                   # QueryHandler (AI Q&A)
│   │   └── sender.go                  # BookSender (chunk delivery)
│   ├── service/
│   │   ├── pdf.go                     # PDF parsing
│   │   ├── ollama.go                  # AI client
│   │   ├── azure_openai.go            # Azure OpenAI client
│   │   ├── blob_storage.go            # Azure Blob Storage
│   │   ├── antispoiler.go             # Spoiler prevention
│   │   ├── context.go                 # Context builder
│   │   ├── bookmanager.go             # Book management
│   │   └── service.go                 # Service interfaces
│   ├── repository/
│   │   ├── repository.go              # Repository interfaces
│   │   ├── user.go                    # User CRUD
│   │   ├── book.go                    # Book CRUD
│   │   ├── progress.go                # Progress CRUD
│   │   ├── message.go                 # Message CRUD
│   │   ├── chunk.go                   # Chunk CRUD
│   │   └── test_helper.go             # In-memory DB for tests
│   ├── database/
│   │   ├── db.go                      # Database connection
│   │   └── migrations/
│   │       ├── 001_initial.sql        # Schema (embedded)
│   │       └── 002_chunks.sql         # Chunk storage (embedded)
│   └── config/
│       └── config.go                  # Config loading
├── books/                             # PDF files go here
├── data/                              # Data files
├── tests/
├── go.mod
├── go.sum
├── .env
├── .gitignore
└── README.md
```

## Important Implementation Details

### PDF Parsing

- Uses `ledongthuc/pdf` library
- Text extracted page by page
- Split into sentences, then grouped into ~500 char chunks
- Chunks stored with metadata (chunk_number, total_chunks)

### AI Context Management

- When user asks question:
  1. Check if user has active reading session
  2. If yes: Build context from sent_messages table
  3. Include only chunks already sent (anti-spoiler)
  4. Send context + question to AI (Azure OpenAI or Ollama)
  5. Return AI response
- System prompt guides AI to only use provided context

### Ollama Integration

- Uses `/api/chat` endpoint for chat completions
- Sends chat messages in OpenAI-compatible format
- 120 second timeout for slow models

### Discord Adapter

- Uses `bwmarrin/discordgo` library
- Requires MESSAGE_CONTENT_INTENT enabled
- Filters out bot messages
- Normalizes to platform-agnostic `IncomingMessage`

## Known Issues / TODO

### Not Yet Implemented

- ❌ Auto-send chunks on timer (background worker needed)
- ❌ !resume command (needs query for paused readings)
- ❌ !speed command (adjust reading pace)
- ❌ !jump command (skip to specific chunk)
- ❌ Discord rich embeds (prettier formatting)
- ❌ Chunk caching (currently re-parses PDF each time)

### Potential Improvements

- Cache parsed chunks in database
- Add reading statistics
- Support for multiple active books per user
- Chapter detection in PDFs
- Book cover images
- Reading groups/clubs
- Export reading history

## Testing Strategy

- Unit tests for services and repositories
- PostgreSQL test database for repository tests
- Mock implementations for interfaces
- Integration tests needed for full flow

## Development Workflow

```bash
# Install dependencies
go mod download

# Run tests
go test ./...

# Build
go build ./...

# Run
go run cmd/bot/main.go

# With Ollama
ollama serve  # separate terminal
ollama pull llama3.2:3b
```

## Common Commands

### Bot Commands

```
!help              - Show help
!books             - List loaded books
!load <file> <title> - Load a PDF
!start <book-id>   - Start reading
!next              - Get next chunk
!status            - Show progress
!pause             - Pause reading
```

### Development

```bash
# Add new dependency
go get package/name

# Tidy dependencies
go mod tidy

# Run specific test
go test ./internal/service -v -run TestName

# Build for production
go build -o bin/aibook cmd/bot/main.go
```

## Module Path

```
github.com/kuma-ninja/aibook
```

## Git Repository

Organization: kuma-ninja  
Repository: aibook  
Branch: main

## Current Phase

**Current:** v1.1 Housekeeping milestone — tech debt, security hardening, refactoring, testing
**See:** .planning/ROADMAP.md for phase details

## Key Commits

1. Initial project setup with core interfaces
2. Phase 3: Infrastructure (database, Discord adapter, orchestrator)
3. Phase 4: Core functionality (services, repositories, AI integration)
4. Phase 5: Real PDF support and book management
5. Fix: AI context integration for book questions

## Environment Requirements

- Go 1.21+
- PostgreSQL 16+ (or compatible)
- Azure OpenAI API access (or Ollama running locally as fallback)
- Discord or Telegram bot token
- PDF files in books/ folder (or Azure Blob Storage configured)

## Important Notes

- All file updates should be provided as diffs with line context
- Username in all examples: kuma-ninja
- Ollama uses /api/chat endpoint
- PostgreSQL connection pool: max 10 open, 5 idle connections
- Migrations embedded at compile time (no runtime file reads)
- Context builder prevents spoilers by only using sent chunks
