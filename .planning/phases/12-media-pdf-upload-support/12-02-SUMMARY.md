---
phase: 12-media-pdf-upload-support
plan: 02
subsystem: core/orchestrator
tags: [file-upload, local-path, whatsapp, os-open]
dependency_graph:
  requires: [12-01]
  provides: [local-file-path-upload]
  affects: [internal/core/cmd_books.go]
tech_stack:
  added: []
  patterns: [os.PathSeparator prefix detection, os.Open for local files]
key_files:
  created: []
  modified:
    - internal/core/cmd_books.go
    - internal/core/cmd_books_test.go
decisions:
  - "strings.HasPrefix with os.PathSeparator for local path detection — unambiguous on Unix, cross-platform correct"
  - "Local file branch placed BEFORE URL parsing — early return avoids allowlist rejection"
metrics:
  duration: 2m24s
  completed: "2026-04-24T02:03:00Z"
---

# Phase 12 Plan 02: Local File Path Detection in handleFileUpload Summary

Local file path detection in handleFileUpload using os.PathSeparator prefix check and os.Open, bypassing CDN allowlist for WhatsApp adapter temp files.

## What Was Done

### Task 1: Add local file path detection to handleFileUpload
**Commit:** `edfae6e`
**Files:** `internal/core/cmd_books.go`

- Added `"os"` import to the import block
- Inserted local file path detection branch at the top of `handleFileUpload`, before the existing URL parsing logic
- `strings.HasPrefix(fu.URL, string(os.PathSeparator))` detects absolute paths from WhatsApp adapter's `os.CreateTemp`
- Local paths: `os.Open` → pass `*os.File` as `io.Reader` to `LoadBookFromReader`
- Non-existent local files: user-friendly "Failed to open uploaded file" error
- Existing URL-based uploads (Discord, Telegram CDN) unchanged — fall through to existing allowlist logic

### Task 2: Add tests for local file path handling
**Commit:** `ff3cd4a`
**Files:** `internal/core/cmd_books_test.go`

- Added `"os"` and `"strings"` imports
- `TestHandleFileUpload_LocalFilePath`: Creates real temp file, verifies local path enters local branch (sends "Processing..." message), NOT blocked by allowedUploadHosts. Mock PDF parser returns "PDF contains no text" as expected.
- `TestHandleFileUpload_LocalFilePath_NotFound`: Non-existent path returns "Failed to open uploaded file" error, NOT a URL blocking error.
- Existing `TestHandleFileUpload_BlockedHost` still passes unchanged.

## Verification Results

- `go build ./...` — ✅ clean build
- `go test ./internal/core/ -v -run "TestHandleFileUpload" -count=1` — ✅ all 3 tests pass
- `go test ./... -count=1` — ✅ all packages pass (adapters, core, database, repository, service)

## Deviations from Plan

None — plan executed exactly as written.

## Self-Check: PASSED

- [x] `internal/core/cmd_books.go` modified with local file path branch
- [x] `internal/core/cmd_books_test.go` modified with 2 new tests
- [x] Commit `edfae6e` exists
- [x] Commit `ff3cd4a` exists
- [x] All tests pass
- [x] No stubs or TODOs found
