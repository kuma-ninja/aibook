# Phase 4: Orchestrator Refactor - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-04-22
**Phase:** 04-orchestrator-refactor
**Areas discussed:** File split strategy, Recover() placement

---

## File Split Strategy

| Option | Description | Selected |
|--------|-------------|----------|
| By domain (Recommended) | cmd_books.go (help, listBooks, fileUpload), cmd_reading.go (start, next, pause, resume, speed), cmd_status.go (status, question), orchestrator.go keeps routing + struct + helpers | ✓ |
| By handler type | commands.go (all cmd_* methods), handlers.go (handleMessage, handleCommand, handleQuestion, handleFileUpload), orchestrator.go keeps struct/constructor | |
| Minimal split | Just move cmd_* methods out, keep everything else in orchestrator.go | |

**User's choice:** By domain (Recommended)
**Notes:** Clean domain grouping keeps related functionality together. Phase 3's sanitizeTitle/allowedUploadHosts go to cmd_books.go with handleFileUpload.

---

## Recover() Placement

| Option | Description | Selected |
|--------|-------------|----------|
| Single recover in handleMessage (Recommended) | One recover() at the top of handleMessage catches panics from any handler path. Logs stack trace, sends generic error to user. Simplest, covers all paths. | ✓ |
| Per-handler recover | Wrap each cmd_* method individually. More granular logging of which command panicked, but more boilerplate. | |

**User's choice:** Single recover in handleMessage (Recommended)
**Notes:** handleMessage is the sole entry point — single recover covers all paths with minimal boilerplate.

---

## Agent's Discretion

- GetActiveReadings replacement is mechanical (5 call sites → GetActiveReadingsByUser) — no user decision needed
- Error message text for panic recovery
- Helper method placement during file split

## Deferred Ideas

None
