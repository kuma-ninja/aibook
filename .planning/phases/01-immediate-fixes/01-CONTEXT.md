# Phase 1: Immediate Fixes - Context

**Gathered:** 2026-04-21
**Status:** Ready for planning

<domain>
## Phase Boundary

Close critical security gaps and fix dormant bugs before any structural changes. Covers: SSH key gitignore protection (SEC-01), Telegram ParseInt error handling (BUG-01), spoiler response randomization (BUG-02), division by zero guards (BUG-04), and AI prompt injection risk documentation (SEC-04).

</domain>

<decisions>
## Implementation Decisions

### Agent's Discretion
- **D-01:** Telegram ParseInt error handling — return error immediately on bad chat ID (matches existing adapter pattern of returning `fmt.Errorf` on failures). Apply to both `SendMessage` (line 86) and `SendTyping` (line 208).
- **D-02:** Spoiler response randomization — use `math/rand` to pick a random index from the existing 4-response slice. No need to add more responses; the existing 4 provide sufficient variety.
- **D-03:** Division by zero guard — add `if book.TotalChunks > 0` before every percentage calculation (5 locations in orchestrator.go: lines 312, 445, 532, 549, 645). When TotalChunks is 0, show "0%" instead of crashing.
- **D-04:** SSH key gitignore — add `*.key`, `*.pem`, and `*.pub` patterns to `.gitignore`. Do not move existing keys (user responsibility).
- **D-05:** AI prompt injection documentation — add a code comment near the system prompt construction in `query.go` (lines 60-73) documenting that prompt injection is an accepted risk for this low-impact reading companion bot.

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Bug locations
- `.planning/codebase/CONCERNS.md` — Full concern descriptions with exact file paths and line numbers for all 5 items in this phase

### Files to modify
- `internal/adapters/telegram.go` §86-88, §208-209 — ParseInt error handling (BUG-01)
- `internal/core/query.go` §50-57 — Spoiler response randomization (BUG-02)
- `internal/core/query.go` §60-73 — Prompt injection documentation site (SEC-04)
- `internal/core/orchestrator.go` §312, §445, §532, §549, §645 — Division by zero sites (BUG-04)
- `.gitignore` — SSH key pattern additions (SEC-01)

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- Telegram adapter already follows `fmt.Errorf("failed to ...: %w", err)` pattern for all error returns — ParseInt fix should match
- `responses` slice in `query.go` already has 4 well-written anti-spoiler messages — just needs random selection

### Established Patterns
- Error handling: wrap with `fmt.Errorf` and descriptive message, return to caller
- Go standard library: `math/rand` for randomization (no crypto needed here)
- `.gitignore` uses glob patterns, one per line

### Integration Points
- No new integration needed — all fixes are in-place modifications to existing code
- Telegram adapter changes are isolated from other adapters (Discord, WhatsApp)
- Division by zero guards are all in orchestrator.go — same file, same pattern

</code_context>

<specifics>
## Specific Ideas

No specific requirements — user deferred all gray areas to agent discretion. Standard approaches are appropriate for all items.

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope

</deferred>

---

*Phase: 01-immediate-fixes*
*Context gathered: 2026-04-21*
