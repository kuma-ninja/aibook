# Phase 06: Test Coverage — Implementation Context

## Decisions

### D-01: Hand-rolled mocks
**Status:** Locked
**Decision:** Use hand-rolled mock structs implementing repository/service interfaces. No external mocking libraries (testify/mock, mockgen).
**Rationale:** Follows existing pattern in `antispoiler_test.go` and `context_test.go`. Lightweight, no new dependencies.

### D-02: Repository tests use docker-compose PostgreSQL
**Status:** Locked
**Decision:** Repository tests (TEST-07) run against a real PostgreSQL instance started via `docker-compose`. Use existing `test_helper.go` pattern for DB connection setup.
**Rationale:** User confirmed docker-compose is the right approach for spinning up PostgreSQL. Tests should be realistic against actual DB.

### D-03: Shared mock package
**Status:** Agent Discretion
**Decision:** Create `internal/testutil/mocks.go` with reusable mock structs for all repository and service interfaces, shared across test files.
**Rationale:** Avoids duplicating mock structs in every `_test.go` file. Orchestrator, sender, and query handler all need the same repository mocks.

### D-04: Test file organization
**Status:** Agent Discretion
**Decision:** One `_test.go` file per source file (e.g., `orchestrator_test.go`, `sender_test.go`). Tests in same package for access to unexported functions.
**Rationale:** Standard Go convention. Keeps test discovery simple.

### D-05: AI client tests use httptest
**Status:** Locked
**Decision:** Ollama and Azure OpenAI client tests use Go's `net/http/httptest` package to create mock HTTP servers. Test happy path + error responses.
**Rationale:** Per REQUIREMENTS.md (TEST-05, TEST-06). No external HTTP mocking libraries needed.

### D-06: Test scope
**Status:** Locked
**Decision:** Cover happy path + key error paths for each function. No exhaustive edge-case testing — focus on meaningful coverage of the stabilized codebase.
**Rationale:** Phase goal is establishing baseline test coverage, not 100% coverage.

## Deferred Ideas
None.

## Prior Phase Context
- Phase 4 refactored orchestrator into cmd_books.go, cmd_reading.go, cmd_status.go + slim orchestrator.go
- Phase 5 rewrote context.go (sliding window), added async goroutine in cmd_reading.go
- Existing tests: antispoiler_test.go (5 tests), context_test.go (11 tests), pdf_test.go, adapter tests, user_test.go
