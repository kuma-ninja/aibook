# Roadmap: AIBook

## Milestones

- ✅ **v1.1 Housekeeping** — Phases 1-6 (shipped 2026-04-22)
- 🚧 **v1.2 Deployment & CI/CD** — Phases 7-9 (in progress)

## Phases

<details>
<summary>✅ v1.1 Housekeeping (Phases 1-6) — SHIPPED 2026-04-22</summary>

- [x] Phase 1: Immediate Fixes (2/2 plans) — security gaps + bug fixes
- [x] Phase 2: Tech Debt Cleanup (3/3 plans) — naming, docs, duplicate types
- [x] Phase 3: Security Hardening & Spoiler Fix (2/2 plans) — upload validation, input sanitization, FilterContext
- [x] Phase 4: Orchestrator Refactor (1/1 plan) — file split + panic recovery + per-user queries
- [x] Phase 5: Performance (2/2 plans) — sliding window context, async delivery, sent_messages decoupling
- [x] Phase 6: Test Coverage (5/5 plans) — 100+ tests across core, service, repository layers

Full details: [milestones/v1.1-ROADMAP.md](milestones/v1.1-ROADMAP.md)

</details>

### 🚧 v1.2 Deployment & CI/CD

**Milestone Goal:** Remove the committed binary, add CI/CD pipelines with GitHub Actions, add health check endpoint, and automate Azure Container Apps deployment on merge to main.

- [x] **Phase 7: Repo Cleanup & Deploy Structure** — Remove binary, reorganize deploy/, document secrets (1 plan) (completed 2026-04-22)
- [ ] **Phase 8: CI Pipeline & Health Endpoint** — GitHub Actions CI on PRs + HTTP health check in bot (2 plans)
- [ ] **Phase 9: CD Pipeline & Production Deploy** — Auto-deploy to Azure Container Apps on merge to main (2 plans)

## Phase Details

### Phase 7: Repo Cleanup & Deploy Structure
**Goal**: Repository is clean of build artifacts and deploy/ is organized for automated CI/CD
**Depends on**: Phase 6 (v1.1 complete)
**Requirements**: CLEAN-01, CLEAN-02, DEPLOY-01, DEPLOY-02
**Plans:** 1/1 plans complete

Plans:
- [x] 07-01-PLAN.md — Binary cleanup, infra restructure (.github/infra/), README secrets documentation

**Success Criteria** (what must be TRUE):
  1. The `bot` binary no longer exists in tracked files or git history (verified via `git log --all -- bot`)
  2. A newly built `bot` binary in the repo root is ignored by git (`git status` does not show it)
  3. deploy/ directory has a clear structure separating infra templates from deployment scripts
  4. All required GitHub repo secrets are listed and documented so a new contributor can configure the pipeline

### Phase 8: CI Pipeline & Health Endpoint
**Goal**: Pull requests are automatically validated by CI, and the bot exposes a health check endpoint
**Depends on**: Phase 7
**Requirements**: CI-01, CI-02, CI-03, CI-04, HEALTH-01, HEALTH-02
**Success Criteria** (what must be TRUE):
  1. Opening a PR triggers a GitHub Actions workflow that runs `go build`, `go test`, and `golangci-lint`
  2. A PR with a failing test or lint error cannot be merged (CI status check required to pass)
  3. GET /healthz on the running bot returns 200 OK when the database is reachable
  4. GET /healthz returns a non-200 status when the database is unreachable
**Plans**: 2 plans

Plans:
- [x] 08-01-PLAN.md — Health endpoint (/healthz) with DB connectivity check + Dockerfile EXPOSE
- [x] 08-02-PLAN.md — GitHub Actions CI workflow (build, test, lint) + golangci-lint config + branch protection docs

### Phase 9: CD Pipeline & Production Deploy
**Goal**: Merging to main automatically builds, pushes, and deploys to Azure Container Apps with health monitoring
**Depends on**: Phase 8
**Requirements**: CD-01, CD-02, CD-03, CD-04, HEALTH-03
**Success Criteria** (what must be TRUE):
  1. Merging a PR to main triggers a workflow that builds a Docker image and pushes it to Azure Container Registry
  2. After image push, the Container App is automatically updated to run the new image
  3. The deployment uses the existing Bicep template for infrastructure (no manual infra steps)
  4. Azure Container Apps is configured with a health probe on /healthz that gates traffic to healthy instances
**Plans**: 2 plans

Plans:
- [ ] 09-01-PLAN.md — Bicep infrastructure: ACR resource + health probe + internal ingress
- [ ] 09-02-PLAN.md — CD workflow (build, push, deploy) + README OIDC documentation

## Progress

| Phase | Milestone | Plans Complete | Status | Completed |
|-------|-----------|----------------|--------|-----------|
| 1. Immediate Fixes | v1.1 | 2/2 | Complete | 2026-04-21 |
| 2. Tech Debt Cleanup | v1.1 | 3/3 | Complete | 2026-04-21 |
| 3. Security & Spoiler | v1.1 | 2/2 | Complete | 2026-04-21 |
| 4. Orchestrator Refactor | v1.1 | 1/1 | Complete | 2026-04-22 |
| 5. Performance | v1.1 | 2/2 | Complete | 2026-04-22 |
| 6. Test Coverage | v1.1 | 5/5 | Complete | 2026-04-22 |
| 7. Repo Cleanup & Deploy Structure | v1.2 | 1/1 | Complete   | 2026-04-22 |
| 8. CI Pipeline & Health Endpoint | v1.2 | 0/? | Not started | - |
| 9. CD Pipeline & Production Deploy | v1.2 | 0/? | Not started | - |
