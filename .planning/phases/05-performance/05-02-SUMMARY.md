---
phase: 05-performance
plan: "02"
subsystem: core/cmd_reading
tags: [performance, async, goroutine, non-blocking]
dependency_graph:
  requires: []
  provides: [async-chunk-delivery, goroutine-panic-recovery]
  affects: [internal/core/cmd_reading.go]
tech_stack:
  added: []
  patterns: [fire-and-forget-goroutine, goroutine-panic-recovery, context.Background-for-goroutines]
key_files:
  created: []
  modified: [internal/core/cmd_reading.go]
decisions:
  - "First chunk sent synchronously for immediate feedback; remaining chunks in goroutine (D-04)"
  - "Goroutine has independent defer recover() with debug.Stack() since handleMessage recover doesn't cover goroutines (D-05)"
  - "Goroutine uses context.Background() instead of parent ctx which may be cancelled after handler returns"
  - "Extracted sendChunkProgress helper to deduplicate progress logic between sync and async paths"
metrics:
  duration: 1m 10s
  completed: "2026-04-22T04:53:51Z"
  tasks_completed: 1
  tasks_total: 1
  files_modified: 1
---

# Phase 5 Plan 2: Async Multi-Chunk Delivery Summary

Refactored cmdNextChunk to dispatch remaining chunks via background goroutine with dedicated panic recovery, eliminating blocking time.Sleep from the message handler path.

## What Changed

### Task 1: Refactor cmdNextChunk for async multi-chunk delivery
**Commit:** `45cd3c9`

Rewrote `cmdNextChunk` in `internal/core/cmd_reading.go` to:

1. **Send first chunk synchronously** — immediate user feedback, no change for single-chunk requests (readingSpeed=1 default)
2. **Dispatch remaining chunks via goroutine** — when readingSpeed > 1, sends acknowledgment message ("📖 Sending N more chunk(s) in the background...") and spawns a goroutine for the remaining chunks
3. **Goroutine-level panic recovery** — `defer func() { recover() }()` with `debug.Stack()` logging, independent of `handleMessage`'s recover which doesn't cover child goroutines
4. **Background context** — goroutine uses `context.Background()` since the parent handler's context may be cancelled after return
5. **Error handling in goroutine** — logs errors with chunk index and sends user-facing retry instructions via `b.sendMessage`
6. **Extracted `sendChunkProgress` helper** — deduplicates the progress refresh + status message logic used by both sync path and goroutine completion

**Key behavioral changes:**
- Handler returns immediately when readingSpeed > 1 (was blocking for `N * 2s`)
- `time.Sleep(2s)` only exists inside the goroutine, not in the handler path
- Single-chunk requests remain fully synchronous (no goroutine spawned)

## Deviations from Plan

None — plan executed exactly as written.

## Decisions Made

| # | Decision | Rationale |
|---|----------|-----------|
| 1 | First chunk sync, rest async | Immediate user feedback while unblocking handler |
| 2 | Independent goroutine recover() | Parent handleMessage's recover doesn't cover child goroutines |
| 3 | context.Background() in goroutine | Parent ctx may be cancelled after handler returns |
| 4 | sendChunkProgress helper extraction | Avoids duplicating progress logic between sync and async paths |

## Verification Results

| Check | Expected | Actual |
|-------|----------|--------|
| `go build ./...` | success | ✅ |
| `grep -c "go func()" cmd_reading.go` | 1 | ✅ 1 |
| `grep "PANIC in chunk delivery goroutine"` | present | ✅ |
| `grep -c "runtime/debug"` | 1 | ✅ 1 |
| `grep "debug.Stack()"` | present | ✅ |
| `grep -c "time.Sleep"` | 1 (inside goroutine only) | ✅ 1 |
| `grep "context.Background()"` | present | ✅ |
| `grep -c "sendChunkProgress"` | ≥3 | ✅ 4 |
| `grep "Sending.*more chunk.*background"` | present | ✅ |

## Commits

| Task | Commit | Message |
|------|--------|---------|
| 1 | `45cd3c9` | perf(05-02): async multi-chunk delivery in cmdNextChunk |

## Self-Check: PASSED

- [x] `internal/core/cmd_reading.go` exists and contains goroutine
- [x] Commit `45cd3c9` exists in git log
- [x] `go build ./...` passes
- [x] No unexpected file deletions
