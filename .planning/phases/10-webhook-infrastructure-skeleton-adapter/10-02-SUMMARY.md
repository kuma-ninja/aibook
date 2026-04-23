---
phase: 10-webhook-infrastructure-skeleton-adapter
plan: "02"
subsystem: whatsapp-webhook-infrastructure
tags: [whatsapp, webhook, bicep, cd-pipeline, ingress, infrastructure]
dependency_graph:
  requires: [10-01]
  provides: [whatsapp-webhook-handlers, external-ingress, whatsapp-cd-secrets]
  affects: [cmd/bot/main.go, .github/infra/main.bicep, .github/workflows/cd.yml, .env.example]
tech_stack:
  added: []
  patterns: [closure-capture-adapter, goroutine-async-processing, 1mb-body-limit, secure-bicep-params]
key_files:
  created: []
  modified:
    - cmd/bot/main.go
    - .github/infra/main.bicep
    - .github/workflows/cd.yml
    - .env.example
decisions:
  - "Webhook /webhook registered on healthMux alongside /healthz — single HTTP server on :8080"
  - "whatsappAdapter captured by closure in webhook handler — nil-safe checks for unconfigured state"
  - "WHATSAPP_PHONE_NUMBER_ID uses plain Bicep value (non-sensitive ID), other 3 use @secure + secretRef"
metrics:
  duration: 175s
  completed: "2026-04-23T11:42:00Z"
  tasks_completed: 2
  tasks_total: 2
  files_created: 0
  files_modified: 4
---

# Phase 10 Plan 02: Webhook Handlers, Infrastructure & CD Pipeline Summary

Webhook GET/POST handlers on healthMux with 1MB body limit and HMAC validation, Bicep external ingress with WhatsApp secrets, CD pipeline WhatsApp params in both deploy steps, .env.example documentation

## Tasks Completed

### Task 1: Wire webhook handlers + WhatsApp adapter creation in main.go
- **Commit:** 4d58429
- Added `"io"` import for body reading
- Updated `createAdapters()` signature to return `*adapters.WhatsAppAdapter` alongside the adapter slice
- Added WhatsApp adapter creation when `WHATSAPP_ACCESS_TOKEN` is configured
- Registered `/webhook` handler on `healthMux` with GET and POST method handling
- GET handler: verifies `hub.mode=subscribe` + `hub.verify_token` match, returns `hub.challenge` with 200 OK
- POST handler: nil-checks whatsappAdapter, reads body with `io.LimitReader` (1MB), validates HMAC-SHA256 signature, returns 200 OK immediately, spawns goroutine for async processing
- Invalid GET returns 403, invalid signature returns 403, unknown methods return 405
- `go build ./cmd/bot/...` succeeds

### Task 2: Azure Bicep external ingress + WhatsApp secrets + CD pipeline + .env.example
- **Commit:** b4e3451
- Added 4 WhatsApp Bicep parameters (3 `@secure()`, 1 plain) with empty string defaults
- Changed ingress from `external: false` to `external: true` for Meta webhook delivery
- Added 3 WhatsApp secrets to Container App secrets array
- Added 4 WHATSAPP_* env vars to container env array (3 secretRef, 1 value)
- Updated Bicep comment to reflect external ingress purpose
- Added WhatsApp secret params to both "Provision infrastructure" and "Deploy application" CD steps
- Added WhatsApp section to `.env.example` with all-or-nothing documentation note
- All tests pass: `go test ./...`

## Deviations from Plan

None — plan executed exactly as written.

## Known Stubs

None in this plan. Stubs from Plan 01 (SendMessage/SendTyping no-ops) remain unchanged.

## Threat Surface Verification

All threat model mitigations from the plan are implemented:
- **T-10-06 (Spoofing GET):** Verify token comparison before returning challenge; 403 for invalid; nil-check whatsappAdapter ✓
- **T-10-07 (Spoofing POST):** HMAC-SHA256 signature validation via `ValidateSignature()` before processing ✓
- **T-10-08 (DoS POST):** `io.LimitReader(r.Body, 1<<20)` limits body to 1MB ✓
- **T-10-09 (Info Disclosure Bicep):** Sensitive values use `@secure()` param decorator + `secretRef` in env mapping; phone number ID uses plain `value` ✓
- **T-10-10 (DoS External Ingress):** Accepted — /healthz is read-only DB ping, /webhook protected by HMAC, Azure Container Apps has built-in DDoS protection ✓
- **T-10-11 (Info Disclosure Rejection):** Logs "Invalid webhook signature" but never logs payload body or signature header value ✓

## Self-Check: PASSED

```
FOUND: cmd/bot/main.go (modified)
FOUND: .github/infra/main.bicep (modified)
FOUND: .github/workflows/cd.yml (modified)
FOUND: .env.example (modified)
FOUND: 4d58429 (Task 1 commit)
FOUND: b4e3451 (Task 2 commit)
```
