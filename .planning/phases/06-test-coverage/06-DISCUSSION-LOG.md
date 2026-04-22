# Phase 06: Test Coverage — Discussion Log

## Session: 2026-04-22

### Gray Area 1: Mock Strategy
**Question:** How to create test doubles for 5+ repository and 3+ service interfaces?
**Options:** Hand-rolled mocks | testify/mock | mockgen
**Selected:** Hand-rolled mocks — follows existing antispoiler_test.go pattern
**Decision:** D-01

### Gray Area 2: Repository Tests (TEST-07)
**Question:** Repository tests need PostgreSQL. No local instance available.
**Options:** Skip DB tests | dockertest | docker-compose
**Selected:** docker-compose to spin up PostgreSQL container
**Decision:** D-02
