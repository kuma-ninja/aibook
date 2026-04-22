---
phase: 02-tech-debt-cleanup
reviewed: 2025-01-28T20:45:00Z
depth: standard
files_reviewed: 14
files_reviewed_list:
  - .env.example
  - cmd/bot/main.go
  - internal/database/db.go
  - internal/repository/book.go
  - internal/repository/message.go
  - internal/repository/progress.go
  - internal/repository/user.go
  - internal/repository/user_test.go
  - internal/service/antispoiler.go
  - internal/service/antispoiler_test.go
  - internal/service/context.go
  - internal/service/context_test.go
  - PROJECT_CONTEXT.md
  - README.md
findings:
  critical: 0
  warning: 4
  info: 5
  total: 9
status: issues_found
---

# Phase 02: Code Review Report

**Reviewed:** 2025-01-28T20:45:00Z
**Depth:** standard
**Files Reviewed:** 14
**Status:** issues_found

## Summary

Reviewed the core Go source files across `cmd/bot/`, `internal/database/`, `internal/repository/`, and `internal/service/` packages, plus configuration and documentation. The codebase follows clean architecture well, with clear separation of concerns and proper use of interfaces. Repository implementations use parameterized queries (no SQL injection risk) and handle `rows.Err()` correctly.

Key concerns:
1. **Repository error handling** — "not found" conditions produce plain `fmt.Errorf` strings instead of sentinel/typed errors, making it impossible for callers to distinguish "not found" from actual DB failures without string matching.
2. **Anti-spoiler stub** — `FilterContext` is a documented no-op that returns unfiltered content, violating its interface contract.
3. **Test infrastructure** — Misleadingly named `setupInMemoryDB` actually requires a live PostgreSQL instance, and tests lack data isolation/cleanup.

No critical security vulnerabilities found. SSH key files exist in the project root but are properly `.gitignore`d and not tracked by git.

## Warnings

### WR-01: Repository "not found" errors are indistinguishable from real DB errors

**File:** `internal/repository/user.go:71-72`, `internal/repository/user.go:99-100`, `internal/repository/book.go:69-70`, `internal/repository/progress.go:74-75`
**Issue:** When a record is not found (`sql.ErrNoRows`), the repository wraps it into a plain `fmt.Errorf("user not found: %s", id)`. This loses the sentinel error — callers cannot use `errors.Is(err, ...)` to distinguish "not found" (expected, non-fatal) from an actual database failure (unexpected, fatal). This forces callers into fragile string-matching or treating all errors as fatal, leading to incorrect error handling upstream (e.g., returning HTTP 500 instead of 404).
**Fix:** Define a sentinel error or custom error type and use it consistently:
```go
// In repository/repository.go
var ErrNotFound = fmt.Errorf("not found")

// In repository/user.go (and book.go, progress.go)
if err == sql.ErrNoRows {
    return nil, fmt.Errorf("user %s: %w", id, ErrNotFound)
}
```
Callers can then use `errors.Is(err, repository.ErrNotFound)` reliably.

### WR-02: `FilterContext` stub silently returns unfiltered book text

**File:** `internal/service/antispoiler.go:44`
**Issue:** `FilterContext` is documented as a stub (line 24–26) but its fallback behavior is to return `fullBookText` unchanged. If any caller relies on this function for anti-spoiler filtering (as the `AntiSpoilerGuard` interface implies), the user receives the entire book content — a complete spoiler. While the comment explains that `BuildContext` provides the real protection, the interface contract is violated: a function named `FilterContext` that returns everything unfiltered is a latent bug waiting for a caller that trusts the interface.
**Fix:** Until proper chunk-based filtering is implemented, return only an empty string or an explicit error to make callers aware the function is not operational:
```go
func (a *AntiSpoilerService) FilterContext(ctx context.Context, userID, bookID string, fullBookText string) (string, error) {
    // Stub: not yet implemented. Return empty to avoid spoilers.
    // Real filtering tracked under DEBT-05.
    return "", fmt.Errorf("FilterContext not yet implemented (DEBT-05)")
}
```
Alternatively, if callers must not break, keep returning empty string (not the full text).

### WR-03: Test helper `setupInMemoryDB` is misleadingly named and requires live PostgreSQL

**File:** `internal/repository/test_helper.go:10-12`
**Issue:** The function is named `setupInMemoryDB` but opens a real PostgreSQL TCP connection (defaulting to `localhost:5432`). This is misleading — developers expect "in-memory" to mean no external dependencies (like SQLite `:memory:`). Tests silently fail with obscure connection errors when PostgreSQL isn't running, with no indication that a real database is required. The function also doesn't document this requirement.
**Fix:** Rename the function to match its actual behavior, and add a `t.Skip()` guard:
```go
// setupTestDB connects to a real PostgreSQL instance for integration tests.
// Requires TEST_DATABASE_URL or a local PostgreSQL at localhost:5432.
func setupTestDB(t *testing.T) (*sql.DB, error) {
    t.Helper()
    connStr := os.Getenv("TEST_DATABASE_URL")
    if connStr == "" {
        connStr = "postgres://aibook:aibook@localhost:5432/aibook?sslmode=disable"
    }
    db, err := sql.Open("postgres", connStr)
    if err != nil {
        return nil, err
    }
    if err := db.Ping(); err != nil {
        t.Skip("PostgreSQL not available, skipping integration test")
    }
    // ... schema creation ...
    return db, nil
}
```

### WR-04: Tests lack data isolation — repeated runs will fail on unique constraints

**File:** `internal/repository/user_test.go:11-17`
**Issue:** `setupTestDB` creates tables with `IF NOT EXISTS` but never truncates data between test runs. Tests use hardcoded `ChatID` values like `"test-chat-123"` with a `UNIQUE(chat_id, platform)` constraint. Running `go test` twice against the same database causes unique constraint violations. Tests also don't use `t.Cleanup()` to remove created records.
**Fix:** Add cleanup in the test helper to truncate tables before each test suite, or use `t.Cleanup` per test:
```go
func setupTestDB(t *testing.T) *PostgresUserRepository {
    db, err := setupInMemoryDB()
    require.NoError(t, err)
    
    // Clean state for each test
    t.Cleanup(func() {
        db.Exec("DELETE FROM sent_messages")
        db.Exec("DELETE FROM reading_progress")
        db.Exec("DELETE FROM book_chunks")
        db.Exec("DELETE FROM books")
        db.Exec("DELETE FROM users")
        db.Close()
    })
    
    return NewUserRepository(db)
}
```

## Info

### IN-01: Interface `OllamaClient` is misnamed for a generic AI client

**File:** `cmd/bot/main.go:136`, `internal/service/service.go:47`
**Issue:** The `createAIClient` function returns `service.OllamaClient`, but it may create an `AzureOpenAIClient`. The interface name `OllamaClient` is misleading — it describes the original implementation, not the abstraction. This violates the interface segregation principle the project documents.
**Fix:** Rename the interface to `AIClient` or `LLMClient` in `service/service.go` and update all references:
```go
// AIClient communicates with an AI backend (Ollama, Azure OpenAI, etc.)
type AIClient interface {
    Generate(ctx context.Context, systemPrompt, userPrompt string) (string, error)
    Chat(ctx context.Context, messages []ChatMessage) (string, error)
    IsAvailable(ctx context.Context) (bool, error)
}
```

### IN-02: TODO comment in production code

**File:** `internal/service/antispoiler.go:42`
**Issue:** `// TODO: Implement proper chunk-based filtering` — this is tracked as DEBT-05 in the project but remains a bare TODO in the source. Ensures it doesn't get lost.
**Fix:** Keep the DEBT-05 reference (already present in line 26). Consider removing the generic TODO on line 42 once it's tracked in the planning system.

### IN-03: `fmt.Println` used for startup logging instead of structured logger

**File:** `cmd/bot/main.go:21-132`
**Issue:** The entire `main()` function uses `fmt.Println`/`fmt.Printf` for output (17 occurrences). The `.env.example` defines `LOG_LEVEL=info`, suggesting a structured logger was intended but never wired in. `fmt.Println` lacks timestamps, levels, and structured fields — making production debugging difficult.
**Fix:** Use `log/slog` (available in Go 1.21+, which the project targets) or a structured logger:
```go
logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
    Level: parseLogLevel(cfg.LogLevel),
}))
logger.Info("Bot starting")
logger.Info("Database initialized", "driver", "postgresql")
```

### IN-04: Magic number 1000 in BuildContext message limit

**File:** `internal/service/context.go:29`
**Issue:** `c.messageRepo.GetByUserAndBook(ctx, userID, bookID, 1000)` — the limit `1000` is a magic number with no constant or documentation explaining why this value was chosen. If a book has more than 1000 chunks, context will silently be truncated.
**Fix:** Extract to a named constant:
```go
const maxContextMessages = 1000 // Upper bound on messages to include in AI context

messages, err := c.messageRepo.GetByUserAndBook(ctx, userID, bookID, maxContextMessages)
```

### IN-05: SSH private key file in project directory

**File:** (project root) `ssh-key-2026-02-02.key`
**Issue:** A private SSH key file exists in the project root directory. While `.gitignore` correctly excludes `*.key` and `*.pub` patterns (and git confirms these files are not tracked), keeping private keys in the project directory is risky — one `git add -f` or a CI misconfiguration could expose them.
**Fix:** Move the key files outside the project directory (e.g., `~/.ssh/`) and reference them from there. If they must stay local for deployment scripts, add them to `.dockerignore` as well (currently `.dockerignore` was not checked for this pattern).

---

_Reviewed: 2025-01-28T20:45:00Z_
_Reviewer: the agent (gsd-code-reviewer)_
_Depth: standard_
