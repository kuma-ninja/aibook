# Roadmap: AIBook

## Milestones

- ✅ **v1.1 Housekeeping** — Phases 1-6 (shipped 2026-04-22)
- ✅ **v1.2 Deployment & CI/CD** — Phases 7-9 (shipped 2026-04-23)
- 🚧 **v1.3 WhatsApp Adapter** — Phases 10-13 (in progress)

## Phases

<details>
<summary>✅ v1.1 Housekeeping (Phases 1-6) — SHIPPED 2026-04-22</summary>

- [x] Phase 1: Immediate Fixes (2/2 plans) — security gaps + bug fixes
- [x] Phase 2: Tech Debt Cleanup (3/3 plans) — naming, docs, duplicate types
- [x] Phase 3: Security Hardening & Spoiler Fix (2/2 plans) — upload validation, input sanitization, FilterContext
- [x] Phase 4: Orchestrator Refactor (1/1 plan) — file split + panic recovery + per-user queries
- [x] Phase 5: Performance (2/2 plans) — sliding window context, async delivery, sent_messages decoupling
- [x] Phase 6: Test Coverage (5/5 plans) — 100+ tests across core, service, repository layers

Full details: [milestones/v1.1-ROADMAP.md](milestones/v1.1-ROADMAP.md)

</details>

<details>
<summary>✅ v1.2 Deployment & CI/CD (Phases 7-9) — SHIPPED 2026-04-23</summary>

- [x] Phase 7: Repo Cleanup & Deploy Structure (1/1 plan) — binary removal, .github/infra/, secrets docs
- [x] Phase 8: CI Pipeline & Health Endpoint (2/2 plans) — GitHub Actions CI, /healthz endpoint
- [x] Phase 9: CD Pipeline & Production Deploy (2/2 plans) — CD workflow, ACR, OIDC, Bicep deploy

Full details: [milestones/v1.2-ROADMAP.md](milestones/v1.2-ROADMAP.md)

</details>

### 🚧 v1.3 WhatsApp Adapter (In Progress)

**Milestone Goal:** Add WhatsApp Business Cloud API as a third messaging platform with full feature parity alongside Discord and Telegram.

- [x] **Phase 10: Webhook Infrastructure & Skeleton Adapter** - Publicly reachable webhook with Meta verification, signature validation, and skeleton MessagingClient (completed 2026-04-23)
- [x] **Phase 11: Text Messaging & Commands** - Full text round-trip: receive messages, dispatch commands, send replies via Graph API (completed 2026-04-23)
- [x] **Phase 12: Media/PDF Upload Support** - PDF file upload via WhatsApp with 2-step media download flow (completed 2026-04-24)
- [x] **Phase 13: Documentation & Setup Guide** - Meta Business account setup guide and WhatsApp configuration docs (completed 2026-04-25)

## Phase Details

### Phase 10: Webhook Infrastructure & Skeleton Adapter
**Goal**: Meta can reach the bot's webhook endpoint and verify the subscription
**Depends on**: Phase 9 (CD pipeline must exist to deploy infrastructure changes)
**Requirements**: WHOOK-01, WHOOK-02, WHOOK-03, WHOOK-04, WHOOK-05, CFG-01, CFG-02
**Success Criteria** (what must be TRUE):
  1. Meta's webhook verification request (GET /webhook) receives a correct hub.challenge response and subscription succeeds
  2. Incoming POST webhooks are validated via HMAC-SHA256 signature — invalid signatures are rejected with 403
  3. Bot returns 200 OK immediately on webhook receipt before processing the message payload
  4. Azure Container App accepts external traffic so Meta can deliver webhooks to the bot
  5. WhatsApp adapter starts and stops cleanly via MessagingClient Connect/Disconnect lifecycle using 4 environment variables
**Plans:** 2/2 plans complete
Plans:
- [x] 10-01-PLAN.md — Config + WhatsApp adapter skeleton + HMAC signature validation + tests
- [x] 10-02-PLAN.md — Webhook handlers wiring + Bicep external ingress + CD pipeline + .env.example

### Phase 11: Text Messaging & Commands
**Goal**: Users can interact with the bot through WhatsApp using all existing commands
**Depends on**: Phase 10
**Requirements**: MSG-01, MSG-02, MSG-03, MSG-04
**Success Criteria** (what must be TRUE):
  1. User sends a text message on WhatsApp and receives the bot's response in the same chat
  2. All six commands work via WhatsApp: !start, !next, !pause, !status, !books, !ask
  3. Incoming messages show blue checkmarks (read receipts) after the bot processes them
  4. Duplicate webhook deliveries from Meta are deduplicated — user sees only one bot response per message
**Plans:** 2/2 plans complete
Plans:
- [x] 11-01-PLAN.md — Graph API send helper + SendMessage replacement + tests
- [x] 11-02-PLAN.md — Webhook dedup (sync.Map) + read receipts + Connect/Disconnect lifecycle + tests

### Phase 12: Media/PDF Upload Support
**Goal**: Users can upload PDF books via WhatsApp and have them processed for reading
**Depends on**: Phase 11
**Requirements**: MEDIA-01, MEDIA-02
**Success Criteria** (what must be TRUE):
  1. User sends a PDF file in WhatsApp and the bot loads it as a new book available for reading
  2. Bot correctly resolves WhatsApp media IDs and downloads files using Bearer token authentication
**Plans:** 2/2 plans complete
Plans:
- [x] 12-01-PLAN.md — WhatsApp media download & document message handling in ProcessWebhook
- [x] 12-02-PLAN.md — Orchestrator local file path support in handleFileUpload

### Phase 13: Documentation & Setup Guide
**Goal**: A new user can set up and configure the WhatsApp adapter from documentation alone
**Depends on**: Phase 12
**Requirements**: DOC-01, DOC-02
**Success Criteria** (what must be TRUE):
  1. README contains step-by-step Meta Business account setup guide covering app creation, phone number registration, and webhook configuration
  2. README documents all WhatsApp-specific environment variables with descriptions and example values
**Plans:** 1/1 plans complete
Plans:
- [x] 13-01-PLAN.md — WhatsApp secrets table rows + setup guide section + QUICKSTART.md update

## Progress

| Phase | Milestone | Plans Complete | Status | Completed |
|-------|-----------|----------------|--------|-----------|
| 1. Immediate Fixes | v1.1 | 2/2 | Complete | 2026-04-21 |
| 2. Tech Debt Cleanup | v1.1 | 3/3 | Complete | 2026-04-21 |
| 3. Security & Spoiler | v1.1 | 2/2 | Complete | 2026-04-21 |
| 4. Orchestrator Refactor | v1.1 | 1/1 | Complete | 2026-04-22 |
| 5. Performance | v1.1 | 2/2 | Complete | 2026-04-22 |
| 6. Test Coverage | v1.1 | 5/5 | Complete | 2026-04-22 |
| 7. Repo Cleanup & Deploy Structure | v1.2 | 1/1 | Complete | 2026-04-22 |
| 8. CI Pipeline & Health Endpoint | v1.2 | 2/2 | Complete | 2026-04-23 |
| 9. CD Pipeline & Production Deploy | v1.2 | 2/2 | Complete | 2026-04-23 |
| 10. Webhook Infrastructure & Skeleton Adapter | v1.3 | 2/2 | Complete    | 2026-04-23 |
| 11. Text Messaging & Commands | v1.3 | 2/2 | Complete    | 2026-04-23 |
| 12. Media/PDF Upload Support | v1.3 | 2/2 | Complete    | 2026-04-24 |
| 13. Documentation & Setup Guide | v1.3 | 1/1 | Complete   | 2026-04-25 |
