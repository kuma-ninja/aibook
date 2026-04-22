---
phase: 07-repo-cleanup-deploy-structure
plan: 01
subsystem: repo-config
tags: [cleanup, gitignore, infra, documentation, secrets]
dependency_graph:
  requires: []
  provides: [".github/infra/main.bicep", "README deployment docs"]
  affects: ["Phase 8 CI pipeline", "Phase 9 CD pipeline"]
tech_stack:
  added: []
  patterns: ["Bicep infra under .github/infra/", "GitHub Secrets documented in README"]
key_files:
  created:
    - .github/infra/main.bicep
  modified:
    - .gitignore
    - README.md
decisions:
  - "Documented secrets in README.md (not a separate DEPLOY.md) per D-03"
  - "Removed orphaned deploy/.env gitignore entry since deploy/ dir was deleted"
  - "Used pure file copy for main.bicep — zero content modification"
metrics:
  duration: "112s"
  completed: "2026-04-22T15:58:39Z"
  tasks_completed: 2
  tasks_total: 2
  files_changed: 3
---

# Phase 7 Plan 1: Binary Cleanup, Infra Restructure & Secrets Documentation Summary

**One-liner:** Removed bot binary, moved Bicep infra to .github/infra/, deleted deploy/, and documented all 10 GitHub repo secrets in README.md with Azure prerequisite warnings.

## What Was Done

### Task 1: Binary cleanup, gitignore update, and infra restructure (`d07bacc`)

- Added `bot` to `.gitignore` under `# Binaries` section (line 3)
- Deleted 12MB `bot` binary from repo root
- Created `.github/infra/` directory structure
- Copied `deploy/main.bicep` → `.github/infra/main.bicep` (byte-identical, 197 lines)
- Deleted entire `deploy/` directory (deploy.sh, .env.example, .env)
- Removed orphaned `deploy/.env` line from `.gitignore`

### Task 2: Document GitHub repo secrets in README.md (`2cdff81`)

- Added `## 🚀 Deployment` section between Development and Architecture
- Documented all 10 GitHub secrets in a table with required/optional/conditional classification
- Added `### ⚠️ Azure Prerequisites (Manual Setup Required)` with 3 emphatic warning items
- Added `### Infrastructure` subsection referencing `.github/infra/main.bicep` with provisioned resource list

## Deviations from Plan

None — plan executed exactly as written.

## Verification Results

All 10 plan verification checks passed:
1. ✓ bot binary deleted
2. ✓ bot is gitignored (`git check-ignore bot` returns 0)
3. ✓ bot not in git history
4. ✓ deploy/ directory gone
5. ✓ .github/infra/main.bicep exists (197 lines, content intact)
6. ✓ Bicep template parameter `postgresAdminPassword` present
7. ✓ POSTGRES_ADMIN_PASSWORD documented in README
8. ✓ TELEGRAM_BOT_TOKEN documented in README
9. ✓ ⚠️ Azure warnings present (4 occurrences)
10. ✓ No orphan `deploy/.env` in .gitignore

## Commits

| Task | Commit | Message |
|------|--------|---------|
| 1 | `d07bacc` | chore(07-01): clean binary, restructure deploy to .github/infra |
| 2 | `2cdff81` | docs(07-01): add deployment secrets documentation to README |

## Known Stubs

None — no stubs or placeholders in modified files.

## Threat Flags

None — no new security-relevant surface introduced beyond what was in the plan's threat model.
