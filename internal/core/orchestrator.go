package core

import (
	"context"
	"fmt"
	"log"
	"runtime/debug"
	"strings"
	"unicode"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/kuma-ninja/aibook/internal/service"
)

// BotOrchestrator coordinates all bot operations
type BotOrchestrator struct {
	messagingClient adapters.MessagingClient
	userRepo        repository.UserRepository
	bookRepo        repository.BookRepository
	progressRepo    repository.ProgressRepository
	feedbackRepo    repository.FeedbackRepository
	queryHandler    *QueryHandler
	bookSender      *BookSender
	bookManager     *service.BookManager
	router          *IntentRouter
	ingestion       service.IngestionClient // nil = upload feature disabled
	rateLimiter     *RateLimiter            // nil = rate limiting disabled
	ctx             context.Context
	cancel          context.CancelFunc
}

// NewBotOrchestrator creates a new bot orchestrator.
//
// ingestion may be nil: in that case the bot still works for everything except
// PDF uploads — incoming uploads are politely rejected.
func NewBotOrchestrator(
	client adapters.MessagingClient,
	userRepo repository.UserRepository,
	bookRepo repository.BookRepository,
	progressRepo repository.ProgressRepository,
	feedbackRepo repository.FeedbackRepository,
	queryHandler *QueryHandler,
	bookSender *BookSender,
	bookManager *service.BookManager,
	router *IntentRouter,
	ingestion service.IngestionClient,
	rateLimiter *RateLimiter,
) *BotOrchestrator {
	return &BotOrchestrator{
		messagingClient: client,
		userRepo:        userRepo,
		bookRepo:        bookRepo,
		progressRepo:    progressRepo,
		feedbackRepo:    feedbackRepo,
		queryHandler:    queryHandler,
		bookSender:      bookSender,
		bookManager:     bookManager,
		router:          router,
		ingestion:       ingestion,
		rateLimiter:     rateLimiter,
	}
}

// Start starts the bot
func (b *BotOrchestrator) Start(ctx context.Context) error {
	// Create cancelable context for the bot lifecycle
	b.ctx, b.cancel = context.WithCancel(ctx)

	// Connect to messaging platform
	if err := b.messagingClient.Connect(b.ctx); err != nil {
		return fmt.Errorf("failed to connect messaging client: %w", err)
	}

	log.Printf("✅ Connected to %s", b.messagingClient.GetPlatform())

	// Register message handler
	b.messagingClient.OnMessage(b.handleMessage)

	log.Println("🎯 Bot is running and listening for messages...")

	return nil
}

// Stop stops the bot
func (b *BotOrchestrator) Stop(ctx context.Context) error {
	log.Println("🛑 Stopping bot...")
	
	// Cancel the bot context to stop all background work
	if b.cancel != nil {
		b.cancel()
	}
	
	return b.messagingClient.Disconnect(ctx)
}

// handleMessage processes incoming messages
func (b *BotOrchestrator) handleMessage(msg adapters.IncomingMessage) {
	// Use bot's cancelable context
	ctx := b.ctx

	defer func() {
		if r := recover(); r != nil {
			log.Printf("🔥 PANIC in handleMessage: %v\n%s", r, debug.Stack())
			b.sendMessage(ctx, msg.ChatID, msgErrTryAgainLater)
		}
	}()

	if msg.Action != "" {
		log.Printf("🔘 Button tap from %s (%s): action=%q (no agent call)", msg.Username, msg.UserID, msg.Action)
	} else {
		log.Printf("📨 Received message from %s (%s): %s", msg.Username, msg.UserID, msg.Text)
	}

	// Rate limit before touching the DB or the (paid) AI agents. Keyed per
	// chat+platform so one abusive sender can't spend our Foundry budget or
	// hammer Postgres. The user is warned once per burst, then silently dropped.
	if b.rateLimiter != nil {
		allowed, firstBlock := b.rateLimiter.Allow(string(msg.Platform) + ":" + msg.ChatID)
		if !allowed {
			log.Printf("🚦 Rate limited %s on %s", msg.ChatID, msg.Platform)
			if firstBlock {
				b.sendMessage(ctx, msg.ChatID, msgRateLimited)
			}
			return
		}
	}

	// Ensure user exists in database
	user, err := b.getOrCreateUser(ctx, msg)
	if err != nil {
		log.Printf("❌ Failed to get/create user: %v", err)
		b.sendError(ctx, msg.ChatID, msgErrGeneric)
		return
	}

	// File uploads short-circuit the router: a PDF is always a "please ingest
	// this as a private book" intent regardless of any accompanying caption.
	if msg.FileUpload != nil {
		b.handleFileUpload(ctx, user, msg)
		return
	}

	// Interactive button taps carry a deterministic action ID; handle them
	// directly instead of sending the (empty) text through the intent router.
	if msg.Action != "" {
		b.handleAction(ctx, user, msg.ChatID, msg.Action)
		return
	}

	if strings.TrimSpace(msg.Text) == "" {
		return
	}

	intent, err := b.router.Route(ctx, msg.Text)
	if err != nil {
		log.Printf("❌ Router error: %v", err)
		b.sendError(ctx, msg.ChatID, msgErrDidntUnderstand)
		return
	}

	b.dispatchIntent(ctx, user, msg.ChatID, intent)
}

// getOrCreateUser gets an existing user or creates a new one
func (b *BotOrchestrator) getOrCreateUser(ctx context.Context, msg adapters.IncomingMessage) (*repository.User, error) {
	// Try to get existing user
	user, err := b.userRepo.GetByChatID(ctx, msg.ChatID, string(msg.Platform))
	if err == nil {
		return user, nil
	}

	// Check if it's a real DB error (not just "not found")
	if !strings.Contains(err.Error(), "not found") {
		return nil, fmt.Errorf("database error while looking up user: %w", err)
	}

	// User doesn't exist, create new one
	newUser := &repository.User{
		ChatID:   msg.ChatID,
		Platform: string(msg.Platform),
		Username: msg.Username,
	}

	if err := b.userRepo.Create(ctx, newUser); err != nil {
		return nil, err
	}

	return newUser, nil
}

// dispatchIntent routes a router-returned tool call to the matching handler.
func (b *BotOrchestrator) dispatchIntent(ctx context.Context, user *repository.User, chatID string, intent *service.ToolCall) {
	switch intent.Name {
	case IntentNext:
		b.cmdNextChunk(ctx, user, chatID)
	case IntentPause:
		b.cmdPauseReading(ctx, user, chatID)
	case IntentResume:
		b.cmdResumeReading(ctx, user, chatID)
	case IntentListBooks:
		category, _ := intent.Arguments["category"].(string)
		page := intArg(intent.Arguments, "page")
		if page <= 0 {
			page = 1
		}
		b.cmdListBooksPaginated(ctx, user, chatID, category, page)
	case IntentSearchBooks:
		query, _ := intent.Arguments["query"].(string)
		b.cmdSearchBooks(ctx, user, chatID, query)
	case IntentStatus:
		b.cmdStatus(ctx, user, chatID)
	case IntentHelp:
		b.cmdHelp(ctx, chatID)
	case IntentStart:
		title, _ := intent.Arguments["book_title"].(string)
		b.handleStartIntent(ctx, user, chatID, title)
	case IntentSetSpeed:
		speed := intArg(intent.Arguments, "messages_per_turn")
		b.cmdSetSpeed(ctx, user, chatID, speed)
	case IntentAskQuestion:
		question, _ := intent.Arguments["question"].(string)
		if question == "" {
			return
		}
		b.handleQuestionText(ctx, user, chatID, question)
	case IntentFeedback:
		message, _ := intent.Arguments["message"].(string)
		b.cmdFeedback(ctx, user, chatID, message)
	case IntentOutOfScope:
		b.sendMessage(ctx, chatID, msgOutOfScope)
	default:
		log.Printf("⚠️ Router returned unknown intent %q", intent.Name)
		b.handleQuestionText(ctx, user, chatID, fmt.Sprintf("%v", intent.Arguments))
	}
}

// handleStartIntent resolves a book by title (fuzzy) and starts reading.
func (b *BotOrchestrator) handleStartIntent(ctx context.Context, user *repository.User, chatID, title string) {
	title = strings.TrimSpace(title)
	if title == "" {
		b.sendMessage(ctx, chatID, msgWhichBookToStart)
		return
	}

	books, err := b.bookManager.ListVisibleToUser(ctx, user.ID)
	if err != nil {
		b.sendError(ctx, chatID, msgErrLookUpBooks)
		return
	}

	matches := matchBooks(books, title)
	switch len(matches) {
	case 0:
		b.sendMessage(ctx, chatID, fmt.Sprintf(msgNoBookMatchF, title))
	case 1:
		b.cmdStartReading(ctx, user, chatID, matches[0])
	default:
		var sb strings.Builder
		fmt.Fprintf(&sb, msgMultipleBooksMatchF, title)
		for i, m := range matches {
			fmt.Fprintf(&sb, msgBookByAuthorItemF, i+1, m.Title, m.Author)
		}
		b.sendMessage(ctx, chatID, sb.String())
	}
}

// matchBooks returns books whose title, author, or category matches the query
// (case-insensitive). Prioritizes exact > prefix > word-subset across all
// searchable fields. Matching is separator-insensitive: runs of non-alphanumeric
// characters (spaces, hyphens, etc.) are normalized to single spaces, so
// "a divina comedia" matches a book titled "a-divina-comedia-inferno".
func matchBooks(books []*repository.Book, query string) []*repository.Book {
	q := normalizeForSearch(query)
	if q == "" {
		return nil
	}
	tokens := strings.Fields(q)

	var exact []*repository.Book
	var prefix []*repository.Book
	var subset []*repository.Book
	for _, bk := range books {
		t := normalizeForSearch(bk.Title)
		a := normalizeForSearch(bk.Author)
		c := normalizeForSearch(bk.Category)
		switch {
		case t == q || a == q || c == q:
			exact = append(exact, bk)
		case strings.HasPrefix(t, q) || strings.HasPrefix(a, q) || strings.HasPrefix(c, q):
			prefix = append(prefix, bk)
		case allTokensIn(tokens, t) || allTokensIn(tokens, a) || allTokensIn(tokens, c):
			subset = append(subset, bk)
		}
	}

	if len(exact) > 0 {
		return exact
	}
	if len(prefix) > 0 {
		return prefix
	}
	return subset
}

// normalizeForSearch lowercases s and collapses every run of non-letter/
// non-digit characters into a single space, trimming the ends. This makes
// matching insensitive to separator style ("a-b", "a b", "a_b" all become "a b").
func normalizeForSearch(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}), " ")
}

// allTokensIn reports whether every token is a substring of text.
func allTokensIn(tokens []string, text string) bool {
	for _, tok := range tokens {
		if !strings.Contains(text, tok) {
			return false
		}
	}
	return len(tokens) > 0
}

// intArg coerces a JSON-decoded value (often float64) into an int.
func intArg(args map[string]any, key string) int {
	switch v := args[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	case string:
		var n int
		_, _ = fmt.Sscanf(v, "%d", &n)
		return n
	default:
		return 0
	}
}

// handleAction dispatches an interactive button tap by its action ID.
// IDs are minted in cmdListBooksPaginated (nav buttons) and are deterministic,
// so they bypass the intent router entirely.
func (b *BotOrchestrator) handleAction(ctx context.Context, user *repository.User, chatID, action string) {
	switch {
	case action == actionNext:
		b.cmdNextChunk(ctx, user, chatID)
	case action == actionCategories:
		b.cmdListCategories(ctx, user, chatID)
	case strings.HasPrefix(action, actionBooksPrefix):
		// Format: "books:<category>:<page>" (category may be empty).
		rest := strings.TrimPrefix(action, actionBooksPrefix)
		category, pageStr, ok := strings.Cut(rest, ":")
		if !ok {
			log.Printf("⚠️ Malformed books action %q", action)
			return
		}
		page := 1
		if _, err := fmt.Sscanf(pageStr, "%d", &page); err != nil || page < 1 {
			page = 1
		}
		b.cmdListBooksPaginated(ctx, user, chatID, category, page)
	default:
		log.Printf("⚠️ Unknown interactive action %q", action)
	}
}

// maxWhatsAppInteractiveBody is WhatsApp's body-length cap for interactive
// (button) messages. Above this we split into a plain text list + a short
// buttons-only follow-up. On platforms without buttons the full text is sent.
const maxWhatsAppInteractiveBody = 1024

// isTransientSendRateLimit reports whether err is WhatsApp's outbound "pair
// rate limit" (#131056) — Meta throttling how fast we send to a single user.
// It's transient and expected under bursts, so callers log it softly instead of
// dumping the full Graph API error (with JSON) on every dropped reply.
func isTransientSendRateLimit(err error) bool {
	return err != nil && strings.Contains(err.Error(), "(#131056)")
}

// logSendFailure logs an outbound send failure, collapsing the noisy (and
// expected) WhatsApp pair-rate-limit error into a single concise line so real
// send errors stay visible.
func logSendFailure(what string, err error) {
	if isTransientSendRateLimit(err) {
		log.Printf("⏳ WhatsApp pair rate limit (#131056) — %s dropped (transient, expected under bursts)", what)
		return
	}
	log.Printf("❌ Failed to send %s: %v", what, err)
}

// sendMessage sends a message to a chat
func (b *BotOrchestrator) sendMessage(ctx context.Context, chatID, text string) {
	msg := adapters.OutgoingMessage{
		ChatID: chatID,
		Text:   text,
	}

	if err := b.messagingClient.SendMessage(ctx, msg); err != nil {
		logSendFailure("message", err)
	}
}

// sendMessageWithButtons sends text plus interactive reply buttons. If the text
// fits within WhatsApp's interactive body limit it goes as a single message;
// otherwise the list is sent as plain text and the buttons follow in a short
// second message bodied with navPrompt.
//
// Buttons are a progressive enhancement: if the interactive send fails (e.g. an
// API rejection), we degrade to plain text so the user still gets the content
// instead of silence. If even that fails, we surface a maintenance notice.
func (b *BotOrchestrator) sendMessageWithButtons(ctx context.Context, chatID, text, navPrompt string, buttons []adapters.ReplyButton) {
	if len(buttons) == 0 {
		b.sendMessage(ctx, chatID, text)
		return
	}

	if len(text) <= maxWhatsAppInteractiveBody {
		msg := adapters.OutgoingMessage{ChatID: chatID, Text: text, Buttons: buttons}
		if err := b.messagingClient.SendMessage(ctx, msg); err != nil {
			logSendFailure("message with buttons (retrying as plain text)", err)
			// Degrade: deliver the list without buttons.
			if err := b.messagingClient.SendMessage(ctx, adapters.OutgoingMessage{ChatID: chatID, Text: text}); err != nil {
				logSendFailure("plain-text fallback", err)
				b.sendMessage(ctx, chatID, msgErrTryAgainLater)
			}
		}
		return
	}

	// Too long for an interactive body: send the list, then the buttons.
	b.sendMessage(ctx, chatID, text)
	msg := adapters.OutgoingMessage{ChatID: chatID, Text: navPrompt, Buttons: buttons}
	if err := b.messagingClient.SendMessage(ctx, msg); err != nil {
		// The list (content) already went out; the buttons are non-essential.
		logSendFailure("navigation buttons", err)
	}
}

// sendError sends an error message to a chat
func (b *BotOrchestrator) sendError(ctx context.Context, chatID, errorMsg string) {
	b.sendMessage(ctx, chatID, "❌ "+errorMsg)
}
