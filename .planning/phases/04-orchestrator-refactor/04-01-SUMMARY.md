---
phase: 04-orchestrator-refactor
plan: "01"
subsystem: core/orchestrator
tags: [refactor, stability, bug-fix, panic-recovery]
dependency_graph:
  requires: []
  provides: [cmd_books.go, cmd_reading.go, cmd_status.go, panic-recovery, per-user-queries]
  affects: [internal/core/orchestrator.go]
tech_stack:
  added: [runtime/debug]
  patterns: [domain-grouped-file-split, defer-recover-pattern, per-user-query-replacement]
key_files:
  created:
    - internal/core/cmd_books.go
    - internal/core/cmd_reading.go
    - internal/core/cmd_status.go
  modified:
    - internal/core/orchestrator.go
key_decisions:
  - "Domain-based file split keeps all files in core package — no interface changes needed"
  - "Single recover() at handleMessage entry point covers all code paths (D-03, D-04)"
  - "GetActiveReadingsByUser replaces GetActiveReadings at all 5 sites — filter loops eliminated"
metrics:
  duration: 4m
  completed: "2026-04-22T04:28:39Z"
  tasks_completed: 2
  tasks_total: 2
  files_created: 3
  files_modified: 1
---

# Phase 4 Plan 1: Orchestrator Split, Panic Recovery & Per-User Query Fix Summary

**One-liner:** Split 767-line orchestrator monolith into 4 domain files, added defer/recover crash protection, replaced 5 full-table GetActiveReadings() calls with per-user queries.

## What Was Done

### Task 1: Create cmd_books.go, cmd_reading.go, cmd_status.go (858e944)

Extracted command handler methods from orchestrator.go into three domain-grouped files:

- **cmd_books.go** (3 methods): `cmdHelp`, `cmdListBooks`, `handleFileUpload` + package-level vars `allowedUploadHosts`, `markdownEscaper`, and helper `sanitizeTitle`
- **cmd_reading.go** (5 methods): `cmdStartReading`, `cmdNextChunk`, `cmdPauseReading`, `cmdResumeReading`, `cmdSetSpeed`
- **cmd_status.go** (2 methods): `handleQuestion`, `cmdStatus`

**BUG-03 fix applied at 5 sites:** Replaced `GetActiveReadings(ctx)` + manual user-filtering loop with `GetActiveReadingsByUser(ctx, user.ID)` in:
1. `cmdNextChunk` (cmd_reading.go)
2. `cmdPauseReading` (cmd_reading.go)
3. `cmdSetSpeed` (cmd_reading.go)
4. `handleQuestion` (cmd_status.go)
5. `cmdStatus` (cmd_status.go)

Each replacement eliminates the `for _, p := range progressList { if p.UserID == user.ID }` loop.

### Task 2: Slim orchestrator.go + panic recovery (caff10b)

- Removed all extracted code (command methods, package-level vars, helpers)
- Trimmed imports: removed `io`, `net/http`, `net/url`, `time`, `unicode`; added `runtime/debug`
- Added `defer func() { recover() }()` at top of `handleMessage` with `debug.Stack()` logging
- orchestrator.go reduced from 767 to 177 lines (77% reduction)
- `go build ./...` passes cleanly

## Deviations from Plan

None — plan executed exactly as written.

## Verification Results

| Check | Result |
|-------|--------|
| `go build ./...` | ✅ PASS |
| cmd_books.go method count (3) | ✅ PASS |
| cmd_reading.go method count (5) | ✅ PASS |
| cmd_status.go method count (2) | ✅ PASS |
| GetActiveReadingsByUser in cmd_reading.go (3) | ✅ PASS |
| GetActiveReadingsByUser in cmd_status.go (2) | ✅ PASS |
| Zero GetActiveReadings(ctx) in internal/core/ | ✅ PASS |
| recover() in orchestrator.go | ✅ PASS |
| runtime/debug import | ✅ PASS |
| debug.Stack() call | ✅ PASS |
| orchestrator.go under 200 lines (177) | ✅ PASS |
| No removed imports remain | ✅ PASS |

## Requirements Addressed

- **STAB-01:** Orchestrator monolith split into domain-grouped files
- **STAB-02:** Panic recovery via defer/recover in handleMessage
- **BUG-03:** All 5 GetActiveReadings() full-table scans replaced with per-user queries

## Commits

| Task | Commit | Description |
|------|--------|-------------|
| 1 | 858e944 | feat(04-01): extract command handlers into domain-grouped files with BUG-03 fixes |
| 2 | caff10b | refactor(04-01): slim orchestrator.go, add panic recovery, remove extracted code |
