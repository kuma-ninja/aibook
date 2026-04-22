---
phase: 06-test-coverage
plan: 04
subsystem: service
tags: [testing, bookmanager, ollama, azure-openai, httptest]
dependency_graph:
  requires: [06-01]
  provides: [service-layer-tests]
  affects: [internal/service]
tech_stack:
  added: []
  patterns: [httptest-mock-server, local-mock-structs]
key_files:
  created:
    - internal/service/bookmanager_test.go
    - internal/service/ollama_test.go
    - internal/service/azure_openai_test.go
  modified: []
decisions:
  - Used local mock structs in bookmanager_test.go (not testutil) to avoid circular dependency
  - All AI client tests use net/http/httptest per D-05
metrics:
  duration: 2m
  completed: 2026-04-22T11:31:00Z
  tasks_completed: 2
  tasks_total: 2
  test_count: 25
---

# Phase 06 Plan 04: Service Layer Tests Summary

BookManager pipeline + Ollama/Azure OpenAI httptest client tests covering processBook, GetChunk, ListBooks, DeleteBook, Chat, Generate, and IsAvailable with local mocks and mock HTTP servers.

## Task Results

### Task 1: BookManager tests with local mocks
- **Commit:** 8ed8888
- **Files:** `internal/service/bookmanager_test.go`
- **Tests (10):**
  - `TestProcessBook_HappyPath` — 3 chunks parsed, stored, correct BookID
  - `TestProcessBook_EmptyPDF` — error contains "no text"
  - `TestProcessBook_NoBlobStorage` — BlobURL falls back to local path
  - `TestProcessBook_WithBlobStorage` — BlobURL from blob.Upload
  - `TestProcessBook_ChunkStoreError` — error contains "failed to store chunks"
  - `TestProcessBook_BookCreateError` — error contains "failed to create book"
  - `TestGetChunk_HappyPath` — returns correct Text, TotalChunks from book
  - `TestGetChunk_BookNotFound` — error contains "book not found"
  - `TestListBooks` — returns 2 books from mock repo
  - `TestDeleteBook` — removes book from mock repo

### Task 2: Ollama and Azure OpenAI httptest tests
- **Commit:** 5de0ba8
- **Files:** `internal/service/ollama_test.go`, `internal/service/azure_openai_test.go`
- **Ollama tests (7):**
  - `TestOllamaChat_HappyPath` — validates path, method, headers, model, stream:false, messages
  - `TestOllamaGenerate` — verifies system+user message construction
  - `TestOllamaChat_ErrorStatus` — 500 → error contains "status 500"
  - `TestOllamaChat_MalformedJSON` — invalid body → error contains "failed to decode"
  - `TestOllamaIsAvailable_Up` — 200 on /api/tags → true
  - `TestOllamaIsAvailable_Down` — connection refused → false, error
  - `TestOllamaIsAvailable_NonOK` — 503 → false, no error
- **Azure OpenAI tests (8):**
  - `TestAzureOpenAIChat_HappyPath` — validates path, api-key header, api-version query, body
  - `TestAzureOpenAIGenerate` — verifies system+user message construction
  - `TestAzureOpenAIChat_ErrorStatus` — 429 → error contains "status 429"
  - `TestAzureOpenAIChat_EmptyChoices` — empty choices → error contains "no choices"
  - `TestAzureOpenAIChat_MalformedJSON` — invalid body → error contains "failed to decode"
  - `TestAzureOpenAIIsAvailable_Up` — 200 + verifies api-key header sent
  - `TestAzureOpenAIIsAvailable_Down` — connection refused → false, error
  - `TestNewAzureOpenAIClient_TrimsTrailingSlash` — trailing "/" removed from endpoint

## Deviations from Plan

None — plan executed exactly as written.

## Known Stubs

None.

## Verification

```
$ go test -v -count=1 ./internal/service/
PASS (37 tests total: 12 existing + 25 new)
ok  github.com/kuma-ninja/aibook/internal/service  0.354s
```

## Self-Check: PASSED
- [x] internal/service/bookmanager_test.go exists
- [x] internal/service/ollama_test.go exists
- [x] internal/service/azure_openai_test.go exists
- [x] Commit 8ed8888 exists
- [x] Commit 5de0ba8 exists
- [x] All 37 service tests pass
