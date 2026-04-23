# Technology Stack

**Project:** AIBook v1.3 — WhatsApp Business Cloud API Adapter
**Researched:** 2026-04-23

## Recommendation: ZERO New Go Dependencies

The WhatsApp Business Cloud API is a straightforward REST/JSON API. Everything needed ships with Go's standard library, which the codebase already uses extensively. **Do not add a third-party WhatsApp library.**

### Why Not `piusalfred/whatsapp`?

The only serious Go library for WhatsApp Cloud API (`github.com/piusalfred/whatsapp`, 92★, MIT, actively maintained) was evaluated and **rejected** for these reasons:

| Factor | Detail |
|--------|--------|
| **Go version incompatibility** | Requires `go 1.25.1+` (all tagged releases v0.0.40–v0.0.51). Project is on `go 1.24.3`. **Hard blocker.** |
| **Pre-1.0 instability** | At v0.0.51 — API surface may change without notice |
| **Complexity mismatch** | Library has MCP SDK, OpenTelemetry extras, mock framework. We need 4 API calls. |
| **Codebase philosophy** | Existing adapters (Discord, Telegram) are thin wrappers. Telegram already hand-rolls HTTP for file resolution. A heavyweight library breaks the pattern. |

*Source: GitHub API, Context7 `/piusalfred/whatsapp` docs, go.mod inspection — HIGH confidence*

### Other Libraries Evaluated

| Library | Stars | Why Not |
|---------|-------|---------|
| `febriliankr/whatsapp-cloud-api` | 24 | Last updated 2025-10, thin wrapper, not maintained |
| `IamNator/go-whatsapp` | 15 | Minimal, focused on sending only |
| `Lautarotetamusa/whatsapp-go` | 3 | Abandoned |

*None justify a dependency. The API is simple enough to implement directly.*

## Recommended Stack

### Existing (No Changes Needed)

| Technology | Version | Purpose | Already In |
|------------|---------|---------|------------|
| Go | 1.24.3 | Runtime | `go.mod` |
| `net/http` | stdlib | HTTP server (webhooks) + HTTP client (Meta API) | `cmd/bot/main.go` |
| `encoding/json` | stdlib | JSON marshal/unmarshal for API payloads | Throughout |
| `io` | stdlib | Stream media downloads | `internal/adapters/telegram.go` |
| PostgreSQL | — | User/book/progress storage | `go.mod` (`lib/pq`) |

### New Standard Library Usage (Zero Dependencies)

| Package | Purpose | Why This |
|---------|---------|----------|
| `crypto/hmac` | Webhook signature verification (HMAC-SHA256) | Go stdlib. Meta sends `X-Hub-Signature-256` header. Verify with `hmac.New(sha256.New, []byte(appSecret))`. No library needed. |
| `crypto/sha256` | SHA-256 hash for HMAC | Used with `crypto/hmac` above |
| `fmt` + `net/http` | Graph API client for sending messages | 4 endpoints total. `http.NewRequest` + `json.NewEncoder` is simpler than any library |
| `bytes` | Buffer request bodies for API calls | Standard pattern for `http.NewRequest` with JSON body |

### Configuration Additions

New environment variables to add to `internal/config/config.go`:

| Variable | Purpose | Example |
|----------|---------|---------|
| `WHATSAPP_ACCESS_TOKEN` | System User permanent access token from Meta Business | `EAABs...` |
| `WHATSAPP_PHONE_NUMBER_ID` | Business phone number ID from Meta dashboard | `107123456789` |
| `WHATSAPP_VERIFY_TOKEN` | Arbitrary string for webhook subscription handshake | `my-secret-verify-token-123` |
| `WHATSAPP_APP_SECRET` | App Secret from Meta App Dashboard for HMAC verification | `abc123def456...` |

*Source: Meta WhatsApp Cloud API Get Started docs — HIGH confidence*

## WhatsApp Cloud API Endpoints to Implement

Only 5 HTTP calls are needed. This is why a library is overkill.

### 1. Send Text Message
```
POST https://graph.facebook.com/v23.0/{phone_number_id}/messages
Authorization: Bearer {access_token}
Content-Type: application/json

{
  "messaging_product": "whatsapp",
  "recipient_type": "individual",
  "to": "{user_phone}",
  "type": "text",
  "text": { "body": "Hello!" }
}
```

### 2. Webhook Verification (GET)
```
GET /webhook?hub.mode=subscribe&hub.verify_token={verify_token}&hub.challenge={challenge}

→ Respond with hub.challenge value if hub.verify_token matches
```

### 3. Webhook Receive (POST)
```
POST /webhook
X-Hub-Signature-256: sha256={hmac_signature}
Content-Type: application/json

{
  "object": "whatsapp_business_account",
  "entry": [{
    "changes": [{
      "value": {
        "messages": [{
          "from": "17863559966",
          "type": "text",
          "text": { "body": "!start" }
        }]
      }
    }]
  }]
}
```

### 4. Get Media URL (for document/PDF downloads)
```
GET https://graph.facebook.com/v23.0/{media_id}
Authorization: Bearer {access_token}

→ Returns { "url": "https://lookaside.fbsbx.com/...", "mime_type": "...", "file_size": ... }
```

### 5. Download Media Binary
```
GET {media_url_from_step_4}
Authorization: Bearer {access_token}

→ Returns raw binary file content
```

### 6. Mark Message as Read (optional, nice UX)
```
POST https://graph.facebook.com/v23.0/{phone_number_id}/messages
Authorization: Bearer {access_token}
Content-Type: application/json

{
  "messaging_product": "whatsapp",
  "status": "read",
  "message_id": "{incoming_message_id}"
}
```

*Source: Meta Official WhatsApp Cloud API docs (Context7 `/websites/developers_facebook_business-messaging_whatsapp_v4`), `piusalfred/whatsapp` library code patterns — HIGH confidence*

## Infrastructure Changes Required

### HTTP Server: Merge Webhook Routes into Existing Health Server

The existing health check server on `:8080` in `cmd/bot/main.go` should gain webhook routes:

```go
// Current:
healthMux.HandleFunc("/healthz", healthHandler)

// Add:
healthMux.HandleFunc("/webhook", whatsappAdapter.HandleWebhook)
```

**Rationale:** One HTTP server is simpler than two. Azure Container Apps already routes to `:8080`.

### Container App Ingress: Internal → External

**Current:** `internal` ingress (per v1.2 decision: "Internal-only ingress on Container App — Probe access without exposing HTTP externally")

**Required:** `external` ingress because Meta must POST to the webhook URL from the internet.

This is a Bicep template change:
```bicep
ingress: {
  external: true    // was: false
  targetPort: 8080
  transport: 'http'
}
```

**Security mitigation:** The webhook endpoint validates `X-Hub-Signature-256` HMAC signatures. Health endpoint remains safe (read-only, no auth needed).

### HTTPS Requirement

Meta requires HTTPS for webhook URLs. Azure Container Apps provides HTTPS automatically via managed TLS certificates on the `*.azurecontainerapps.io` domain. **No additional work needed.**

## Alternatives Considered

| Category | Recommended | Alternative | Why Not |
|----------|-------------|-------------|---------|
| WhatsApp Go client | Hand-rolled (stdlib) | `piusalfred/whatsapp` v0.0.51 | Requires Go 1.25.1+, pre-1.0, adds complexity for 5 API calls |
| Webhook server | Extend existing `:8080` mux | New HTTP server on separate port | Unnecessary complexity, more Container App config |
| HTTP router | `net/http` ServeMux | `chi`, `gorilla/mux`, `gin` | Overkill for 2 routes. Existing codebase uses stdlib. |
| Webhook signature | `crypto/hmac` + `crypto/sha256` | No verification | Security requirement. Meta docs mandate it. |
| API version | `v23.0` | Older versions | v23.0 is current as of 2025. Use latest stable. |

## What NOT to Add

| Don't Add | Why |
|-----------|-----|
| Any WhatsApp Go library | Go version incompatibility + unnecessary complexity |
| HTTP router framework | 2 new routes don't justify a framework |
| Message queue (Redis, NATS) | Bot is single-instance, direct handling is fine |
| Rate limiting library | WhatsApp Cloud API has generous limits (80 msg/sec for business), not needed at this scale |
| Template message support | Bot responds to user-initiated conversations (24h window). Templates are for outbound marketing — not in scope |

## Installation

```bash
# No new dependencies! Zero changes to go.mod.
# All implementation uses Go standard library packages:
#   crypto/hmac, crypto/sha256, net/http, encoding/json, bytes, io, fmt
```

## Sources

- Meta WhatsApp Cloud API Get Started — https://developers.facebook.com/docs/whatsapp/cloud-api/get-started (HIGH confidence)
- Meta WhatsApp Cloud API Reference — https://developers.facebook.com/docs/whatsapp/cloud-api/reference (HIGH confidence)
- `piusalfred/whatsapp` Go library docs via Context7 — `/piusalfred/whatsapp` (HIGH confidence)
- `piusalfred/whatsapp` GitHub — https://github.com/piusalfred/whatsapp (HIGH confidence, checked go.mod directly)
- GitHub search for WhatsApp Cloud API Go libraries — GitHub Search API (HIGH confidence)
