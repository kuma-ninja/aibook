# Requirements — v1.3 WhatsApp Adapter

## Milestone Goal

Add WhatsApp Business Cloud API as a third messaging platform with full feature parity alongside Discord and Telegram.

## v1.3 Requirements

### Webhook Infrastructure

- [x] **WHOOK-01**: Bot receives WhatsApp text messages via Meta webhook (POST /webhook with signature verification)
- [x] **WHOOK-02**: Bot completes webhook subscription verification (GET /webhook challenge-response)
- [x] **WHOOK-03**: All incoming webhooks are verified via HMAC-SHA256 signature before processing
- [x] **WHOOK-04**: Azure Container App ingress changed from internal to external to receive Meta webhooks
- [x] **WHOOK-05**: Bot responds 200 OK immediately on webhook receipt, processes messages asynchronously

### Messaging

- [x] **MSG-01**: Bot sends text messages to WhatsApp users via Graph API
- [x] **MSG-02**: All existing commands work via WhatsApp (!start, !next, !pause, !status, !books, !ask)
- [x] **MSG-03**: Bot marks incoming messages as read (blue checkmarks)
- [x] **MSG-04**: Bot deduplicates webhook retries using message ID tracking

### Media

- [ ] **MEDIA-01**: User can upload PDF files via WhatsApp and bot processes them for reading
- [ ] **MEDIA-02**: Bot downloads WhatsApp media via 2-step flow (resolve media ID → download with Bearer auth)

### Configuration

- [x] **CFG-01**: WhatsApp adapter configured via 4 environment variables (access token, phone number ID, verify token, app secret)
- [x] **CFG-02**: WhatsApp adapter implements MessagingClient interface with Connect/Disconnect lifecycle

### Documentation

- [x] **DOC-01**: README includes Meta Business account setup guide (app creation, phone number, webhook configuration)
- [x] **DOC-02**: README includes WhatsApp-specific secrets and environment variables

## Future Requirements

- Interactive reply buttons (Next / Pause / Status) after each chunk — WhatsApp differentiator
- Message template support for out-of-window notifications
- Typing indicator via WhatsApp (if API supports)

## Out of Scope

- Template messages (require Meta pre-approval, unnecessary for reactive bot)
- Interactive list messages (complexity not justified for command set)
- WhatsApp Business on-premises API (Cloud API only)
- Auto-send chunks on timer (separate feature, would hit 24h window constraint)
- Multi-phone-number support (single business number sufficient)
- WhatsApp Flows (overkill for text-based bot)

## Traceability

| Requirement | Phase | Plan | Status |
|-------------|-------|------|--------|
| WHOOK-01    | 10    |      | Pending |
| WHOOK-02    | 10    |      | Pending |
| WHOOK-03    | 10    |      | Pending |
| WHOOK-04    | 10    |      | Pending |
| WHOOK-05    | 10    |      | Pending |
| MSG-01      | 11    |      | Pending |
| MSG-02      | 11    |      | Pending |
| MSG-03      | 11    |      | Pending |
| MSG-04      | 11    |      | Pending |
| MEDIA-01    | 12    |      | Pending |
| MEDIA-02    | 12    |      | Pending |
| CFG-01      | 10    |      | Pending |
| CFG-02      | 10    |      | Pending |
| DOC-01      | 13    |      | Pending |
| DOC-02      | 13    |      | Pending |
