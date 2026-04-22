# Phase 5: Performance - Context

**Gathered:** 2026-04-22
**Status:** Ready for planning

<domain>
## Phase Boundary

Optimize AI context building with a sliding window, make multi-chunk delivery non-blocking, and eliminate unbounded sent_messages growth by switching BuildContext to use reading_progress + book_chunks. Covers PERF-01, PERF-02, PERF-03.

</domain>

<decisions>
## Implementation Decisions

### Context Builder Sliding Window (PERF-01)
- **D-01:** Fixed chunk count — replace `GetByUserAndBook(ctx, userID, bookID, 1000)` with a sliding window that keeps only the last N chunks (e.g., 50). No token counting needed — chunks are roughly uniform size from PDF splitting.
- **D-02:** BuildContext should query `reading_progress.current_chunk` to know how far the user has read, then fetch the last N chunks from `book_chunks` table (already cached). This replaces the current dependency on `sent_messages` for context.
- **D-03:** The sliding window limit should be configurable (environment variable or constant) but default to 50.

### Async Chunk Delivery (PERF-02)
- **D-04:** Fire-and-forget goroutine — spawn a goroutine for multi-chunk sends in `cmdNextChunk`. The handler returns immediately with a "sending..." response. The goroutine handles the loop with `time.Sleep(2s)` delays and typing indicators.
- **D-05:** Errors in the background goroutine are logged but don't block the message handler. The `recover()` in `handleMessage` does NOT cover goroutines — add a separate `defer recover()` inside the goroutine.

### sent_messages Cleanup (PERF-03)
- **D-06:** Remove `sent_messages` dependency from core flow — BuildContext no longer queries `sent_messages`. Instead, it uses `reading_progress.current_chunk` + `book_chunks` table to get chunk text.
- **D-07:** The `sent_messages` table stays in the database (no migration to drop it) but is no longer used by the context builder. The `Create` method in MessageRepository can still be called for audit logging if desired, but BuildContext does not depend on it.
- **D-08:** `GetByUserAndBook` on MessageRepository is no longer needed by BuildContext. The new context builder will use `ChunkRepository.GetByBookAndNumbers` (added in Phase 3) or a similar method to fetch chunk content by numbers.

### Agent's Discretion
- Exact default value for sliding window chunk count (50 is suggested, agent can adjust based on typical chunk sizes)
- Whether to add a `GetChunksByRange(bookID, fromChunk, toChunk)` repo method or reuse existing `GetByBookAndNumbers`
- Error message text for the "sending..." immediate response
- Whether `cmdNextChunk` sends the first chunk synchronously (immediate feedback) and only backgrounds subsequent chunks

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Performance concerns
- `.planning/codebase/CONCERNS.md` — Full descriptions of PERF-01 (context window), PERF-02 (blocking sleep), PERF-03 (sent_messages growth)

### Files to modify
- `internal/service/context.go` §27-50 — `BuildContext` method: replace sent_messages query with reading_progress + book_chunks
- `internal/core/cmd_reading.go` §140-190 — `cmdNextChunk` chunk send loop with `time.Sleep(2s)`: move to goroutine
- `internal/core/sender.go` — `BookSender` sends chunks, may need adjustment for async flow

### Supporting code (already exists)
- `internal/repository/repository.go` §108-109 — `ProgressRepository.GetActiveReadingsByUser` (for getting current_chunk)
- `internal/repository/repository.go` — `ChunkRepository` interface with `GetByBookAndNumbers` (added Phase 3)
- `internal/repository/chunk.go` — `GetByBookAndNumbers` implementation
- `internal/repository/progress.go` — `GetByUserAndBook` returns `ReadingProgress` with `CurrentChunk` field

### Prior phase context
- `.planning/phases/03-security-hardening-spoiler-fix/03-02-PLAN.md` — Added `GetByBookAndNumbers` to ChunkRepository (reusable for PERF-01)

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `ChunkRepository.GetByBookAndNumbers(ctx, bookID, chunkNumbers)` — added in Phase 3, can fetch specific chunk contents by number
- `ProgressRepository.GetByUserAndBook(ctx, userID, bookID)` — returns `ReadingProgress` with `CurrentChunk` field
- `BookSender.SendNextChunk` — already handles individual chunk sending, can be reused inside goroutine
- `recover()` pattern in `handleMessage` — template for goroutine-level panic recovery

### Established Patterns
- Error handling: `fmt.Errorf("failed to ...: %w", err)` throughout
- Repository pattern: all DB access through interfaces
- Constructor injection: services receive repo dependencies via constructors
- Goroutines: not yet used in core — this is the first async pattern

### Integration Points
- `ContextBuilderService` needs `ChunkRepository` and `ProgressRepository` injected (currently only has `MessageRepository`)
- Constructor change in `cmd/bot/main.go` to wire new dependencies
- `cmdNextChunk` in `cmd_reading.go` needs refactoring for goroutine pattern

</code_context>

<specifics>
## Specific Ideas

- User suggested: instead of tracking sent chunks individually, just use `reading_progress.current_chunk` as the single source of truth for "what the user has read" — eliminates the need for sent_messages in the hot path entirely.

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope

</deferred>

---

*Phase: 05-performance*
*Context gathered: 2026-04-22*
