---
phase: 12-media-pdf-upload-support
plan: "01"
subsystem: whatsapp-adapter
tags: [whatsapp, media-download, pdf-upload, webhook, adapter]
dependency_graph:
  requires: [Phase 10 WhatsApp adapter skeleton, Phase 11 Graph API integration]
  provides: [downloadMedia helper, document message webhook handling, FileUpload population]
  affects: [internal/adapters/whatsapp.go, internal/adapters/whatsapp_test.go]
tech_stack:
  added: []
  patterns: [2-step media download (resolve ID → CDN download), io.LimitReader size enforcement, temp file lifecycle management]
key_files:
  created: []
  modified:
    - internal/adapters/whatsapp.go
    - internal/adapters/whatsapp_test.go
decisions:
  - "downloadMedia uses own HTTP GET requests (not sendGraphAPI which is POST-only)"
  - "MIME type filter before dedup — non-PDF docs never marked as seen"
  - "Temp file cleanup after handler returns synchronously (not deferred)"
  - "context.Background() for downloadMedia call — matches existing read receipt pattern"
metrics:
  duration: "250s (~4 min)"
  completed: "2026-04-24"
  tasks_completed: 2
  tasks_total: 2
  files_modified: 2
  tests_added: 6
  tests_total_pass: 49
---

# Phase 12 Plan 01: WhatsApp Document Message Handling & Media Download Summary

2-step media download flow (resolve media ID via Graph API → download from CDN) with MIME type filtering, 10 MB size enforcement, io.LimitReader safety, and temp file lifecycle management in ProcessWebhook

## Tasks Completed

| Task | Name | Commit | Files |
|------|------|--------|-------|
| 1 | Add downloadMedia helper and document handling to ProcessWebhook | 67bba88 | internal/adapters/whatsapp.go |
| 2 | Add comprehensive tests for document message handling | 986ef10 | internal/adapters/whatsapp_test.go |

## Changes Made

### Task 1: downloadMedia helper + ProcessWebhook document handling

- Added `"os"` import for temp file operations
- Added `Document` struct to webhook payload with ID, Filename, MimeType, Sha256 fields
- Implemented `downloadMedia` method with 2-step flow:
  - Step 1: GET `/{media_id}` with Bearer token → parse CDN URL + file_size
  - Step 2: GET `{cdn_url}` with Bearer token → download to temp file via io.LimitReader
- Restructured ProcessWebhook message loop from `if msg.Type != "text" { continue }` to explicit `if msg.Type == "text"` and `if msg.Type == "document"` branches
- Non-PDF documents filtered before dedup (MIME check is first guard)
- 10 MB file size enforced at two levels: pre-download check on `file_size` field + io.LimitReader(maxFileSize+1) during download
- 30s combined timeout via context.WithTimeout for both download steps
- Temp file cleaned up after handler returns; also cleaned up if no handler registered or on download error paths

### Task 2: 6 new test functions

1. **TestWhatsAppAdapter_ProcessWebhook_DocumentMessage** — Happy path end-to-end with mock server for resolve + CDN
2. **TestWhatsAppAdapter_ProcessWebhook_NonPDFDocumentIgnored** — image/jpeg document → handler not called
3. **TestWhatsAppAdapter_ProcessWebhook_DocumentMediaResolveFails** — 401 on resolve → handler not called
4. **TestWhatsAppAdapter_ProcessWebhook_DocumentFileTooLarge** — 20 MB file_size → rejected before CDN download
5. **TestWhatsAppAdapter_ProcessWebhook_DocumentDeduplication** — Same webhook twice → handler called once
6. **TestWhatsAppAdapter_ProcessWebhook_DocumentMissingMediaID** — Empty document.id → handler not called

## Verification Results

- All 6 new document tests pass ✅
- All 43 existing adapter tests still pass ✅ (49 total)
- Full project test suite passes (`go test ./...`) ✅
- Full build succeeds (`go build ./...`) ✅

## Deviations from Plan

None — plan executed exactly as written.

## Threat Mitigations Applied

| Threat ID | Mitigation | Status |
|-----------|-----------|--------|
| T-12-01 (MIME tampering) | `msg.Document.MimeType != "application/pdf"` filter before any download | ✅ Implemented |
| T-12-02 (DoS via file size) | Pre-download `file_size` check + `io.LimitReader(maxFileSize+1)` during download | ✅ Implemented |
| T-12-03 (DoS via slow download) | 30s `context.WithTimeout` for combined 2-step flow | ✅ Implemented |
| T-12-04 (Temp file exhaustion) | `os.Remove(tmpPath)` after handler + on all error paths | ✅ Implemented |
| T-12-05 (Path traversal via filename) | User filename only in `FileUpload.Filename`; temp path from `os.CreateTemp` | ✅ Implemented |
| T-12-06 (Bearer token disclosure) | Token sent only to Graph API/CDN (Meta-controlled) | ✅ Accepted |
| T-12-07 (CDN URL spoofing) | URL from authenticated Graph API response | ✅ Accepted |

## Self-Check: PASSED

- [x] internal/adapters/whatsapp.go — modified, compiles
- [x] internal/adapters/whatsapp_test.go — modified, all tests pass
- [x] Commit 67bba88 — verified in git log
- [x] Commit 986ef10 — verified in git log
- [x] No stubs, no TODOs, no untracked files
