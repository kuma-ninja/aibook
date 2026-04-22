# Phase 2: Tech Debt Cleanup - Research

**Researched:** 2025-07-17
**Domain:** Go code refactoring, documentation, naming cleanup
**Confidence:** HIGH

## Summary

Phase 2 is a mechanical refactoring and documentation update phase with **zero behavioral changes** to the application. The work divides into four categories: (1) renaming 4 repository structs from `SQLite*` to `Postgres*`, (2) updating `.env.example` to match the 16 environment variables actually read by `config.go`, (3) rewriting `PROJECT_CONTEXT.md` to reflect the current PostgreSQL/Azure OpenAI/Blob Storage stack, (4) eliminating the duplicate `service.SentMessage` type and `MessageRepoAdapter`, and (5) adding code comments documenting anti-spoiler limitations and migration system constraints.

All changes are confined to the repository layer, service layer, config template, and markdown documentation. No SQL migrations, no new dependencies, no API changes. The codebase already uses PostgreSQL via `lib/pq` — the struct names are the only SQLite artifact left in Go code.

**Primary recommendation:** Execute as a sequence of small, independently-verifiable renames and doc edits. Each requirement can be a separate task verified by `go build ./...` and `grep -r "SQLite" --include="*.go"`.

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Repository struct rename (DEBT-01) | Database / Repository Layer | — | Struct names in `internal/repository/*.go` only |
| .env.example update (DEBT-02) | Config / Infrastructure | — | Template file, no runtime effect |
| PROJECT_CONTEXT.md update (DEBT-03) | Documentation | — | Markdown only |
| Duplicate type elimination (DEBT-04) | Service Layer | Core Layer | `service.SentMessage` used in service + core; adapter in `main.go` |
| Anti-spoiler limitations docs (DEBT-06) | Service Layer | — | Comments in `internal/service/antispoiler.go` |
| Migration system docs (STAB-03) | Database Layer | — | Comments in `internal/database/db.go` |

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| DEBT-01 | Repository structs renamed from SQLite* to Postgres* (user, book, progress, message) | 4 files identified: `user.go`, `book.go`, `progress.go`, `message.go`. Plus `user_test.go` reference. Exact rename locations documented in §Rename Inventory below. |
| DEBT-02 | `.env.example` updated with correct `DATABASE_URL` and all required env vars | Full gap analysis: 16 vars in `config.go` vs 6 in `.env.example`. Exact additions documented in §Env Var Gap Analysis. |
| DEBT-03 | `PROJECT_CONTEXT.md` updated to reflect PostgreSQL usage, correct config vars, and current API endpoints | 17+ outdated references found: SQLite3 tech stack, DATABASE_PATH config, /api/generate claim (actual: /api/chat), missing Azure config. Full list in §PROJECT_CONTEXT.md Stale References. |
| DEBT-04 | Duplicate `SentMessage` type eliminated — service layer uses repository type directly; `MessageRepoAdapter` removed | Complete dependency chain mapped: 2 interfaces, 1 adapter, 2 test mocks, 2 main.go lines. Approach documented in §Duplicate SentMessage Elimination. |
| DEBT-06 | Anti-spoiler keyword detection limitations documented in code comments | Current keyword list (10 phrases) analyzed. Specific bypass patterns identified. Comment template in §Anti-Spoiler Documentation. |
| STAB-03 | Migration system documented with limitations and safe modification guidelines | Current system analyzed: 2 embedded SQL files, no version tracking table, `IF NOT EXISTS` idempotency. Constraints documented in §Migration System Documentation. |
</phase_requirements>

## Standard Stack

No new libraries needed. This phase is pure refactoring within the existing stack.

### Core (already installed)
| Library | Version | Purpose | Relevance to Phase |
|---------|---------|---------|---------------------|
| `github.com/lib/pq` | 1.10.9 | PostgreSQL driver | Repository structs renamed to match this driver [VERIFIED: go.mod line 11] |
| `github.com/stretchr/testify` | 1.11.1 | Test assertions | Tests reference `SQLiteUserRepository` type [VERIFIED: user_test.go line 11] |

### No New Dependencies
This phase adds zero new Go packages. All changes are renames, deletions, and documentation edits.

## Architecture Patterns

### System Architecture (Relevant to Phase 2)

```
┌─────────────┐     ┌──────────────────────┐     ┌────────────────────┐
│  cmd/bot/    │────▶│  internal/core/       │────▶│  internal/service/ │
│  main.go     │     │  orchestrator.go      │     │  context.go        │
│              │     │  sender.go            │     │  antispoiler.go    │
│  Creates:    │     │  query.go             │     │  repository_adapter│
│  MessageRepo │     │                       │     │  .go (DELETE)      │
│  Adapter     │     │  Uses:                │     │                    │
│  (DELETE)    │     │  repository.SentMessage│     │  Uses:             │
└─────────────┘     └──────────────────────┘     │  service.SentMessage│
                                                  │  (DELETE → use repo)│
                                                  └────────────────────┘
                              │
                              ▼
                    ┌──────────────────────┐
                    │  internal/repository/ │
                    │  user.go     → rename │
                    │  book.go     → rename │
                    │  progress.go → rename │
                    │  message.go  → rename │
                    │  chunk.go    ✓ already│
                    │  repository.go (types)│
                    └──────────────────────┘
```

### Pattern: Mechanical Rename (DEBT-01)

**What:** Find-and-replace struct names from `SQLite*Repository` to `Postgres*Repository` in 4 files + 1 test file.
**Why safe:** The constructors already return the same interface types. External code uses interface types (`repository.UserRepository`, etc.), not concrete types. Only `main.go` and tests reference concrete types, and `main.go` uses the constructor functions (e.g., `NewUserRepository`) which already exist. [VERIFIED: main.go lines 49-53 use constructor functions]
**Compile check:** `go build ./...` will catch any missed references.

### Pattern: Interface Consolidation (DEBT-04)

**What:** Remove `service.SentMessage` type, `service.MessageRepo` interface, `service.MessageRepoForAntiSpoiler` interface, and `MessageRepoAdapter`. Replace with direct use of `repository.SentMessage` and `repository.MessageRepository`.
**Why safe:** Both types are structurally identical (same fields, same types). The adapter does field-by-field copy with zero transformation logic. [VERIFIED: repository_adapter.go lines 27-35]
**Risk:** The service package will import the repository package directly. This is acceptable — `service/bookmanager.go` already imports `repository` (line 12). The original circular-dependency concern noted in context.go line 16 is unfounded.

### Anti-Patterns to Avoid
- **Renaming to generic names (e.g., `UserRepository` instead of `PostgresUserRepository`):** The requirement explicitly says `Postgres*` prefix. Follow the requirement. `chunk.go` already uses `PostgresChunkRepository` as the pattern. [VERIFIED: chunk.go line 12]
- **Changing function signatures on constructors:** Keep `NewUserRepository(db *sql.DB) *PostgresUserRepository`. Don't change to return the interface type — that's a separate refactor.
- **Updating .env (the real file):** Only `.env.example` is in scope. The actual `.env` file contains real credentials and is not tracked.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Multi-file rename verification | Manual grep per file | `grep -rn "SQLite" --include="*.go"` + `go build ./...` | Compiler catches type mismatches; grep catches stale comments |
| Env var completeness check | Manual comparison | Diff `config.go` getEnv calls vs `.env.example` | 16 vars in config vs 6 in example — easy to miss one |

## Rename Inventory (DEBT-01)

Complete inventory of every `SQLite` reference that must change: [VERIFIED: grep -rn "SQLite" --include="*.go"]

### internal/repository/user.go
| Line | Current | New |
|------|---------|-----|
| 12 | `// SQLiteUserRepository implements UserRepository using PostgreSQL` | `// PostgresUserRepository implements UserRepository using PostgreSQL` |
| 13 | `type SQLiteUserRepository struct {` | `type PostgresUserRepository struct {` |
| 18 | `func NewUserRepository(db *sql.DB) *SQLiteUserRepository {` | `func NewUserRepository(db *sql.DB) *PostgresUserRepository {` |
| 19 | `return &SQLiteUserRepository{db: db}` | `return &PostgresUserRepository{db: db}` |
| 23 | `func (r *SQLiteUserRepository) Create(` | `func (r *PostgresUserRepository) Create(` |
| 54 | `func (r *SQLiteUserRepository) GetByID(` | `func (r *PostgresUserRepository) GetByID(` |
| 82 | `func (r *SQLiteUserRepository) GetByChatID(` | `func (r *PostgresUserRepository) GetByChatID(` |
| 110 | `func (r *SQLiteUserRepository) Update(` | `func (r *PostgresUserRepository) Update(` |
| 144 | `func (r *SQLiteUserRepository) Delete(` | `func (r *PostgresUserRepository) Delete(` |

### internal/repository/book.go
| Line | Current | New |
|------|---------|-----|
| 12 | `// SQLiteBookRepository implements BookRepository using PostgreSQL` | `// PostgresBookRepository implements BookRepository using PostgreSQL` |
| 13 | `type SQLiteBookRepository struct {` | `type PostgresBookRepository struct {` |
| 18 | `func NewBookRepository(db *sql.DB) *SQLiteBookRepository {` | `func NewBookRepository(db *sql.DB) *PostgresBookRepository {` |
| 19 | `return &SQLiteBookRepository{db: db}` | `return &PostgresBookRepository{db: db}` |
| 23 | `func (r *SQLiteBookRepository) Create(` | `func (r *PostgresBookRepository) Create(` |
| 52 | `func (r *SQLiteBookRepository) GetByID(` | `func (r *PostgresBookRepository) GetByID(` |
| 80 | `func (r *SQLiteBookRepository) List(` | `func (r *PostgresBookRepository) List(` |
| 118 | `func (r *SQLiteBookRepository) Update(` | `func (r *PostgresBookRepository) Update(` |
| 150 | `func (r *SQLiteBookRepository) Delete(` | `func (r *PostgresBookRepository) Delete(` |

### internal/repository/progress.go
| Line | Current | New |
|------|---------|-----|
| 12 | `// SQLiteProgressRepository implements ProgressRepository using PostgreSQL` | `// PostgresProgressRepository implements ProgressRepository using PostgreSQL` |
| 13 | `type SQLiteProgressRepository struct {` | `type PostgresProgressRepository struct {` |
| 18 | `func NewProgressRepository(db *sql.DB) *SQLiteProgressRepository {` | `func NewProgressRepository(db *sql.DB) *PostgresProgressRepository {` |
| 19 | `return &SQLiteProgressRepository{db: db}` | `return &PostgresProgressRepository{db: db}` |
| 23 | `func (r *SQLiteProgressRepository) Create(` | `func (r *PostgresProgressRepository) Create(` |
| 53 | `func (r *SQLiteProgressRepository) GetByUserAndBook(` | `func (r *PostgresProgressRepository) GetByUserAndBook(` |
| 92 | `func (r *SQLiteProgressRepository) Update(` | `func (r *PostgresProgressRepository) Update(` |
| 125 | `func (r *SQLiteProgressRepository) GetActiveReadings(` | `func (r *PostgresProgressRepository) GetActiveReadings(` |
| 143 | `func (r *SQLiteProgressRepository) GetActiveReadingsByUser(` | `func (r *PostgresProgressRepository) GetActiveReadingsByUser(` |
| 161 | `func (r *SQLiteProgressRepository) GetPausedReadingsByUser(` | `func (r *PostgresProgressRepository) GetPausedReadingsByUser(` |
| 179 | `func (r *SQLiteProgressRepository) Delete(` | `func (r *PostgresProgressRepository) Delete(` |

### internal/repository/message.go
| Line | Current | New |
|------|---------|-----|
| 12 | `// SQLiteMessageRepository implements MessageRepository using PostgreSQL` | `// PostgresMessageRepository implements MessageRepository using PostgreSQL` |
| 13 | `type SQLiteMessageRepository struct {` | `type PostgresMessageRepository struct {` |
| 18 | `func NewMessageRepository(db *sql.DB) *SQLiteMessageRepository {` | `func NewMessageRepository(db *sql.DB) *PostgresMessageRepository {` |
| 19 | `return &SQLiteMessageRepository{db: db}` | `return &PostgresMessageRepository{db: db}` |
| 23 | `func (r *SQLiteMessageRepository) Create(` | `func (r *PostgresMessageRepository) Create(` |
| 52 | `func (r *SQLiteMessageRepository) GetByUserAndBook(` | `func (r *PostgresMessageRepository) GetByUserAndBook(` |
| 96 | `func (r *SQLiteMessageRepository) GetChunksReadByUser(` | `func (r *PostgresMessageRepository) GetChunksReadByUser(` |

### internal/repository/user_test.go
| Line | Current | New |
|------|---------|-----|
| 11 | `func setupTestDB(t *testing.T) *SQLiteUserRepository {` | `func setupTestDB(t *testing.T) *PostgresUserRepository {` |

### Also rename in test_helper.go comment
| Line | Current | New |
|------|---------|-----|
| 10 | `// setupInMemoryDB creates a PostgreSQL database connection for testing.` | No change needed (already says PostgreSQL) |

**Total: 39 SQLite→Postgres renames across 5 files**

## Env Var Gap Analysis (DEBT-02)

Config.go reads 16 environment variables. `.env.example` has only 6 (4 of which are wrong or outdated). [VERIFIED: config.go lines 47-62, .env.example]

### Current `.env.example` (WRONG)
```
DISCORD_BOT_TOKEN=your_bot_token_here
TELEGRAM_BOT_TOKEN=your_bot_token_here
OLLAMA_HOST=http://localhost:11434
DATABASE_PATH=./data/aibook.db          ← WRONG: should be DATABASE_URL
ENVIRONMENT=development
LOG_LEVEL=info
```

### Required `.env.example` (CORRECT)
All vars from `config.go` `LoadConfig()`:

| Variable | Default in Code | Current in .env.example | Action |
|----------|----------------|------------------------|--------|
| `DISCORD_BOT_TOKEN` | `""` | ✅ Present | Keep |
| `TELEGRAM_BOT_TOKEN` | `""` | ✅ Present | Keep |
| `OLLAMA_HOST` | `http://localhost:11434` | ✅ Present | Keep |
| `OLLAMA_MODEL` | `llama3.2:3b` | ❌ Missing | Add |
| `AZURE_OPENAI_ENDPOINT` | `""` | ❌ Missing | Add |
| `AZURE_OPENAI_KEY` | `""` | ❌ Missing | Add |
| `AZURE_OPENAI_DEPLOYMENT` | `gpt-4o-mini` | ❌ Missing | Add |
| `AZURE_OPENAI_API_VERSION` | `2024-02-01` | ❌ Missing | Add |
| `DATABASE_URL` | `""` (required) | ❌ Missing (has wrong `DATABASE_PATH`) | Replace |
| `AZURE_STORAGE_CONNECTION_STRING` | `""` | ❌ Missing | Add |
| `AZURE_STORAGE_CONTAINER` | `books` | ❌ Missing | Add |
| `ENVIRONMENT` | `development` | ✅ Present | Keep |
| `LOG_LEVEL` | `info` | ✅ Present | Keep |
| `DEFAULT_CHUNK_SIZE` | `500` | ❌ Missing | Add |
| `DEFAULT_READING_SPEED` | `1` | ❌ Missing | Add |
| `MAX_CONCURRENT_READINGS` | `100` | ❌ Missing | Add |

**Summary:** Remove `DATABASE_PATH`, add `DATABASE_URL` + 10 other missing vars. Group with comments for clarity.

## PROJECT_CONTEXT.md Stale References (DEBT-03)

Every line in `PROJECT_CONTEXT.md` that needs updating: [VERIFIED: grep analysis + line-by-line review]

| Line(s) | Current Content | Issue | Correct Content |
|---------|----------------|-------|-----------------|
| 5 | "answers questions using local AI (Ollama)" | Missing Azure OpenAI as primary AI backend | "answers questions using AI (Azure OpenAI or local Ollama)" |
| 11 | `**Database:** SQLite3` | Wrong DB | `**Database:** PostgreSQL 16` |
| 12 | `**AI:** Ollama (Llama 3.2:3b)` | Missing Azure OpenAI | `**AI:** Azure OpenAI (gpt-4o-mini) or Ollama (Llama 3.2:3b)` |
| 88-99 | Config section shows `DATABASE_PATH`, missing Azure vars | Stale config | Match config.go LoadConfig() |
| 97 | `DATABASE_PATH=./data/aibook.db` | Wrong var name | `DATABASE_URL=postgres://...` |
| 118 | Missing `azure_openai.go` and `blob_storage.go` | Incomplete file list | Add these service files |
| 122 | `repository_adapter.go` listed | Will be deleted in DEBT-04 | Remove from list |
| 131 | Missing `chunk.go` in repository listing | Incomplete | Add chunk.go |
| 138 | `data/` described as "SQLite database" | Wrong | Remove or update — data dir may not be needed |
| 162 | "Send context + question to Ollama" | Missing Azure path | "Send context + question to AI (Azure OpenAI or Ollama)" |
| 166-169 | "Type Conversion Adapter" section | Will be eliminated by DEBT-04 | Remove section |
| 172-177 | "Ollama Integration" section says `/api/generate` | WRONG — code uses `/api/chat` | Update to `/api/chat` |
| 200 | "SQLite connection pool: max 1 connection" in testing | Wrong | "PostgreSQL connection pool: max 10 connections" |
| 210 | "In-memory SQLite for repository tests" | Wrong | "PostgreSQL test database for repository tests" |
| 278 | "Current Phase" section is outdated | Says "Phase 5 Complete" from initial build | Update to current housekeeping milestone |
| 290 | "Ollama running locally" in env requirements | Missing Azure/PostgreSQL | Add PostgreSQL, optional Azure OpenAI |
| 300 | "Ollama uses /api/generate endpoint" | Wrong — uses `/api/chat` | Fix to `/api/chat` |
| 301 | "SQLite connection pool: max 1 connection (SQLite limitation)" | Wrong | Remove or replace with PostgreSQL pool info |

**Note:** The PROJECT_CONTEXT.md update should also add the `!upload` file upload workflow and Telegram adapter, since the doc still frames this as Discord-only. However, this must be scoped carefully — only update what DEBT-03 requires (PostgreSQL usage, correct config vars, current API endpoints).

## Duplicate SentMessage Elimination (DEBT-04)

### Current Dependency Chain

```
repository/repository.go:49  →  type SentMessage struct { ... }
                                 (canonical type with 6 fields)

service/context.go:17        →  type SentMessage struct { ... }
                                 (identical duplicate, comment says "avoid circular dependency")

service/context.go:11-13     →  type MessageRepo interface {
                                    GetByUserAndBook(...) ([]*SentMessage, ...)
                                    GetChunksReadByUser(...) ([]int, ...)
                                 }

service/antispoiler.go:10-12 →  type MessageRepoForAntiSpoiler interface {
                                    GetChunksReadByUser(...) ([]int, ...)
                                 }

service/repository_adapter.go →  type MessageRepoAdapter struct { ... }
                                  (converts repo.SentMessage → service.SentMessage)

cmd/bot/main.go:56           →  messageRepoAdapter := service.NewMessageRepoAdapter(messageRepo)
cmd/bot/main.go:74-75        →  antiSpoiler, contextBuilder use messageRepoAdapter
```

### Elimination Approach

1. **Delete** `service.SentMessage` from `context.go` (lines 16-24)
2. **Change** `service.MessageRepo` interface to use `repository.SentMessage`:
   ```go
   // In context.go
   import "github.com/kuma-ninja/aibook/internal/repository"
   
   type MessageRepo interface {
       GetByUserAndBook(ctx context.Context, userID, bookID string, limit int) ([]*repository.SentMessage, error)
       GetChunksReadByUser(ctx context.Context, userID, bookID string) ([]int, error)
   }
   ```
3. **Observe** that `repository.MessageRepository` already satisfies this interface — its methods return `[]*SentMessage` (which is `repository.SentMessage`) and `[]int`. **No adapter needed.**
4. **Delete** `service/repository_adapter.go` entirely
5. **Delete** `service.MessageRepoForAntiSpoiler` interface from `antispoiler.go` — replace with the same `MessageRepo` interface (or have `AntiSpoilerService` accept `repository.MessageRepository` directly)
6. **Update** `cmd/bot/main.go`:
   - Remove `messageRepoAdapter` creation (line 56)
   - Pass `messageRepo` directly to `NewAntiSpoilerGuard` and `NewContextBuilder`
7. **Update** test mocks in `context_test.go` and `antispoiler_test.go` to use `repository.SentMessage`

### Files Changed
| File | Action |
|------|--------|
| `service/context.go` | Remove `SentMessage` type, update `MessageRepo` interface to use `repository.SentMessage`, add import |
| `service/antispoiler.go` | Remove `MessageRepoForAntiSpoiler` interface, change constructor to accept `repository.MessageRepository` (or consolidated interface) |
| `service/repository_adapter.go` | **DELETE entirely** |
| `service/context_test.go` | Update mock to return `[]*repository.SentMessage` |
| `service/antispoiler_test.go` | Update mock to implement `repository.MessageRepository` (or new consolidated interface) |
| `cmd/bot/main.go` | Remove adapter creation, pass `messageRepo` directly |

### Circular Dependency Risk Assessment
The comment in `context.go` line 16 says the duplicate exists "to avoid circular dependency." Let me verify:
- `service` package imports `repository` package? **YES** — `bookmanager.go` line 12: `import "github.com/kuma-ninja/aibook/internal/repository"` [VERIFIED]
- `repository` package imports `service` package? **NO** — repository has zero imports of service [VERIFIED: grep shows no such import]
- **Conclusion:** There is no circular dependency risk. The service layer can safely import and use `repository.SentMessage`. The original concern was unfounded.

## Anti-Spoiler Documentation (DEBT-06)

### Current Implementation Analysis [VERIFIED: antispoiler.go lines 47-73]

The `IsQuestionAboutFuture()` function uses 10 hardcoded English keyword phrases:
```go
spoilerKeywords := []string{
    "what happens", "who dies", "who kills", "how does it end",
    "does he die", "does she die", "what's the ending", "spoil",
    "tell me the ending", "final chapter", "in the end",
}
```

### Limitations to Document
1. **Keyword-only detection** — trivially bypassed by rephrasing (e.g., "what occurs next" instead of "what happens")
2. **English-only** — no detection for other languages
3. **No semantic understanding** — can't detect indirect spoiler requests (e.g., "tell me about chapter 50" when user is on chapter 5)
4. **Case-insensitive but exact substring match** — "what happens" matches but "whathappens" or "wh@t happens" don't
5. **The real safety net is the AI system prompt** — even if spoiler detection fails, `BuildContext` only provides already-read chunks, and the system prompt instructs the AI to stay within provided context
6. **`FilterContext` is a non-functional stub** — returns full book text without filtering (DEBT-05, out of scope for this phase but should be noted)

### Recommended Comment Template
```go
// IsQuestionAboutFuture detects if a question is trying to get spoilers.
//
// LIMITATIONS (DEBT-06):
//   - Keyword-only heuristic: matches 10 hardcoded English phrases via substring search.
//     Trivially bypassed by rephrasing (e.g., "what occurs later" won't trigger).
//   - English-only: no detection for questions in other languages.
//   - No semantic analysis: can't detect indirect spoiler requests
//     (e.g., "tell me about chapter 50" when user is on chapter 5).
//   - This is a best-effort first line of defense. The primary anti-spoiler protection
//     is BuildContext, which only provides already-read chunks to the AI, combined with
//     the system prompt that instructs the AI to stay within provided context.
```

## Migration System Documentation (STAB-03)

### Current System Analysis [VERIFIED: database/db.go lines 44-52, migrations/*.sql]

The migration system is minimal:
- **2 SQL files** embedded at compile time via `//go:embed`
- **Sequential execution** — `migration001` then `migration002`, every startup
- **Idempotent via `IF NOT EXISTS`** — `CREATE TABLE IF NOT EXISTS`, `ADD COLUMN IF NOT EXISTS`
- **No version tracking** — no `schema_migrations` table, no record of which migrations ran
- **No rollback support** — no down migrations
- **No destructive migration safety** — column renames, type changes, or drops would re-execute on every startup

### Constraints to Document
1. **Additive-only safety** — `CREATE TABLE IF NOT EXISTS` and `ADD COLUMN IF NOT EXISTS` make additive migrations safe to re-run. New tables and columns work fine.
2. **Destructive operations are dangerous** — `DROP COLUMN`, `ALTER TYPE`, `RENAME COLUMN` would execute on every startup. Without version tracking, there's no way to skip already-applied destructive migrations.
3. **Migration ordering matters** — migrations run in hardcoded order (`001` then `002`). New migrations must be added to `db.go`'s `migrate()` function in sequence.
4. **All-or-nothing per file** — each migration file runs as a single `Exec()`. If a file partially succeeds, there's no rollback of the successful statements.
5. **Safe modification guidelines:**
   - ✅ New table: Add `CREATE TABLE IF NOT EXISTS` in a new migration file
   - ✅ New column: Add `ALTER TABLE ADD COLUMN IF NOT EXISTS` in a new migration file
   - ✅ New index: Add `CREATE INDEX IF NOT EXISTS` in a new migration file
   - ⚠️ Column rename: Requires adding version tracking first (add `schema_migrations` table)
   - ❌ Drop column/table: Unsafe without version tracking — would try to drop on every startup

### Recommended Comment Template
```go
// migrate runs database migrations using embedded SQL files.
//
// LIMITATIONS (STAB-03):
// The migration system is simple and has no version tracking (no schema_migrations table).
// Each migration file is executed on every application startup. This is safe because:
//   - All statements use IF NOT EXISTS / IF EXISTS guards
//   - Migrations are additive-only (CREATE TABLE, ADD COLUMN, CREATE INDEX)
//
// SAFE MODIFICATIONS:
//   - Adding new tables: CREATE TABLE IF NOT EXISTS in a new 00N_name.sql file
//   - Adding new columns: ALTER TABLE ADD COLUMN IF NOT EXISTS
//   - Adding new indexes: CREATE INDEX IF NOT EXISTS
//   - Remember to embed the new file and add it to the migrate() function
//
// UNSAFE MODIFICATIONS (require migration system upgrade first):
//   - Column renames, type changes, or drops — these would re-execute on every startup
//   - Data migrations — no guarantee of single-execution without version tracking
//   - If destructive migrations are needed, add a schema_migrations table first
```

## Common Pitfalls

### Pitfall 1: Missing a SQLite Reference in Comments or Strings
**What goes wrong:** Renaming the struct type but leaving "SQLite" in a comment (e.g., line 12 doc comment) or the test helper function name.
**Why it happens:** `go build` catches type/method mismatches but not stale comments.
**How to avoid:** After all renames, run `grep -rn "SQLite" --include="*.go"` and verify zero results.
**Warning signs:** `grep` returns hits after the rename task is marked complete.

### Pitfall 2: Breaking the MessageRepo Interface Chain (DEBT-04)
**What goes wrong:** Changing `service.MessageRepo` to use `repository.SentMessage` but forgetting to update the mock in `context_test.go`, causing test compilation failures.
**Why it happens:** The mock `MockMessageRepoForContext` returns `[]*SentMessage` which after the change must be `[]*repository.SentMessage`.
**How to avoid:** After changing the interface, immediately update both test mocks (`context_test.go` and `antispoiler_test.go`), then run `go build ./...`.
**Warning signs:** `go test ./internal/service/...` fails to compile.

### Pitfall 3: .env.example Including Secret Values
**What goes wrong:** Putting real connection strings or API keys in `.env.example`.
**Why it happens:** Copy-pasting from the real `.env` file or `docker-compose.yml`.
**How to avoid:** Use placeholder values for secrets (`your_key_here`), only use real-looking values for local dev defaults (`postgres://aibook:aibook@localhost:5432/aibook?sslmode=disable` is fine — it's the standard local dev connection).
**Warning signs:** Values that look like real API keys or contain non-standard passwords.

### Pitfall 4: PROJECT_CONTEXT.md Scope Creep
**What goes wrong:** Attempting to fully rewrite PROJECT_CONTEXT.md to fix everything, turning a focused task into a multi-hour documentation overhaul.
**Why it happens:** The file has many outdated sections (env requirements, file structure, implementation details).
**How to avoid:** Focus strictly on DEBT-03 criteria: (1) PostgreSQL usage, (2) correct config vars, (3) current `/api/chat` endpoint. Fix what the requirement says; leave unrelated sections for future updates.
**Warning signs:** Touching sections about features, commands, or development workflow that aren't mentioned in DEBT-03.

### Pitfall 5: Forgetting to Update README.md
**What goes wrong:** `PROJECT_CONTEXT.md` is fixed but `README.md` still says "SQLite3" in prerequisites.
**Why it happens:** README.md line 17 says `- SQLite3` [VERIFIED]. QUICKSTART.md also has outdated references.
**How to avoid:** DEBT-03 scope says "PROJECT_CONTEXT.md" specifically, but README.md and QUICKSTART.md should be updated too as they reference the same outdated info.
**Warning signs:** `grep -rn "SQLite" --include="*.md"` finds hits outside PROJECT_CONTEXT.md.

## Code Examples

### Repository Struct Rename Pattern
```go
// Before (user.go)
// SQLiteUserRepository implements UserRepository using PostgreSQL
type SQLiteUserRepository struct {
    db *sql.DB
}

func NewUserRepository(db *sql.DB) *SQLiteUserRepository {
    return &SQLiteUserRepository{db: db}
}

func (r *SQLiteUserRepository) Create(ctx context.Context, user *User) error {

// After (user.go)
// PostgresUserRepository implements UserRepository using PostgreSQL
type PostgresUserRepository struct {
    db *sql.DB
}

func NewUserRepository(db *sql.DB) *PostgresUserRepository {
    return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) Create(ctx context.Context, user *User) error {
```

### SentMessage Consolidation Pattern
```go
// Before (service/context.go)
type MessageRepo interface {
    GetByUserAndBook(ctx context.Context, userID, bookID string, limit int) ([]*SentMessage, error)
    GetChunksReadByUser(ctx context.Context, userID, bookID string) ([]int, error)
}

type SentMessage struct {  // duplicate of repository.SentMessage
    ID          string
    // ... identical fields
}

// After (service/context.go)
import "github.com/kuma-ninja/aibook/internal/repository"

// ContextBuilderService implements ContextBuilder interface
type ContextBuilderService struct {
    messageRepo repository.MessageRepository  // use repository interface directly
    pdfParser   PDFParser
}

func NewContextBuilder(messageRepo repository.MessageRepository, pdfParser PDFParser) *ContextBuilderService {
    return &ContextBuilderService{
        messageRepo: messageRepo,
        pdfParser:   pdfParser,
    }
}
```

### Updated .env.example
```env
# === Bot Tokens (at least one required) ===
DISCORD_BOT_TOKEN=your_discord_bot_token_here
TELEGRAM_BOT_TOKEN=your_telegram_bot_token_here

# === AI Backend (Azure OpenAI takes priority if endpoint is set) ===
AZURE_OPENAI_ENDPOINT=
AZURE_OPENAI_KEY=
AZURE_OPENAI_DEPLOYMENT=gpt-4o-mini
AZURE_OPENAI_API_VERSION=2024-02-01

# Ollama fallback (used when AZURE_OPENAI_ENDPOINT is not set)
OLLAMA_HOST=http://localhost:11434
OLLAMA_MODEL=llama3.2:3b

# === Database (required) ===
DATABASE_URL=postgres://aibook:aibook@localhost:5432/aibook?sslmode=disable

# === Azure Blob Storage (optional — skipped if empty) ===
AZURE_STORAGE_CONNECTION_STRING=
AZURE_STORAGE_CONTAINER=books

# === Application ===
ENVIRONMENT=development
LOG_LEVEL=info
DEFAULT_CHUNK_SIZE=500
DEFAULT_READING_SPEED=1
MAX_CONCURRENT_READINGS=100
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| SQLite (`mattn/go-sqlite3`) | PostgreSQL (`lib/pq`) | Before Phase 1 | DB driver changed but struct names left stale |
| Ollama `/api/generate` | Ollama `/api/chat` | Before Phase 1 | PROJECT_CONTEXT.md still says `/api/generate` |
| Local PDF files (`pdf_path`) | Azure Blob Storage (`blob_url`) | Before Phase 1 | Migration 002 drops `pdf_path`, adds `blob_url` |
| Ollama only | Azure OpenAI primary, Ollama fallback | Before Phase 1 | Config supports both, docs only mention Ollama |

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | README.md and QUICKSTART.md should be updated alongside PROJECT_CONTEXT.md for DEBT-03 | Pitfall 5 | Low — DEBT-03 explicitly says PROJECT_CONTEXT.md but leaving README saying "SQLite3" is inconsistent |
| A2 | `service.MessageRepoForAntiSpoiler` can be replaced with `repository.MessageRepository` directly | DEBT-04 Approach | Low — both expose `GetChunksReadByUser`. If separated interface is preferred, use a subset interface in service that repo.MessageRepository satisfies |

All other claims were verified by direct codebase inspection.

## Open Questions

1. **Should README.md and QUICKSTART.md also be updated in DEBT-03?**
   - What we know: DEBT-03 says "PROJECT_CONTEXT.md updated to reflect PostgreSQL usage, correct config vars, and current API endpoints"
   - What's unclear: README.md line 17 says "SQLite3" and QUICKSTART.md references only Discord/Ollama
   - Recommendation: Include README.md prerequisite line update (1 line change). QUICKSTART.md can wait — it's a larger rewrite.

2. **Should DEBT-04 use a consolidated service-layer interface or import repository directly?**
   - What we know: Both approaches work. The service layer already imports repository (bookmanager.go).
   - What's unclear: Whether to keep a thin interface in the service layer for testability vs. using repository types directly.
   - Recommendation: Use `repository.MessageRepository` directly in service constructors. Tests can still mock it — Go interfaces are satisfied implicitly. This is simpler and eliminates the most code.

## Environment Availability

Step 2.6: SKIPPED (no external dependencies identified — phase is code/config-only changes). Go 1.24.3 is available. [VERIFIED: `go version`]

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Go testing + testify v1.11.1 |
| Config file | None (Go standard) |
| Quick run command | `go build ./...` |
| Full suite command | `go test ./...` (requires PostgreSQL) |

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| DEBT-01 | No `SQLite*` struct names remain | build + grep | `go build ./... && ! grep -rn "SQLite" --include="*.go" internal/` | ✅ Existing tests compile |
| DEBT-02 | `.env.example` has all 16 vars | grep | `diff <(grep -oP '^\w+' .env.example \| sort) <(grep -oP 'getEnv\("(\w+)"' internal/config/config.go \| sort)` | ❌ Manual |
| DEBT-03 | PROJECT_CONTEXT.md no SQLite refs | grep | `! grep -in "sqlite" PROJECT_CONTEXT.md` | ❌ Manual |
| DEBT-04 | No `service.SentMessage` or `MessageRepoAdapter` | build + grep | `go build ./... && ! grep -rn "MessageRepoAdapter\|service\.SentMessage" --include="*.go"` | ✅ Existing tests compile |
| DEBT-06 | Anti-spoiler limitations documented | manual review | N/A — comment content | ❌ Manual |
| STAB-03 | Migration system documented | manual review | N/A — comment content | ❌ Manual |

### Sampling Rate
- **Per task commit:** `go build ./...` (compilation check)
- **Per wave merge:** `go build ./...` + `grep -rn "SQLite" --include="*.go" internal/` (zero hits)
- **Phase gate:** Full grep audit + `go build ./...` + visual review of doc changes

### Wave 0 Gaps
None — existing test infrastructure covers compilation verification. Documentation tasks are manually verified.

## Security Domain

> This phase makes no security-relevant changes. All modifications are renames, documentation, and type consolidation with zero behavioral impact. No new inputs, no new endpoints, no authentication changes.

## Sources

### Primary (HIGH confidence)
- Direct codebase inspection of all files in `internal/repository/`, `internal/service/`, `internal/database/`, `internal/config/`, `cmd/bot/main.go`
- `go.mod` for dependency versions
- `.env.example` for current template state
- `grep -rn "SQLite"` for complete rename inventory
- `grep -rn "SentMessage"` for complete type dependency chain
- `config.go` `LoadConfig()` for authoritative env var list

### Secondary (MEDIUM confidence)
- `.planning/codebase/CONCERNS.md` for pre-existing analysis of tech debt items

### Tertiary (LOW confidence)
- None — all findings verified by direct code inspection

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — no new libraries, pure refactoring
- Architecture: HIGH — all affected files read line-by-line, dependency chain fully mapped
- Pitfalls: HIGH — based on actual codebase state, not hypothetical
- Rename inventory: HIGH — verified by grep, every line documented

**Research date:** 2025-07-17
**Valid until:** Indefinite — codebase-specific findings don't expire unless code changes
