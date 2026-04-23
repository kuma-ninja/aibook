---
phase: 11-text-messaging-commands
plan: "02"
subsystem: adapters
tags: [whatsapp, dedup, read-receipt, sync-map, lifecycle, webhook]
dependency_graph:
  requires: [11-01 sendGraphAPI helper, graphAPIReadRequest struct, apiBaseURL field]
  provides: [Webhook dedup via sync.Map, read receipt goroutine, Connect/Disconnect lifecycle]
  affects: [WhatsApp message processing reliability, blue checkmarks UX]
tech_stack:
  added: []
  patterns: [sync.Map for concurrent dedup, fire-and-forget goroutine, ticker-based TTL cleanup, stopCh lifecycle]
key_files:
  created: []
  modified:
    - internal/adapters/whatsapp.go
    - internal/adapters/whatsapp_test.go
decisions:
  - "sync.Map chosen for dedup — lock-free concurrent reads, matches Go stdlib pattern for high-read workloads"
  - "5-minute TTL with 1-minute ticker — matches Meta's retry window without excessive memory"
  - "context.Background() for read receipt goroutine — fire-and-forget must outlive parent request"
  - "Connect/Disconnect lifecycle mirrors Telegram adapter pattern — consistent across adapters"
metrics:
  duration: 240s
  completed: "2026-04-23T18:33:51Z"
  tasks_completed: 2
  tasks_total: 2
  files_modified: 2
  tests_added: 8
  tests_total: 31
---

# Phase 11 Plan 02: Webhook Dedup & Read Receipts Summary

**One-liner:** sync.Map dedup drops duplicate webhook deliveries (LoadOrStore on message ID), fire-and-forget goroutine sends read receipts after handler dispatch, and Connect/Disconnect manage cleanup goroutine lifecycle.

## What Was Done

### Task 1: Implement dedup sync.Map, read receipt goroutine, and Connect/Disconnect lifecycle
**Commit:** `e59e4f6`

- Added `dedupEntry` struct with `seen time.Time` for TTL tracking
- Added 3 new fields to `WhatsAppAdapter`: `connected bool`, `seenMessages sync.Map`, `stopCh chan struct{}`
- Added dedup check in ProcessWebhook using `seenMessages.LoadOrStore(msg.ID, dedupEntry{...})` — duplicate message IDs are silently dropped with debug log
- Added fire-and-forget read receipt goroutine after handler dispatch — sends `graphAPIReadRequest` with `Status: "read"` via `sendGraphAPI(context.Background(), ...)`
- Replaced Connect no-op with lifecycle-aware version: creates `stopCh`, starts `cleanupDedup` goroutine, sets `connected = true`
- Replaced Disconnect no-op with lifecycle-aware version: closes `stopCh`, sets `connected = false`
- Added `cleanupDedup` method: 1-minute ticker, removes dedup entries older than 5 minutes via `seenMessages.Range`/`Delete`

### Task 2: Tests for dedup, read receipt, and Connect/Disconnect lifecycle
**Commit:** `287d683`

- Added `buildWebhookPayload` helper for constructing webhook JSON with specific message IDs
- Added 8 new tests:
  - `TestWhatsAppAdapter_ProcessWebhook_Dedup` — handler called exactly once for duplicate message IDs
  - `TestWhatsAppAdapter_ProcessWebhook_DedupDifferentIDs` — unique IDs each invoke handler
  - `TestWhatsAppAdapter_DedupCleanup` — 6-minute-old entries removed, 1-minute-old entries kept
  - `TestWhatsAppAdapter_ProcessWebhook_ReadReceipt` — verifies read receipt POST with correct message_id and status="read" via assert.Eventually
  - `TestWhatsAppAdapter_ReadReceipt_FailureIgnored` — handler completes even when read receipt returns 500
  - `TestWhatsAppAdapter_Connect_AlreadyConnected` — double connect returns "already connected" error
  - `TestWhatsAppAdapter_Disconnect_NotConnected` — disconnect before connect returns "not connected" error
- Updated existing tests:
  - `TestWhatsAppAdapter_Connect` — now verifies `connected` flag and `stopCh` initialization, with cleanup disconnect
  - `TestWhatsAppAdapter_Disconnect` — now connects first, verifies `connected = false` after disconnect
  - `TestWhatsAppAdapter_ProcessWebhook_TextMessage` — added discard httptest server for clean goroutine exit
  - `TestWhatsAppAdapter_ProcessWebhook_NonCommandMessage` — added discard httptest server for clean goroutine exit
- All 31 WhatsApp tests pass, full suite green (no regressions)

## Deviations from Plan

None — plan executed exactly as written.

## Requirements Satisfied

- **MSG-03:** Read receipts — after processing an incoming message, a fire-and-forget goroutine POSTs `{"messaging_product":"whatsapp","status":"read","message_id":"..."}` to Graph API, marking the message as read (blue checkmarks)
- **MSG-04:** Webhook deduplication — `sync.Map.LoadOrStore` ensures each WhatsApp message ID is processed exactly once, even if Meta retries delivery

## Threat Model Compliance

- **T-11-04 (DoS via seenMessages growth):** ✅ cleanupDedup goroutine runs every 1 minute, deletes entries older than 5 minutes. HMAC validation in Phase 10 prevents arbitrary injection.
- **T-11-05 (Spoofing via crafted message IDs):** ✅ Accepted — HMAC-SHA256 signature verification ensures only Meta-signed payloads reach ProcessWebhook.
- **T-11-06 (Repudiation via silent read receipt failure):** ✅ Accepted — failures logged with ⚠️ prefix, non-critical UX feature.
- **T-11-07 (DoS via read receipt goroutine pile-up):** ✅ Each goroutine bounded by sendGraphAPI's 10s context timeout. Rate bounded by Meta webhook delivery.

## Self-Check: PASSED

- [x] `internal/adapters/whatsapp.go` exists and contains dedupEntry, seenMessages, cleanupDedup, LoadOrStore, read receipt goroutine
- [x] `internal/adapters/whatsapp_test.go` exists and contains 8 new test functions
- [x] Commit `e59e4f6` exists in git log
- [x] Commit `287d683` exists in git log
- [x] `go build ./internal/adapters/...` exits 0
- [x] `go test ./... -count=1` exits 0 (all tests pass)
