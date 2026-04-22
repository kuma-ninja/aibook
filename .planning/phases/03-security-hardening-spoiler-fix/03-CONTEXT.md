# Phase 3: Security Hardening & Spoiler Fix - Context

**Gathered:** 2026-04-22
**Status:** Ready for planning

<domain>
## Phase Boundary

Validate file upload URLs against a CDN allowlist, sanitize user-provided book titles, and implement proper chunk-based filtering in `FilterContext` to close the dormant spoiler leak. Covers SEC-02, SEC-03, and DEBT-05.

</domain>

<decisions>
## Implementation Decisions

### URL Validation (SEC-02)
- **D-01:** Strict CDN allowlist — only allow downloads from known platform CDN domains (`cdn.discordapp.com`, `api.telegram.org`). Reject any URL not matching the allowlist.
- **D-02:** Response size limit — enforce 50 MB maximum on downloaded file size. Abort download if exceeded.
- **D-03:** HTTP timeout — use `http.NewRequestWithContext` with a 30-second timeout. Replace the bare `http.Get` call in `handleFileUpload`.

### Title Sanitization (SEC-03)
- **D-04:** Maximum title length — truncate user-provided book titles to 200 characters.
- **D-05:** Content sanitization — strip control characters and escape markdown special characters (`*`, `_`, `` ` ``, `~`, `|`, `>`) to prevent formatting injection in Discord/Telegram messages. Preserve unicode and emoji.
- **D-06:** Apply sanitization in `handleFileUpload` after the `.pdf` suffix stripping, before passing the title to `LoadBookFromReader`.

### FilterContext Fix (DEBT-05)
- **D-07:** Implement proper chunk-based filtering — use `GetChunksReadByUser` to get the list of chunk numbers the user has read, then fetch those chunks' content and concatenate in order.
- **D-08:** When no chunks have been read, return empty string (existing behavior preserved).
- **D-09:** Remove the TODO comment and stub implementation. The method should fulfill its interface contract.

### Agent's Discretion
- Error messages for URL validation failures (domain not allowed, size exceeded, timeout) — agent can choose appropriate user-facing messages
- Whether to add a `GetChunksByNumbers` repository method or reuse existing queries for FilterContext implementation
- Exact markdown escape implementation (regexp vs character-by-character replacement)

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Security concerns
- `.planning/codebase/CONCERNS.md` — Full concern descriptions with file paths and line numbers for FilterContext stub (lines 31-35) and upload validation needs

### Files to modify
- `internal/core/orchestrator.go` §203-232 — `handleFileUpload` method: add URL validation, title sanitization, timeout
- `internal/service/antispoiler.go` §27-44 — `FilterContext` method: replace stub with proper chunk-based implementation
- `internal/adapters/types.go` §15-20 — `FileUpload` struct: reference for URL field

### Supporting code
- `internal/repository/message.go` §95-96 — `GetChunksReadByUser` implementation (already exists, needed by FilterContext)
- `internal/repository/repository.go` §138-139 — `GetChunksReadByUser` interface definition
- `internal/service/service.go` §30-31 — `AntiSpoilerGuard` interface with `FilterContext` signature

### Phase 2 context
- `.planning/phases/02-tech-debt-cleanup/02-02-PLAN.md` — Documents the DEBT-04 cleanup that removed `MessageRepoAdapter`, which this phase's FilterContext fix builds on

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `GetChunksReadByUser(ctx, userID, bookID)` already exists in `PostgresMessageRepository` — returns `[]int` of chunk numbers
- `AntiSpoilerService` already holds a `messageRepo` field with the `MessageRepository` interface — no new dependency injection needed
- Telegram adapter already has retry logic for CDN downloads (lines 148-166) — URL validation should happen before this

### Established Patterns
- Error handling: wrap with `fmt.Errorf("failed to ...: %w", err)` and return to caller
- HTTP clients: no shared HTTP client exists — `handleFileUpload` creates requests inline
- Repository pattern: all DB access goes through repository interfaces

### Integration Points
- `handleFileUpload` in `orchestrator.go` is the single entry point for file uploads — all validation and sanitization applies here
- `FilterContext` is on the `AntiSpoilerGuard` interface — implementation change is isolated to `antispoiler.go`
- Book chunk content is stored in `book_chunks` table — FilterContext will need to query chunk content by chunk numbers

</code_context>

<specifics>
## Specific Ideas

No specific requirements — user selected recommended approaches for all decisions. Standard implementations are appropriate.

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope

</deferred>

---

*Phase: 03-security-hardening-spoiler-fix*
*Context gathered: 2026-04-22*
