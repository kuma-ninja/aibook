---
phase: 06-test-coverage
plan: 02
subsystem: core
tags: [testing, orchestrator, commands, routing]
dependency_graph:
  requires: [06-01]
  provides: [orchestrator-tests, cmd-books-tests, cmd-status-tests]
  affects: [internal/core]
tech_stack:
  added: []
  patterns: [table-driven-tests, hand-rolled-mocks, same-package-testing]
key_files:
  created:
    - internal/core/orchestrator_test.go
    - internal/core/cmd_books_test.go
    - internal/core/cmd_status_test.go
  modified: []
decisions:
  - Used newTestOrchestrator helper from 06-01 for all tests
  - Kept service-interface mocks in test_helpers_test.go (same package)
  - Used table-driven tests for command routing and sanitizeTitle
metrics:
  duration: 2m 32s
  completed: 2025-04-22T11:31:43Z
  tasks_completed: 2
  tasks_total: 2
  test_functions: 18
  test_subtests: 24
  lines_added: 566
---

# Phase 06 Plan 02: Core Command and Orchestrator Tests Summary

**One-liner:** 18 test functions covering orchestrator command routing, user creation, message dispatch, sanitizeTitle validation, SSRF blocking, and status/question handling with hand-rolled mocks.

## What Was Done

### Task 1: orchestrator_test.go and cmd_books_test.go
Created two test files with 12 test functions:

**orchestrator_test.go** (7 test functions):
- `TestHandleCommand_Routing` — table-driven test with 6 subtests verifying correct dispatch for help, books (empty + populated), unknown command, status, and speed
- `TestGetOrCreateUser_ExistingUser` — verifies existing user returned without Create call
- `TestGetOrCreateUser_NewUser` — verifies new user creation path
- `TestGetOrCreateUser_CreateError` — verifies error propagation from Create
- `TestHandleMessage_RoutesToCommand` — verifies IsCommand flag routes to handleCommand
- `TestHandleMessage_RoutesToFileUpload` — verifies FileUpload presence routes to handleFileUpload (with SSRF block)
- `TestHandleMessage_RoutesToQuestion` — verifies plain text routes to handleQuestion (general AI)

**cmd_books_test.go** (5 test functions):
- `TestSanitizeTitle` — 7-case table-driven: basic, markdown escape, truncation, control char strip, emoji preserve, empty, all special chars
- `TestHandleFileUpload_BlockedHost` — SSRF protection rejects evil.com
- `TestCmdHelp` — verifies help text includes key commands
- `TestCmdListBooks_Empty` — no books yields "No books available"
- `TestCmdListBooks_WithBooks` — multiple books listed correctly

### Task 2: cmd_status_test.go
Created one test file with 6 test functions:

**cmd_status_test.go** (6 test functions):
- `TestHandleQuestion_WithActiveReading` — active reading routes through book-context AI (📚 prefix)
- `TestHandleQuestion_NoActiveReading` — no reading routes to general AI (🤖 prefix)
- `TestHandleQuestion_AIErrorWithBookContext` — AI error returns user-facing error message
- `TestCmdStatus_NoSessions` — no active readings shows "No Active Reading Sessions"
- `TestCmdStatus_SingleActiveSession` — shows book title, 50% progress, 5/10 chunks, Active status
- `TestCmdStatus_MixedSessions` — shows both active and paused sessions

## Deviations from Plan

None — plan executed exactly as written.

## Verification

```
go test -v -count=1 -run "TestHandleCommand|TestGetOrCreateUser|TestHandleMessage|TestSanitizeTitle|TestHandleFileUpload|TestCmdHelp|TestCmdListBooks|TestHandleQuestion|TestCmdStatus" ./internal/core/
```
All 18 test functions pass (24 including subtests). Exit code 0.

Full package test: `go test ./internal/core/...` — PASS.

## Known Stubs

None — all tests exercise real logic through mocked dependencies.

## Commits

| Task | Commit | Description |
|------|--------|-------------|
| 1 | 044434b | test(06-02): add orchestrator routing and book command tests |
| 2 | a3041a9 | test(06-02): add status and question handler tests |

## Self-Check: PASSED

All 4 files found. All 2 commits verified in git log.
