# Testing Patterns

**Analysis Date:** 2025-07-14

## Test Framework

**Runner:**
- Go standard `testing` package
- No external test runner

**Assertion Library:**
- `github.com/stretchr/testify` v1.11.1
  - `assert` — for soft assertions (test continues on failure)
  - `require` — for hard assertions (test stops on failure)

**Run Commands:**
```bash
make test                # go test -v ./...
make test-coverage       # go test -v -coverprofile=coverage.out ./... && go tool cover -html=coverage.out
go test ./internal/...   # Run specific package tests
go test -run TestName    # Run specific test
```

## Test File Organization

**Location:**
- Co-located with source files in the same package (standard Go convention)
- One exception: `internal/adapters/messaging_test.go` uses `package adapters_test` (external test package) to test the interface from an outsider perspective

**Naming:**
- `<source_file>_test.go` — mirrors the source file name
- Test helpers in dedicated file: `test_helper.go`

**Current test files:**
```
internal/
├── adapters/
│   ├── discord_test.go       # Discord adapter unit tests
│   ├── messaging_test.go     # Interface mock + integration tests (external package)
│   └── telegram_test.go      # Telegram adapter unit tests
├── database/
│   └── db_test.go            # Database connection & migration tests
├── repository/
│   ├── test_helper.go        # Shared test DB setup
│   └── user_test.go          # User repository CRUD tests
└── service/
    ├── antispoiler_test.go   # Anti-spoiler heuristic tests
    ├── context_test.go       # Context builder tests
    └── pdf_test.go           # PDF parser & chunking tests
```

## Test Structure

**Suite Organization:**

Tests follow two patterns:

**Pattern 1: Individual test functions (most common)**
```go
func TestUserRepository_Create(t *testing.T) {
    repo := setupTestDB(t)
    ctx := context.Background()

    user := &User{
        ChatID:   "test-chat-123",
        Platform: "discord",
        Username: "TestUser",
    }

    err := repo.Create(ctx, user)
    require.NoError(t, err)
    assert.NotEmpty(t, user.ID)
    assert.NotZero(t, user.CreatedAt)
}
```

**Pattern 2: Table-driven tests (for parameterized logic)**
```go
func TestIsQuestionAboutFuture(t *testing.T) {
    mockRepo := &MockMessageRepoForAntiSpoiler{}
    guard := NewAntiSpoilerGuard(mockRepo)
    ctx := context.Background()

    tests := []struct {
        name        string
        question    string
        wantSpoiler bool
    }{
        {
            name:        "obvious spoiler question",
            question:    "What happens at the end?",
            wantSpoiler: true,
        },
        {
            name:        "legitimate question about read content",
            question:    "What was the main character's name?",
            wantSpoiler: false,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            isSpoiler, err := guard.IsQuestionAboutFuture(ctx, tt.question, "some read text")
            assert.NoError(t, err)
            assert.Equal(t, tt.wantSpoiler, isSpoiler)
        })
    }
}
```

**Pattern 3: Subtests with `t.Run` (for grouped scenarios)**
```go
func TestNewDiscordAdapter(t *testing.T) {
    t.Run("creates adapter with valid token", func(t *testing.T) {
        adapter, err := NewDiscordAdapter("test-token")
        require.NoError(t, err)
        assert.NotNil(t, adapter)
        assert.Equal(t, PlatformDiscord, adapter.GetPlatform())
    })

    t.Run("fails with empty token", func(t *testing.T) {
        adapter, err := NewDiscordAdapter("")
        assert.Error(t, err)
        assert.Nil(t, adapter)
    })
}
```

**Naming convention:**
- `Test<Type>_<Method>` for method tests: `TestUserRepository_Create`, `TestUserRepository_GetByID`
- `Test<Concept>_<Scenario>` for behavior tests: `TestBuildContext_NoMessages`, `TestBuildContext_WithMessages`
- `Test<Type>_<Edge>` for edge cases: `TestNewPDFParser_DefaultChunkSize`, `TestTelegramAdapter_SendMessage_NotConnected`

**Setup pattern:**
- Per-test setup via helper functions: `setupTestDB(t)` returns repository ready to use
- `require.NoError(t, err)` for setup steps (fail fast)
- `assert.*` for actual assertions (report all failures)

## Mocking

**Framework:** Hand-rolled mocks (no mocking library)

**Pattern: Struct-based mocks implementing interfaces**

```go
// MockMessagingClient is a mock implementation for testing
type MockMessagingClient struct {
    sentMessages []adapters.OutgoingMessage
    platform     adapters.Platform
}

func (m *MockMessagingClient) SendMessage(ctx context.Context, msg adapters.OutgoingMessage) error {
    m.sentMessages = append(m.sentMessages, msg)
    return nil
}

func (m *MockMessagingClient) OnMessage(handler func(msg adapters.IncomingMessage)) {
    handler(adapters.IncomingMessage{
        ChatID: "test-chat",
        UserID: "test-user",
        // ...
    })
}

// ... remaining interface methods with no-op implementations
```

**Location of mocks:**
- Defined at the top of the test file that uses them
- Each test file defines its own mocks, even if similar to mocks in other files
- Example: `MockMessageRepoForAntiSpoiler` in `internal/service/antispoiler_test.go` and `MockMessageRepoForContext` in `internal/service/context_test.go` — both mock different sub-interfaces of the message repo

**Compile-time interface check pattern:**
```go
var _ adapters.MessagingClient = (*MockMessagingClient)(nil)
```
- Used in `internal/adapters/messaging_test.go` and `internal/adapters/telegram_test.go`

**What to Mock:**
- External service clients (messaging platforms, AI backends)
- Repository interfaces for service-layer tests
- Any interface dependency

**What NOT to Mock:**
- Repository tests use a real PostgreSQL database (see Database Testing below)
- PDF parser tests use the real implementation with in-memory test data

## Database Testing

**Strategy:** Real PostgreSQL database

**Setup helper** in `internal/repository/test_helper.go`:
```go
func setupInMemoryDB() (*sql.DB, error) {
    connStr := os.Getenv("TEST_DATABASE_URL")
    if connStr == "" {
        connStr = "postgres://aibook:aibook@localhost:5432/aibook?sslmode=disable"
    }

    db, err := sql.Open("postgres", connStr)
    if err != nil {
        return nil, err
    }

    // Creates all tables with IF NOT EXISTS
    schema := `CREATE TABLE IF NOT EXISTS users (...); ...`
    if _, err := db.Exec(schema); err != nil {
        db.Close()
        return nil, err
    }

    return db, nil
}
```

**Key details:**
- Requires a running PostgreSQL instance (local or Docker)
- Default connection: `postgres://aibook:aibook@localhost:5432/aibook?sslmode=disable`
- Overridable via `TEST_DATABASE_URL` environment variable
- Schema uses `IF NOT EXISTS` — safe for repeated runs
- **No automatic cleanup between tests** — tests may interfere with each other if run against the same database
- The function is misleadingly named `setupInMemoryDB` (historically was SQLite in-memory)

**Database test in** `internal/database/db_test.go`:
- Tests connection establishment and migration execution
- Verifies table existence via `information_schema`

## Fixtures and Factories

**Test Data:**
- Inline test data created directly in test functions
- No shared factory functions or fixture files
- The `tests/fixtures/` directory exists but is empty

```go
user := &User{
    ChatID:   "test-chat-123",
    Platform: "discord",
    Username: "TestUser",
}
```

**Location:**
- `tests/fixtures/` — exists but empty (unused)
- All test data is defined inline within test functions

## Coverage

**Requirements:** No minimum coverage enforced

**View Coverage:**
```bash
make test-coverage       # Generates coverage.out and opens HTML report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Test Types

**Unit Tests:**
- Adapter tests: Test construction, interface compliance, error conditions for edge cases (empty token, not connected, etc.)
- Service tests: Test business logic with mocked dependencies (anti-spoiler detection, context building, PDF chunking)
- Test without hitting external services or network

**Integration Tests:**
- Repository tests: Test against real PostgreSQL — full CRUD operations
- Database tests: Test connection and migration execution
- Require running PostgreSQL (not isolated)

**E2E Tests:**
- Not implemented
- No tests for the full bot orchestrator flow
- No tests for actual Discord/Telegram API interaction

## Common Patterns

**Async Testing:**
- Not used — all tests are synchronous
- No goroutine-based test patterns

**Error Testing:**
```go
// Assert error occurred
err := adapter.SendMessage(ctx, msg)
assert.Error(t, err)

// Assert error message content
assert.Contains(t, err.Error(), "not connected")

// Assert no error for happy path
err := repo.Create(ctx, user)
require.NoError(t, err)
```

**Interface Compliance Testing:**
```go
func TestNewTelegramAdapter_ImplementsInterface(t *testing.T) {
    var _ MessagingClient = (*TelegramAdapter)(nil)
}
```

**State Inspection Testing (accessing unexported fields via same-package tests):**
```go
func TestDiscordAdapter_OnMessage(t *testing.T) {
    adapter, _ := NewDiscordAdapter("test-token")
    
    adapter.mu.RLock()
    assert.Nil(t, adapter.handler)
    adapter.mu.RUnlock()
    
    adapter.OnMessage(func(msg IncomingMessage) {})
    
    adapter.mu.RLock()
    assert.NotNil(t, adapter.handler)
    adapter.mu.RUnlock()
}
```

## Test Dependencies

**Required for running tests:**
- PostgreSQL running at `localhost:5432` with database `aibook`, user `aibook`, password `aibook`
  - Override with `TEST_DATABASE_URL` environment variable
- No other external services needed (AI, Discord, Telegram are mocked or tested only for construction/error paths)

## Untested Areas

**No tests exist for:**
- `internal/core/orchestrator.go` — The largest file (677 lines) with all command handling logic
- `internal/core/query.go` — AI query handling
- `internal/core/sender.go` — Book chunk sending
- `internal/service/bookmanager.go` — Book loading pipeline
- `internal/service/ollama.go` — Ollama API client
- `internal/service/azure_openai.go` — Azure OpenAI client
- `internal/service/blob_storage.go` — Azure Blob Storage client
- `internal/service/repository_adapter.go` — Repository adapter
- `internal/config/config.go` — Configuration loading
- `internal/repository/book.go`, `chunk.go`, `message.go`, `progress.go` — All repository implementations except user

---

*Testing analysis: 2025-07-14*
