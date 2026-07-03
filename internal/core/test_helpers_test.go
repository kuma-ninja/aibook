package core

import (
	"context"
	"testing"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/kuma-ninja/aibook/internal/service"
	"github.com/kuma-ninja/aibook/internal/testutil"
)

// ---------------------------------------------------------------------------
// Compile-time interface checks for service-interface mocks
// ---------------------------------------------------------------------------

var _ service.FoundryClient = (*mockFoundryClient)(nil)
var _ service.ContextBuilder = (*mockContextBuilder)(nil)
var _ service.AntiSpoilerGuard = (*mockAntiSpoiler)(nil)
var _ service.IngestionClient = (*mockIngestionClient)(nil)

// ---------------------------------------------------------------------------
// mockFoundryClient implements service.FoundryClient.
//
// Set Response to control what the next InvokeAgent returns. AgentCalls records
// every invocation so tests can assert routing.
// ---------------------------------------------------------------------------

type agentCall struct {
	Name    string
	Version string
	Input   string
}

type mockFoundryClient struct {
	Response  *service.AgentResponse
	Err       error
	Available bool
	Calls     []agentCall
}

func (m *mockFoundryClient) InvokeAgent(_ context.Context, name, version, input string) (*service.AgentResponse, error) {
	m.Calls = append(m.Calls, agentCall{Name: name, Version: version, Input: input})
	if m.Response == nil {
		return &service.AgentResponse{}, m.Err
	}
	return m.Response, m.Err
}

func (m *mockFoundryClient) IsAvailable(_ context.Context) (bool, error) {
	return m.Available, nil
}

// ---------------------------------------------------------------------------
// mockIngestionClient implements service.IngestionClient
// ---------------------------------------------------------------------------

type mockIngestionClient struct {
	Result *service.IngestResult
	Err    error
	Calls  []service.IngestRequest
}

func (m *mockIngestionClient) Ingest(_ context.Context, req service.IngestRequest) (*service.IngestResult, error) {
	m.Calls = append(m.Calls, req)
	return m.Result, m.Err
}

// ---------------------------------------------------------------------------
// mockContextBuilder implements service.ContextBuilder
// ---------------------------------------------------------------------------

type mockContextBuilder struct {
	Context string
	Err     error
}

func (m *mockContextBuilder) BuildContext(_ context.Context, _, _ string) (string, error) {
	return m.Context, m.Err
}

// ---------------------------------------------------------------------------
// mockAntiSpoiler implements service.AntiSpoilerGuard
// ---------------------------------------------------------------------------

type mockAntiSpoiler struct {
	IsSpoiler       bool
	FilteredContext string
	Err             error
}

func (m *mockAntiSpoiler) FilterContext(_ context.Context, _, _, _ string) (string, error) {
	return m.FilteredContext, m.Err
}

func (m *mockAntiSpoiler) IsQuestionAboutFuture(_ context.Context, _, _ string) (bool, error) {
	return m.IsSpoiler, m.Err
}

// ---------------------------------------------------------------------------
// Helper constructor functions
// ---------------------------------------------------------------------------

// newTestOrchestrator creates a fully-mocked BotOrchestrator for testing command handlers.
func newTestOrchestrator(t *testing.T) (
	*BotOrchestrator,
	*testutil.MockMessagingClient,
	*testutil.MockUserRepo,
	*testutil.MockBookRepo,
	*testutil.MockProgressRepo,
	*testutil.MockChunkRepo,
) {
	t.Helper()

	mc := &testutil.MockMessagingClient{Platform: adapters.PlatformDiscord}
	ur := &testutil.MockUserRepo{Users: map[string]*repository.User{}}
	br := &testutil.MockBookRepo{Books: map[string]*repository.Book{}}
	pr := &testutil.MockProgressRepo{Progresses: map[string]*repository.ReadingProgress{}}
	cr := &testutil.MockChunkRepo{Chunks: map[string]*repository.BookChunk{}}
	mr := &testutil.MockMessageRepo{}
	fr := &testutil.MockFeedbackRepo{}

	qaClient := &mockFoundryClient{
		Response:  &service.AgentResponse{Text: "AI response"},
		Available: true,
	}
	routerClient := &mockFoundryClient{Available: true}
	mockCtx := &mockContextBuilder{Context: "chapter 1 text"}
	mockAS := &mockAntiSpoiler{IsSpoiler: false}

	qh := NewQueryHandler(qaClient, "QA", "test", mockCtx, mockAS)
	bs := NewBookSender(mc, br, pr, mr)
	bm := service.NewBookManager(br, cr)
	router := NewIntentRouter(routerClient, "Router", "test")
	orch := NewBotOrchestrator(mc, ur, br, pr, fr, qh, bs, bm, router, nil, nil)

	return orch, mc, ur, br, pr, cr
}

// setIngestion swaps in a mock ingestion client and returns it for assertions.
func setIngestion(orch *BotOrchestrator, result *service.IngestResult, err error) *mockIngestionClient {
	mc := &mockIngestionClient{Result: result, Err: err}
	orch.ingestion = mc
	return mc
}

// newTestSender creates a mocked BookSender for testing delivery logic.
func newTestSender(t *testing.T) (
	*BookSender,
	*testutil.MockMessagingClient,
	*testutil.MockBookRepo,
	*testutil.MockProgressRepo,
	*testutil.MockMessageRepo,
) {
	t.Helper()

	mc := &testutil.MockMessagingClient{Platform: adapters.PlatformDiscord}
	br := &testutil.MockBookRepo{Books: map[string]*repository.Book{}}
	pr := &testutil.MockProgressRepo{Progresses: map[string]*repository.ReadingProgress{}}
	mr := &testutil.MockMessageRepo{}

	sender := NewBookSender(mc, br, pr, mr)
	return sender, mc, br, pr, mr
}

// newTestQueryHandler creates a mocked QueryHandler for testing AI query logic.
func newTestQueryHandler(t *testing.T) (
	*QueryHandler,
	*mockFoundryClient,
	*mockContextBuilder,
	*mockAntiSpoiler,
) {
	t.Helper()

	qaClient := &mockFoundryClient{
		Response:  &service.AgentResponse{Text: "AI response"},
		Available: true,
	}
	mockCtx := &mockContextBuilder{Context: "chapter 1 text"}
	mockAS := &mockAntiSpoiler{IsSpoiler: false}

	qh := NewQueryHandler(qaClient, "QA", "test", mockCtx, mockAS)
	return qh, qaClient, mockCtx, mockAS
}

// setRouter swaps the router's underlying client to make it return a specific tool call or text.
func setRouter(orch *BotOrchestrator, call *service.ToolCall) {
	resp := &service.AgentResponse{}
	if call != nil {
		resp.ToolCall = call
	}
	orch.router = NewIntentRouter(&mockFoundryClient{Response: resp, Available: true}, "Router", "test")
}
