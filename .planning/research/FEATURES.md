# Feature Landscape

**Domain:** WhatsApp Business Cloud API adapter for book-reading bot
**Researched:** 2026-04-23

## Table Stakes

Features required for parity with existing Discord/Telegram adapters.

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| Receive text messages via webhook | Core functionality — how users send commands | Medium | Webhook POST handler with signature verification. Unlike Discord/Telegram (polling/WebSocket), WhatsApp pushes to us. |
| Send text messages | Core functionality — how bot responds | Low | Single POST to Graph API with auth header. Message limit: 4096 chars (vs Discord 2000, Telegram 4096). |
| Webhook subscription verification | Meta won't deliver webhooks without it | Low | GET handler returns `hub.challenge` when `hub.verify_token` matches. One-time setup. |
| Webhook signature verification (HMAC-SHA256) | Security requirement — Meta mandates it | Low | Verify `X-Hub-Signature-256` header against request body using app secret. ~15 lines of code. |
| Parse commands from messages | Users type `!start`, `!next`, etc. | Low | Same prefix detection as Discord adapter. WhatsApp text messages arrive as plain strings. |
| PDF file download from WhatsApp | Feature parity with Discord/Telegram upload | Medium | 2-step: GET media info → download binary. Unlike Telegram (direct URL), WhatsApp requires auth token for download. |
| Typing indicator | UX parity — shows bot is processing | Low | Not natively supported in WhatsApp Cloud API. Use "mark as read" (`status: "read"`) as alternative signal. |
| Connect/Disconnect lifecycle | Implements `MessagingClient` interface | Low | Connect validates config + starts webhook readiness. Disconnect is a no-op (webhook server lifecycle managed by main). |
| Config via environment variables | Follows existing pattern | Low | 4 new env vars: access token, phone number ID, verify token, app secret. |

## Differentiators

Features that add value beyond parity. Not blocking for MVP.

| Feature | Value Proposition | Complexity | Notes |
|---------|-------------------|------------|-------|
| Mark messages as read | Better UX — user sees blue checkmarks when bot processes their message | Low | Single API call: POST with `status: "read"` and `message_id`. Costs nothing, improves perceived responsiveness. |
| Message deduplication | Prevents double-processing if Meta retries webhook delivery | Low | Track last N message IDs in memory. WhatsApp message IDs (`wamid.*`) are globally unique. |
| Graceful long message splitting | WhatsApp has 4096 char limit. Book chunks + AI responses may exceed this. | Low | Split on sentence boundaries. Same pattern Telegram would need at 4096 chars. Discord is 2000. |
| Read receipt filtering | Ignore non-message webhooks (delivery reports, read receipts, status updates) | Low | Check `entry[].changes[].value.messages` exists before processing. Status-only webhooks have `statuses` array instead. |

## Anti-Features

Features to explicitly NOT build.

| Anti-Feature | Why Avoid | What to Do Instead |
|--------------|-----------|-------------------|
| Template messages | Only needed for business-initiated outbound messaging (marketing). Bot is reactive — users message first, opening 24h window. Templates require Meta approval process and add significant complexity. | Rely on 24h customer service window. Bot only responds to user-initiated conversations. |
| Interactive buttons/lists | WhatsApp supports rich interactive messages with buttons, lists, CTAs. Adds complexity with no value for a text-command bot. | Keep plain text commands (`!start`, `!next`) consistent across all platforms. |
| Message queue / async processing | Overkill for single-instance bot processing sequential messages | Direct handler invocation in webhook POST, same as Discord/Telegram adapters |
| WhatsApp Business Profile management | API exists for setting profile photo, about text, etc. Not part of bot functionality. | Configure manually in Meta Business Suite. |
| Multi-phone-number support | API supports multiple business numbers. Unnecessary complexity. | Single phone number, single adapter instance. |
| Webhook retry queue | If bot is down, Meta retries for 7 days. No need to build our own retry. | Return 200 OK quickly from webhook. Process asynchronously if needed. |

## Feature Dependencies

```
Webhook Verification (GET) → Webhook Receive (POST)  [Meta won't POST until GET succeeds]
Webhook Receive → Parse Commands                       [Commands come from webhook messages]
Parse Commands → All Bot Commands                      [!start, !next, !pause, !status, !books, !ask]
Webhook Receive → PDF Download (2-step)                [Document message triggers media download]
PDF Download → Book Upload Flow                        [Downloaded file feeds into existing BookManager]
External Ingress (Bicep) → Webhook Verification        [Meta must reach webhook URL from internet]
```

## MVP Recommendation

Prioritize:
1. **Webhook handlers (GET verify + POST receive)** — nothing works without these
2. **Send text message** — bot needs to respond
3. **Command parsing + orchestrator wiring** — connects to all existing bot logic
4. **Signature verification** — security requirement, not optional
5. **PDF download** — feature parity for file uploads

Defer:
- **Mark as read** — nice UX but not blocking
- **Message splitting** — only matters if chunks exceed 4096 chars (unlikely with default 500-char chunks)
- **Template messages** — explicitly out of scope

## WhatsApp-Specific Constraints

| Constraint | Impact | Mitigation |
|------------|--------|------------|
| 24-hour customer service window | Bot can only respond within 24h of user's last message | Non-issue for reactive bot. User always messages first. |
| 100MB media upload limit | Larger than Telegram's 20MB bot limit | Use consistent messaging: "File too large" for PDFs over 20MB (match Telegram limit for consistency) |
| No persistent connection | Unlike Discord (WebSocket) and Telegram (long-polling), no way to detect "offline" | Webhook-based. Bot appears always online to WhatsApp. Health check validates liveness. |
| Phone number verification | Business phone number must be verified with Meta | One-time setup. Document in setup guide. |
| HTTPS required for webhooks | Meta only sends webhooks to HTTPS endpoints | Azure Container Apps provides HTTPS automatically. No extra work. |

## Sources

- Meta WhatsApp Cloud API docs via Context7 — `/websites/developers_facebook_business-messaging_whatsapp_v4` (HIGH confidence)
- `piusalfred/whatsapp` library patterns via Context7 — `/piusalfred/whatsapp` (HIGH confidence)
- Existing adapter code inspection — `internal/adapters/telegram.go`, `discord.go`, `messaging.go` (HIGH confidence)
