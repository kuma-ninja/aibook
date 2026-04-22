# Requirements: AIBook v1.2

**Defined:** 2026-04-22
**Core Value:** Users can read books through chat — receiving content progressively and asking questions without spoilers — using a self-hosted, platform-agnostic bot.

## v1.2 Requirements

### Cleanup

- [x] **CLEAN-01**: Committed `bot` binary removed from repo history
- [x] **CLEAN-02**: `bot` binary added to .gitignore

### CI Pipeline

- [x] **CI-01**: GitHub Actions workflow runs `go build ./...` on PRs
- [x] **CI-02**: GitHub Actions workflow runs `go test ./...` on PRs
- [x] **CI-03**: GitHub Actions workflow runs `golangci-lint` on PRs
- [x] **CI-04**: CI blocks merge on failure

### Health

- [x] **HEALTH-01**: Bot exposes HTTP health check endpoint (/healthz)
- [x] **HEALTH-02**: Health check verifies database connectivity
- [ ] **HEALTH-03**: Container Apps configured to use health probe

### CD Pipeline

- [ ] **CD-01**: On merge to main, workflow builds Docker image
- [ ] **CD-02**: Image pushed to Azure Container Registry
- [ ] **CD-03**: Container App updated with new image automatically
- [ ] **CD-04**: Deploy uses existing Bicep template for infra

### Deploy

- [x] **DEPLOY-01**: deploy/ directory reorganized for CI/CD flow
- [x] **DEPLOY-02**: Required secrets documented as GitHub repo secrets

## Future Requirements

### Monitoring

- **MON-01**: Application logging to Azure Log Analytics
- **MON-02**: Alert on container restart or health check failure

## Out of Scope

| Feature | Reason |
|---------|--------|
| Staging environment | Single-env for now, can add later |
| Blue/green deployment | Overkill for single-instance bot |
| Terraform migration | Bicep already works, no need to switch |
| Kubernetes/AKS | Container Apps is simpler and cheaper |

## Traceability

| Requirement | Phase | Status |
|-------------|-------|--------|
| CLEAN-01 | Phase 7 | Complete |
| CLEAN-02 | Phase 7 | Complete |
| CI-01 | Phase 8 | Complete |
| CI-02 | Phase 8 | Complete |
| CI-03 | Phase 8 | Complete |
| CI-04 | Phase 8 | Complete |
| HEALTH-01 | Phase 8 | Complete |
| HEALTH-02 | Phase 8 | Complete |
| HEALTH-03 | Phase 9 | Pending |
| CD-01 | Phase 9 | Pending |
| CD-02 | Phase 9 | Pending |
| CD-03 | Phase 9 | Pending |
| CD-04 | Phase 9 | Pending |
| DEPLOY-01 | Phase 7 | Complete |
| DEPLOY-02 | Phase 7 | Complete |

**Coverage:**
- v1.2 requirements: 15 total
- Mapped to phases: 15 ✓
- Unmapped: 0

---
*Requirements defined: 2026-04-22*
*Last updated: 2026-04-22 after initial definition*
