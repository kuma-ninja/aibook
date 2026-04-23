---
phase: 11-text-messaging-commands
plan: "01"
subsystem: adapters
tags: [whatsapp, graph-api, send-message, http-client]
dependency_graph:
  requires: [10-01 WhatsApp adapter skeleton]
  provides: [SendMessage via Graph API, sendGraphAPI helper, graphAPIReadRequest struct]
  affects: [all 6 bot commands via WhatsApp, Plan 02 read receipts]
tech_stack:
  added: [Meta Graph API v21.0]
  patterns: [Bearer auth HTTP POST, httptest-based adapter testing, injectable base URL for test isolation]
key_files:
  created: []
  modified:
    - internal/adapters/whatsapp.go
    - internal/adapters/whatsapp_test.go
decisions:
  - "Used http.DefaultClient instead of custom client for sendGraphAPI — matches stdlib convention (D-01)"
  - "Added apiBaseURL unexported field for test URL injection — no constructor change needed (zero value fallback)"
  - "graphAPIReadRequest struct defined now for Plan 02 use — avoids future modification to same file"
metrics:
  duration: 171s
  completed: "2026-04-23T18:27:09Z"
  tasks_completed: 2
  tasks_total: 2
  files_modified: 2
  tests_added: 4
  tests_total: 24
---

# Phase 11 Plan 01: Graph API Send Helper & SendMessage Summary

**One-liner:** sendGraphAPI helper POSTs JSON to Meta Graph API v21.0 with Bearer auth and 10s timeout, replacing the Phase 10 no-op stub — all 6 commands now work on WhatsApp.

## What Was Done

### Task 1: Implement sendGraphAPI helper and replace SendMessage stub
**Commit:** `393503d`

- Added `graphAPIBaseURL` constant (`https://graph.facebook.com/v21.0`)
- Added `apiBaseURL` field to `WhatsAppAdapter` struct for test URL injection (zero value falls back to constant)
- Added typed request structs: `graphAPITextRequest`, `graphAPITextBody`, `graphAPIReadRequest`
- Implemented `sendGraphAPI` private helper:
  - POSTs JSON to `{baseURL}/{phoneNumberID}/messages`
  - Sets `Authorization: Bearer {accessToken}` header
  - Sets `Content-Type: application/json` header
  - Enforces 10-second timeout via `context.WithTimeout`
  - Wraps Graph API errors with HTTP status code and response body
- Replaced `SendMessage` no-op stub with real implementation that builds `graphAPITextRequest` payload and calls `sendGraphAPI`
- Removed Phase 10 warning log: `"WhatsApp SendMessage called but Graph API not yet implemented"`
- `SendTyping` unchanged — remains no-op per D-04

### Task 2: Tests for SendMessage and sendGraphAPI
**Commit:** `e87e26a`

- Added `createTestWhatsAppAdapter` helper for httptest-based tests with injectable server URL
- Added 4 new tests:
  - `TestWhatsAppAdapter_SendMessage_Success` — verifies correct JSON payload, auth header, content-type, HTTP method, and URL path
  - `TestWhatsAppAdapter_SendMessage_APIError` — verifies 400 errors wrap with status code and response body
  - `TestWhatsAppAdapter_SendMessage_ServerError` — verifies 500 errors wrap with status code
  - `TestWhatsAppAdapter_SendMessage_Timeout` — verifies context deadline cancellation via 100ms timeout
- Replaced old `TestWhatsAppAdapter_SendMessage_NoOp` with real tests
- All 24 WhatsApp tests pass, full suite green (no regressions)

## Deviations from Plan

None — plan executed exactly as written.

## Requirements Satisfied

- **MSG-01:** Text messages sent via Graph API — SendMessage POSTs to `/{phoneNumberID}/messages` with Bearer auth
- **MSG-02:** All commands work because the BotOrchestrator is platform-agnostic — it routes all responses through `MessagingClient.SendMessage()`

## Threat Model Compliance

- **T-11-01 (Information Disclosure):** ✅ Error messages include response body text only, never the Authorization header. `accessToken` is unexported.
- **T-11-02 (Denial of Service):** ✅ `context.WithTimeout(ctx, 10*time.Second)` prevents goroutine pile-up. Verified by timeout test.
- **T-11-03 (Tampering):** ✅ `apiBaseURL` is unexported, only settable within `adapters` package. Production uses constant.

## Self-Check: PASSED

- [x] `internal/adapters/whatsapp.go` exists and contains sendGraphAPI, SendMessage, graphAPIReadRequest
- [x] `internal/adapters/whatsapp_test.go` exists and contains 4 new test functions
- [x] Commit `393503d` exists in git log
- [x] Commit `e87e26a` exists in git log
- [x] `go build ./internal/adapters/...` exits 0
- [x] `go test ./... -count=1` exits 0 (all tests pass)
