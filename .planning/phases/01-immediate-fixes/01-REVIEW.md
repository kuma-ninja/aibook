---
phase: 01-immediate-fixes
reviewed: 2025-06-19T21:45:00Z
depth: standard
files_reviewed: 4
files_reviewed_list:
  - .gitignore
  - internal/adapters/telegram.go
  - internal/core/orchestrator.go
  - internal/core/query.go
findings:
  critical: 0
  warning: 5
  info: 3
  total: 8
status: issues_found
---

# Phase 01: Code Review Report

**Reviewed:** 2025-06-19T21:45:00Z
**Depth:** standard
**Files Reviewed:** 4
**Status:** issues_found

## Summary

Reviewed four files from the Phase 01 immediate-fixes changes in this Go Telegram bot project. The targeted fixes (ParseInt error handling, division-by-zero guards, randomized spoiler responses, SSH key gitignore patterns) are all correctly implemented. No critical issues found.

However, the review identified 5 warnings in surrounding code — a potential nil-pointer crash in Telegram message handling, internal error details leaked to users, a silently-swallowed database error, missing context propagation on HTTP calls, and an unbounded speed parameter. Three info-level items cover copy-paste doc comments, inconsistent indentation, and a repeated code pattern.

**.gitignore:** SSH key patterns (`*.key`, `*.pem`, `*.pub`) correctly added. Verified the SSH key files on disk are NOT tracked by git and were never committed to history.

**query.go:** `math/rand.Intn` usage is correct — Go 1.24 auto-seeds the global source. Prompt injection risk is properly documented with a clear accept rationale.

**orchestrator.go:** All 5 division-by-zero guards correctly protect percentage calculations with `if book.TotalChunks > 0` checks.

**telegram.go:** ParseInt error handling in `SendMessage` and `SendTyping` is well-implemented with descriptive error messages.

## Warnings

### WR-01: Potential nil-pointer panic on `m.From` in Telegram handler

**File:** `internal/adapters/telegram.go:130`
**Issue:** `m.From.ID` is accessed without a nil check on `m.From`. Telegram messages from channels, anonymous group admins, or service messages can have a nil `From` field. This would cause a nil-pointer dereference panic, crashing the goroutine.
**Fix:**
```go
func (t *TelegramAdapter) handleTelegramMessage(m *tgbotapi.Message) {
	t.mu.RLock()
	handler := t.handler
	t.mu.RUnlock()

	if handler == nil {
		return
	}

	if m.From == nil {
		log.Printf("⚠️ Received message without From field (chat=%d), skipping", m.Chat.ID)
		return
	}

	msg := IncomingMessage{
		// ... rest unchanged
```

### WR-02: Internal error details leaked to end users

**File:** `internal/core/orchestrator.go:188-194`
**Issue:** The raw `err` value (which may contain internal paths, hostnames, connection strings, or Ollama error details) is sent directly to the Telegram user via `Error: %v`. This leaks implementation details that could aid reconnaissance.
**Fix:**
```go
	if err != nil {
		log.Printf("❌ AI Error: %v", err)

		errorMsg := `❌ **AI Error**

I couldn't process your question. Make sure Ollama is running!

Type "!help" for available commands.`

		b.sendMessage(ctx, msg.ChatID, errorMsg)
		return
	}
```

### WR-03: Database errors silently swallowed in getOrCreateUser

**File:** `internal/core/orchestrator.go:104-107`
**Issue:** `GetByChatID` returns `err == nil` only on success, but any error (including database connection failures, timeouts, or corruption) falls through to the "create new user" path. A transient DB error could cause duplicate user creation or mask real failures.
**Fix:**
```go
func (b *BotOrchestrator) getOrCreateUser(ctx context.Context, msg adapters.IncomingMessage) (*repository.User, error) {
	user, err := b.userRepo.GetByChatID(ctx, msg.ChatID, string(msg.Platform))
	if err == nil {
		return user, nil
	}

	// Only create a new user if the error indicates "not found".
	// If this is a real DB error, propagate it instead of silently creating a duplicate.
	// TODO: Distinguish "not found" from other errors in UserRepository interface
	// (e.g., return a sentinel error or use errors.Is).

	newUser := &repository.User{
		// ...
```
This requires a repository-level change to distinguish not-found from other errors. For now, document the risk with a comment.

### WR-04: `http.Get` used without context — not cancellable

**File:** `internal/adapters/telegram.go:181` and `internal/core/orchestrator.go:211`
**Issue:** Both `http.Get` calls ignore the available `context.Context`, making them uncancellable during bot shutdown or request timeout. If Telegram's CDN or the file download hangs, the goroutine blocks indefinitely.
**Fix** (telegram.go:179-183):
```go
func (t *TelegramAdapter) resolveFileURL(ctx context.Context, fileID string) (string, error) {
	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/getFile?file_id=%s", t.token, fileID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
```
Apply the same pattern to `orchestrator.go:211`.

### WR-05: No upper bound on reading speed

**File:** `internal/core/orchestrator.go:583-586`
**Issue:** `cmdSetSpeed` validates `speed >= 1` but has no upper bound. A user could set `!speed 999999`, causing the bot to attempt sending hundreds of thousands of chunks in a single `!next` invocation, overwhelming the Telegram API rate limits and potentially blocking the bot for that user.
**Fix:**
```go
	if speed < 1 {
		b.sendMessage(ctx, chatID, "❌ Speed must be at least 1.")
		return
	}

	const maxSpeed = 10
	if speed > maxSpeed {
		b.sendMessage(ctx, chatID, fmt.Sprintf("❌ Speed must be between 1 and %d.", maxSpeed))
		return
	}
```

## Info

### IN-01: Copy-paste doc comments on Telegram adapter methods

**File:** `internal/adapters/telegram.go:64,80,99`
**Issue:** `Disconnect`, `SendMessage`, and `OnMessage` all have the doc comment "establishes connection to Telegram", which was clearly copy-pasted from `Connect`. These are misleading.
**Fix:** Update each to describe its actual purpose:
- Line 64: `// Disconnect closes the connection to Telegram`
- Line 80: `// SendMessage sends a message to a Telegram chat`
- Line 99: `// OnMessage registers a handler for incoming messages`

### IN-02: Inconsistent indentation in HandleQueryGeneral

**File:** `internal/core/query.go:98-99`
**Issue:** The `systemPrompt` assignment and string literal use mixed tab+space indentation that doesn't match the rest of the file. The body of `HandleQueryGeneral` is indented with two tabs instead of one.
**Fix:**
```go
func (q *QueryHandler) HandleQueryGeneral(ctx context.Context, question string) (string, error) {
	systemPrompt := `You are a helpful AI assistant. Be friendly, concise and accurate.
Keep your response brief (2-3 sentences) unless asked for more detail.`

	response, err := q.ollamaClient.Generate(ctx, systemPrompt, question)
```

### IN-03: Repeated user-filtering pattern across orchestrator commands

**File:** `internal/core/orchestrator.go:161-179, 370-383, 464-479, 588-602, 628-640`
**Issue:** The pattern of calling `GetActiveReadings()`, then iterating to find a specific user's progress, is duplicated ~5 times. This suggests a missing `GetActiveReadingByUser(ctx, userID)` repository method. Not a bug, but increases maintenance burden and risk of inconsistent filtering.
**Fix:** Add a `GetActiveReadingByUser(ctx context.Context, userID string) (*ReadingProgress, error)` method to the `ProgressRepository` interface and use it in place of the filter loops.

---

_Reviewed: 2025-06-19T21:45:00Z_
_Reviewer: the agent (gsd-code-reviewer)_
_Depth: standard_
