---
phase: v1.1-housekeeping-all-phases
verified: 2026-04-22T10:00:00Z
status: passed
score: 23/24 must-haves verified
overrides_applied: 0
gaps:
  - truth: "sent_messages table has a cleanup mechanism (periodic purge or schema change to store only chunk numbers)"
    status: partial
    reason: "Context builder fully decoupled from sent_messages (reads book_chunks via progress instead). However, no periodic purge or schema change to remove message_text column was implemented. The table still stores full text and grows unboundedly."
    artifacts:
      - path: "internal/repository/message.go"
        issue: "SentMessage struct still includes MessageText field; no Delete/Purge method exists on MessageRepository"
      - path: "internal/repository/repository.go"
        issue: "MessageRepository interface has no cleanup/purge method"
    missing:
      - "Add a PurgeOlderThan(ctx, duration) method to MessageRepository, OR drop the message_text column since only chunk_number is needed"
      - "Alternatively, add a periodic goroutine that purges old sent_messages rows"
human_verification:
  - test: "Run repository tests against a live PostgreSQL instance"
    expected: "All 32 repository tests pass (book 7, chunk 7, message 5, progress 8, user 5)"
    why_human: "Repository tests require a running PostgreSQL database (TEST_DATABASE_URL) and will t.Skip without one"
---

# Milestone v1.1 Housekeeping — Full Verification Report

**Milestone Goal:** Address all concerns from the July 2025 CONCERNS.md audit
**Verified:** 2026-04-22T10:00:00Z
**Status:** GAPS_FOUND (1 gap in Phase 5)
**Score:** 23/24 truths verified across 6 phases

## Phase 1: Immediate Fixes

**Phase Goal:** Critical security gaps closed and dormant bugs fixed
**Requirements:** SEC-01, BUG-01, BUG-02, BUG-04, SEC-04

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | SSH key patterns in `.gitignore`, git status clean | ✓ VERIFIED | `.gitignore:16-18` has `*.key`, `*.pem`, `*.pub`; `git check-ignore` confirms both SSH key files matched |
| 2 | Telegram adapter returns errors on bad chat ID | ✓ VERIFIED | `telegram.go:87-89` (SendMessage) and `telegram.go:211-213` (SendTyping) both return `fmt.Errorf("failed to parse chat ID %q: %w"...)` after ParseInt |
| 3 | Anti-spoiler responses vary (randomized) | ✓ VERIFIED | `query.go:57` uses `responses[rand.Intn(len(responses))]` with 4 response variants; `math/rand` imported |
| 4 | Zero-division guarded for TotalChunks=0 | ✓ VERIFIED | Guards in `cmd_reading.go:47,224,310,330` and `cmd_status.go:81` — all use `if book.TotalChunks > 0` pattern |
| 5 | AI prompt injection documented as accepted risk | ✓ VERIFIED | `query.go:60-71` contains `SECURITY: Prompt injection risk — ACCEPTED.` with 3-point rationale |

**Score:** 5/5

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|------------|-------------|--------|----------|
| SEC-01 | 01-01 | SSH key patterns in .gitignore | ✓ SATISFIED | `.gitignore:16-18` |
| BUG-01 | 01-01 | Telegram ParseInt error handling | ✓ SATISFIED | `telegram.go:87-89, 211-213` |
| BUG-02 | 01-02 | Spoiler response randomized | ✓ SATISFIED | `query.go:57` rand.Intn |
| BUG-04 | 01-02 | Division by zero guarded | ✓ SATISFIED | 5 guard sites across cmd_reading, cmd_status |
| SEC-04 | 01-02 | Prompt injection documented | ✓ SATISFIED | `query.go:60-71` |

---

## Phase 2: Tech Debt Cleanup

**Phase Goal:** Stale SQLite naming artifacts, outdated docs, and duplicate types eliminated
**Requirements:** DEBT-01, DEBT-02, DEBT-03, DEBT-04, DEBT-06, STAB-03

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | All repos use `Postgres*` prefix, no `SQLite*` refs | ✓ VERIFIED | `grep -rn "SQLite" --include="*.go" internal/` → 0 hits. All 5 repo files use `PostgresXXXRepository` |
| 2 | `.env.example` has `DATABASE_URL` with PostgreSQL format | ✓ VERIFIED | `DATABASE_URL=postgres://aibook:aibook@localhost:5432/aibook?sslmode=disable`; 16 total env vars |
| 3 | `PROJECT_CONTEXT.md` describes PostgreSQL | ✓ VERIFIED | `PostgreSQL 16` present; zero SQLite references; Azure OpenAI documented |
| 4 | Service layer uses `repository.SentMessage` directly | ✓ VERIFIED | No `service.SentMessage` type; no `repository_adapter.go`; no `MessageRepoAdapter` anywhere |
| 5 | Anti-spoiler limitations + migration docs in code | ✓ VERIFIED | `antispoiler.go:60` has `LIMITATIONS (DEBT-06)`; `db.go:45` has `LIMITATIONS (STAB-03)` with SAFE/UNSAFE sections |

**Score:** 5/5

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|------------|-------------|--------|----------|
| DEBT-01 | 02-01 | Repository structs renamed SQLite→Postgres | ✓ SATISFIED | Zero SQLite refs in Go code |
| DEBT-02 | 02-03 | .env.example updated | ✓ SATISFIED | 16 vars, PostgreSQL URL |
| DEBT-03 | 02-03 | PROJECT_CONTEXT.md accurate | ✓ SATISFIED | PostgreSQL 16, /api/chat |
| DEBT-04 | 02-02 | Duplicate SentMessage eliminated | ✓ SATISFIED | No service-layer type or adapter |
| DEBT-06 | 02-02 | Anti-spoiler limitations documented | ✓ SATISFIED | LIMITATIONS (DEBT-06) block |
| STAB-03 | 02-01 | Migration system documented | ✓ SATISFIED | LIMITATIONS (STAB-03) in db.go |

---

## Phase 3: Security Hardening & Spoiler Fix

**Phase Goal:** File uploads validated, user input sanitized, spoiler filtering fixed
**Requirements:** SEC-02, SEC-03, DEBT-05

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | URL allowlist, size limit, timeout on uploads | ✓ VERIFIED | `cmd_books.go:20-23` allowedUploadHosts (discord CDN, telegram API); `cmd_books.go:79` maxFileSize 50MB; `cmd_books.go:80` context.WithTimeout 30s; `cmd_books.go:83` http.NewRequestWithContext |
| 2 | Title truncation, control char stripping, markdown escape | ✓ VERIFIED | `sanitizeTitle` in `cmd_books.go:37-56`: strips control chars via `unicode.IsControl`, truncates to maxLen runes, escapes markdown via `markdownEscaper` replacer |
| 3 | FilterContext returns only chunks user has read | ✓ VERIFIED | `antispoiler.go:27-56` calls `messageRepo.GetChunksReadByUser` then `chunkRepo.GetByBookAndNumbers` — returns only read chunk text |

**Score:** 3/3

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `cmd_books.go:handleFileUpload` | `allowedUploadHosts` | `parsedURL.Hostname()` check | ✓ WIRED | Line 69: `if !allowedUploadHosts[parsedURL.Hostname()]` |
| `cmd_books.go:handleFileUpload` | `sanitizeTitle` | Called at line 105 | ✓ WIRED | `sanitizeTitle(title, 200)` |
| `antispoiler.go:FilterContext` | `messageRepo.GetChunksReadByUser` | Direct call at line 29 | ✓ WIRED | Returns chunk numbers, fed to `chunkRepo.GetByBookAndNumbers` |
| `antispoiler.go:FilterContext` | `chunkRepo.GetByBookAndNumbers` | Called at line 39 | ✓ WIRED | Fetches actual chunk text for read chunks |

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|------------|-------------|--------|----------|
| SEC-02 | 03-01 | File upload URL validation | ✓ SATISFIED | Allowlist, size limit, timeout in cmd_books.go |
| SEC-03 | 03-01 | Book title sanitization | ✓ SATISFIED | sanitizeTitle function |
| DEBT-05 | 03-02 | FilterContext chunk-based | ✓ SATISFIED | Uses GetChunksReadByUser + GetByBookAndNumbers |

---

## Phase 4: Orchestrator Refactor

**Phase Goal:** Monolith broken into command files with crash protection and per-user queries
**Requirements:** STAB-01, STAB-02, BUG-03

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | Command handlers in separate files, routing in orchestrator.go | ✓ VERIFIED | `cmd_books.go` (165 lines), `cmd_reading.go` (391 lines), `cmd_status.go` (98 lines) exist; `orchestrator.go:140-159` has switch routing |
| 2 | recover() wraps all handlers | ✓ VERIFIED | `orchestrator.go:74-79`: defer recover in handleMessage; `cmd_reading.go:173-177`: defer recover in background goroutine |
| 3 | GetActiveReadingsByUser replaced GetActiveReadings | ✓ VERIFIED | 6 call sites in core all use `GetActiveReadingsByUser(ctx, user.ID)`; zero calls to old `GetActiveReadings()` in core/, service/, cmd/ |

**Score:** 3/3

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `orchestrator.go:handleCommand` | `cmd_books.go`, `cmd_reading.go`, `cmd_status.go` | switch/case routing | ✓ WIRED | help→cmdHelp, books→cmdListBooks, start→cmdStartReading, etc. |
| `orchestrator.go:handleMessage` | `recover()` | defer func at entry | ✓ WIRED | Line 74: `defer func() { if r := recover() ... }` |
| core/ call sites | `GetActiveReadingsByUser` | Direct method calls | ✓ WIRED | 6 sites: cmd_reading.go:104,241,360; cmd_status.go:18,59; sender.go:154 |

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|------------|-------------|--------|----------|
| STAB-01 | 04-01 | Orchestrator split into cmd files | ✓ SATISFIED | 3 cmd files with routing in orchestrator.go |
| STAB-02 | 04-01 | Panic recovery wrapping | ✓ SATISFIED | recover() in handleMessage + goroutine |
| BUG-03 | 04-01 | GetActiveReadingsByUser replaces GetActiveReadings | ✓ SATISFIED | All 6 core call sites use ByUser variant |

**Note:** `GetActiveReadings()` (no user param) still exists in the `ProgressRepository` interface and implementation. This is dead code in production — no core, service, or cmd code calls it. It remains only because mock implementations satisfy the interface. Consider removing in a future cleanup.

---

## Phase 5: Performance

**Phase Goal:** AI context building, chunk delivery, and message storage optimized
**Requirements:** PERF-01, PERF-02, PERF-03

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | Sliding window context builder (last N chunks, not 1000 messages) | ✓ VERIFIED | `context.go:24` constructor takes `windowSize`; lines 51-58 compute sliding window from `progress.CurrentChunk - windowSize` to `progress.CurrentChunk`; reads from `chunkRepo.GetByBookAndNumbers` |
| 2 | Multi-chunk delivery in background goroutine | ✓ VERIFIED | `cmd_reading.go:172` launches `go func()` for remaining chunks; first chunk sent synchronously; `time.Sleep(2s)` is inside goroutine (line 193), not blocking handler; goroutine has own `recover()` (line 175) |
| 3 | sent_messages cleanup mechanism | ✗ FAILED | Context builder decoupled (uses progress+chunks, not sent_messages). But NO periodic purge and NO schema change. `SentMessage` still stores full `MessageText`. `MessageRepository` has no Delete/Purge method. Table grows unboundedly. |

**Score:** 2/3

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `context.go:BuildContext` | `progressRepo.GetByUserAndBook` | Direct call at line 40 | ✓ WIRED | Gets current reading position |
| `context.go:BuildContext` | `chunkRepo.GetByBookAndNumbers` | Direct call at line 61 | ✓ WIRED | Fetches chunk content for sliding window |
| `cmd/bot/main.go` | `service.NewContextBuilder` | Constructor wiring at line 77 | ✓ WIRED | `NewContextBuilder(progressRepo, chunkRepo, cfg.ContextWindowChunks)` |
| `cmd_reading.go:cmdNextChunk` | background goroutine | `go func()` at line 172 | ✓ WIRED | Goroutine sends remaining chunks with timer |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|--------------|--------|--------------------|--------|
| `context.go` | `chunks` | `chunkRepo.GetByBookAndNumbers` | Yes — PostgreSQL query with `WHERE book_id = $1 AND chunk_number IN (...)` | ✓ FLOWING |
| `context.go` | `progress` | `progressRepo.GetByUserAndBook` | Yes — PostgreSQL query with `WHERE user_id = $1 AND book_id = $2` | ✓ FLOWING |

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|------------|-------------|--------|----------|
| PERF-01 | 05-01 | Sliding window context builder | ✓ SATISFIED | context.go uses progressRepo + chunkRepo with configurable windowSize |
| PERF-02 | 05-02 | Background goroutine for multi-chunk delivery | ✓ SATISFIED | go func() in cmd_reading.go with timer |
| PERF-03 | 05-01 | sent_messages cleanup mechanism | ✗ BLOCKED | Decoupled from context builder, but no purge method or schema change |

---

## Phase 6: Test Coverage

**Phase Goal:** Core business logic and data layer covered by automated unit tests
**Requirements:** TEST-01, TEST-02, TEST-03, TEST-04, TEST-05, TEST-06, TEST-07

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | Orchestrator routing + handler tests | ✓ VERIFIED | `orchestrator_test.go` (7 tests), `cmd_books_test.go` (5), `cmd_reading_test.go` (15), `cmd_status_test.go` (6) — 33 tests covering routing, user creation, all commands |
| 2 | Sender + query handler tests with mocks | ✓ VERIFIED | `sender_test.go` (12 tests), `query_test.go` (7 tests) — mock repos/AI clients; covers happy path, errors, edge cases |
| 3 | BookManager pipeline tests | ✓ VERIFIED | `bookmanager_test.go` (10 tests) — processBook happy path, empty PDF, with/without blob storage, errors, GetChunk, ListBooks, DeleteBook |
| 4 | Ollama + Azure OpenAI httptest tests | ✓ VERIFIED | `ollama_test.go` (7 tests, 7 httptest usages), `azure_openai_test.go` (8 tests, 7 httptest usages) — happy path, error status, malformed JSON, availability |
| 5 | Repository tests (PostgreSQL-backed) | ✓ VERIFIED | `book_test.go` (7), `chunk_test.go` (7), `message_test.go` (5), `progress_test.go` (8), `user_test.go` (5) — all use `setupTestDatabase(t)` connecting to PostgreSQL; graceful `t.Skip` if DB unavailable |

**Score:** 5/5

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `internal/testutil/mocks.go` | Shared mock package for all repo + adapter interfaces | ✓ VERIFIED | 365 lines; compile-time interface checks (lines 25-30); MockMessagingClient, MockUserRepo, MockBookRepo, MockProgressRepo, MockChunkRepo, MockMessageRepo |
| `internal/core/test_helpers_test.go` | Core test helpers (service-interface mocks) | ✓ VERIFIED | 174 lines; mock QueryHandler, BookSender, BookManager for core tests |
| `internal/core/orchestrator_test.go` | Orchestrator routing tests | ✓ VERIFIED | 242 lines, 7 tests |
| `internal/core/cmd_books_test.go` | Book command tests | ✓ VERIFIED | 153 lines, 5 tests |
| `internal/core/cmd_reading_test.go` | Reading command tests | ✓ VERIFIED | 379 lines, 15 tests |
| `internal/core/cmd_status_test.go` | Status/question handler tests | ✓ VERIFIED | 171 lines, 6 tests |
| `internal/core/query_test.go` | Query handler tests | ✓ VERIFIED | 131 lines, 7 tests |
| `internal/core/sender_test.go` | Book sender tests | ✓ VERIFIED | 220 lines, 12 tests |
| `internal/service/bookmanager_test.go` | BookManager pipeline tests | ✓ VERIFIED | 322 lines, 10 tests |
| `internal/service/ollama_test.go` | Ollama httptest tests | ✓ VERIFIED | 156 lines, 7 tests |
| `internal/service/azure_openai_test.go` | Azure OpenAI httptest tests | ✓ VERIFIED | 174 lines, 8 tests |
| `internal/service/antispoiler_test.go` | Anti-spoiler tests | ✓ VERIFIED | 176 lines, 3 test functions (with subtests) |
| `internal/service/context_test.go` | Context builder tests | ✓ VERIFIED | 216 lines, 6 tests |
| `internal/repository/book_test.go` | Book repo PostgreSQL tests | ✓ VERIFIED | 116 lines, 7 tests |
| `internal/repository/chunk_test.go` | Chunk repo PostgreSQL tests | ✓ VERIFIED | 144 lines, 7 tests |
| `internal/repository/message_test.go` | Message repo PostgreSQL tests | ✓ VERIFIED | 124 lines, 5 tests |
| `internal/repository/progress_test.go` | Progress repo PostgreSQL tests | ✓ VERIFIED | 215 lines, 8 tests |
| `internal/repository/user_test.go` | User repo PostgreSQL tests | ✓ VERIFIED | 117 lines, 5 tests |
| `internal/repository/test_helper.go` | Test DB setup + cleanup | ✓ VERIFIED | 117 lines; PostgreSQL connect, schema create, cleanupTestDB |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Project compiles | `go build ./...` | Exit 0 | ✓ PASS |
| Go vet passes | `go vet ./...` | Exit 0 | ✓ PASS |
| Core tests pass | `go test -count=1 ./internal/core/...` | All 52 tests PASS | ✓ PASS |
| Service tests pass | `go test -count=1 ./internal/service/...` | All 41 tests PASS | ✓ PASS |
| Adapter tests pass | `go test -count=1 ./internal/adapters/...` | All tests PASS | ✓ PASS |
| SSH keys git-ignored | `git check-ignore ssh-key-2026-02-02.key` | Matched by `.gitignore:16` | ✓ PASS |
| Zero SQLite refs in Go | `grep -rn "SQLite" --include="*.go" internal/` | 0 hits | ✓ PASS |
| No adapter refs anywhere | `grep -rn "MessageRepoAdapter" --include="*.go" .` | 0 hits | ✓ PASS |
| httptest in AI tests | `grep -c "httptest" ollama_test.go azure_openai_test.go` | 7, 7 | ✓ PASS |
| No TODOs/FIXMEs in prod code | `grep -rn "TODO\|FIXME" --include="*.go" internal/ -i` (excl. tests) | 0 hits | ✓ PASS |

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|------------|-------------|--------|----------|
| TEST-01 | 06-02 | Orchestrator routing + handler tests | ✓ SATISFIED | orchestrator_test.go (7), cmd_books_test.go (5), cmd_reading_test.go (15), cmd_status_test.go (6) |
| TEST-02 | 06-03 | Sender chunk delivery tests | ✓ SATISFIED | sender_test.go (12 tests) with mocked repos |
| TEST-03 | 06-03 | Query handler AI tests | ✓ SATISFIED | query_test.go (7 tests) with mocked AI client |
| TEST-04 | 06-04 | BookManager pipeline tests | ✓ SATISFIED | bookmanager_test.go (10 tests) covering full pipeline |
| TEST-05 | 06-04 | Ollama httptest tests | ✓ SATISFIED | ollama_test.go (7 tests) with httptest.NewServer |
| TEST-06 | 06-04 | Azure OpenAI httptest tests | ✓ SATISFIED | azure_openai_test.go (8 tests) with httptest.NewServer |
| TEST-07 | 06-05 | Repository PostgreSQL tests | ✓ SATISFIED | book_test.go (7), chunk_test.go (7), message_test.go (5), progress_test.go (8), user_test.go (5) |

---

## Full Milestone Requirements Traceability

| Requirement | Phase | Description | Status |
|-------------|-------|-------------|--------|
| SEC-01 | 1 | SSH key .gitignore patterns | ✓ SATISFIED |
| BUG-01 | 1 | Telegram ParseInt error handling | ✓ SATISFIED |
| BUG-02 | 1 | Spoiler response randomized | ✓ SATISFIED |
| BUG-04 | 1 | Division by zero guarded | ✓ SATISFIED |
| SEC-04 | 1 | Prompt injection documented | ✓ SATISFIED |
| DEBT-01 | 2 | SQLite→Postgres rename | ✓ SATISFIED |
| DEBT-02 | 2 | .env.example updated | ✓ SATISFIED |
| DEBT-03 | 2 | PROJECT_CONTEXT.md updated | ✓ SATISFIED |
| DEBT-04 | 2 | Duplicate SentMessage eliminated | ✓ SATISFIED |
| DEBT-06 | 2 | Anti-spoiler limitations documented | ✓ SATISFIED |
| STAB-03 | 2 | Migration system documented | ✓ SATISFIED |
| SEC-02 | 3 | File upload validation | ✓ SATISFIED |
| SEC-03 | 3 | Title sanitization | ✓ SATISFIED |
| DEBT-05 | 3 | FilterContext chunk-based | ✓ SATISFIED |
| STAB-01 | 4 | Orchestrator file split | ✓ SATISFIED |
| STAB-02 | 4 | Panic recovery wrapping | ✓ SATISFIED |
| BUG-03 | 4 | GetActiveReadingsByUser | ✓ SATISFIED |
| PERF-01 | 5 | Sliding window context builder | ✓ SATISFIED |
| PERF-02 | 5 | Background goroutine delivery | ✓ SATISFIED |
| PERF-03 | 5 | sent_messages cleanup mechanism | ✗ BLOCKED |
| TEST-01 | 6 | Orchestrator tests | ✓ SATISFIED |
| TEST-02 | 6 | Sender tests | ✓ SATISFIED |
| TEST-03 | 6 | Query handler tests | ✓ SATISFIED |
| TEST-04 | 6 | BookManager tests | ✓ SATISFIED |
| TEST-05 | 6 | Ollama httptest tests | ✓ SATISFIED |
| TEST-06 | 6 | Azure OpenAI httptest tests | ✓ SATISFIED |
| TEST-07 | 6 | Repository PostgreSQL tests | ✓ SATISFIED |

**Coverage:** 26/27 requirements satisfied (96%)

---

## Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `internal/repository/repository.go` | 105-106 | `GetActiveReadings()` (full-table scan) still in interface | ℹ️ Info | Dead code — not called in production; only satisfied by mocks |
| — | — | No TODOs, FIXMEs, placeholders, or stubs in production code | — | Clean |

## Human Verification Required

### 1. Repository Tests Against Live PostgreSQL

**Test:** Run `go test -v ./internal/repository/...` with a live PostgreSQL instance (set `TEST_DATABASE_URL` or use default `postgres://aibook:aibook@localhost:5432/aibook?sslmode=disable`)
**Expected:** All 32 repository tests pass (book 7, chunk 7, message 5, progress 8, user 5)
**Why human:** Tests gracefully `t.Skip` without a database connection; automated verification can only confirm test code is substantive

## Gaps Summary

**1 gap found across 6 phases:**

**Phase 5, SC3 — PERF-03: sent_messages cleanup mechanism**

The context builder was successfully decoupled from sent_messages (now uses reading_progress + book_chunks). This eliminates the performance bottleneck of fetching up to 1000 message rows. However, the roadmap success criterion explicitly requires a "cleanup mechanism (periodic purge or schema change to store only chunk numbers)."

Current state:
- `SentMessage` struct still stores `MessageText` (full chunk text)
- `MessageRepository` has no `Delete`, `Purge`, or `DeleteOlderThan` method
- No background worker or periodic cleanup exists
- In production, only `GetChunksReadByUser` is called (reads DISTINCT chunk_number only — the text column is written but never read)

To close this gap, one of:
1. Add `PurgeOlderThan(ctx context.Context, olderThan time.Duration) error` to `MessageRepository` + implement in PostgresMessageRepository + call from a periodic goroutine
2. Remove `MessageText` from `SentMessage` struct and `message_text` column from the table (requires migration)
3. Accept the deviation as an override (the decoupling already eliminates the performance concern; the table growth is bounded by active usage and not a practical issue for the bot's scale)

**This may warrant an override.** The core performance concern (context builder reading 1000 rows) is eliminated. The remaining gap is about data hygiene, not performance. To accept:

```yaml
overrides:
  - must_have: "sent_messages table has a cleanup mechanism"
    reason: "Context builder fully decoupled from sent_messages — table is write-only in practice (only chunk_number read by anti-spoiler). Data growth is bounded by active users and not a practical concern at current scale."
    accepted_by: "{your name}"
    accepted_at: "{ISO timestamp}"
```

---

_Verified: 2026-04-22T10:00:00Z_
_Verifier: the agent (gsd-verifier)_
_Test count: 118 test functions across 16 test files (3,897 lines)_
_Build: go build ./... ✓ | go vet ./... ✓ | go test (core+service+adapters) ✓_

## Override: PERF-03 Gap Accepted

**Decision:** User accepted decoupling as sufficient. sent_messages table stays but is unused by context builder hot path. No purge mechanism needed — the actual performance concern (1000-message queries) is eliminated.
**Date:** 2026-04-22
