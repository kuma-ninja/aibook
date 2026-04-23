# Project Research Summary

**Project:** AIBook v1.3 — WhatsApp Business Cloud API Adapter
**Domain:** WhatsApp Cloud API integration into existing multi-platform messaging bot
**Researched:** 2026-04-23
**Confidence:** HIGH

## Executive Summary

AIBook v1.3 adds WhatsApp as a third messaging platform alongside Discord and Telegram. The existing codebase already has a clean adapter pattern (`MessagingClient` interface) and even declares `PlatformWhatsApp` in `types.go`, making this a well-scoped integration. The WhatsApp Business Cloud API is a straightforward REST/JSON API requiring only 5-6 HTTP calls — no third-party Go library is needed or recommended. The entire implementation uses Go's standard library (`net/http`, `crypto/hmac`, `encoding/json`), adding zero new dependencies to `go.mod`.

The recommended approach is to implement a thin `WhatsAppAdapter` in `internal/adapters/whatsapp.go` that implements `MessagingClient`, registers webhook routes on the existing `:8080` HTTP server, and communicates with Meta's Graph API v23.0 for outbound messages and media downloads. The biggest architectural change is the shift from pull-based messaging (Discord WebSocket, Telegram long-polling) to push-based webhooks — Meta POSTs to your endpoint. This requires changing Azure Container App ingress from internal to external, which is a one-line Bicep change with HMAC signature verification providing access control.

The key risks are: (1) slow webhook responses causing Meta to retry and duplicate messages — mitigated by returning 200 OK immediately and processing asynchronously; (2) forgetting auth tokens on media downloads — WhatsApp media URLs require Bearer tokens unlike Discord/Telegram; (3) deploying with internal-only ingress — a known v1.2 setting that must be flipped before Meta can reach webhooks. All risks are well-documented with clear prevention strategies. The scope is tight: no template messages, no interactive buttons, no message queues — just text commands and PDF uploads via a clean adapter.

## Key Findings

### Recommended Stack

Zero new dependencies. The WhatsApp Cloud API surface is small enough (5 HTTP calls) that hand-rolling with Go stdlib is simpler and more consistent with the existing Telegram adapter pattern than adopting any library. The only viable Go library (`piusalfred/whatsapp` v0.0.51) was rejected due to requiring Go 1.25.1+ (project is on 1.24.3), pre-1.0 instability, and complexity overkill.

**Core technologies (all existing):**
- **Go 1.24.3 + `net/http`**: HTTP server (webhooks) + client (Graph API) — already used throughout
- **`crypto/hmac` + `crypto/sha256`**: Webhook signature verification (HMAC-SHA256) — Go stdlib, ~15 lines of code
- **`encoding/json`**: Marshal/unmarshal Graph API payloads — already used everywhere
- **PostgreSQL + `lib/pq`**: User/book/progress storage — no schema changes needed

**New configuration (4 env vars):**
- `WHATSAPP_ACCESS_TOKEN` — System User permanent token from Meta Business Suite
- `WHATSAPP_PHONE_NUMBER_ID` — Business phone number ID from Meta dashboard
- `WHATSAPP_VERIFY_TOKEN` — Arbitrary string for webhook subscription handshake
- `WHATSAPP_APP_SECRET` — For HMAC-SHA256 signature verification

### Expected Features

**Must have (table stakes for parity with Discord/Telegram):**
- Receive text messages via webhook (POST handler with signature verification)
- Send text messages via Graph API (single POST with auth header)
- Webhook subscription verification (GET challenge-response)
- HMAC-SHA256 signature verification on all incoming webhooks
- Command parsing from plain text messages (`!start`, `!next`, etc.)
- PDF file download from WhatsApp (2-step: resolve media ID → download binary with auth)
- Connect/Disconnect lifecycle implementing `MessagingClient` interface
- Config via environment variables (4 new env vars)

**Should have (differentiators, low cost):**
- Mark messages as read (blue checkmarks, single API call)
- Message deduplication (in-memory tracking of recent `wamid.*` IDs to handle Meta retries)
- Read receipt/status update filtering (ignore non-message webhooks)

**Defer (v2+):**
- Template messages (only needed for outbound marketing, not reactive bot)
- Interactive buttons/lists (adds complexity without value for text-command bot)
- Message splitting for >4096 chars (book chunks are 500 chars, AI responses rarely hit this)
- Multi-phone-number support
- WhatsApp Business Profile management

### Architecture Approach

The WhatsApp adapter fits cleanly into the existing architecture. A new `WhatsAppAdapter` struct implements `MessagingClient`, registers webhook routes on the shared `:8080` mux, and uses the same handler callback pattern as Discord and Telegram. The fundamental architectural shift is pull → push: instead of the adapter initiating a connection, Meta pushes webhook payloads to the bot. This requires external ingress but changes nothing about the orchestrator, services, or data layer.

**Major components:**
1. **WhatsAppAdapter** (`internal/adapters/whatsapp.go`) — NEW. Webhook handlers (GET verify + POST receive), Graph API client (send text, get media URL, download media), signature verification. Implements full `MessagingClient` interface.
2. **Shared HTTP Server** (`cmd/bot/main.go`) — MODIFIED. Extract `http.ServeMux`, pass to WhatsApp adapter for route registration. Health + webhook coexist on `:8080`.
3. **Config** (`internal/config/config.go`) — MODIFIED. Add 4 WhatsApp fields. Update validation to accept WhatsApp-only deployments.
4. **FileUpload** (`internal/adapters/types.go`) — MODIFIED. Add `AuthHeader string` field for WhatsApp media auth.
5. **CDN Allowlist** (`internal/core/cmd_books.go`) — MODIFIED. Add `lookaside.fbcdn.net` to `allowedUploadHosts`. Apply `AuthHeader` if present on download.
6. **Bicep template** — MODIFIED. `external: true` on ingress + 4 new secrets.

**Unchanged (platform-agnostic):** BotOrchestrator, BookSender, QueryHandler, all repositories, all services, Discord adapter, Telegram adapter.

### Critical Pitfalls

1. **Processing webhooks before returning 200** — Meta retries on timeout (~20s), causing duplicate messages. **Prevent:** Return 200 OK immediately, process in a goroutine. This is the #1 pitfall.
2. **Not filtering status updates** — Meta sends delivery/read receipts to the same webhook endpoint. Treating them as messages causes nil pointer panics. **Prevent:** Check `value.messages` exists and is non-empty before processing.
3. **Missing auth token on media download** — WhatsApp media URLs require Bearer token (unlike Discord/Telegram CDN URLs). First API call succeeds, download silently fails with 401. **Prevent:** Pass auth header through `FileUpload` struct.
4. **Container App ingress still internal** — v1.2 explicitly set `external: false`. If not updated, Meta can't reach webhooks. Works locally (ngrok), fails in production. **Prevent:** Bicep update is a Phase 1 task, not an afterthought.
5. **Token confusion** — Verify token, access token, and app secret are easily mixed up. **Prevent:** Clear naming in config and documentation with examples of each token's source.

## Implications for Roadmap

Based on dependency analysis, architecture boundaries, and pitfall mitigation, the work splits cleanly into 4 phases. Each phase is independently deployable and testable.

### Phase 1: Webhook Infrastructure & Skeleton Adapter
**Rationale:** Nothing works without a publicly reachable webhook that passes Meta's verification. This is the foundation with zero dependencies on later phases.
**Delivers:** Publicly accessible webhook endpoint that responds to Meta's verification challenge. Skeleton `MessagingClient` implementation. External ingress on Azure.
**Addresses:** Webhook verification (GET), webhook receive stub (POST), signature verification, config loading
**Avoids:** Pitfall 4 (internal ingress) by including Bicep change. Pitfall 6 (token confusion) by establishing clear config naming. Pitfall 1 (slow 200) by implementing respond-then-process from the start.

**Key tasks:**
- Refactor `main.go` to extract `http.ServeMux`
- Create `whatsapp.go` skeleton implementing `MessagingClient`
- Webhook verification handler (GET)
- Webhook receive handler (POST) with HMAC-SHA256 validation
- Update `config.go` with 4 new fields
- Update `createAdapters()` in `main.go`
- Update Bicep: `external: true` + new secrets

### Phase 2: Text Message Send/Receive
**Rationale:** Text messaging is the core loop. Once this works, all existing commands (`!help`, `!books`, `!start`, `!next`, `!pause`, `!status`) work through WhatsApp.
**Delivers:** Full text round-trip: receive user message via webhook → dispatch to orchestrator → send reply via Graph API. All text-based bot commands functional.
**Addresses:** Webhook payload parsing, `SendMessage()` via Graph API, `SendTyping()` via mark-as-read, handler callback wiring, status update filtering
**Avoids:** Pitfall 2 (status update noise) by filtering for `messages[]` array. Pitfall 10 (own-message loop) by filtering message source. Pitfall 8 (phone format) by using `from` field consistently as ChatID.

**Key tasks:**
- Parse webhook payloads into `IncomingMessage` (handle deeply nested JSON)
- Implement `SendMessage()` with Graph API POST
- Implement `SendTyping()` via mark-as-read API
- Wire handler callback (same pattern as Discord/Telegram)
- Filter status updates and non-message webhooks

### Phase 3: Media/File Support (PDF Uploads)
**Rationale:** Builds on working text flow. PDF upload enables feature parity with Discord/Telegram for book loading via WhatsApp. Can be deferred if books are pre-loaded.
**Delivers:** Users can send PDF files via WhatsApp and have them processed as books.
**Addresses:** PDF download (2-step media resolution), `AuthHeader` on `FileUpload`, CDN allowlist update
**Avoids:** Pitfall 3 (missing auth on media download) by adding Bearer token to both API calls.

**Key tasks:**
- Add `AuthHeader` field to `FileUpload` struct in `types.go`
- Handle `type: "document"` in webhook parser
- Resolve media ID → URL via Graph API
- Add `lookaside.fbcdn.net` to `allowedUploadHosts`
- Update `handleFileUpload` to apply `AuthHeader` if present

### Phase 4: Production Hardening & Documentation
**Rationale:** Polish after core functionality works end-to-end. Some items (dedup) become important with real usage but aren't blocking for initial deployment.
**Delivers:** Robustness, security hardening, and setup documentation for WhatsApp Business account configuration.
**Addresses:** Message deduplication, mark-as-read UX, error handling for Graph API failures, setup documentation
**Avoids:** Pitfall 1 (duplicate processing from retries) via message ID cache. Pitfall 7 (API version deprecation) via single constant.

**Key tasks:**
- Idempotency via in-memory message ID dedup (TTL-based)
- Graph API error handling (expired media URLs, rate limits)
- `SETUP_WHATSAPP.md` documentation (Meta Business account, phone verification, webhook subscription)
- Update README with WhatsApp instructions
- Graph API version constant (`v23.0`) audit

### Phase Ordering Rationale

- **Phases are strictly sequential by dependency:** Webhook infra (1) → text messaging (2) → media support (3) → hardening (4). Each phase builds on the previous.
- **Phase 1 is the riskiest** because it involves infrastructure changes (external ingress) and third-party integration (Meta webhook verification). Isolating it lets you validate the Meta ↔ Azure connection before writing business logic.
- **Phase 2 delivers the most value** — once text works, all existing bot commands immediately work on WhatsApp. This is the "it's alive" moment.
- **Phase 3 is optional for MVP** — books can be pre-loaded via other platforms. PDF upload is parity, not critical path.
- **Phase 4 is polish** — dedup and docs matter for production but not for proving the integration works.
- **All phases avoid the #1 pitfall** (slow webhook response) because Phase 1 establishes the respond-then-process pattern.

### Research Flags

Phases likely needing deeper research during planning:
- **Phase 1:** May need `/gsd-research-phase` for Bicep template specifics (exact secret injection syntax, ingress configuration options). Meta App Dashboard setup steps may need validation.
- **Phase 3:** Media download flow has nuances (CDN domain variations like `scontent.xx.fbcdn.net`, media URL expiration). Warrants a quick research pass.

Phases with standard patterns (skip research-phase):
- **Phase 2:** Well-documented Graph API send/receive. Webhook payload structure is thoroughly covered in research. Follows existing adapter patterns exactly.
- **Phase 4:** Standard hardening work (dedup, error handling, docs). No novel patterns.

## Confidence Assessment

| Area | Confidence | Notes |
|------|------------|-------|
| Stack | **HIGH** | Official Meta docs + Go library evaluation + direct go.mod inspection. Zero ambiguity — stdlib only. |
| Features | **HIGH** | Feature list derived from existing adapter parity + official API capabilities. MVP is well-scoped. |
| Architecture | **HIGH** | Full codebase analysis of existing adapters. WhatsApp adapter follows established patterns with one well-understood change (pull → push). |
| Pitfalls | **HIGH** | Sourced from official Meta docs (webhook timeouts, signature requirements), existing codebase patterns (auth'd downloads, CDN allowlist), and known deployment config (internal ingress). |

**Overall confidence: HIGH**

All research was sourced from official Meta documentation (via Context7), direct codebase inspection, and Go library evaluation. No findings rely on community blog posts or inference.

### Gaps to Address

- **Meta App Dashboard setup:** The exact steps for creating a WhatsApp Business app, verifying a phone number, and subscribing to webhooks are operational (not code). Need a setup guide (Phase 4).
- **CDN domain exhaustiveness:** WhatsApp media may be served from `lookaside.fbcdn.net`, `scontent.xx.fbcdn.net`, or other Meta CDN subdomains. The allowlist may need expansion during testing.
- **Test phone number:** Meta provides test phone numbers for development. The workflow for switching from test to production number should be documented.
- **Token refresh:** System User permanent tokens don't expire, but if the app uses short-lived tokens, refresh logic would be needed. Confirm token type during setup.

## Sources

### Primary (HIGH confidence)
- Meta WhatsApp Cloud API Get Started — https://developers.facebook.com/docs/whatsapp/cloud-api/get-started
- Meta WhatsApp Cloud API Reference — https://developers.facebook.com/docs/whatsapp/cloud-api/reference
- Meta WhatsApp Cloud API docs via Context7 — `/websites/developers_facebook_business-messaging_whatsapp_v4`
- `piusalfred/whatsapp` Go library docs via Context7 — `/piusalfred/whatsapp`
- `piusalfred/whatsapp` GitHub — https://github.com/piusalfred/whatsapp (go.mod inspection for version requirements)
- Azure Container Apps ingress docs via Context7 — `/websites/learn_microsoft_en-us_azure`
- Existing codebase — `internal/adapters/*.go`, `cmd/bot/main.go`, `internal/config/config.go`, `internal/core/cmd_books.go`

### Secondary (MEDIUM confidence)
- GitHub search for WhatsApp Cloud API Go libraries — GitHub Search API (evaluated 4 libraries, all rejected)

### Tertiary (LOW confidence)
- None — all findings are primary-sourced

---
*Research completed: 2026-04-23*
*Ready for roadmap: yes*
