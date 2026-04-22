---
phase: 03-security-hardening-spoiler-fix
plan: "01"
subsystem: core/orchestrator
tags: [security, ssrf, input-sanitization, file-upload]
dependency_graph:
  requires: []
  provides:
    - "Secure handleFileUpload with URL validation, size limit, timeout, and title sanitization"
  affects:
    - internal/core/orchestrator.go
tech_stack:
  added: []
  patterns:
    - "CDN allowlist for SSRF prevention"
    - "context.WithTimeout for download timeout"
    - "io.LimitReader for response body size cap"
    - "strings.NewReplacer for markdown escaping"
    - "unicode.IsControl for control character stripping"
key_files:
  created: []
  modified:
    - internal/core/orchestrator.go
decisions:
  - "Used map[string]bool for allowlist (fast lookup, extensible)"
  - "50 MB limit checked via both Content-Length header and io.LimitReader safety net"
  - "Markdown escaper covers *, _, `, ~, |, > characters"
metrics:
  duration: "2m 18s"
  completed: "2026-04-22T03:59:31Z"
  tasks_completed: 2
  tasks_total: 2
  files_modified: 1
requirements_completed:
  - SEC-02
  - SEC-03
---

# Phase 03 Plan 01: Secure File Upload Handler Summary

**One-liner:** SSRF prevention via CDN allowlist, 50MB size cap with LimitReader safety net, 30s download timeout, and title sanitization (control char strip + markdown escape + 200-rune truncation)

## Tasks Completed

| # | Task | Commit | Key Changes |
|---|------|--------|-------------|
| 1 | Add URL validation, size limit, and timeout (SEC-02) | `9befff7` | CDN allowlist, 30s timeout, 50MB Content-Length + LimitReader, replaced bare http.Get |
| 2 | Add title sanitization (SEC-03) | `2f512b9` | sanitizeTitle function, markdownEscaper, 200-rune truncation, control char stripping |

## Changes Made

### Task 1: URL Validation, Size Limit, Timeout (SEC-02)

- Added `allowedUploadHosts` package-level map with `cdn.discordapp.com` and `api.telegram.org`
- Replaced bare `http.Get(fu.URL)` with `url.Parse` → hostname allowlist check → `http.NewRequestWithContext` with 30-second timeout → `http.DefaultClient.Do`
- Added `const maxFileSize int64 = 50 * 1024 * 1024` with Content-Length pre-check
- Wrapped response body with `io.LimitReader(resp.Body, maxFileSize)` as safety net
- Added `"io"` and `"net/url"` imports

### Task 2: Title Sanitization (SEC-03)

- Added `markdownEscaper` using `strings.NewReplacer` for `*`, `_`, `` ` ``, `~`, `|`, `>`
- Added `sanitizeTitle(title string, maxLen int) string` function:
  - Strips control characters via `strings.Map` + `unicode.IsControl`
  - Truncates to `maxLen` runes (called with 200)
  - Escapes markdown special characters
  - Trims whitespace
- Inserted `title = sanitizeTitle(title, 200)` call after `.pdf`/`.PDF` suffix stripping
- Added `"unicode"` import

## Deviations from Plan

None — plan executed exactly as written.

## Verification Results

- `go build ./internal/core/...` — PASS
- No bare `http.Get(` in orchestrator.go — PASS
- `allowedUploadHosts[parsedURL.Hostname()]` present — PASS
- `context.WithTimeout` present — PASS
- `maxFileSize` / `io.LimitReader` present — PASS
- `sanitizeTitle(title, 200)` present — PASS
- `unicode.IsControl` present — PASS

**Note:** Pre-existing build failures exist in `cmd/bot/main.go` (`NewAntiSpoilerGuard` signature mismatch) and DB tests fail without PostgreSQL. These are unrelated to this plan's changes.

## Threat Surface Scan

No new threat surface introduced. All changes reduce existing attack surface:
- SSRF vector closed by CDN allowlist (T-03-01 mitigated)
- Memory exhaustion vector closed by size limit (T-03-03 mitigated)
- Title injection vector closed by sanitization (T-03-02 mitigated)
