# Phase 3: Security Hardening & Spoiler Fix - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-04-22
**Phase:** 03-security-hardening-spoiler-fix
**Areas discussed:** URL validation, Title sanitization, FilterContext fix approach

---

## URL Validation

### Q1: Download URL validation strategy

| Option | Description | Selected |
|--------|-------------|----------|
| Strict allowlist | Only known CDN domains (cdn.discordapp.com, api.telegram.org) | ✓ |
| Open with denylist | Allow any URL but block private IPs/localhost (SSRF protection only) | |
| No domain check | Just add timeout + size limit (trust the adapter-provided URL) | |
| You decide | Agent's discretion | |

**User's choice:** Strict allowlist — only known CDN domains
**Notes:** Recommended option — these are the only platforms the bot supports

### Q2: Maximum response size

| Option | Description | Selected |
|--------|-------------|----------|
| 50 MB | Generous for most PDF books, prevents abuse | ✓ |
| 20 MB | More conservative | |
| 100 MB | For very large PDFs/textbooks | |
| You decide | Agent's discretion | |

**User's choice:** 50 MB
**Notes:** None

### Q3: HTTP timeout

| Option | Description | Selected |
|--------|-------------|----------|
| 30 seconds | Enough for large PDFs over slow connections | ✓ |
| 15 seconds | Faster fail | |
| 60 seconds | Very generous | |
| You decide | Agent's discretion | |

**User's choice:** 30 seconds
**Notes:** None

---

## Title Sanitization

### Q4: Maximum title length

| Option | Description | Selected |
|--------|-------------|----------|
| 200 characters | Long enough for any real book title | ✓ |
| 100 characters | Stricter | |
| 500 characters | Very permissive | |
| You decide | Agent's discretion | |

**User's choice:** 200 characters
**Notes:** None

### Q5: Sanitization aggressiveness

| Option | Description | Selected |
|--------|-------------|----------|
| Strip control chars + markdown escape | Prevents formatting injection, keeps unicode/emoji | ✓ |
| Strip control chars only | Minimal, keeps markdown special chars | |
| Strip control chars + markdown + emoji + non-ASCII | Aggressive sanitization | |
| You decide | Agent's discretion | |

**User's choice:** Strip control chars + markdown escape
**Notes:** Recommended — prevents formatting injection in Discord/Telegram messages while keeping unicode/emoji intact

---

## FilterContext Fix Approach

### Q6: Fix or remove FilterContext

| Option | Description | Selected |
|--------|-------------|----------|
| Implement proper filtering | Use GetChunksReadByUser to reconstruct only read content | ✓ |
| Remove from interface | Since BuildContext handles real protection, delete the dead method | |
| You decide | Agent's discretion | |

**User's choice:** Implement proper filtering
**Notes:** Fulfills the interface contract, makes the method safe to call

### Q7: How to reconstruct filtered text

| Option | Description | Selected |
|--------|-------------|----------|
| Concatenate chunk text in order | Simple, uses existing book_chunks table content field | ✓ |
| Return empty if no chunks read | Strictest — no content for users who haven't started | |
| You decide | Agent's discretion | |

**User's choice:** Concatenate chunk text in order
**Notes:** None

---

## Agent's Discretion

- Error messages for URL validation failures
- Whether to add a `GetChunksByNumbers` repository method
- Exact markdown escape implementation approach

## Deferred Ideas

None — discussion stayed within phase scope
