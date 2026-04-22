---
phase: "05"
plan: "01"
subsystem: service/context
tags: [performance, context-builder, sliding-window, PERF-01, PERF-03]
dependency_graph:
  requires: [repository.ProgressRepository, repository.ChunkRepository]
  provides: [sliding-window-context-builder, context-window-config]
  affects: [cmd/bot/main.go, internal/service/context.go]
tech_stack:
  added: []
  patterns: [sliding-window, progress-based-context, constructor-injection]
key_files:
  created: []
  modified:
    - internal/service/context.go
    - internal/service/context_test.go
    - internal/config/config.go
    - cmd/bot/main.go
decisions:
  - "D-01: Fixed chunk count sliding window (last N chunks, default 50)"
  - "D-02: BuildContext uses reading_progress.current_chunk + book_chunks table"
  - "D-03: Window size configurable via CONTEXT_WINDOW_CHUNKS env var"
  - "D-06: sent_messages fully decoupled from context builder"
  - "T-05-03: windowSize validated in constructor (zero/negative → default 50)"
metrics:
  duration: "4m"
  completed: "2026-04-22"
  tasks_completed: 2
  tasks_total: 2
  files_modified: 4
---

# Phase 05 Plan 01: Sliding Window Context Builder Summary

Rewrote ContextBuilder to use ProgressRepository + ChunkRepository with configurable sliding window (default 50 chunks) instead of fetching up to 1000 sent_messages rows.

## Results

| Task | Name | Commit | Files |
|------|------|--------|-------|
| 1 (RED) | Failing tests for sliding window context builder | `62f76d5` | context_test.go, config.go |
| 1 (GREEN) | Implement sliding window context builder | `c9dc533` | context.go |
| 2 | Wire ContextBuilder with progressRepo + chunkRepo in main.go | `d6280fe` | main.go |

## What Changed

### internal/service/context.go
- **Struct:** `ContextBuilderService` now holds `progressRepo repository.ProgressRepository`, `chunkRepo repository.ChunkRepository`, `windowSize int` (was: `messageRepo`, `pdfParser`)
- **Constructor:** `NewContextBuilder(progressRepo, chunkRepo, windowSize)` — validates windowSize > 0, defaults to 50
- **BuildContext:** Gets user position via `progressRepo.GetByUserAndBook`, computes window `[max(0, currentChunk-windowSize), currentChunk)`, fetches chunks via `chunkRepo.GetByBookAndNumbers`, concatenates with `\n\n` separator

### internal/service/context_test.go
- Replaced old `MockMessageRepoForContext` with `MockProgressRepoForContext` + `MockChunkRepoForContext`
- 6 test cases: constructor non-nil, no progress, chunk zero, small position (window > position), sliding window (window clips), exact window match

### internal/config/config.go
- Added `ContextWindowChunks int` field with `CONTEXT_WINDOW_CHUNKS` env var (default 50)

### cmd/bot/main.go
- Changed `NewContextBuilder(messageRepo, pdfParser)` → `NewContextBuilder(progressRepo, chunkRepo, cfg.ContextWindowChunks)`

## Deviations from Plan

None — plan executed exactly as written.

## TDD Gate Compliance

- ✅ RED gate: `test(05-01)` commit `62f76d5` — tests fail against old constructor signature
- ✅ GREEN gate: `feat(05-01)` commit `c9dc533` — all tests pass with new implementation
- ⏭️ REFACTOR: Not needed — implementation is clean

## Verification Results

| Check | Result |
|-------|--------|
| `go build ./...` | ✅ Pass |
| `go test ./internal/service/ -run TestBuildContext -v -count=1` | ✅ 5/5 pass |
| `go test ./internal/service/ -count=1` | ✅ 16/16 pass (includes antispoiler) |
| `grep -c "messageRepo" internal/service/context.go` | ✅ 0 (fully decoupled) |
| `grep "NewContextBuilder(progressRepo, chunkRepo" cmd/bot/main.go` | ✅ Match |
| `grep -c "ContextWindowChunks" internal/config/config.go` | ✅ 2 (field + assignment) |

## Self-Check: PASSED
