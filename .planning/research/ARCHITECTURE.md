# Architecture Patterns: WhatsApp Business Cloud API Adapter

**Domain:** WhatsApp Cloud API integration into existing multi-platform messaging bot
**Researched:** 2025-07-18
**Confidence:** HIGH (official Meta docs + Go library docs via Context7 + full codebase analysis)

## Current Architecture Snapshot

```
                    ┌────────────┐
                    │  main.go   │
                    │  (cmd/bot) │
                    └─────┬──────┘
                          │ creates adapters + orchestrators
              ┌───────────┼───────────┐
              ▼           ▼           ▼
      ┌──────────┐ ┌──────────┐ ┌──────────┐
      │ Discord  │ │ Telegram │ │ WhatsApp │ ← NEW
      │ Adapter  │ │ Adapter  │ │ Adapter  │
      └────┬─────┘ └────┬─────┘ └────┬─────┘
           │             │             │
           ▼             ▼             ▼
      ┌──────────────────────────────────┐
      │     MessagingClient interface    │
      │  SendMessage / SendTyping /      │
      │  OnMessage / Connect / Disconnect│
      └────────────────┬─────────────────┘
                       │ each adapter gets its own
                       ▼
              ┌─────────────────┐
              │ BotOrchestrator │ (one per adapter)
              └────────┬────────┘
                       │ dispatches to
           ┌───────────┼───────────┐
           ▼           ▼           ▼
      cmd_books   cmd_reading   cmd_status / query
```

### Key Observations From Codebase

1. **One orchestrator per adapter** — `main.go` loops through `createAdapters()`, creates a `BotOrchestrator` per adapter, each with its own `BookSender` and `MessagingClient`.
2. **Pull-based adapters** — Discord uses WebSocket (discordgo), Telegram uses long-polling (`GetUpdatesChan`). Both internally call the registered `handler` callback.
3. **Health server on :8080** — Inline `http.ServeMux` in `main.go` serving `/healthz`. Runs as a goroutine.
4. **Internal-only ingress** — Bicep sets `external: false` on Container App ingress. Probes can hit `:8080` internally but nothing is exposed to the internet.
5. **CDN allowlist for uploads** — `allowedUploadHosts` map in `cmd_books.go` gates file downloads (SSRF protection). Currently: `cdn.discordapp.com`, `api.telegram.org`.
6. **Platform already declared** — `PlatformWhatsApp Platform = "whatsapp"` exists in `types.go`.

## Recommended Architecture: WhatsApp Adapter Integration

### The Fundamental Shift: Pull → Push

Discord and Telegram adapters are **pull-based**: they initiate outbound connections (WebSocket / long-poll) and receive messages on those connections. WhatsApp Cloud API is **push-based**: Meta POSTs webhook payloads to **your** HTTP endpoint. This is the single biggest architectural change.

**Impact:** The bot must expose a publicly reachable HTTPS endpoint. This means:
- Container App ingress changes from `external: false` to `external: true`
- The existing `:8080` HTTP server gains webhook routes alongside `/healthz`
- Meta verifies your endpoint before sending webhooks (GET challenge-response)

### Component Architecture

```
                                    INTERNET
                                       │
                    ┌──────────────────┼──────────────────┐
                    │  Azure Container App (:8080)         │
                    │                  │                    │
                    │    ┌─────────────▼──────────────┐    │
                    │    │  Shared HTTP Server (mux)  │    │
                    │    │                            │    │
                    │    │  GET  /healthz  → health   │    │
                    │    │  GET  /webhook  → verify   │    │
                    │    │  POST /webhook  → receive  │    │
                    │    └─────┬──────────────────────┘    │
                    │          │                            │
                    │          ▼                            │
                    │    ┌───────────────┐                  │
                    │    │   WhatsApp    │                  │
                    │    │   Adapter     │                  │
                    │    │              │                  │
                    │    │ webhook ──────┤ OnMessage(h)     │
                    │    │ handler       │ → h(IncomingMsg) │
                    │    │              │                  │
                    │    │ Graph API ◄───┤ SendMessage()    │
                    │    │ client        │ SendTyping()     │
                    │    └───────────────┘                  │
                    │                                       │
                    │    ┌───────────────┐  ┌────────────┐ │
                    │    │ Discord Adapt │  │ Telegram   │ │
                    │    │ (WebSocket)   │  │ (LongPoll) │ │
                    │    └───────────────┘  └────────────┘ │
                    └──────────────────────────────────────┘
                                       │
                    ┌──────────────────┼──────────────────┐
                    │          Graph API (v23.0)           │
                    │  POST /{phone_id}/messages → send   │
                    │  GET  /{media_id}          → info   │
                    │  GET  {media_url}          → download│
                    └─────────────────────────────────────┘
```

### Component Boundaries

| Component | Responsibility | Communicates With | New/Modified |
|-----------|---------------|-------------------|--------------|
| **WhatsAppAdapter** | Implements `MessagingClient` — webhook receive, Graph API send | Shared HTTP server (inbound), Graph API (outbound), BotOrchestrator (callback) | **NEW** |
| **Shared HTTP Server** | Routes `/healthz` + `/webhook` on `:8080` | WhatsAppAdapter, health check, Azure liveness probe | **MODIFIED** (add webhook routes) |
| **Config** | WhatsApp env vars: token, phone ID, verify token, app secret | main.go | **MODIFIED** (add 4 new fields) |
| **Bicep template** | Container App ingress `external: true`, new secrets | Azure ARM | **MODIFIED** |
| **cmd_books.go** | CDN allowlist for file downloads | WhatsApp media URLs | **MODIFIED** (add `*.fbcdn.net` or Graph API host) |
| **BotOrchestrator** | Command dispatch, user management | Unchanged — adapter-agnostic | **UNCHANGED** |
| **BookSender** | Chunk delivery | Unchanged | **UNCHANGED** |
| **QueryHandler** | AI Q&A | Unchanged | **UNCHANGED** |
| **All repositories** | Data layer | Unchanged | **UNCHANGED** |

### New Component: WhatsAppAdapter

```
internal/adapters/whatsapp.go

WhatsAppAdapter struct {
    // Config
    accessToken   string
    phoneNumberID string
    verifyToken   string   // For webhook subscription verification
    appSecret     string   // For payload signature validation (X-Hub-Signature-256)

    // HTTP server reference
    mux           *http.ServeMux  // Shared mux — registers /webhook routes

    // State
    handler       func(msg IncomingMessage)
    mu            sync.RWMutex
    httpClient    *http.Client   // For Graph API calls + media downloads
}
```

**Why no third-party library:** The `piusalfred/whatsapp` Go library exists and is well-structured, but for this project the API surface is small (send text, receive webhook, download media). The existing codebase hand-rolls HTTP calls for Telegram's `resolveFileURL` and uses simple REST patterns throughout. Rolling a thin WhatsApp client keeps the dependency count low and aligns with the codebase's existing style. If complexity grows (templates, interactive messages), the library can be adopted later.

**Alternative considered:** Using `piusalfred/whatsapp` — it provides webhook validation, message sending, and media operations out of the box. It's a viable option if you prefer not hand-rolling, but it introduces a moderately complex dependency with its own config/reader patterns that differ from this project's style. **Decision: hand-roll initially, same as Telegram adapter.**

## Data Flow

### Inbound Message Flow (Webhook → Orchestrator)

```
1. Meta POSTs to https://{app-fqdn}/webhook
   Headers: X-Hub-Signature-256 = sha256={hmac}
   Body: { "object": "whatsapp_business_account", "entry": [...] }

2. WhatsAppAdapter.webhookHandler(w, r):
   a. Validate X-Hub-Signature-256 using HMAC-SHA256(body, appSecret)
   b. Respond 200 OK immediately (Meta requires fast response, retries on timeout)
   c. Parse notification body
   d. For each message in entry[].changes[].value.messages[]:
      - Extract: from (phone), id, timestamp, type, text/document/image
      - Normalize to adapters.IncomingMessage
      - If type == "document" && mime == "application/pdf":
        → Get media URL: GET https://graph.facebook.com/v23.0/{media_id}
        → Set FileUpload{URL: media_url, ...} (adapter resolves URL before passing up)
      - Call handler(msg)  ← same callback path as Discord/Telegram

3. BotOrchestrator.handleMessage(msg) — completely unchanged
```

### Outbound Message Flow (Orchestrator → Graph API)

```
1. BotOrchestrator calls adapter.SendMessage(ctx, OutgoingMessage{ChatID, Text})

2. WhatsAppAdapter.SendMessage:
   POST https://graph.facebook.com/v23.0/{phoneNumberID}/messages
   Headers: Authorization: Bearer {accessToken}, Content-Type: application/json
   Body: {
     "messaging_product": "whatsapp",
     "to": chatID,         ← user's phone number (from webhook "from" field)
     "type": "text",
     "text": { "body": text }
   }

   Returns: { "messages": [{"id": "wamid.xxx"}] }
```

### Webhook Verification Flow (One-time subscription setup)

```
Meta sends GET /webhook?hub.mode=subscribe&hub.verify_token={token}&hub.challenge={challenge}

WhatsAppAdapter.verifyHandler(w, r):
  if r.URL.Query().Get("hub.verify_token") == adapter.verifyToken:
    w.Write([]byte(r.URL.Query().Get("hub.challenge")))
    return 200
  else:
    return 403
```

### Media Download Flow (PDF uploads via WhatsApp)

```
1. Webhook arrives with message type "document", containing media ID (not URL)
2. Adapter calls: GET https://graph.facebook.com/v23.0/{media_id}
   Authorization: Bearer {accessToken}
   → Returns: { "url": "https://lookaside.fbcdn.net/...", "mime_type": "...", "sha256": "...", "file_size": N }
3. Adapter sets FileUpload.URL = media_url
4. Existing handleFileUpload in cmd_books.go downloads from that URL
   ⚠️ REQUIRES: Adding "lookaside.fbcdn.net" to allowedUploadHosts
   ⚠️ REQUIRES: Authorization header on the download request (WhatsApp media URLs need Bearer token)
```

**Critical difference from Discord/Telegram:** WhatsApp media download URLs require an `Authorization: Bearer` header. Discord/Telegram CDN URLs are public. This means `handleFileUpload` in `cmd_books.go` either needs to:
- (a) Accept an optional auth header in `FileUpload` struct, or
- (b) Have the WhatsApp adapter download the media itself and pass the bytes/reader, or
- (c) Have the WhatsApp adapter re-upload to a temporary public URL

**Recommendation: Option (a)** — Add an optional `AuthHeader string` field to `FileUpload`. The WhatsApp adapter sets it; Discord/Telegram leave it empty. The download code in `cmd_books.go` applies it if present. Minimal change, no breaking changes.

## Patterns to Follow

### Pattern 1: Shared HTTP Server with Injected Mux

**What:** Pass the `*http.ServeMux` from `main.go` to the WhatsApp adapter so it can register `/webhook` routes. The health server and webhook share the same `:8080` listener.

**When:** Always — there's no need for a second HTTP port.

**Example:**
```go
// main.go — modified health server setup
mux := http.NewServeMux()
mux.HandleFunc("/healthz", healthHandler)

// WhatsApp adapter registers its routes on same mux
if whatsappAdapter != nil {
    whatsappAdapter.RegisterRoutes(mux)
}

healthServer := &http.Server{Addr: ":8080", Handler: mux}
```

**Why:** Single port, single listener, matches Container App's `targetPort: 8080` config. No Bicep port changes needed.

### Pattern 2: Respond-Then-Process for Webhooks

**What:** Return `200 OK` to Meta immediately, then process the message asynchronously. Meta times out after ~20 seconds and will retry, potentially causing duplicate processing.

**When:** Always for WhatsApp webhook handlers.

**Example:**
```go
func (w *WhatsAppAdapter) webhookHandler(rw http.ResponseWriter, r *http.Request) {
    // Read and validate body
    body, _ := io.ReadAll(r.Body)
    if !w.validateSignature(r, body) {
        rw.WriteHeader(http.StatusForbidden)
        return
    }

    // ACK immediately
    rw.WriteHeader(http.StatusOK)

    // Process async (already on a goroutine from net/http)
    go w.processNotification(body)
}
```

### Pattern 3: Phone Number as ChatID

**What:** Use the sender's WhatsApp phone number (the `from` field in webhooks) as `ChatID` in `IncomingMessage`. This is the natural identifier — replies go back to this phone number.

**When:** Always. WhatsApp conversations are phone-number-based, not channel-based.

**Note:** The `phone_number_id` in metadata is **your** business phone number, not the sender's. Use `messages[].from` for the user's phone number.

### Pattern 4: Webhook Signature Verification (HMAC-SHA256)

**What:** Every POST to `/webhook` must be verified using the `X-Hub-Signature-256` header.
**When:** Always — this is a security requirement, not optional.
**Example:**

```go
func (w *WhatsAppAdapter) verifySignature(body []byte, signature string) bool {
    mac := hmac.New(sha256.New, []byte(w.appSecret))
    mac.Write(body)
    expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
    return hmac.Equal([]byte(expected), []byte(signature))
}
```

### Pattern 5: Connect as No-Op, Routes Pre-Registered

**What:** Unlike Discord/Telegram where `Connect()` opens an outbound connection, WhatsApp's `Connect()` is a validation-only step (verify token is set, test a Graph API call). The webhook routes are already registered via `RegisterRoutes()` which is called before `Connect()`.

**When:** WhatsApp adapter only.

### Pattern 6: Graph API Version as Constant

**What:** Define `const graphAPIVersion = "v23.0"` rather than sprinkling version strings through the code.
**When:** Always. Meta deprecates API versions; a single constant makes upgrades trivial.

## Anti-Patterns to Avoid

### Anti-Pattern 1: Separate HTTP Server for Webhooks
**What:** Starting a second HTTP listener on a different port (e.g., `:8081`) for webhooks.
**Why bad:** Azure Container Apps only exposes one target port per app. You'd need a second Container App or a reverse proxy. Massive overcomplication.
**Instead:** Share the existing `:8080` mux. Health + webhook coexist.

### Anti-Pattern 2: Blocking Webhook Response While Processing
**What:** Processing the full message (AI queries, DB lookups, file downloads) before responding 200 to Meta.
**Why bad:** Meta's webhook delivery has a ~20s timeout. AI queries can take 10-30s. Timeout → retry → duplicate messages → confused users.
**Instead:** ACK immediately, process in background. Meta doesn't need your processing result.

### Anti-Pattern 3: Using WhatsApp Message ID as Internal ChatID
**What:** Using `wamid.xxx` (the message ID) instead of the phone number as ChatID.
**Why bad:** `wamid` is per-message, not per-conversation. All existing user/progress queries use ChatID (= conversation identifier).
**Instead:** Use `messages[].from` (phone number) as ChatID consistently.

### Anti-Pattern 4: Downloading Media Without Bearer Token
**What:** Trying to GET the WhatsApp media URL without the Authorization header.
**Why bad:** Unlike Discord/Telegram CDN URLs, WhatsApp media URLs (on `lookaside.fbcdn.net`) require `Authorization: Bearer {access_token}`. You'll get 403s.
**Instead:** Pass auth context through `FileUpload` struct or have adapter pre-download.

### Anti-Pattern 5: Storing Media Files Locally
**What:** Downloading WhatsApp media to local filesystem before processing.
**Why bad:** Container Apps are ephemeral. Local storage is lost on restart. Telegram adapter already uses URL-based approach.
**Instead:** Stream media directly or pass download URL through to BookManager.

## Integration Points: New vs. Modified Components

### New Files

| File | Purpose |
|------|---------|
| `internal/adapters/whatsapp.go` | WhatsApp adapter implementing `MessagingClient` |
| `internal/adapters/whatsapp_test.go` | Unit tests for webhook parsing, signature validation, Graph API calls |

### Modified Files

| File | Change | Reason |
|------|--------|--------|
| `internal/config/config.go` | Add `WhatsAppAccessToken`, `WhatsAppPhoneNumberID`, `WhatsAppVerifyToken`, `WhatsAppAppSecret` fields | New platform credentials |
| `internal/config/config.go` | Update validation: require at least one of Discord/Telegram/WhatsApp | Allow WhatsApp-only deployments |
| `internal/adapters/types.go` | Add `AuthHeader string` to `FileUpload` struct | WhatsApp media needs Bearer token |
| `internal/core/cmd_books.go` | Add `lookaside.fbcdn.net` (and possibly `scontent.xx.fbcdn.net`) to `allowedUploadHosts`; use `FileUpload.AuthHeader` on download request | WhatsApp media domain + auth |
| `cmd/bot/main.go` | (1) Extract `http.ServeMux` before server start; (2) pass mux to WhatsApp adapter; (3) add WhatsApp to `createAdapters()` | Shared HTTP + new adapter |
| `.github/infra/main.bicep` | (1) `external: true` on ingress; (2) new secrets for WhatsApp credentials | Public webhook endpoint |
| `.env.example` | Add `WHATSAPP_ACCESS_TOKEN`, `WHATSAPP_PHONE_NUMBER_ID`, `WHATSAPP_VERIFY_TOKEN`, `WHATSAPP_APP_SECRET` | Documentation |

### Unchanged Components

| Component | Why Unchanged |
|-----------|---------------|
| `BotOrchestrator` | Receives `IncomingMessage` from adapter callback — platform-agnostic |
| `BookSender` | Sends via `MessagingClient.SendMessage()` — platform-agnostic |
| `QueryHandler` | AI Q&A uses abstract interfaces — no platform awareness |
| All repositories | Database layer has no platform-specific logic |
| All services | PDF parsing, anti-spoiler, context builder — all platform-agnostic |
| Discord adapter | No changes needed |
| Telegram adapter | No changes needed |

## Infrastructure Changes

### Ingress: Internal → External

The current Bicep has `external: false` because Discord (WebSocket) and Telegram (long-poll) only make outbound connections. WhatsApp requires inbound HTTPS.

```bicep
// BEFORE
ingress: {
    external: false
    targetPort: 8080
}

// AFTER
ingress: {
    external: true
    targetPort: 8080
}
```

**Azure Container Apps gives you:** `https://{app-name}.{region}.azurecontainerapps.io` — a TLS-terminated, publicly routable FQDN. This is what you register as the webhook URL in Meta's App Dashboard.

**Security consideration:** Exposing the app externally means `/healthz` is also publicly accessible. This is fine — health endpoints are read-only and return no sensitive data. But you should ensure webhook payloads are signature-validated (HMAC-SHA256) to reject forged requests.

### New Bicep Secrets

```bicep
{ name: 'whatsapp-access-token', value: whatsAppAccessToken }
{ name: 'whatsapp-phone-number-id', value: whatsAppPhoneNumberID }
{ name: 'whatsapp-verify-token', value: whatsAppVerifyToken }
{ name: 'whatsapp-app-secret', value: whatsAppAppSecret }
```

## WhatsApp-Specific Constraints

### 24-Hour Customer Service Window
- You can only send **non-template** messages within 24 hours of the user's last inbound message.
- After 24 hours, only pre-approved **template messages** can be sent.
- For this bot (user-initiated commands like `!next`, `!ask`), this is not a problem: users always message first, opening the window.
- **Edge case:** If `!start` triggers delayed/scheduled chunk delivery, chunks sent >24h after last user message will fail. Current architecture sends chunks only on `!next` (user-initiated), so this is safe.

### Message Size Limits
- Text messages: **4096 characters** max. Book chunks default to 500 chars — well within limits.
- If chunk size is increased, the adapter should split messages >4096 chars.

### Rate Limits
- **Messaging limits** vary by tier (1K, 10K, 100K, unlimited per 24h rolling window). Starts at 1K for new numbers. For a personal bot, this is unlikely to be hit.
- **API rate limits:** 80 messages/second for Cloud API. Not a concern for this use case.

### WhatsApp Number
- You need a real phone number that's **not** already registered with WhatsApp/WhatsApp Business. Meta provides a test number for development.

## WhatsApp Adapter vs Existing Adapters

| Aspect | Discord | Telegram | WhatsApp |
|--------|---------|----------|----------|
| Connection | WebSocket (persistent) | Long-polling (persistent) | Webhook (HTTP push) |
| Message receipt | Event callback from lib | Channel from lib | HTTP POST handler |
| Send message | Library method call | Library method call | HTTP POST to Graph API |
| File access | Direct URL (public) | API call → direct URL | API call → auth'd URL → auth'd download |
| Auth | Bot token in WebSocket | Bot token in API calls | Bearer token in HTTP headers |
| Typing indicator | `ChannelTyping()` method | `ChatAction` API call | Mark as read (closest equivalent) |
| Connect() | Opens WebSocket | Creates bot + starts polling | Validates config (webhook is always ready) |
| Disconnect() | Closes session | Stops updates, closes chan | No-op (HTTP server lifecycle managed separately) |

## Suggested Build Order

Based on dependency analysis — each phase builds on the previous and is independently testable:

### Phase 1: Webhook Infrastructure & Skeleton Adapter
**Goal:** Publicly reachable webhook that passes Meta's verification challenge.

1. Refactor `main.go` — extract `http.ServeMux` from inline health server
2. Create `whatsapp.go` skeleton implementing `MessagingClient` (Connect = no-op, stubs)
3. Implement webhook verification handler (GET `/webhook` → challenge response)
4. Implement webhook receive handler (POST `/webhook` → log payload, 200 OK, signature validation)
5. Update `config.go` with WhatsApp fields
6. Update `createAdapters()` in `main.go`
7. Update Bicep: `external: true` + new secrets
8. **Tests:** Webhook verification, signature validation, config loading

**Why first:** Everything else depends on receiving webhooks. This is independently verifiable — register webhook URL in Meta dashboard and see verification succeed.

### Phase 2: Message Send/Receive (Text Only)
**Goal:** Receive text messages via webhook, dispatch to orchestrator, send replies via Graph API.

1. Implement webhook payload parsing → `IncomingMessage` normalization
2. Implement `SendMessage()` via Graph API (text messages)
3. Implement `SendTyping()` via Graph API (mark-as-read + typing indicator)
4. Wire handler callback (same pattern as Discord/Telegram)
5. **Tests:** Payload parsing, Graph API request formation, full round-trip mock test

**Why second:** Text messaging is the core loop. All `!help`, `!books`, `!start`, `!next`, `!pause`, `!status`, `!speed` commands work once text send/receive works.

### Phase 3: Media/File Support (PDF Uploads)
**Goal:** Receive PDF documents, download via Media API, process as books.

1. Add `AuthHeader` field to `FileUpload` struct in `types.go`
2. Handle `type: "document"` in webhook parser — resolve media ID → URL via Graph API
3. Add WhatsApp CDN domains to `allowedUploadHosts` in `cmd_books.go`
4. Update download logic in `handleFileUpload` to use `AuthHeader` if present
5. **Tests:** Media ID resolution mock, download with auth header, FileUpload struct compatibility

**Why third:** Builds on working text flow. PDF upload is a differentiator but not required for core reading commands (books can be pre-loaded).

### Phase 4: Production Hardening & Docs
**Goal:** Security, robustness, documentation.

1. Idempotency — deduplicate webhook retries using message ID cache (in-memory, TTL-based)
2. Rate limiting on webhook endpoint (prevent abuse on now-public endpoint)
3. Error handling for expired media URLs, Graph API errors, token refresh
4. Meta Business account setup documentation (SETUP_WHATSAPP.md)
5. Update README with WhatsApp instructions
6. **Tests:** Duplicate message handling, error scenarios

**Why last:** Polish and robustness after core functionality works end-to-end.

## Scalability Considerations

| Concern | At current scale (1 user) | At 100 users | At 1000+ users |
|---------|---------------------------|--------------|----------------|
| Webhook throughput | Trivial | Fine — Go HTTP server handles thousands of req/sec | Still fine — single Container App handles this |
| Meta rate limits | ~80 msg/sec | No concern | May need request pacing for bulk sends |
| Media downloads | Sequential, fine | Sequential, fine | Could bottleneck if many PDFs uploaded simultaneously. Consider worker pool. |
| Message dedup | Optional | Should have — retries more likely with latency | Required — use in-memory set with TTL |

## Sources

- WhatsApp Cloud API official documentation — via Context7 (`/websites/developers_facebook_business-messaging_whatsapp_v4`), HIGH confidence
- `piusalfred/whatsapp` Go library documentation — via Context7 (`/piusalfred/whatsapp`), HIGH confidence (used as reference pattern, not as dependency)
- Azure Container Apps ingress documentation — via Context7 (`/websites/learn_microsoft_en-us_azure`), HIGH confidence
- Codebase analysis — direct file inspection of `internal/adapters/*.go`, `cmd/bot/main.go`, `internal/config/config.go`, `.github/infra/main.bicep`, HIGH confidence
- Graph API v23.0 send message endpoint — from official WhatsApp docs via Context7, HIGH confidence
- Webhook payload structure — from official WhatsApp docs via Context7, HIGH confidence
