---
phase: 06-test-coverage
plan: 01
subsystem: test-infrastructure
tags: [mocks, test-helpers, testing]
dependency_graph:
  requires: []
  provides: [testutil-mocks, core-test-helpers]
  affects: [internal/testutil, internal/core]
tech_stack:
  added: []
  patterns: [hand-rolled-mocks, compile-time-interface-checks, test-constructor-helpers]
key_files:
  created:
    - internal/testutil/mocks.go
    - internal/core/test_helpers_test.go
  modified: []
decisions:
  - "Service-interface mocks live in core/test_helpers_test.go to avoid circular dependency (testutil cannot import service)"
  - "All mocks use exported fields for configurable return values and call recording"
  - "Helper constructors return individual mocks alongside the constructed service for assertion"
metrics:
  duration: 2m
  completed: "2026-04-22T11:27:16Z"
  tasks_completed: 2
  tasks_total: 2
  files_created: 2
  files_modified: 0
---

# Phase 06 Plan 01: Test Infrastructure (Shared Mocks) Summary

**One-liner:** Hand-rolled mock structs for 11 interfaces across testutil and core packages with compile-time verification and 3 test constructor helpers

## What Was Built

### internal/testutil/mocks.go (shared mock package)
Created 6 reusable mock structs implementing all repository and adapter interfaces:

| Mock Struct | Interface | Key Features |
|-------------|-----------|--------------|
| `MockMessagingClient` | `adapters.MessagingClient` | Records SentMessages and TypingSent for assertion |
| `MockUserRepo` | `repository.UserRepository` | In-memory map, configurable GetByChatID/CreateErr |
| `MockBookRepo` | `repository.BookRepository` | In-memory map, configurable ListBooks override |
| `MockProgressRepo` | `repository.ProgressRepository` | Keyed by userID:bookID, configurable ActiveByUser/PausedByUser |
| `MockChunkRepo` | `repository.ChunkRepository` | Keyed by bookID:chunkNumber, ordered GetByBookAndNumbers |
| `MockMessageRepo` | `repository.MessageRepository` | Appends to Messages slice, configurable ChunksRead |

All 6 have compile-time `var _ Interface = (*Mock)(nil)` verification.

### internal/core/test_helpers_test.go (core test helpers)
Created 5 service-interface mocks (unexported, core package only):

| Mock Struct | Interface |
|-------------|-----------|
| `mockOllamaClient` | `service.OllamaClient` |
| `mockContextBuilder` | `service.ContextBuilder` |
| `mockAntiSpoiler` | `service.AntiSpoilerGuard` |
| `mockPDFParser` | `service.PDFParser` |
| `mockBlobStorage` | `service.BlobStorage` |

Created 3 helper constructor functions:
- `newTestOrchestrator(t)` → fully-wired BotOrchestrator + 5 mocks
- `newTestSender(t)` → BookSender + 4 mocks
- `newTestQueryHandler(t)` → QueryHandler + 3 mocks

## Commits

| Task | Commit | Description |
|------|--------|-------------|
| 1 | `7f607c0` | Shared mock package with 6 mock structs |
| 2 | `27015d9` | Core test helpers with 5 service mocks and 3 constructors |

## Deviations from Plan

None — plan executed exactly as written.

## Verification Results

| Check | Result |
|-------|--------|
| `go vet ./internal/testutil/` | ✅ PASS |
| `go test -run "^$" -count=1 ./internal/core/` | ✅ PASS (compiles) |
| 11 compile-time interface checks | ✅ All pass |

## Known Stubs

None — all mock methods have functional implementations (configurable returns, in-memory storage).

## Self-Check: PASSED
