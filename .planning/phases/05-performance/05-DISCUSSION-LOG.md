# Phase 5: Performance - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-04-22
**Phase:** 05-performance
**Areas discussed:** Context window strategy, Async chunk delivery, sent_messages cleanup

---

## Context Window Strategy

| Option | Description | Selected |
|--------|-------------|----------|
| Fixed chunk count (Recommended) | Keep the last N chunks (e.g., 50). Simple, predictable, no token counting needed. | ✓ |
| Token-based limit | Count tokens and fit as many recent chunks as possible within the model's context window. | |

**User's choice:** Fixed chunk count
**Notes:** Chunks are roughly uniform size from PDF splitting, making fixed count sufficient.

---

## Async Chunk Delivery

| Option | Description | Selected |
|--------|-------------|----------|
| Fire-and-forget goroutine (Recommended) | Spawn goroutine for multi-chunk sends. Log errors, don't block handler. | ✓ |
| Channel-based worker | Dedicated worker goroutine with channel queue. | |

**User's choice:** Fire-and-forget goroutine
**Notes:** Simple Go idiom. User gets immediate response. Separate recover() needed inside goroutine.

---

## sent_messages Cleanup

| Option | Description | Selected |
|--------|-------------|----------|
| Schema change — drop message_text | Stop storing full text, keep chunk numbers only | |
| Periodic purge | Background goroutine deletes old messages | |
| Remove sent_messages dependency | BuildContext uses reading_progress + book_chunks instead | ✓ |

**User's choice:** Remove sent_messages dependency from core flow
**Notes:** User suggested simplifying further: use `reading_progress.current_chunk` as single source of truth for "what user has read." After trade-off analysis of "single row per user+book" vs "remove dependency entirely," user chose to remove the dependency. sent_messages table stays for legacy but is no longer used by BuildContext.

---

## Agent's Discretion

- Exact sliding window chunk count default
- Whether first chunk sends synchronously in cmdNextChunk
- Repo method choice for fetching chunk range

## Deferred Ideas

None
