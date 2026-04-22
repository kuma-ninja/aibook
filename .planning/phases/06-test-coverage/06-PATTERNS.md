# Phase 06: Test Coverage - Pattern Map

**Mapped:** 2025-01-27
**Files analyzed:** 16 (1 shared mock package + 15 test files)
**Analogs found:** 16 / 16

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|-------------------|------|-----------|----------------|---------------|
| `internal/testutil/mocks.go` | utility (shared mocks) | N/A | `internal/service/context_test.go` | exact |
| `internal/core/orchestrator_test.go` | test | request-response | `internal/service/antispoiler_test.go` | role-match |
| `internal/core/cmd_books_test.go` | test | request-response | `internal/service/antispoiler_test.go` | role-match |
| `internal/core/cmd_reading_test.go` | test | request-response + async | `internal/service/context_test.go` | role-match |
| `internal/core/cmd_status_test.go` | test | request-response | `internal/service/antispoiler_test.go` | role-match |
| `internal/core/sender_test.go` | test | CRUD | `internal/service/context_test.go` | role-match |
| `internal/core/query_test.go` | test | request-response | `internal/service/antispoiler_test.go` | exact |
| `internal/service/bookmanager_test.go` | test | CRUD + file-I/O | `internal/service/context_test.go` | role-match |
| `internal/service/ollama_test.go` | test | request-response (HTTP) | `internal/service/antispoiler_test.go` | partial (httptest is new) |
| `internal/service/azure_openai_test.go` | test | request-response (HTTP) | `internal/service/ollama_test.go` | exact (same pattern) |
| `internal/repository/book_test.go` | test | CRUD (DB) | `internal/repository/user_test.go` | exact |
| `internal/repository/chunk_test.go` | test | CRUD (DB) | `internal/repository/user_test.go` | exact |
| `internal/repository/message_test.go` | test | CRUD (DB) | `internal/repository/user_test.go` | exact |
| `internal/repository/progress_test.go` | test | CRUD (DB) | `internal/repository/user_test.go` | exact |
| `internal/repository/test_helper.go` | utility (modify) | DB setup | self (already exists) | exact |

---

## Pattern Assignments

### `internal/testutil/mocks.go` (shared mock package — NEW)

**Analog:** `internal/service/context_test.go` (lines 15-67) + `internal/service/antispoiler_test.go` (lines 12-58) + `internal/adapters/messaging_test.go` (lines 12-50)

This file consolidates the hand-rolled mock structs currently duplicated per test file. It must be a **non-test Go file** (no `_test.go` suffix) in its own package so all test files across packages can import it.

**Package & imports pattern:**
```go
package testutil

import (
	"context"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/kuma-ninja/aibook/internal/service"
)
```

**Mock struct pattern** (from `context_test.go` lines 15-41 — hand-rolled, field-based return values):
```go
// MockProgressRepoForContext for testing the new ContextBuilder
type MockProgressRepoForContext struct {
	progress *repository.ReadingProgress
	err      error
}

func (m *MockProgressRepoForContext) Create(ctx context.Context, progress *repository.ReadingProgress) error {
	return nil
}
func (m *MockProgressRepoForContext) GetByUserAndBook(ctx context.Context, userID, bookID string) (*repository.ReadingProgress, error) {
	return m.progress, m.err
}
func (m *MockProgressRepoForContext) Update(ctx context.Context, progress *repository.ReadingProgress) error {
	return nil
}
// ... all interface methods stubbed
```

**Required mock structs to create (all interfaces from `repository/repository.go` and `service/service.go` and `adapters/messaging.go`):**

1. **`MockMessagingClient`** — implements `adapters.MessagingClient` (from `messaging_test.go` lines 13-50)
   - Fields: `SentMessages []adapters.OutgoingMessage`, `TypingSent []string`, `Platform adapters.Platform`, `ConnectErr error`, `SendErr error`
   - Must capture calls for assertion (record `SentMessages`, `TypingSent` calls)

2. **`MockUserRepo`** — implements `repository.UserRepository`
   - Fields: `Users map[string]*repository.User`, `GetByChatIDErr error`, `CreateErr error`

3. **`MockBookRepo`** — implements `repository.BookRepository`
   - Fields: `Books map[string]*repository.Book`, `CreateErr error`, `GetByIDErr error`

4. **`MockProgressRepo`** — implements `repository.ProgressRepository`
   - Fields: `Progresses map[string]*repository.ReadingProgress`, `ActiveByUser []*repository.ReadingProgress`, `PausedByUser []*repository.ReadingProgress`, `GetErr error`, `CreateErr error`, `UpdateErr error`

5. **`MockChunkRepo`** — implements `repository.ChunkRepository`
   - Fields: `Chunks []*repository.BookChunk`, `CreateErr error`

6. **`MockMessageRepo`** — implements `repository.MessageRepository`
   - Fields: `Messages []*repository.SentMessage`, `ChunksRead []int`, `CreateErr error`

7. **`MockOllamaClient`** — implements `service.OllamaClient`
   - Fields: `Response string`, `Err error`, `Available bool`

8. **`MockContextBuilder`** — implements `service.ContextBuilder`
   - Fields: `Context string`, `Err error`

9. **`MockAntiSpoiler`** — implements `service.AntiSpoilerGuard`
   - Fields: `IsSpoiler bool`, `FilteredContext string`, `Err error`

10. **`MockPDFParser`** — implements `service.PDFParser`
    - Fields: `Chunks []service.BookChunk`, `Err error`

11. **`MockBlobStorage`** — implements `service.BlobStorage`
    - Fields: `URL string`, `Err error`

**Key pattern: interface verification** (from `messaging_test.go` line 54):
```go
var _ adapters.MessagingClient = (*MockMessagingClient)(nil)
```
Include this compile-time check for every mock struct.

---

### `internal/core/orchestrator_test.go` (controller, request-response)

**Analog:** `internal/service/antispoiler_test.go` + `internal/adapters/messaging_test.go`

**Imports pattern:**
```go
package core

import (
	"context"
	"testing"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/kuma-ninja/aibook/internal/service"
	"github.com/kuma-ninja/aibook/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)
```

**Same-package testing:** Uses `package core` (not `package core_test`) to access unexported methods like `handleMessage`, `handleCommand`, `getOrCreateUser`, `sendMessage`, `sendError`.

**Constructor + test helper pattern** (derived from how `orchestrator.go` lines 27-45 builds the struct):
```go
func newTestOrchestrator(t *testing.T) (*BotOrchestrator, *testutil.MockMessagingClient, *testutil.MockUserRepo, *testutil.MockBookRepo, *testutil.MockProgressRepo) {
	mc := &testutil.MockMessagingClient{Platform: adapters.PlatformDiscord}
	ur := &testutil.MockUserRepo{Users: map[string]*repository.User{}}
	br := &testutil.MockBookRepo{Books: map[string]*repository.Book{}}
	pr := &testutil.MockProgressRepo{Progresses: map[string]*repository.ReadingProgress{}}
	// QueryHandler and BookSender also need mocks injected into them
	qh := NewQueryHandler(/* mock ollama, context, antispoiler */)
	bs := NewBookSender(mc, br, pr, &testutil.MockMessageRepo{})
	bm := service.NewBookManager(/* mock pdf, br, chunk, blob, dir */)

	orch := NewBotOrchestrator(mc, ur, br, pr, qh, bs, bm)
	return orch, mc, ur, br, pr
}
```

**Key functions to test from `orchestrator.go`:**

| Function (line) | Test Cases |
|-----------------|------------|
| `handleMessage` (71-105) | routes commands, routes questions, handles file uploads, recovers from panics, calls getOrCreateUser |
| `handleCommand` (130-160) | routes `help`, `books`, `start`, `pause`, `resume`, `status`, `next`, `speed`, unknown command |
| `getOrCreateUser` (108-127) | existing user returned, new user created, create error propagated |
| `sendMessage` (163-172) | sends outgoing message via client |

**Table-driven test pattern** (from `antispoiler_test.go` lines 74-112):
```go
func TestHandleCommand_Routing(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		wantSent string // substring expected in sent message
	}{
		{name: "help command", text: "!help", wantSent: "AIBook Bot Commands"},
		{name: "unknown command", text: "!foobar", wantSent: "Unknown command"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orch, mc, _, _, _ := newTestOrchestrator(t)
			// ... invoke handleCommand, assert mc.SentMessages contains tt.wantSent
		})
	}
}
```

---

### `internal/core/cmd_books_test.go` (controller, request-response)

**Analog:** `internal/service/antispoiler_test.go`

**Same-package:** `package core`

**Key functions to test from `cmd_books.go`:**

| Function (line) | Test Cases |
|-----------------|------------|
| `sanitizeTitle` (37-56) | strips control chars, truncates, escapes markdown, preserves emoji |
| `handleFileUpload` (59-118) | blocked host, content-length over limit, successful upload |
| `cmdHelp` (120-140) | sends help text |
| `cmdListBooks` (142-164) | no books, multiple books listed |

**`sanitizeTitle` is a pure function — ideal for table-driven tests:**
```go
func TestSanitizeTitle(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		maxLen int
		want   string
	}{
		{name: "basic title", input: "My Book", maxLen: 200, want: "My Book"},
		{name: "markdown escaped", input: "Hello *world*", maxLen: 200, want: "Hello \\*world\\*"},
		{name: "truncated", input: "A very long title", maxLen: 5, want: "A ver"},
		{name: "control chars stripped", input: "Hello\x00World", maxLen: 200, want: "HelloWorld"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizeTitle(tt.input, tt.maxLen)
			assert.Equal(t, tt.want, got)
		})
	}
}
```

**File upload SSRF test pattern** (validating `allowedUploadHosts` at line 20-23):
```go
func TestHandleFileUpload_BlockedHost(t *testing.T) {
	orch, mc, _, _, _ := newTestOrchestrator(t)
	user := &repository.User{ID: "u1", ChatID: "chat1"}
	msg := adapters.IncomingMessage{
		ChatID: "chat1",
		FileUpload: &adapters.FileUpload{
			Filename: "book.pdf",
			URL:      "https://evil.com/book.pdf",
			Size:     1000,
		},
	}
	orch.handleFileUpload(context.Background(), user, msg)
	// Assert mc.SentMessages contains "blocked" error
}
```

---

### `internal/core/cmd_reading_test.go` (controller, request-response + async goroutine)

**Analog:** `internal/service/context_test.go` (multi-step test setup with mock data)

**Same-package:** `package core`

**Key functions to test from `cmd_reading.go`:**

| Function (line) | Test Cases |
|-----------------|------------|
| `cmdStartReading` (14-100) | no book-id arg, book not found, new reading session, resume paused book, already active book, autopause notification |
| `cmdNextChunk` (102-213) | no active reading, book finished, single chunk sent, multi-chunk with speed>1 (goroutine) |
| `sendChunkProgress` (216-237) | mid-book progress, book completion |
| `cmdPauseReading` (239-271) | no active reading, successful pause |
| `cmdResumeReading` (273-339) | no paused books, one paused book auto-resumes, multiple paused books lists them |
| `cmdSetSpeed` (341-390) | no arg, invalid number, speed < 1, no active reading, successful set |

**Async goroutine testing pattern:** For `cmdNextChunk` when `ReadingSpeed > 1`, the function spawns a goroutine (lines 172-212). Test by:
```go
func TestCmdNextChunk_MultiSpeed(t *testing.T) {
	orch, mc, _, _, _ := newTestOrchestrator(t)
	// Setup: active reading with ReadingSpeed=2, CurrentChunk=0, TotalChunks=5
	// ...
	orch.cmdNextChunk(context.Background(), user, "chat1")

	// Wait for goroutine to finish (it uses time.Sleep(2s) between chunks)
	time.Sleep(3 * time.Second)

	// Assert: mc.SentMessages should contain the first chunk (sync) +
	//         background notification + second chunk + progress update
}
```

**`cmdSetSpeed` table-driven pattern:**
```go
func TestCmdSetSpeed(t *testing.T) {
	tests := []struct {
		name     string
		parts    []string
		wantSent string
	}{
		{name: "no arg", parts: []string{"speed"}, wantSent: "Usage"},
		{name: "invalid", parts: []string{"speed", "abc"}, wantSent: "Invalid speed"},
		{name: "zero", parts: []string{"speed", "0"}, wantSent: "at least 1"},
	}
	// ...
}
```

---

### `internal/core/cmd_status_test.go` (controller, request-response)

**Analog:** `internal/service/antispoiler_test.go`

**Same-package:** `package core`

**Key functions to test from `cmd_status.go`:**

| Function (line) | Test Cases |
|-----------------|------------|
| `handleQuestion` (14-54) | active reading with book context, no active reading (general AI), AI error with book context, AI error general |
| `cmdStatus` (56-98) | no active sessions, single active session, multiple sessions with mixed paused/active |

**`cmdStatus` test pattern:**
```go
func TestCmdStatus_ActiveReading(t *testing.T) {
	orch, mc, _, _, pr := newTestOrchestrator(t)
	user := &repository.User{ID: "u1"}
	pr.ActiveByUser = []*repository.ReadingProgress{
		{BookID: "b1", CurrentChunk: 5, ReadingSpeed: 1, IsPaused: false},
	}
	// Also setup bookManager mock to return Book{Title:"Test", TotalChunks:10}

	orch.cmdStatus(context.Background(), user, "chat1")

	require.Len(t, mc.SentMessages, 1)
	assert.Contains(t, mc.SentMessages[0].Text, "50%")
}
```

---

### `internal/core/sender_test.go` (service, CRUD)

**Analog:** `internal/service/context_test.go` (lines 70-216 — service with injected mock repos)

**Same-package:** `package core`

**Key functions to test from `sender.go`:**

| Function (line) | Test Cases |
|-----------------|------------|
| `NewBookSender` (21-33) | constructor returns non-nil |
| `SendNextChunk` (36-73) | happy path (send + record + update), send error, message record failure (non-fatal), progress get error, progress update error |
| `StartReading` (76-97) | happy path, already exists error |
| `PauseReading` (100-113) | happy path, session not found |
| `ResumeReading` (116-129) | happy path, session not found |
| `SetReadingSpeed` (132-149) | happy path, speed < 1, session not found |
| `PauseAllUserReadingsExcept` (152-177) | no active readings, pauses others keeps target, update failure logged |

**Test construction pattern:**
```go
func newTestSender(t *testing.T) (*BookSender, *testutil.MockMessagingClient, *testutil.MockBookRepo, *testutil.MockProgressRepo, *testutil.MockMessageRepo) {
	mc := &testutil.MockMessagingClient{Platform: adapters.PlatformDiscord}
	br := &testutil.MockBookRepo{Books: map[string]*repository.Book{}}
	pr := &testutil.MockProgressRepo{Progresses: map[string]*repository.ReadingProgress{}}
	mr := &testutil.MockMessageRepo{}
	sender := NewBookSender(mc, br, pr, mr)
	return sender, mc, br, pr, mr
}
```

**Error path test pattern** (from `context_test.go` lines 78-91):
```go
func TestSendNextChunk_SendError(t *testing.T) {
	sender, mc, _, _, _ := newTestSender(t)
	mc.SendErr = fmt.Errorf("connection lost")

	err := sender.SendNextChunk(context.Background(), "u1", "b1", "chat1", "text", 0)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to send message")
}
```

---

### `internal/core/query_test.go` (service, request-response)

**Analog:** `internal/service/antispoiler_test.go` (exact — same pattern of mock interfaces + table-driven)

**Same-package:** `package core`

**Key functions to test from `query.go`:**

| Function (line) | Test Cases |
|-----------------|------------|
| `NewQueryHandler` (20-29) | constructor returns non-nil |
| `HandleQuery` (33-95) | happy path, empty context ("haven't started reading"), spoiler detected (returns random anti-spoiler response), context build error, AI error |
| `HandleQueryGeneral` (97-107) | happy path, AI error |

**Test pattern** (mirrors `antispoiler_test.go` structure):
```go
func TestHandleQuery_Spoiler(t *testing.T) {
	mockOllama := &testutil.MockOllamaClient{Response: "some answer"}
	mockCtxBuilder := &testutil.MockContextBuilder{Context: "chapter 1 text"}
	mockAntiSpoiler := &testutil.MockAntiSpoiler{IsSpoiler: true}
	qh := NewQueryHandler(mockOllama, mockCtxBuilder, mockAntiSpoiler)

	response, err := qh.HandleQuery(context.Background(), "u1", "b1", "What happens at the end?")
	require.NoError(t, err)
	// Response should be one of the anti-spoiler canned responses
	assert.Contains(t, []string{
		"I can't answer that",
		"No spoilers!",
		"I don't know, I didn't get there yet!",
		"That sounds like it might be ahead",
	}, response) // or use a looser check
}
```

---

### `internal/service/bookmanager_test.go` (service, CRUD + file-I/O)

**Analog:** `internal/service/context_test.go` (service test with mock repos)

**Same-package:** `package service` (to access unexported `processBook`)

**Imports pattern:**
```go
package service

import (
	"context"
	"testing"

	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)
```

**Note:** BookManager tests need **local mocks in the test file** (same package) rather than `testutil` mocks, because the `service` package interfaces (`PDFParser`, `BlobStorage`) are defined in `service.go` and the mock needs to be in the same package. Alternatively, `testutil` can import `service` and export mocks — but that creates a dependency from testutil → service. **Recommended:** Define `PDFParser`/`BlobStorage` mocks locally in `bookmanager_test.go` (following `antispoiler_test.go` pattern) and use `testutil` for repository mocks.

**Mock pattern for PDFParser** (hand-rolled, from `antispoiler_test.go` style):
```go
type MockPDFParser struct {
	chunks []BookChunk
	err    error
}

func (m *MockPDFParser) ParsePDF(ctx context.Context, pdfPath string, chunkSize int) ([]BookChunk, error) {
	return m.chunks, m.err
}
```

**Mock pattern for BookRepo** (needed in same package):
```go
type MockBookRepoForBM struct {
	books     map[string]*repository.Book
	createErr error
}

func (m *MockBookRepoForBM) Create(ctx context.Context, book *repository.Book) error {
	if m.createErr != nil {
		return m.createErr
	}
	if book.ID == "" {
		book.ID = "test-book-id"
	}
	m.books[book.ID] = book
	return nil
}
// ... implement all BookRepository interface methods
```

**Key functions to test from `bookmanager.go`:**

| Function (line) | Test Cases |
|-----------------|------------|
| `NewBookManager` (25-39) | constructor |
| `GetBook` (121-123) | delegates to repo |
| `ListBooks` (126-128) | delegates to repo |
| `DeleteBook` (131-133) | delegates to repo |
| `GetChunk` (136-153) | happy path, book not found, chunk not found |
| `processBook` (72-118) | happy path (parse + store), empty PDF error, blob upload (with and without storage), chunk store error |
| `LoadBookFromReader` (54-69) | happy path via temp file |

---

### `internal/service/ollama_test.go` (service, HTTP client — httptest)

**Analog:** No existing httptest pattern in codebase. Uses Go stdlib `net/http/httptest` per D-05.

**Same-package:** `package service`

**Imports pattern:**
```go
package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)
```

**httptest server pattern** (new to codebase — canonical Go pattern):
```go
func TestOllamaChat_HappyPath(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		assert.Equal(t, "/api/chat", r.URL.Path)
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		// Decode and verify request body
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		assert.Equal(t, "test-model", body["model"])
		assert.Equal(t, false, body["stream"])

		// Return mock response
		resp := map[string]interface{}{
			"message": map[string]string{
				"content": "Hello from AI!",
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewOllamaClient(server.URL, "test-model")
	result, err := client.Generate(context.Background(), "system prompt", "user question")
	require.NoError(t, err)
	assert.Equal(t, "Hello from AI!", result)
}
```

**Error response test:**
```go
func TestOllamaChat_ErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("model not found"))
	}))
	defer server.Close()

	client := NewOllamaClient(server.URL, "test-model")
	_, err := client.Chat(context.Background(), []ChatMessage{{Role: "user", Content: "hi"}})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "status 500")
}
```

**Key functions to test from `ollama.go`:**

| Function (line) | Test Cases |
|-----------------|------------|
| `NewOllamaClient` (21-29) | constructor sets host, model, timeout |
| `Generate` (32-39) | builds system+user messages, delegates to Chat |
| `Chat` (42-93) | happy path, non-200 status, malformed JSON response |
| `IsAvailable` (96-110) | server up (200), server down (error), non-200 status |

---

### `internal/service/azure_openai_test.go` (service, HTTP client — httptest)

**Analog:** `internal/service/ollama_test.go` (identical httptest pattern)

**Same-package:** `package service`

**httptest pattern — Azure-specific details** (from `azure_openai.go` lines 64-73):
```go
func TestAzureOpenAIChat_HappyPath(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify Azure-specific URL format
		assert.Contains(t, r.URL.Path, "/openai/deployments/test-deploy/chat/completions")
		assert.Equal(t, "test-key", r.Header.Get("api-key"))
		assert.Equal(t, "2024-02-01", r.URL.Query().Get("api-version"))

		resp := map[string]interface{}{
			"choices": []map[string]interface{}{
				{"message": map[string]string{"content": "Azure says hello"}},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewAzureOpenAIClient(server.URL, "test-key", "test-deploy", "2024-02-01")
	result, err := client.Generate(context.Background(), "system", "user")
	require.NoError(t, err)
	assert.Equal(t, "Azure says hello", result)
}
```

**Key functions to test from `azure_openai.go`:**

| Function (line) | Test Cases |
|-----------------|------------|
| `NewAzureOpenAIClient` (24-34) | constructor trims trailing slash from endpoint |
| `Generate` (37-43) | builds messages, delegates to Chat |
| `Chat` (46-103) | happy path, non-200 status, empty choices array, malformed JSON |
| `IsAvailable` (106-122) | reachable, unreachable, sends api-key header |

---

### `internal/repository/book_test.go` (repository, CRUD — DB)

**Analog:** `internal/repository/user_test.go` (exact match)

**Imports pattern** (from `user_test.go` lines 1-9):
```go
package repository

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)
```

**DB setup pattern** (from `user_test.go` lines 11-17, using `test_helper.go`):
```go
func setupBookTestDB(t *testing.T) *PostgresBookRepository {
	db, err := setupInMemoryDB()
	require.NoError(t, err)
	return NewBookRepository(db)
}
```

**CRUD test pattern** (from `user_test.go` lines 19-117):
```go
func TestBookRepository_Create(t *testing.T) {
	repo := setupBookTestDB(t)
	ctx := context.Background()

	book := &Book{
		Title:       "Test Book",
		Author:      "Test Author",
		BlobURL:     "https://example.com/book.pdf",
		TotalChunks: 10,
	}

	err := repo.Create(ctx, book)
	require.NoError(t, err)
	assert.NotEmpty(t, book.ID)
	assert.NotZero(t, book.CreatedAt)
}

func TestBookRepository_GetByID(t *testing.T) {
	repo := setupBookTestDB(t)
	ctx := context.Background()

	book := &Book{Title: "Test", Author: "Auth", TotalChunks: 5}
	err := repo.Create(ctx, book)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, book.ID)
	require.NoError(t, err)
	assert.Equal(t, book.Title, retrieved.Title)
}
```

**Test functions:** Create, GetByID (found + not found), List (empty + multiple), Update, Delete (found + not found)

---

### `internal/repository/chunk_test.go` (repository, CRUD — DB)

**Analog:** `internal/repository/user_test.go`

**Setup pattern** (needs book FK first):
```go
func setupChunkTestDB(t *testing.T) (*PostgresChunkRepository, *PostgresBookRepository) {
	db, err := setupInMemoryDB()
	require.NoError(t, err)
	return NewChunkRepository(db), NewBookRepository(db)
}

func createTestBook(t *testing.T, bookRepo *PostgresBookRepository) *Book {
	book := &Book{Title: "Test", Author: "Author", TotalChunks: 3}
	require.NoError(t, bookRepo.Create(context.Background(), book))
	return book
}
```

**Test functions:** CreateBatch (happy path + ON CONFLICT), GetByBookAndNumber (found + not found), GetByBookAndNumbers (multiple + empty), CountByBook

---

### `internal/repository/message_test.go` (repository, CRUD — DB)

**Analog:** `internal/repository/user_test.go`

**Setup pattern** (needs user + book FKs):
```go
func setupMessageTestDB(t *testing.T) (*PostgresMessageRepository, *PostgresUserRepository, *PostgresBookRepository) {
	db, err := setupInMemoryDB()
	require.NoError(t, err)
	return NewMessageRepository(db), NewUserRepository(db), NewBookRepository(db)
}
```

**Test functions:** Create, GetByUserAndBook (with limit, ordering), GetChunksReadByUser (distinct, ordered)

---

### `internal/repository/progress_test.go` (repository, CRUD — DB)

**Analog:** `internal/repository/user_test.go`

**Setup pattern** (needs user + book FKs):
```go
func setupProgressTestDB(t *testing.T) (*PostgresProgressRepository, *PostgresUserRepository, *PostgresBookRepository) {
	db, err := setupInMemoryDB()
	require.NoError(t, err)
	return NewProgressRepository(db), NewUserRepository(db), NewBookRepository(db)
}
```

**Test functions:** Create, GetByUserAndBook (found + not found), Update (including NullTime fields), GetActiveReadings, GetActiveReadingsByUser, GetPausedReadingsByUser, Delete

---

### `internal/repository/test_helper.go` (MODIFY — add cleanup)

**Current state:** `test_helper.go` (lines 1-85) creates tables with `CREATE TABLE IF NOT EXISTS`. This works for single-repo test files but will cause FK constraint issues when multiple repos write to the same DB in one test.

**Recommended addition — cleanup function:**
```go
// cleanupTestDB truncates all tables in reverse-FK order for test isolation.
func cleanupTestDB(db *sql.DB) error {
	tables := []string{"sent_messages", "reading_progress", "book_chunks", "books", "users"}
	for _, table := range tables {
		if _, err := db.Exec("DELETE FROM " + table); err != nil {
			return err
		}
	}
	return nil
}
```

Test files needing FK data (chunk, message, progress) should call `cleanupTestDB` in setup to ensure test isolation.

---

## Shared Patterns

### Hand-Rolled Mock Pattern (D-01)
**Source:** `internal/service/context_test.go` lines 15-68, `internal/service/antispoiler_test.go` lines 12-58
**Apply to:** All `core/*_test.go` files, `service/bookmanager_test.go`

Pattern:
1. Define struct with fields for configurable return values
2. Implement all interface methods — methods under test use fields, others return zero values
3. Keep mocks minimal — no call tracking unless tests need to verify calls were made
4. For mocks that need call tracking (e.g., `MockMessagingClient.SentMessages`), append to slices

```go
type MockFoo struct {
	ReturnValue string
	ReturnErr   error
}

func (m *MockFoo) DoThing(ctx context.Context) (string, error) {
	return m.ReturnValue, m.ReturnErr
}
```

### Table-Driven Tests
**Source:** `internal/service/antispoiler_test.go` lines 68-112
**Apply to:** All test files

Pattern:
```go
tests := []struct {
	name     string
	// inputs
	// expected outputs
}{
	{name: "case 1", ...},
	{name: "case 2", ...},
}

for _, tt := range tests {
	t.Run(tt.name, func(t *testing.T) {
		// test body
	})
}
```

### Assertion Library
**Source:** All existing test files
**Apply to:** All new test files

- Use `github.com/stretchr/testify/assert` for non-fatal assertions
- Use `github.com/stretchr/testify/require` for fatal assertions (setup steps that must succeed)
- Pattern: `require.NoError(t, err)` for setup, `assert.Equal/Contains/Error` for assertions

### Context Pattern
**Source:** All existing test files
**Apply to:** All new test files

Every test creates a fresh context:
```go
ctx := context.Background()
```

### httptest Pattern (NEW — D-05)
**Source:** N/A (new to codebase)
**Apply to:** `service/ollama_test.go`, `service/azure_openai_test.go`

Pattern:
1. Create `httptest.NewServer` with handler that validates request and returns canned JSON
2. Use `server.URL` as the host/endpoint when constructing the client
3. `defer server.Close()` immediately after creation
4. Verify request method, path, headers, and body in the handler
5. Test error cases by returning non-200 status codes or malformed JSON

---

## No Analog Found

| File | Role | Data Flow | Reason |
|------|------|-----------|--------|
| `internal/service/ollama_test.go` | test | HTTP client | No `httptest` pattern exists in codebase — use Go stdlib `net/http/httptest` (documented above) |
| `internal/service/azure_openai_test.go` | test | HTTP client | Same as above — follows identical `httptest` pattern |
| `internal/testutil/mocks.go` | utility | N/A | No shared test utility package exists yet — create based on patterns extracted from duplicated mocks in existing test files |

---

## Metadata

**Analog search scope:** `internal/` (adapters, core, service, repository)
**Files scanned:** 31 source files + 8 existing test files
**Pattern extraction date:** 2025-01-27
**Key interfaces mocked:** `MessagingClient`, `UserRepository`, `BookRepository`, `ProgressRepository`, `ChunkRepository`, `MessageRepository`, `OllamaClient`, `ContextBuilder`, `AntiSpoilerGuard`, `PDFParser`, `BlobStorage`
