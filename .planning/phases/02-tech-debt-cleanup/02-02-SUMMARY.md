---
phase: 02-tech-debt-cleanup
plan: "02"
subsystem: service-layer
tags: [tech-debt, refactor, anti-spoiler, DEBT-04, DEBT-06]
dependency_graph:
  requires: []
  provides:
    - "service layer uses repository.MessageRepository directly"
    - "DEBT-06 anti-spoiler limitation comments"
  affects:
    - "internal/service/context.go"
    - "internal/service/antispoiler.go"
    - "cmd/bot/main.go"
tech_stack:
  added: []
  patterns:
    - "Direct repository type usage in service layer (no adapter indirection)"
key_files:
  created: []
  modified:
    - "internal/service/context.go"
    - "internal/service/antispoiler.go"
    - "internal/service/context_test.go"
    - "internal/service/antispoiler_test.go"
    - "cmd/bot/main.go"
  deleted:
    - "internal/service/repository_adapter.go"
decisions:
  - "Removed adapter pattern: repository types used directly since service already imports repository (no circular dep)"
  - "DEBT-06 documented as limitation comments rather than code changes (anti-spoiler behavior unchanged)"
metrics:
  duration: "3m 48s"
  completed: "2026-04-22T02:56:37Z"
  tasks_completed: 2
  tasks_total: 2
  files_changed: 6
---

# Phase 02 Plan 02: Eliminate Duplicate SentMessage Type & Document Anti-Spoiler Limitations Summary

Removed 49-line MessageRepoAdapter and duplicate SentMessage type from service layer; service constructors now accept repository.MessageRepository directly; DEBT-06 keyword heuristic limitations documented on FilterContext and IsQuestionAboutFuture.

## What Was Done

### Task 1: Consolidate service layer to use repository types directly + remove adapter
**Commit:** `b410777`

- Removed `SentMessage` duplicate struct from `internal/service/context.go` (was identical to `repository.SentMessage`)
- Removed `MessageRepo` interface from `internal/service/context.go` (replaced by `repository.MessageRepository`)
- Removed `MessageRepoForAntiSpoiler` interface from `internal/service/antispoiler.go` (replaced by `repository.MessageRepository`)
- Deleted `internal/service/repository_adapter.go` entirely (49 lines of field-by-field copy adapter)
- Updated `cmd/bot/main.go` to pass `messageRepo` directly to `NewAntiSpoilerGuard` and `NewContextBuilder`
- Removed the `messageRepoAdapter` variable creation line from main.go

### Task 2: Update test mocks + add DEBT-06 anti-spoiler limitation comments
**Commit:** `845a869`

- Updated `MockMessageRepoForContext` to implement full `repository.MessageRepository` interface (added `Create` method, changed all types to `repository.SentMessage`)
- Updated `MockMessageRepoForAntiSpoiler` to implement full `repository.MessageRepository` interface (added `Create` and `GetByUserAndBook` methods)
- Added DEBT-06 limitation comments to `IsQuestionAboutFuture`: keyword-only heuristic (10 phrases), English-only, no semantic analysis, trivially bypassable
- Added non-functional stub documentation to `FilterContext`: returns full text unfiltered, real protection is in BuildContext

## Deviations from Plan

None — plan executed exactly as written.

## Verification Results

| Check | Result |
|-------|--------|
| `go build ./...` | ✅ PASS |
| `go test ./internal/service/...` | ✅ PASS (all 13 tests) |
| `repository_adapter.go` deleted | ✅ Confirmed |
| No `MessageRepoAdapter` references | ✅ Zero hits |
| No `service.SentMessage` references | ✅ Zero hits |
| No `MessageRepoForAntiSpoiler` type definition | ✅ Zero hits |
| `repository.MessageRepository` in context.go | ✅ Present |
| `repository.MessageRepository` in antispoiler.go | ✅ Present |
| `NewAntiSpoilerGuard(messageRepo)` in main.go | ✅ Present |
| `NewContextBuilder(messageRepo,` in main.go | ✅ Present |
| DEBT-06 limitation comments | ✅ Present |
| FilterContext stub documentation | ✅ Present |

## Self-Check: PASSED
