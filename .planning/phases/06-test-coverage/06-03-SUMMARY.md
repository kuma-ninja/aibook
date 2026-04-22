---
phase: "06"
plan: "03"
subsystem: core-tests
tags: [testing, sender, query, cmd-reading, async]
dependency_graph:
  requires: [06-01, 06-02]
  provides: [sender-tests, query-tests, reading-command-tests]
  affects: [internal/core]
tech_stack:
  added: []
  patterns: [table-driven-tests, goroutine-testing-with-sleep]
key_files:
  created:
    - internal/core/sender_test.go
    - internal/core/query_test.go
    - internal/core/cmd_reading_test.go
  modified: []
decisions:
  - Used time.Sleep(4s) for goroutine testing in multi-speed chunk delivery (2s inter-chunk delay)
  - Anti-spoiler response test checks for any of 4 valid canned responses (random selection)
  - joinMessages helper concatenates all sent messages for flexible multi-message assertions
metrics:
  duration: "6m"
  completed: "2026-04-22T12:34:42Z"
  tasks_completed: 2
  tasks_total: 2
  test_count: 34
---

# Phase 06 Plan 03: Sender, Query & Reading Command Tests Summary

**One-liner:** 34 tests covering chunk delivery (sender.go), AI query handling with spoiler detection (query.go), and all reading commands including async goroutine multi-speed delivery (cmd_reading.go)

## Tasks Completed

| Task | Name | Commit | Files |
|------|------|--------|-------|
| 1 | Create sender_test.go and query_test.go | b7c40a4 | internal/core/sender_test.go, internal/core/query_test.go |
| 2 | Create cmd_reading_test.go | 41e176f | internal/core/cmd_reading_test.go |

## Test Inventory

### sender_test.go (12 tests)
- **TestSendNextChunk_HappyPath** — Verifies message sent, recorded, and progress updated
- **TestSendNextChunk_SendError** — Error propagated, message not recorded
- **TestSendNextChunk_MessageRecordError** — Non-fatal: send succeeds, progress updates
- **TestSendNextChunk_ProgressGetError** — Error propagated
- **TestStartReading_HappyPath** — Creates progress with defaults (chunk=0, speed=1, paused=false)
- **TestStartReading_AlreadyExists** — Error when session exists
- **TestPauseReading_HappyPath** — Sets IsPaused=true
- **TestPauseReading_NotFound** — Error when no session
- **TestResumeReading_HappyPath** — Sets IsPaused=false
- **TestSetReadingSpeed_HappyPath** — Updates speed to 3
- **TestSetReadingSpeed_TooLow** — Rejects speed=0
- **TestPauseAllUserReadingsExcept** — Pauses b1+b3, keeps b2 active

### query_test.go (7 tests)
- **TestHandleQuery_HappyPath** — Returns AI response for valid question
- **TestHandleQuery_EmptyContext** — Returns "haven't started reading" message
- **TestHandleQuery_SpoilerDetected** — Returns one of 4 canned anti-spoiler responses
- **TestHandleQuery_ContextBuildError** — Error propagated with "failed to build context"
- **TestHandleQuery_AIError** — Error propagated with "failed to get AI response"
- **TestHandleQueryGeneral_HappyPath** — Returns AI response for general question
- **TestHandleQueryGeneral_AIError** — Error propagated

### cmd_reading_test.go (15 tests)
- **TestCmdStartReading_NoBookID** — Sends usage message
- **TestCmdStartReading_BookNotFound** — Sends "Book not found"
- **TestCmdStartReading_NewSession** — Creates progress, sends first chunk, shows "Started Reading"
- **TestCmdStartReading_ResumePaused** — Resumes paused session, shows "Resumed"
- **TestCmdStartReading_AlreadyActive** — Shows "already reading"
- **TestCmdNextChunk_NoActiveReading** — Shows "not currently reading"
- **TestCmdNextChunk_BookFinished** — Shows "Congratulations" and "finished"
- **TestCmdNextChunk_SingleChunk** — Sends chunk content and progress
- **TestCmdNextChunk_MultiSpeed** — Validates goroutine sends 2nd chunk asynchronously (4s wait)
- **TestCmdPauseReading_NoActive** — Shows "not currently reading"
- **TestCmdPauseReading_Success** — Shows "Paused"
- **TestCmdResumeReading_NoPaused** — Shows "don't have any paused"
- **TestCmdResumeReading_SinglePaused** — Auto-resumes single paused book
- **TestCmdResumeReading_MultiplePaused** — Lists all paused books
- **TestCmdSetSpeed** — Table-driven: no arg, invalid, zero, no active, success

## Decisions Made

1. **Goroutine testing approach:** Used `time.Sleep(4s)` to wait for the background chunk delivery goroutine which has a 2-second inter-chunk delay. This is the simplest reliable approach per D-06 scope.
2. **Anti-spoiler response validation:** Since the response is randomly selected from 4 canned messages, the test checks that the response contains any of the expected phrases.
3. **joinMessages helper:** Created a test helper that concatenates all sent messages for flexible multi-message assertions, since commands often send multiple messages.

## Deviations from Plan

None — plan executed exactly as written.

## Known Stubs

None — all tests are fully wired with mock data and assertions.

## Self-Check: PASSED

All 3 created files verified on disk. Both task commits (b7c40a4, 41e176f) verified in git log. All 49 core tests pass together (Wave 1 + 2 + 3 combined).
