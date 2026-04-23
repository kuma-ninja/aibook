# Domain Pitfalls

**Domain:** WhatsApp Business Cloud API adapter integration
**Researched:** 2026-04-23

## Critical Pitfalls

Mistakes that cause rewrites or major issues.

### Pitfall 1: Processing Webhooks Before Returning 200

**What goes wrong:** Bot processes the message (AI query, database writes, send response) before returning HTTP 200 to Meta's webhook delivery.
**Why it happens:** Natural instinct is to handle request → respond. But Meta expects fast responses.
**Consequences:** Meta retries the webhook (up to 7 days). Bot processes the same message 2-5 times. User receives duplicate responses. If AI queries take 3+ seconds, every single message gets duplicated.
**Prevention:** Return `200 OK` immediately in the HTTP handler. Process in a goroutine. This matches the existing codebase pattern (fire-and-forget goroutines for multi-chunk delivery).
**Detection:** Users report getting the same response multiple times. Logs show the same `wamid.*` message ID processed repeatedly.

### Pitfall 2: Not Filtering Status Updates from Webhooks

**What goes wrong:** Bot treats every webhook POST as a user message. But Meta sends delivery receipts, read receipts, and status updates to the same endpoint.
**Why it happens:** The webhook payload structure has `entry[].changes[].value` which may contain `messages[]` (actual user messages) OR `statuses[]` (delivery/read receipts). If you only check for `entry` existing, you'll try to parse status updates as messages.
**Consequences:** Null pointer panics when accessing `messages[0]` on a status-only payload. Or worse: silent failures where the bot logs errors on every delivery receipt.
**Prevention:** Check that `value.messages` exists and is non-empty before processing. Status-only payloads look like:
```json
{
  "entry": [{"changes": [{"value": {"statuses": [{"id": "wamid...", "status": "delivered"}]}}]}]
}
```
**Detection:** High error rates in logs correlating with message volume (each sent message triggers a status webhook).

### Pitfall 3: Missing Auth Token on Media Download

**What goes wrong:** Bot gets the media URL from `GET /{media_id}` but tries to download the binary without the Bearer token.
**Why it happens:** Telegram's file URLs are public (no auth needed for download). Developer assumes WhatsApp works the same. The media URL (`https://lookaside.fbsbx.com/...`) looks like a CDN URL that might be public.
**Consequences:** 401 Unauthorized on media download. PDF upload feature appears broken. Hard to debug because the first API call (get media info) succeeds.
**Prevention:** Both steps require `Authorization: Bearer {access_token}`:
1. `GET https://graph.facebook.com/v23.0/{media_id}` → returns `{url, mime_type, file_size}`
2. `GET {url}` → **also needs Bearer token** → returns binary content
**Detection:** Media downloads fail with 401/403. Text commands work fine, only file uploads are broken.

### Pitfall 4: Container App Ingress Still Internal

**What goes wrong:** WhatsApp adapter is coded and tested locally (ngrok or similar), then deployed. Webhook verification fails in production.
**Why it happens:** v1.2 explicitly set Container App ingress to `internal` ("Internal-only ingress — Probe access without exposing HTTP externally"). Developer forgets to update Bicep template.
**Consequences:** Meta cannot reach the webhook URL. Webhook subscription fails in Meta App Dashboard. No messages are received. Everything works locally but fails in production.
**Prevention:** Bicep template update is a first-phase task, not an afterthought. Change `ingress.external: true` and document the security implication (HMAC signature verification is the access control).
**Detection:** Webhook verification in Meta Dashboard fails with timeout. Container App logs show no incoming requests to `/webhook`.

## Moderate Pitfalls

### Pitfall 5: Not Handling the 24-Hour Window Correctly

**What goes wrong:** Bot tries to send a message to a user who hasn't messaged in >24 hours.
**Why it happens:** User sends `!start`, bot begins sending chunks. If chunks are delivered over multiple days via timer (out of scope currently, but may be added later), the window expires.
**Prevention:** Currently a non-issue because the bot is reactive (only responds to user commands). Document this constraint for future features. If auto-send is ever added, it must use template messages.
**Detection:** API returns error code 131047 ("Re-engagement message") when sending outside the window.

### Pitfall 6: Webhook Verify Token vs. Access Token Confusion

**What goes wrong:** Developer uses the same value for `WHATSAPP_VERIFY_TOKEN` and `WHATSAPP_ACCESS_TOKEN`, or puts the access token in the verify token field of Meta Dashboard.
**Why it happens:** Too many tokens. "Verify token" is easily confused with "access token" or "app secret".
**Prevention:** Clear naming in config and documentation:
- `WHATSAPP_ACCESS_TOKEN` = System User permanent token from Meta Business Suite (long, starts with `EAA...`)
- `WHATSAPP_VERIFY_TOKEN` = Arbitrary string YOU create (e.g., `aibook-webhook-verify-2026`). Used only for webhook subscription handshake.
- `WHATSAPP_APP_SECRET` = From Meta App Dashboard → Settings → Basic → App Secret
**Detection:** Webhook verification fails with 403. Check that verify token in code matches what was entered in Meta Dashboard.

### Pitfall 7: Hardcoded Graph API Version Becomes Deprecated

**What goes wrong:** `v23.0` is hardcoded in multiple places. Meta deprecates it (~2 year lifecycle). API calls start failing.
**Why it happens:** Works initially, forgotten about.
**Prevention:** Define as a single constant: `const graphAPIVersion = "v23.0"`. Or make it a config env var for zero-downtime version bumps.
**Detection:** API calls return error about deprecated version.

### Pitfall 8: WhatsApp Phone Number Format Mismatch

**What goes wrong:** UserID/ChatID stored with different formats across webhook receive and send paths. WhatsApp uses international format without `+` (e.g., `17863559966`), which differs from the `wa_id` field vs. `from` field.
**Why it happens:** The webhook payload has `contacts[].wa_id` and `messages[].from` — they're the same number but in the notification context. The send API needs the number in `to` field.
**Prevention:** Always use the `from` field from `messages[]` as the canonical user identifier. Store as-is (no formatting). Use the same value when sending.
**Detection:** Messages fail to send with "invalid phone number" error.

## Minor Pitfalls

### Pitfall 9: Webhook Payload Nesting Depth

**What goes wrong:** JSON parsing fails or panics due to deeply nested structure. The payload is: `object → entry[] → changes[] → value → messages[]`. That's 5 levels deep.
**Why it happens:** Quick prototyping with nested struct access like `payload.Entry[0].Changes[0].Value.Messages[0]` without checking array lengths.
**Prevention:** Define proper Go structs for the full payload hierarchy. Check array lengths at each level. Use a helper function that safely extracts messages.
**Detection:** Panic on index out of range. Caught by `recover()` wrapper if following existing orchestrator pattern.

### Pitfall 10: Not Ignoring Own Messages

**What goes wrong:** Bot sends a message, which triggers a webhook for the sent message, bot processes it as an incoming command, sends another response, infinite loop.
**Why it happens:** Meta can send notifications for messages sent BY the business number too (if subscribed to message status events).
**Prevention:** Check that webhook message has `"from"` field matching a user (not the business phone number). Or: filter by `messages[].type` — only process `"text"` and `"document"` types.
**Detection:** Infinite loop of messages. Bot rapidly sending duplicate responses.

### Pitfall 11: Message Length Exceeds 4096 Characters

**What goes wrong:** Bot tries to send a message longer than WhatsApp's 4096 char limit. API rejects it.
**Why it happens:** AI responses or long book chunks exceed the limit.
**Prevention:** Check message length before sending. Split on sentence boundaries if exceeded. Default chunk size is 500 chars, so book chunks are safe. AI responses are the risk.
**Detection:** Send API returns error. User gets no response for their `!ask` query.

## Phase-Specific Warnings

| Phase Topic | Likely Pitfall | Mitigation |
|-------------|---------------|------------|
| Webhook handler implementation | Pitfall 1 (slow 200 response) + Pitfall 2 (status update noise) | Return 200 first. Filter for `messages[]` array. |
| Signature verification | Pitfall 6 (token confusion) | Clear naming in config. Document each token's source. |
| Command processing | Pitfall 10 (own-message loop) | Filter by message source. Only process user messages. |
| PDF upload support | Pitfall 3 (auth on media download) | Both API calls need Bearer token. Test explicitly. |
| Deployment to Azure | Pitfall 4 (internal ingress) | Update Bicep to external ingress BEFORE testing webhook subscription. |
| Config/setup | Pitfall 6 (verify vs. access token) | Clear documentation with examples of each token. |
| Ongoing maintenance | Pitfall 7 (API version deprecation) | Single constant for version. Add to monitoring checklist. |

## Sources

- Meta WhatsApp Cloud API documentation via Context7 (HIGH confidence)
- `piusalfred/whatsapp` library error handling patterns via Context7 (HIGH confidence)
- Existing adapter code patterns: `internal/adapters/telegram.go` media handling (HIGH confidence)
- v1.2 deployment decisions: Container App internal ingress (HIGH confidence, from PROJECT.md)
