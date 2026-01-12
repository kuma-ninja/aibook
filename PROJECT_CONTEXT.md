# AIBook - Discord Book Reading Bot

## Project Overview

A Discord bot that progressively sends book content to users and answers questions using local AI (Ollama), with built-in anti-spoiler protection.

## Tech Stack

- **Language:** Go 1.21+
- **Platform:** Discord (via discordgo)
- **Database:** SQLite3
- **AI:** Ollama (Llama 3.2:3b)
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
- Uses Ollama `/api/generate` endpoint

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
books (id, title, author, pdf_path, total_chunks, created_at)

-- Reading progress table
reading_progress (id, user_id, book_id, current_chunk, last_sent_at,
                  completed_at, reading_speed, is_paused)
UNIQUE(user_id, book_id)

-- Sent messages table (history)
sent_messages (id, user_id, book_id, chunk_number, message_text, sent_at)
```

## Configuration (.env)

```env
DISCORD_BOT_TOKEN=your_token_here
OLLAMA_HOST=http://localhost:11434
OLLAMA_MODEL=llama3.2:3b
DATABASE_PATH=./data/aibook.db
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
│   │   └── *_test.go
│   ├── core/
│   │   ├── orchestrator.go            # Main bot coordinator
│   │   ├── query.go                   # QueryHandler (AI Q&A)
│   │   └── sender.go                  # BookSender (chunk delivery)
│   ├── service/
│   │   ├── pdf.go                     # PDF parsing
│   │   ├── ollama.go                  # AI client
│   │   ├── antispoiler.go             # Spoiler prevention
│   │   ├── context.go                 # Context builder
│   │   ├── bookmanager.go             # Book management
│   │   ├── repository_adapter.go      # Type conversion adapter
│   │   └── service.go                 # Service interfaces
│   ├── repository/
│   │   ├── repository.go              # Repository interfaces
│   │   ├── user.go                    # User CRUD
│   │   ├── book.go                    # Book CRUD
│   │   ├── progress.go                # Progress CRUD
│   │   ├── message.go                 # Message CRUD
│   │   └── test_helper.go             # In-memory DB for tests
│   ├── database/
│   │   ├── db.go                      # Database connection
│   │   └── migrations/
│   │       └── 001_initial.sql        # Schema (embedded)
│   └── config/
│       └── config.go                  # Config loading
├── books/                             # PDF files go here
├── data/                              # SQLite database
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
  4. Send context + question to Ollama
  5. Return AI response
- System prompt guides AI to only use provided context

### Type Conversion Adapter

- Problem: `repository.SentMessage` vs `service.SentMessage` are different types
- Solution: `MessageRepoAdapter` converts between layers
- Avoids circular dependencies while maintaining clean architecture

### Ollama Integration

- Originally tried `/api/chat` endpoint → EOF errors
- Switched to `/api/generate` endpoint → works perfectly
- Converts chat messages to single prompt format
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
- In-memory SQLite for repository tests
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

**Phase 5 Complete:** Real PDF support, book management, AI context integration  
**Next Phases:** Auto-send chunks, enhanced commands, UX improvements

## Key Commits

1. Initial project setup with core interfaces
2. Phase 3: Infrastructure (database, Discord adapter, orchestrator)
3. Phase 4: Core functionality (services, repositories, AI integration)
4. Phase 5: Real PDF support and book management
5. Fix: AI context integration for book questions

## Environment Requirements

- Go 1.21+
- Ollama running locally
- Discord bot token
- PDF files in books/ folder

## Important Notes

- All file updates should be provided as diffs with line context
- Username in all examples: kuma-ninja
- Ollama uses /api/generate endpoint (not /api/chat)
- SQLite connection pool: max 1 connection (SQLite limitation)
- Migrations embedded at compile time (no runtime file reads)
- Context builder prevents spoilers by only using sent chunks
