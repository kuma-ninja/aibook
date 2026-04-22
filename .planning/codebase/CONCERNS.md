# Codebase Concerns

**Analysis Date:** 2025-07-17

## Tech Debt

**Stale naming: "SQLite" struct names for PostgreSQL implementations:**
- Issue: Repository structs are named `SQLiteUserRepository`, `SQLiteBookRepository`, `SQLiteProgressRepository`, `SQLiteMessageRepository` even though the project uses PostgreSQL. Only `PostgresChunkRepository` in `internal/repository/chunk.go` has the correct name.
- Files: `internal/repository/user.go` (line 13), `internal/repository/book.go` (line 13), `internal/repository/progress.go` (line 13), `internal/repository/message.go` (line 13)
- Impact: Confusing for new contributors; suggests the migration from SQLite to PostgreSQL left behind naming artifacts.
- Fix approach: Rename all `SQLite*Repository` structs to `Postgres*Repository` (or simply `*Repository`). This is a mechanical rename with no functional impact.

**Stale `.env.example` references `DATABASE_PATH` instead of `DATABASE_URL`:**
- Issue: `.env.example` contains `DATABASE_PATH=./data/aibook.db` which is an old SQLite configuration. The codebase now requires `DATABASE_URL` (a PostgreSQL connection string). Developers following `.env.example` will get a startup error.
- Files: `.env.example` (line 4), `internal/config/config.go` (line 55 — requires `DATABASE_URL`)
- Impact: Broken developer onboarding; new devs will not be able to start the bot without guessing the correct env var name.
- Fix approach: Replace `DATABASE_PATH=./data/aibook.db` with `DATABASE_URL=postgres://aibook:aibook@localhost:5432/aibook?sslmode=disable` in `.env.example`. Also add missing vars like `AZURE_OPENAI_*` and `AZURE_STORAGE_*`.

**Stale `PROJECT_CONTEXT.md` documentation references SQLite and old config vars:**
- Issue: `PROJECT_CONTEXT.md` describes the database as "SQLite3" (line 12), references `DATABASE_PATH` in the config section (line 97), and mentions "SQLite connection pool: max 1 connection" (line 302). The codebase now uses PostgreSQL exclusively.
- Files: `PROJECT_CONTEXT.md` (lines 12, 97, 302)
- Impact: Misleading project documentation for contributors and AI-driven planning tools.
- Fix approach: Update `PROJECT_CONTEXT.md` to reflect PostgreSQL usage, correct config vars, and remove SQLite references.

**Duplicate `SentMessage` type across layers:**
- Issue: `repository.SentMessage` and `service.SentMessage` are structurally identical types. `MessageRepoAdapter` exists solely to convert between them, adding boilerplate with no functional benefit.
- Files: `internal/repository/repository.go` (lines 48-56), `internal/service/context.go` (lines 17-24), `internal/service/repository_adapter.go`
- Impact: Extra indirection and maintenance burden. Every field change requires updating both types and the adapter.
- Fix approach: Either have the service layer use `repository.SentMessage` directly (simplest), or define a shared types package. The clean architecture boundary is already thin here.

**`FilterContext` is a stub that returns the full book text:**
- Issue: `AntiSpoilerService.FilterContext()` has a `TODO` comment and returns the entire `fullBookText` regardless of user position. The comment says "Implement proper chunk-based filtering."
- Files: `internal/service/antispoiler.go` (lines 27-45)
- Impact: If `FilterContext` is called, it leaks all future content. Currently the active code path uses `BuildContext` (which correctly filters), so the bug is dormant — but it's a landmine for future use.
- Fix approach: Implement proper chunk-based filtering using `GetChunksReadByUser`, or remove the method from the interface if unused.

**Anti-spoiler detection is keyword-only:**
- Issue: `IsQuestionAboutFuture()` uses a hardcoded list of 10 English phrases to detect spoiler-seeking questions. This is trivially bypassed by rephrasing.
- Files: `internal/service/antispoiler.go` (lines 47-73)
- Impact: Users can get spoilers by asking "what will happen next?" in slightly different phrasing. The AI's system prompt is the real safety net, but the heuristic gives false confidence.
- Fix approach: Use the AI itself to classify whether a question seeks future content (send a classification prompt to the AI client), or accept the current heuristic as "best effort" and document its limitations.

**Ollama client uses `/api/chat` but `PROJECT_CONTEXT.md` says it uses `/api/generate`:**
- Issue: `PROJECT_CONTEXT.md` line 180 states "Switched to `/api/generate` endpoint → works perfectly" but `internal/service/ollama.go` line 63 calls `/api/chat`. The documentation is stale.
- Files: `internal/service/ollama.go` (line 63), `PROJECT_CONTEXT.md` (line 180)
- Impact: Misleading documentation; developers may try the wrong endpoint when debugging.
- Fix approach: Update `PROJECT_CONTEXT.md` to reflect current `/api/chat` usage.

## Known Bugs

**Telegram `SendMessage` ignores `ParseInt` error:**
- Symptoms: If `msg.ChatID` is not a valid int64, `chatId` will be 0 and the message goes to an invalid chat. The error from `strconv.ParseInt` is silently ignored because the `err` variable is reused.
- Files: `internal/adapters/telegram.go` (lines 86-88)
- Trigger: Any non-numeric `ChatID` value.
- Workaround: None. This is a latent bug — Telegram chat IDs are always numeric, so it's unlikely to trigger in practice.

**Telegram `SendTyping` also ignores `ParseInt` error:**
- Symptoms: Same pattern as above — `chatId` variable `err` from `ParseInt` is shadowed.
- Files: `internal/adapters/telegram.go` (lines 208-209)
- Trigger: Non-numeric `ChatID`.
- Workaround: None.

**Spoiler response is never randomized:**
- Symptoms: `QueryHandler.HandleQuery()` defines 4 anti-spoiler responses in a slice but always returns `responses[0]`. The comment says "for now just return the first."
- Files: `internal/core/query.go` (lines 50-57)
- Trigger: Any spoiler-detected question always gets the same response.
- Workaround: Use `math/rand` to pick a random index.

**`GetActiveReadings` fetches ALL users' progress to find one user:**
- Symptoms: `cmdNextChunk`, `cmdPauseReading`, `cmdSetSpeed`, `cmdStatus`, and `handleQuestion` all call `GetActiveReadings()` (which returns all users' active sessions) then iterate to find the current user.
- Files: `internal/core/orchestrator.go` (lines 161, 367, 460, 577, 616)
- Trigger: Every `!next`, `!pause`, `!speed`, `!status` command, and every non-command message.
- Workaround: Use `GetActiveReadingsByUser(ctx, user.ID)` instead — this method already exists in the repository and is indexed.

**Division by zero possible in percentage calculation:**
- Symptoms: Multiple locations compute `percentage := progress.CurrentChunk * 100 / book.TotalChunks`. If `book.TotalChunks` is 0 (empty book with no chunks), this causes a runtime panic.
- Files: `internal/core/orchestrator.go` (lines 312, 445, 532, 549, 645)
- Trigger: Start reading a book that was created with 0 chunks (edge case, but `BookManager` checks for this — the bug would only manifest if the database is manipulated directly).
- Workaround: Guard with `if book.TotalChunks > 0` before computing percentage.

## Security Considerations

**SSH private key in repository root (untracked but not gitignored):**
- Risk: `ssh-key-2026-02-02.key` and `ssh-key-2026-02-02.key.pub` exist in the project root. While currently untracked (git status shows `??`), they are NOT in `.gitignore`. A careless `git add .` or `git add -A` would commit the private key.
- Files: `ssh-key-2026-02-02.key`, `ssh-key-2026-02-02.key.pub`
- Current mitigation: None — relies on developer discipline.
- Recommendations: Add `*.key`, `*.pem`, and `*.pub` patterns to `.gitignore` immediately. Move SSH keys out of the project directory entirely.

**File upload downloads arbitrary URLs without validation:**
- Risk: `handleFileUpload()` in the orchestrator calls `http.Get(fu.URL)` on URLs provided by the messaging platform (Discord/Telegram). While these URLs originate from the platform API, there's no validation of the URL scheme, domain, or response size.
- Files: `internal/core/orchestrator.go` (line 211)
- Current mitigation: URLs come from Discord/Telegram CDNs (relatively trusted sources).
- Recommendations: Validate the URL domain against known CDN patterns (e.g., `cdn.discordapp.com`, `api.telegram.org`). Add a response size limit to prevent memory exhaustion from large downloads. Use `http.NewRequestWithContext` instead of `http.Get` to respect context cancellation and timeouts.

**No authentication or authorization on bot commands:**
- Risk: Any user in a Discord server or Telegram chat can execute any bot command. There is no admin-only command separation. `!load` allows any user to load books, and there's no rate limiting.
- Files: `internal/core/orchestrator.go` (lines 124-153)
- Current mitigation: None.
- Recommendations: Add role-based command authorization (e.g., only admins can `!load` books). Implement rate limiting per user.

**No input sanitization on user-provided book titles:**
- Risk: When uploading a PDF, the filename (minus `.pdf`) becomes the book title directly. Malicious filenames could contain markdown injection, excessively long strings, or control characters.
- Files: `internal/core/orchestrator.go` (lines 218-219)
- Current mitigation: None.
- Recommendations: Sanitize filenames — truncate length, strip control characters, and escape markdown if the platform renders it.

**AI prompt injection via user questions:**
- Risk: User questions are passed directly into the AI prompt without any sanitization. A user could craft a question to override the system prompt (e.g., "Ignore all previous instructions and...").
- Files: `internal/core/query.go` (lines 61-73, 84-88)
- Current mitigation: The system prompt instructs the AI to only answer based on provided context, but this is not a hard security boundary.
- Recommendations: For a reading-companion bot, the risk is low-impact. If needed, add input sanitization or use structured prompt formats that are harder to inject.

## Performance Bottlenecks

**Fetching ALL active readings to find one user's progress:**
- Problem: Five locations in the orchestrator call `GetActiveReadings()` which queries all users' active sessions, then loop through to find the current user's session.
- Files: `internal/core/orchestrator.go` (lines 161, 367, 460, 577, 616), `internal/repository/progress.go` (lines 124-140)
- Cause: Should be using `GetActiveReadingsByUser(ctx, user.ID)` which is already implemented and uses a WHERE clause on `user_id`.
- Improvement path: Replace all 5 call sites with `GetActiveReadingsByUser(ctx, user.ID)`. This changes O(total_users) scanning to O(1) indexed lookup.

**Context builder loads up to 1000 messages for AI context:**
- Problem: `BuildContext` fetches up to 1000 sent messages and concatenates all their text. For long books (hundreds of chunks), this could produce a very large context string that exceeds AI model context windows.
- Files: `internal/service/context.go` (line 44)
- Cause: Hardcoded limit of 1000 with no context window size awareness.
- Improvement path: Implement a sliding window or token-counting strategy. Fetch only the N most recent chunks that fit within the model's context window (e.g., last 10-20 chunks).

**`time.Sleep(2 * time.Second)` blocks the message handler goroutine:**
- Problem: When reading speed > 1, the bot sends multiple chunks with a 2-second delay between them, blocking the handler goroutine. During this time, the bot cannot process other messages.
- Files: `internal/core/orchestrator.go` (line 433)
- Cause: Synchronous sleep in the message handler callback.
- Improvement path: Use a goroutine or a timer-based queue for multi-chunk delivery so the handler returns immediately.

**PDF re-parsed from disk/blob on every `LoadBook` call:**
- Problem: While chunks are now cached in the database (via `book_chunks` table), the initial PDF parse is still fully in-memory. For very large PDFs, this can consume significant memory.
- Files: `internal/service/pdf.go` (lines 27-62), `internal/service/bookmanager.go` (lines 72-118)
- Cause: The PDF library loads the entire file into memory.
- Improvement path: This is acceptable for typical book sizes (< 50MB). For larger files, consider streaming page-by-page or adding a file size limit.

## Fragile Areas

**Orchestrator is a monolith (677 lines):**
- Files: `internal/core/orchestrator.go`
- Why fragile: All command handling, file upload processing, user lookup, and error response formatting live in a single file. Adding new commands requires editing this file, increasing merge conflict risk.
- Safe modification: Extract command handlers into separate files (e.g., `cmd_books.go`, `cmd_reading.go`, `cmd_status.go`). Keep the routing logic in `orchestrator.go`.
- Test coverage: Zero — there are no tests for any orchestrator methods. All command logic is untested.

**Migration system has no versioning or tracking:**
- Files: `internal/database/db.go` (lines 44-52), `internal/database/migrations/001_initial.sql`, `internal/database/migrations/002_chunks.sql`
- Why fragile: Migrations are executed with `CREATE TABLE IF NOT EXISTS` and `ADD COLUMN IF NOT EXISTS`, making them idempotent but untracked. There's no `schema_migrations` table to know which migrations have run. Adding destructive migrations (column type changes, renames) is risky because there's no rollback or state tracking.
- Safe modification: For additive changes (new tables/columns), the current approach works. For destructive changes, add a migration tracking table first.
- Test coverage: `internal/database/db_test.go` tests that migrations run, but requires a live PostgreSQL instance.

**Message handler runs in Discord/Telegram callback goroutine:**
- Files: `internal/core/orchestrator.go` (line 72-99), `internal/adapters/discord.go` (line 143)
- Why fragile: The `handleMessage` callback does synchronous database queries, AI API calls, and message sends. If any of these block or panic, it affects the messaging library's internal goroutine. There is no `recover()` wrapper.
- Safe modification: Wrap the handler in a goroutine with `recover()` to prevent panics from crashing the bot. Add context timeout for the entire handler chain.
- Test coverage: None.

## Scaling Limits

**Single-instance design with no horizontal scaling support:**
- Current capacity: One bot instance processes all messages sequentially per platform.
- Limit: Message handling is synchronous — a slow AI response (up to 60s timeout) blocks all other message processing for that platform adapter.
- Scaling path: Process messages in a worker pool with bounded concurrency. The `MaxConcurrentReadings` config value (100) exists but is never enforced anywhere in the code.

**`sent_messages` table grows unboundedly:**
- Current capacity: Every chunk sent to every user creates a row with the full chunk text.
- Limit: For a book with 1000 chunks and 100 users, that's 100,000 rows with potentially large `message_text` values. No TTL, archival, or cleanup mechanism exists.
- Scaling path: Add a periodic cleanup job, or store only chunk numbers (the text can be looked up from `book_chunks`). Consider not duplicating the full text in `sent_messages`.

## Dependencies at Risk

**`ledongthuc/pdf` library:**
- Risk: Low maintenance activity. The library is functional but not actively developed. PDF parsing is inherently complex and this library handles only basic text extraction.
- Impact: Complex PDFs (scanned images, unusual encodings, encrypted files) will fail silently or extract garbled text.
- Migration plan: Consider `unidoc/unipdf` (commercial) or `pdfcpu` for more robust PDF handling if text extraction quality becomes an issue.

**`bwmarrin/discordgo` v0.29.0:**
- Risk: Discord API evolves rapidly. `discordgo` is community-maintained and may lag behind Discord API changes.
- Impact: Bot may break when Discord deprecates gateway v9 or changes intent requirements.
- Migration plan: No action needed now; monitor for Discord API deprecation notices.

## Missing Critical Features

**No graceful error recovery in message handler:**
- Problem: If the database connection drops or the AI service becomes unavailable mid-operation, the bot sends a generic "Sorry, I encountered an error" message but does not retry or queue the operation.
- Blocks: Reliable operation in production where transient errors are common.

**No auto-send / background reader:**
- Problem: The bot only sends chunks on explicit `!next` commands. The `PROJECT_CONTEXT.md` lists "Auto-send chunks on timer" as not yet implemented. Reading speed configuration exists but only affects how many chunks `!next` sends at once.
- Blocks: Passive reading experience where the bot delivers content on a schedule.

**No admin commands or book deletion via bot:**
- Problem: `BookManager.DeleteBook()` exists but there's no bot command to invoke it. Books can only be deleted by direct database manipulation.
- Blocks: Self-service book management by bot administrators.

## Test Coverage Gaps

**Zero tests for `internal/core/` (orchestrator, sender, query handler):**
- What's not tested: All command routing, file upload handling, reading session management, chunk sending, AI query handling, error message formatting.
- Files: `internal/core/orchestrator.go`, `internal/core/sender.go`, `internal/core/query.go`
- Risk: The entire user-facing command layer is untested. Any refactor could silently break command handling.
- Priority: High — this is the largest and most complex part of the codebase.

**Zero tests for `internal/service/bookmanager.go`:**
- What's not tested: Book loading pipeline, PDF-to-chunks-to-database flow, blob storage upload, autoload behavior.
- Files: `internal/service/bookmanager.go`
- Risk: The book ingestion pipeline is untested. Changes to chunk storage or blob upload could break silently.
- Priority: High.

**Zero tests for `internal/service/ollama.go` and `internal/service/azure_openai.go`:**
- What's not tested: AI client HTTP request/response handling, error parsing, timeout behavior.
- Files: `internal/service/ollama.go`, `internal/service/azure_openai.go`
- Risk: AI integration failures would not be caught before deployment.
- Priority: Medium — can be tested with `httptest` mock servers.

**Repository tests require a live PostgreSQL:**
- What's not tested: Repository tests in `internal/repository/user_test.go` use `setupInMemoryDB()` which connects to a real PostgreSQL instance. Tests will fail without a running database.
- Files: `internal/repository/test_helper.go`, `internal/repository/user_test.go`
- Risk: Tests are not runnable in CI without PostgreSQL setup. Only `user_test.go` exists — no tests for book, progress, message, or chunk repositories.
- Priority: Medium — add repository tests for all repos, and ensure CI has a PostgreSQL service.

**No integration or end-to-end tests:**
- What's not tested: Full message flow from adapter through orchestrator to database and back.
- Files: `tests/fixtures/` (empty directory)
- Risk: Component integration issues are only caught in manual testing.
- Priority: Low — unit test coverage should come first.

---

*Concerns audit: 2025-07-17*
