---
phase: 03-security-hardening-spoiler-fix
plan: "02"
subsystem: anti-spoiler
tags: [security, spoiler-leak, FilterContext, chunk-repository, DEBT-05]
dependency_graph:
  requires: []
  provides:
    - "GetByBookAndNumbers batch chunk retrieval"
    - "Chunk-based FilterContext (spoiler leak closed)"
  affects:
    - "internal/core (QueryHandler uses FilterContext indirectly)"
    - "AI context pipeline (now receives only read chunks)"
tech_stack:
  added: []
  patterns:
    - "Parameterized IN clause for batch PostgreSQL queries"
    - "Constructor injection for ChunkRepository into AntiSpoilerService"
    - "Table-driven tests with mock repositories"
key_files:
  created: []
  modified:
    - internal/repository/repository.go
    - internal/repository/chunk.go
    - internal/service/antispoiler.go
    - internal/service/antispoiler_test.go
    - cmd/bot/main.go
decisions:
  - "Kept fullBookText parameter in FilterContext signature for interface compatibility (unused)"
  - "Used parameterized $N placeholders for IN clause (PostgreSQL-native, SQL-injection safe)"
metrics:
  duration: "2m 37s"
  completed: "2026-04-22T04:00:16Z"
  tasks_completed: 2
  tasks_total: 2
  files_modified: 5
---

# Phase 03 Plan 02: Fix FilterContext Spoiler Leak Summary

**Chunk-based FilterContext replacing dormant spoiler stub, using batch GetByBookAndNumbers with parameterized IN query**

## What Was Done

### Task 1: Add GetByBookAndNumbers batch method to ChunkRepository
**Commit:** `0de05c8`

- Added `GetByBookAndNumbers(ctx, bookID, chunkNumbers []int) ([]*BookChunk, error)` to the `ChunkRepository` interface in `repository.go`
- Implemented on `PostgresChunkRepository` in `chunk.go` using a parameterized IN clause (`$1` for bookID, `$2..$N+1` for chunk numbers)
- Returns chunks ordered by `chunk_number ASC`
- Empty input returns empty slice without issuing a query
- Added `"strings"` import for placeholder joining

### Task 2: Implement FilterContext with chunkRepo, update constructor and tests (DEBT-05)
**Commit:** `a992415`

- **antispoiler.go:** Added `chunkRepo` field to `AntiSpoilerService` struct; updated `NewAntiSpoilerGuard` constructor to accept both `messageRepo` and `chunkRepo`
- **antispoiler.go:** Replaced the FilterContext stub (`return fullBookText, nil` with TODO comment) with a proper implementation that:
  1. Fetches chunk numbers the user has read via `GetChunksReadByUser`
  2. Retrieves actual chunk text via `GetByBookAndNumbers`
  3. Concatenates in chunk_number order with `\n\n` separators
  4. Returns empty string when no chunks have been read
- **main.go:** Updated wiring from `NewAntiSpoilerGuard(messageRepo)` to `NewAntiSpoilerGuard(messageRepo, chunkRepo)`
- **antispoiler_test.go:** Added `MockChunkRepoForAntiSpoiler` implementing full `ChunkRepository` interface; updated existing tests for new constructor signature; added `TestFilterContext` with 5 table-driven test cases (zero chunks, single chunk, multiple chunks, all chunks, non-contiguous chunks)

## Deviations from Plan

None — plan executed exactly as written.

## Threat Mitigations Applied

| Threat ID | Status | Implementation |
|-----------|--------|----------------|
| T-03-05 | ✅ Mitigated | FilterContext now returns only chunks in `sent_messages` for the user — AI never receives unread content |
| T-03-06 | ✅ Mitigated | All values in GetByBookAndNumbers passed as parameterized query arguments — placeholder positions computed from array indices, not user input |
| T-03-07 | ✅ Accepted | GetChunksReadByUser WHERE clause filters by user_id AND book_id — no cross-user access possible |

## Verification Results

- `go build ./...` — PASS
- `go test ./internal/service/...` — PASS (all 12 test cases across 3 test functions)
- No TODO stub remnants in antispoiler.go — PASS
- No `return fullBookText` in antispoiler.go — PASS
- Constructor wired with chunkRepo in main.go — PASS

## Known Stubs

None — the FilterContext stub was the item being resolved by this plan.

## Self-Check: PASSED
