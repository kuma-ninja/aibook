---
phase: 2
slug: tech-debt-cleanup
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-04-21
---

# Phase 2 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | go test |
| **Config file** | none — standard Go testing |
| **Quick run command** | `go test ./...` |
| **Full suite command** | `go test -v -count=1 ./...` |
| **Estimated runtime** | ~15 seconds |

---

## Sampling Rate

- **After every task commit:** Run `go test ./...`
- **After every plan wave:** Run `go test -v -count=1 ./...`
- **Before `/gsd-verify-work`:** Full suite must be green
- **Max feedback latency:** 15 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 2-01-01 | 01 | 1 | DEBT-01 | — | N/A | grep+build | `grep -r 'SQLite.*Repository' internal/ && go build ./...` | ✅ | ⬜ pending |
| 2-01-02 | 01 | 1 | DEBT-04 | — | N/A | grep+build | `grep -r 'service.SentMessage\|MessageRepoAdapter' internal/ && go build ./...` | ✅ | ⬜ pending |
| 2-02-01 | 02 | 1 | DEBT-02 | — | N/A | grep | `grep 'DATABASE_URL' .env.example` | ✅ | ⬜ pending |
| 2-02-02 | 02 | 1 | DEBT-03 | — | N/A | grep | `grep -i 'postgresql\|postgres' PROJECT_CONTEXT.md` | ✅ | ⬜ pending |
| 2-03-01 | 03 | 1 | DEBT-06, STAB-03 | — | N/A | grep | `grep -r 'TODO\|LIMITATION\|NOTE' internal/` | ✅ | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

*Existing infrastructure covers all phase requirements.*

---

## Manual-Only Verifications

*All phase behaviors have automated verification.*

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 15s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
