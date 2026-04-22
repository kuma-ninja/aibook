# Phase 4: Orchestrator Refactor - Context

**Gathered:** 2026-04-22
**Status:** Ready for planning

<domain>
## Phase Boundary

Break the 766-line orchestrator monolith into manageable domain-grouped command files, add panic recovery to prevent bot crashes, and replace all 5 `GetActiveReadings()` call sites with the existing per-user query. Covers STAB-01, STAB-02, and BUG-03.

</domain>

<decisions>
## Implementation Decisions

### File Split Strategy (STAB-01)
- **D-01:** Domain-based file split — group command methods by functional domain:
  - `cmd_books.go` — `cmdHelp`, `cmdListBooks`, `handleFileUpload` (plus `sanitizeTitle`, `allowedUploadHosts`, `markdownEscaper` which were added in Phase 3)
  - `cmd_reading.go` — `cmdStartReading`, `cmdNextChunk`, `cmdPauseReading`, `cmdResumeReading`, `cmdSetSpeed`
  - `cmd_status.go` — `cmdStatus`, `handleQuestion`
  - `orchestrator.go` — `BotOrchestrator` struct, `NewBotOrchestrator` constructor, `Start`, `Stop`, `handleMessage`, `getOrCreateUser`, `handleCommand`, `sendMessage`, `sendError`
- **D-02:** All files stay in `internal/core/` package — same package, just split across files. No interface changes, no new types.

### Panic Recovery (STAB-02)
- **D-03:** Single `recover()` at the top of `handleMessage` — this is the sole entry point for all message processing. On panic: log the stack trace with `runtime/debug.Stack()` and send a generic "Sorry, something went wrong" error to the user's chat.
- **D-04:** No per-handler recover wrappers — the single recover in handleMessage covers all paths (commands, file uploads, questions).

### GetActiveReadings Fix (BUG-03)
- **D-05:** Replace all 5 `GetActiveReadings()` call sites in orchestrator with `GetActiveReadingsByUser(ctx, user.ID)`. The per-user method already exists in the repository interface and implementation.
- **D-06:** After replacement, the iteration loop that searches for the current user's progress can be simplified — `GetActiveReadingsByUser` returns only that user's readings, so no filtering loop is needed.
- **D-07:** `GetActiveReadings()` can remain in the repository interface (sender.go or future admin features may need it), but it should have zero call sites in orchestrator.go after this phase.

### Agent's Discretion
- Exact method grouping if edge cases arise (e.g., if a helper is only used by one domain file, colocate it)
- Error message text for the panic recovery response
- Whether to remove the filtering loop entirely or simplify it (both achieve the same result)

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Concern descriptions
- `.planning/codebase/CONCERNS.md` — Full descriptions of STAB-01 (orchestrator monolith), STAB-02 (missing recover), BUG-03 (GetActiveReadings perf) with exact line numbers

### Files to modify
- `internal/core/orchestrator.go` — The 766-line monolith being split. Contains struct, constructor, routing, all command methods, helpers
- `internal/core/orchestrator.go` §115-142 — `handleMessage` entry point where recover() will be added
- `internal/core/orchestrator.go` §167-197 — `handleCommand` switch statement (routing stays in orchestrator.go)
- `internal/core/orchestrator.go` §204, §444, §540, §663, §702 — The 5 `GetActiveReadings()` call sites to replace

### Supporting code
- `internal/repository/progress.go` §142-143 — `GetActiveReadingsByUser` implementation (already exists)
- `internal/repository/repository.go` §108-109 — `GetActiveReadingsByUser` interface definition
- `internal/core/sender.go` — Uses `GetActiveReadingsByUser` already (reference for correct call pattern)

### Phase 3 additions (must land in correct file after split)
- `internal/core/orchestrator.go` §22-27 — `allowedUploadHosts` map → goes to `cmd_books.go`
- `internal/core/orchestrator.go` §29-34 — `markdownEscaper` → goes to `cmd_books.go`
- `internal/core/orchestrator.go` §38-60 — `sanitizeTitle` function → goes to `cmd_books.go`

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `GetActiveReadingsByUser(ctx, userID)` already exists in `PostgresProgressRepository` — direct replacement, no new code needed
- `sender.go` line 154 shows the correct call pattern for `GetActiveReadingsByUser`
- `runtime/debug` package provides `debug.Stack()` for panic stack traces

### Established Patterns
- All files in `internal/core/` share the `core` package — split is purely organizational
- Error handling: `fmt.Errorf("failed to ...: %w", err)` throughout
- All command methods follow same signature: `(b *BotOrchestrator) cmdXxx(ctx context.Context, user *repository.User, chatID string, ...)`

### Integration Points
- `handleMessage` is registered as callback via `messagingClient.OnMessage` in `Start()` — no change needed
- `handleCommand` switch statement routes to cmd_* methods — stays in orchestrator.go, methods just move to other files
- All cmd_* methods are on the same `*BotOrchestrator` receiver — file split is transparent to callers

</code_context>

<specifics>
## Specific Ideas

No specific requirements — user selected recommended approaches for both decisions. Standard refactoring patterns apply.

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope

</deferred>

---

*Phase: 04-orchestrator-refactor*
*Context gathered: 2026-04-22*
