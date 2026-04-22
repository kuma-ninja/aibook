---
phase: 08-ci-pipeline-health-endpoint
plan: 02
subsystem: ci
tags: [github-actions, ci, golangci-lint, branch-protection, postgres]
dependency_graph:
  requires: [Makefile, docker-compose.yml, internal/database/db_test.go]
  provides: [CI pipeline, lint config, branch protection docs]
  affects: [README.md, .github/]
tech_stack:
  added: [github-actions, golangci-lint-action@v6, actions/setup-go@v5, actions/checkout@v4]
  patterns: [service-container, module-caching, least-privilege-permissions]
key_files:
  created:
    - .golangci.yml
    - .github/workflows/ci.yml
  modified:
    - README.md
decisions:
  - "Used go-version '1.24' (not '1.24.3') — setup-go resolves latest patch automatically"
  - "Used golangci-lint-action@v6 with version: latest — handles caching and PR annotations"
  - "Added -race and -count=1 flags to test step for race detection and cache-busting in CI"
  - "Used go build ./... instead of Makefile's go build -o bin/bot — catches compile errors in all packages"
  - "Set permissions: contents: read for least-privilege CI access"
metrics:
  duration: "~90s"
  completed: "2026-04-22"
  tasks: 2
  files_created: 2
  files_modified: 1
---

# Phase 8 Plan 02: CI Workflow & Branch Protection Summary

**One-liner:** GitHub Actions CI pipeline with build/test/lint steps, Postgres 16 service container, golangci-lint config (7 linters), and branch protection docs with ⚠️ markers.

## What Was Done

### Task 1: golangci-lint config and CI workflow (c088cd0)

Created `.golangci.yml` at repo root with moderate strictness:
- **7 linters enabled:** errcheck, govet, staticcheck, unused, gosimple, ineffassign, typecheck
- **4 noisy linters disabled:** exhaustive, wrapcheck, gocyclo, funlen
- errcheck configured with `check-type-assertions: true`
- Issue limits: 50 per linter, 5 same-issue cap

Created `.github/workflows/ci.yml` with:
- **Triggers:** `push` to `main` + `pull_request` on all branches
- **Permissions:** `contents: read` (least privilege)
- **PostgreSQL 16 service container:** `postgres:16-alpine` with `aibook/aibook/aibook` credentials matching docker-compose.yml, healthcheck via `pg_isready`
- **`TEST_DATABASE_URL` env var:** `postgres://aibook:aibook@localhost:5432/aibook?sslmode=disable` — matches `internal/database/db_test.go:testConnStr()` fallback format
- **Go setup:** `actions/setup-go@v5` with `go-version: "1.24"`, `cache: true`
- **Build step:** `go build ./...` (all packages, not just cmd/bot)
- **Test step:** `go test -v -race -count=1 ./...` (race detector + no test caching)
- **Lint step:** `golangci/golangci-lint-action@v6` with `version: latest`

### Task 2: Branch protection docs in README (80fca1a)

Added `### ⚠️ Branch Protection (Manual Setup Required)` section to README.md:
- Positioned between Azure Prerequisites and Infrastructure sections (all manual setup steps grouped together)
- Step-by-step instructions for Settings → Branches → Add branch protection rule
- References "Build, Test & Lint" job name for status check selection
- Includes note about needing at least one CI run before the check appears in search
- Uses same ⚠️ emphatic marker pattern as Azure Prerequisites (per D-11)

## Deviations from Plan

None — plan executed exactly as written.

## Commits

| Task | Commit | Message |
|------|--------|---------|
| 1 | c088cd0 | ci(08-02): add GitHub Actions CI workflow and golangci-lint config |
| 2 | 80fca1a | docs(08-02): add branch protection setup guide to README |

## Requirements Addressed

- **CI-01:** PR triggers CI workflow (build, test, lint) ✅
- **CI-02:** Push to main triggers same CI workflow ✅
- **CI-03:** golangci-lint with custom config ✅
- **CI-04:** Branch protection documented with ⚠️ markers (manual GitHub setup required) ✅

## Known Stubs

None — all files are fully implemented configuration and documentation.

## Threat Mitigations Applied

| Threat ID | Mitigation |
|-----------|------------|
| T-08-05 | Actions pinned to major versions: checkout@v4, setup-go@v5, golangci-lint-action@v6 |
| T-08-07 | `permissions: contents: read` — no write access, no secrets passed to CI job |
| T-08-08 | Test credentials (aibook/aibook) are non-sensitive — identical to local docker-compose |
