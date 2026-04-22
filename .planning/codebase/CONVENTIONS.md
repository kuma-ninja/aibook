# Coding Conventions

**Analysis Date:** 2025-07-14

## Naming Patterns

**Files:**
- Use lowercase, single-word filenames: `user.go`, `book.go`, `chunk.go`, `sender.go`
- Compound names use no separator: `bookmanager.go`, `antispoiler.go`
- Test files use standard Go `_test.go` suffix: `user_test.go`, `antispoiler_test.go`
- Test helpers are named explicitly: `test_helper.go`
- Interface-only files named by concept: `messaging.go`, `service.go`, `repository.go`
- Type-only files named `types.go`
- Migration files use sequential numbering: `001_initial.sql`, `002_chunks.sql`

**Packages:**
- All lowercase, single-word package names following Go convention
- Match directory name: `adapters`, `config`, `core`, `database`, `repository`, `service`

**Structs:**
- PascalCase: `BotOrchestrator`, `BookSender`, `QueryHandler`, `PDFParserService`
- Implementations suffixed with purpose: `AntiSpoilerService`, `ContextBuilderService`, `OllamaService`
- Repository implementations prefixed with database type (legacy naming): `SQLiteUserRepository`, `SQLiteBookRepository` (despite using PostgreSQL)
- Adapter structs suffixed with `Adapter`: `DiscordAdapter`, `TelegramAdapter`

**Functions:**
- PascalCase for exported: `NewBookManager`, `HandleQuery`, `SendNextChunk`
- camelCase for unexported: `handleMessage`, `sendError`, `getOrCreateUser`
- Constructor pattern: `New<TypeName>` — always returns pointer and optionally error
- Method receivers are single-letter abbreviations of the type: `(b *BotOrchestrator)`, `(r *SQLiteUserRepository)`, `(o *OllamaService)`, `(a *AntiSpoilerService)`

**Variables:**
- camelCase: `userRepo`, `bookSender`, `queryHandler`
- Short names for loop variables: `i`, `p`, `c`
- Context always named `ctx`
- Errors always named `err`

**Constants:**
- PascalCase with prefix grouping: `PlatformDiscord`, `PlatformTelegram`, `PlatformWhatsApp`
- Typed constants use `iota`-style string constants (see `internal/adapters/types.go`)

**Interfaces:**
- PascalCase, typically nouns or noun phrases: `MessagingClient`, `PDFParser`, `BlobStorage`, `OllamaClient`
- Repository interfaces suffixed with `Repository`: `UserRepository`, `BookRepository`
- Defined close to where consumed, not where implemented

## Code Style

**Formatting:**
- Standard `gofmt` formatting (Go default)
- Tab indentation (Go standard)
- No explicit `.editorconfig` or formatting config files detected
- Linting via `golangci-lint` (referenced in `Makefile`)

**Linting:**
- `golangci-lint run` configured in `Makefile` (`make lint`)
- No `.golangci.yml` config file detected — uses default rules
- Install via `make install-tools`

## Import Organization

**Order:**
1. Standard library imports (`context`, `fmt`, `log`, `strings`, etc.)
2. Third-party imports (`github.com/bwmarrin/discordgo`, `github.com/stretchr/testify`, etc.)
3. Internal project imports (`github.com/kuma-ninja/aibook/internal/...`)

**Grouping:**
- Each group separated by blank line
- Within groups, imports are alphabetically ordered (gofmt default)

**Example from** `cmd/bot/main.go`:
```go
import (
    "context"
    "fmt"
    "log"
    "os"
    "os/signal"
    "syscall"

    "github.com/joho/godotenv"
    "github.com/kuma-ninja/aibook/internal/adapters"
    "github.com/kuma-ninja/aibook/internal/config"
    "github.com/kuma-ninja/aibook/internal/core"
    "github.com/kuma-ninja/aibook/internal/database"
    "github.com/kuma-ninja/aibook/internal/repository"
    "github.com/kuma-ninja/aibook/internal/service"
)
```

**Path Aliases:**
- One alias used: `tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"` in `internal/adapters/telegram.go`
- Otherwise, imports use their default package names

## Error Handling

**Pattern: Wrap and return with `fmt.Errorf` and `%w`**

Use `fmt.Errorf` with `%w` verb to wrap errors with context. This is the universal pattern across the codebase:

```go
if err != nil {
    return nil, fmt.Errorf("failed to create book record: %w", err)
}
```

**Error message conventions:**
- Start with lowercase: `"failed to ..."`, `"book not found: ..."`, `"user not found: ..."`
- Use descriptive prefix: `"failed to <action>: %w"`
- Include relevant identifiers: `fmt.Errorf("user not found: %s", id)`

**Not-found errors:**
- Return plain `fmt.Errorf` (not sentinel errors): `fmt.Errorf("user not found: %s", id)`
- Check `sql.ErrNoRows` explicitly for database lookups before wrapping

```go
if err == sql.ErrNoRows {
    return nil, fmt.Errorf("user not found: %s", id)
}
if err != nil {
    return nil, fmt.Errorf("failed to get user: %w", err)
}
```

**Non-fatal errors:**
- Log with `log.Printf` and continue when the operation isn't critical
- Example from `internal/core/sender.go`:
```go
if err := s.messageRepo.Create(ctx, sentMsg); err != nil {
    log.Printf("⚠️ Failed to record sent message: %v", err)
    // Don't fail the whole operation if we can't record
}
```

**Validation errors:**
- Return early with descriptive message: `return nil, fmt.Errorf("speed must be at least 1")`
- Config validation happens in `LoadConfig()` — returns aggregated requirements

## Logging

**Framework:** Standard library `log` package

**Patterns:**
- Use emoji prefixes for log messages to indicate severity/type:
  - `✅` = success
  - `❌` = error
  - `⚠️` = warning / non-fatal error
  - `📨` = incoming event
  - `📚` = book-related action
  - `💬` = general message
  - `🤔` = processing
  - `🛑` = shutdown
  - `🤖` = AI-related
- `fmt.Println` for startup output in `main.go`
- `log.Printf` for runtime logging with context
- `log.Fatalf` for fatal startup errors only (in `main.go`)

```go
log.Printf("📨 Received message from %s (%s): %s", msg.Username, msg.UserID, msg.Text)
log.Printf("⚠️ Failed to autopause other readings: %v", err)
```

## Comments

**When to Comment:**
- Every exported type and function gets a single-line `//` comment (Go convention)
- Interface methods get descriptive comments explaining behavior
- Inline comments for non-obvious logic

**GoDoc style:**
- Comments start with the name of the thing being documented:
```go
// QueryHandler handles user questions about the book
type QueryHandler struct { ... }

// NewQueryHandler creates a new query handler
func NewQueryHandler(...) *QueryHandler { ... }

// HandleQuery processes a user's question about the book
func (q *QueryHandler) HandleQuery(...) (string, error) { ... }
```

**Interface documentation is thorough** — see `internal/repository/repository.go` and `internal/adapters/messaging.go` for examples with every method documented.

## Function Design

**Size:** Most functions are 10-40 lines. The largest is `BotOrchestrator.cmdStartReading` in `internal/core/orchestrator.go` (~80 lines).

**Parameters:**
- `context.Context` is always the first parameter
- Struct pointers for complex input: `*User`, `*Book`, `*ReadingProgress`
- String IDs (`userID`, `bookID`, `chatID`) for lookups

**Return Values:**
- `error` is always the last return value
- Single value + error: `(*User, error)`, `(string, error)`, `(int, error)`
- Pointer returns for domain objects: `*User`, `*Book`, not value types
- Constructor functions return `(*Type, error)` when initialization can fail, or `*Type` when it cannot

## Module Design

**Exports:**
- Interfaces exported from the package that defines them
- Concrete implementations exported (consumers use interfaces but construct concretely)
- Constructor functions always exported: `NewUserRepository`, `NewDiscordAdapter`

**Barrel Files:**
- Not used — no `index.go` or aggregating files
- Each file defines its own types/functions directly

**Interface Compliance Checks:**
- Compile-time interface assertions used as a pattern:
```go
var _ MessagingClient = (*TelegramAdapter)(nil)
var _ MessageRepo = (*MessageRepoAdapter)(nil)
```
- Found in `internal/service/repository_adapter.go` and test files

## Constructor Pattern

**All constructors follow the same structure:**

```go
// NewBookManager creates a new book manager
func NewBookManager(
    parser PDFParser,
    bookRepo repository.BookRepository,
    chunkRepo repository.ChunkRepository,
    blobStorage BlobStorage,
    booksDir string,
) *BookManager {
    return &BookManager{
        pdfParser:   parser,
        bookRepo:    bookRepo,
        chunkRepo:   chunkRepo,
        blobStorage: blobStorage,
        booksDir:    booksDir,
    }
}
```

- Accept interfaces for dependencies (dependency injection)
- Return concrete pointer types
- No init logic beyond field assignment (except `NewPDFParser` which applies a default)

## Context Usage

- `context.Context` is threaded through all public methods
- `context.Background()` used at entry points: `cmd/bot/main.go` and `BotOrchestrator.handleMessage`
- Context is not stored on structs — passed per-call

## Database Query Style

- Raw SQL with positional placeholders: `$1`, `$2`, `$3` (PostgreSQL style)
- Multi-line query strings with backtick literals
- Always use `ExecContext`/`QueryContext`/`QueryRowContext` (context-aware)
- `defer rows.Close()` immediately after obtaining rows
- Check `RowsAffected()` after UPDATE/DELETE to detect "not found"

---

*Convention analysis: 2025-07-14*
