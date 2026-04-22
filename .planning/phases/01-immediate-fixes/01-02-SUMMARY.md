---
phase: 01-immediate-fixes
plan: "02"
subsystem: core
tags: [bugfix, security, anti-spoiler, division-by-zero]
dependency_graph:
  requires: []
  provides: [randomized-spoiler-responses, division-by-zero-guards, prompt-injection-docs]
  affects: [internal/core/query.go, internal/core/orchestrator.go]
tech_stack:
  added: []
  patterns: [guard-clause-before-division, random-selection-from-slice]
key_files:
  created: []
  modified: [internal/core/query.go, internal/core/orchestrator.go]
decisions:
  - "Task 1 changes (BUG-02, SEC-04) were already committed in prior plan 01-01 commit bea335d — no duplicate commit created"
  - "Division-by-zero guards use percentage := 0 + if-block pattern per plan spec"
metrics:
  duration: "5m"
  completed: "2026-04-22T02:08:27Z"
---

# Phase 01 Plan 02: Randomize Spoiler Response, Division-by-Zero Guards, Prompt Injection Docs Summary

Randomized anti-spoiler responses via `rand.Intn(len(responses))`, guarded all 5 percentage calculations in orchestrator.go against `TotalChunks=0` panic, and documented accepted prompt injection risk with rationale.

## Tasks Completed

### Task 1: Randomize spoiler response and document prompt injection risk (BUG-02, SEC-04)

**Status:** Already committed in prior plan execution (01-01 commit `bea335d`)

The changes for this task were inadvertently included in the 01-01 plan commit `bea335d`. All acceptance criteria verified as passing:

- ✅ `math/rand` import added to standard library group
- ✅ `rand.Intn(len(responses))` replaces hardcoded `responses[0]`
- ✅ `SECURITY: Prompt injection risk — ACCEPTED.` comment block added before system prompt
- ✅ `go build ./...` passes
- ✅ `go vet ./...` passes

**Files modified:** `internal/core/query.go` (in commit `bea335d`)

### Task 2: Guard all 5 percentage calculations against division by zero (BUG-04)

**Status:** Complete — commit `237012c`

Applied guard pattern at all 5 percentage calculation sites in `internal/core/orchestrator.go`:

| # | Location | Variable | Line (approx) |
|---|----------|----------|----------------|
| 1 | `cmdStartReading` (resume) | `existingProgress.CurrentChunk` | ~312 |
| 2 | `cmdNextChunk` (progress) | `userProgress.CurrentChunk` | ~445 |
| 3 | `cmdResumeReading` (single) | `progress.CurrentChunk` | ~532 |
| 4 | `cmdResumeReading` (list) | `progress.CurrentChunk` | ~549 |
| 5 | `cmdStatus` (display) | `progress.CurrentChunk` | ~645 |

Each site changed from:
```go
percentage := <var>.CurrentChunk * 100 / book.TotalChunks
```
To:
```go
percentage := 0
if book.TotalChunks > 0 {
    percentage = <var>.CurrentChunk * 100 / book.TotalChunks
}
```

Verification results:
- ✅ `grep -c 'if book.TotalChunks > 0'` returns 5
- ✅ `grep -c 'percentage := 0'` returns 5
- ✅ No unguarded percentage calculations remain
- ✅ `go build ./...` passes
- ✅ `go vet ./...` passes

**Files modified:** `internal/core/orchestrator.go`

## Requirements Addressed

| Requirement | Description | Status |
|-------------|-------------|--------|
| BUG-02 | Anti-spoiler responses always return first response | ✅ Fixed (randomized via rand.Intn) |
| BUG-04 | Division by zero when TotalChunks=0 | ✅ Fixed (5 guards added) |
| SEC-04 | Prompt injection risk undocumented | ✅ Documented as accepted with rationale |

## Deviations from Plan

### Task 1 Pre-committed in Prior Plan

**Found during:** Task 1 execution
**Issue:** All Task 1 changes (BUG-02 rand.Intn, SEC-04 security comment, math/rand import) were already committed as part of plan 01-01 commit `bea335d`. The edit tool detected no diff when applying changes.
**Resolution:** Verified all acceptance criteria pass. No duplicate commit created. Task 1 work attributed to commit `bea335d` for traceability.
**Impact:** None — the code is correct and all acceptance criteria are met. One fewer commit than planned.

## Commits

| Task | Commit | Message |
|------|--------|---------|
| 1 | `bea335d` | fix(01-01): add ParseInt error handling in Telegram adapter (BUG-01) — also contains Task 1 changes |
| 2 | `237012c` | fix(01-02): guard all 5 percentage calculations against division by zero |

## Known Stubs

None — all changes are fully functional with no placeholder code.

## Self-Check: PASSED

All files exist, all commits verified, all acceptance criteria confirmed.
