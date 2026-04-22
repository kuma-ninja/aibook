# AIBook

## What This Is

A Discord/Telegram bot that progressively sends book content to users and answers questions using local AI (Ollama) or Azure OpenAI, with built-in anti-spoiler protection. Built in Go with clean architecture, supporting multiple messaging platforms through the adapter pattern.

## Core Value

Users can read books through chat — receiving content progressively and asking questions without spoilers — using a self-hosted, platform-agnostic bot.

## Requirements

### Validated

<!-- Shipped and confirmed valuable. -->

- ✓ Book loading from PDF files — v1.0
- ✓ Progressive chunk-based reading (`!start`, `!next`, `!pause`, `!status`) — v1.0
- ✓ AI-powered Q&A with anti-spoiler context filtering — v1.0
- ✓ Discord adapter with full command support — v1.0
- ✓ Telegram adapter — v1.0
- ✓ Azure OpenAI as alternative AI backend — v1.0
- ✓ Blob storage for book uploads — v1.0
- ✓ PostgreSQL database with migrations — v1.0
- ✓ Chunk caching in database (`book_chunks` table) — v1.0
- ✓ All tech debt from CONCERNS.md resolved — v1.1
- ✓ All known bugs fixed (Telegram ParseInt, spoiler response, GetActiveReadings, division by zero) — v1.1
- ✓ Security hardening (SSH gitignore, URL validation, input sanitization) — v1.1
- ✓ Performance improvements (sliding window context, async chunk delivery, per-user queries) — v1.1
- ✓ Orchestrator refactored into command files with recover() wrappers — v1.1
- ✓ Test coverage for core, service, and repository layers (100+ tests) — v1.1

### Active

<!-- Current scope. Building toward these. -->

(None — next milestone not yet planned)

### Out of Scope

<!-- Explicit boundaries. Includes reasoning to prevent re-adding. -->

- Auto-send chunks on timer — new feature, not housekeeping
- Discord rich embeds — UX enhancement
- Reading groups/clubs — new feature
- Chapter detection in PDFs — new feature
- Horizontal scaling — architecture change
- sent_messages periodic purge — decoupled from hot path in v1.1, table stays for audit

## Context

- v1.1 Housekeeping milestone shipped 2026-04-22 — all 27 CONCERNS.md items addressed
- Codebase: 7,654 LOC Go across 22 source files + 3,576 LOC tests across 16 test files
- Orchestrator refactored from 767→177 lines, split into cmd_books/cmd_reading/cmd_status
- Context builder uses sliding window (last 50 chunks) instead of 1000 sent_messages
- Async multi-chunk delivery via goroutine with independent panic recovery
- All repository/service interfaces have hand-rolled mock test infrastructure

## Constraints

- **Tech stack**: Go, PostgreSQL, Ollama/Azure OpenAI — no stack changes
- **Architecture**: Clean architecture with adapter pattern — maintain existing boundaries
- **Backwards compatibility**: No breaking changes to bot commands or database schema
- **Testing**: Use Go's built-in testing + testify; repository tests need PostgreSQL

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Address all CONCERNS.md items in one milestone | Comprehensive cleanup before new features | ✓ Good — all 27 items resolved |
| No new features in this milestone | Focus on stability and quality | ✓ Good — clean separation |
| Rename SQLite structs to Postgres (not generic) | Matches actual database, clear intent | ✓ Good |
| Hand-rolled mocks over mockgen/testify | Lightweight, no deps, follows existing patterns | ✓ Good |
| Decouple sent_messages instead of purge | Eliminates perf concern without migration | ✓ Good |
| Fire-and-forget goroutine for multi-chunk | Simple, first async pattern in codebase | ✓ Good |

## Shipped Milestone: v1.1 Housekeeping

**Shipped:** 2026-04-22
**Phases:** 6 | **Plans:** 15 | **Tests added:** 100+
**Summary:** All 27 CONCERNS.md audit items resolved — security hardened, bugs fixed, tech debt eliminated, orchestrator refactored, performance optimized, test coverage established.

## Evolution

This document evolves at phase transitions and milestone boundaries.

**After each phase transition** (via `/gsd-transition`):
1. Requirements invalidated? → Move to Out of Scope with reason
2. Requirements validated? → Move to Validated with phase reference
3. New requirements emerged? → Add to Active
4. Decisions to log? → Add to Key Decisions
5. "What This Is" still accurate? → Update if drifted

**After each milestone** (via `/gsd-complete-milestone`):
1. Full review of all sections
2. Core Value check — still the right priority?
3. Audit Out of Scope — reasons still valid?
4. Update Context with current state

---
*Last updated: 2026-04-22 after v1.1 Housekeeping milestone*
