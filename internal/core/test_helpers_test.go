package core

import (
	"context"
	"io"
	"testing"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/kuma-ninja/aibook/internal/service"
	"github.com/kuma-ninja/aibook/internal/testutil"
)

// ---------------------------------------------------------------------------
// Compile-time interface checks for service-interface mocks
// ---------------------------------------------------------------------------

var _ service.OllamaClient = (*mockOllamaClient)(nil)
var _ service.ContextBuilder = (*mockContextBuilder)(nil)
var _ service.AntiSpoilerGuard = (*mockAntiSpoiler)(nil)
var _ service.PDFParser = (*mockPDFParser)(nil)
var _ service.BlobStorage = (*mockBlobStorage)(nil)

// ---------------------------------------------------------------------------
// mockOllamaClient implements service.OllamaClient
// ---------------------------------------------------------------------------

type mockOllamaClient struct {
	Response  string
	Err       error
	Available bool
}

func (m *mockOllamaClient) Generate(_ context.Context, _, _ string) (string, error) {
	return m.Response, m.Err
}

func (m *mockOllamaClient) Chat(_ context.Context, _ []service.ChatMessage) (string, error) {
	return m.Response, m.Err
}

func (m *mockOllamaClient) IsAvailable(_ context.Context) (bool, error) {
	return m.Available, nil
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
// mockPDFParser implements service.PDFParser
// ---------------------------------------------------------------------------

type mockPDFParser struct {
	Chunks []service.BookChunk
	Err    error
}

func (m *mockPDFParser) ParsePDF(_ context.Context, _ string, _ int) ([]service.BookChunk, error) {
	return m.Chunks, m.Err
}

// ---------------------------------------------------------------------------
// mockBlobStorage implements service.BlobStorage
// ---------------------------------------------------------------------------

type mockBlobStorage struct {
	URL string
	Err error
}

func (m *mockBlobStorage) Upload(_ context.Context, _ string, _ io.Reader) (string, error) {
	return m.URL, m.Err
}

// ---------------------------------------------------------------------------
// Helper constructor functions
// ---------------------------------------------------------------------------

// newTestOrchestrator creates a fully-mocked BotOrchestrator for testing command handlers.
// Returns the orchestrator plus individual mocks for assertion.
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

	mockOllama := &mockOllamaClient{Response: "AI response", Available: true}
	mockCtx := &mockContextBuilder{Context: "chapter 1 text"}
	mockAS := &mockAntiSpoiler{IsSpoiler: false}
	mockPDF := &mockPDFParser{}
	mockBlob := &mockBlobStorage{}

	qh := NewQueryHandler(mockOllama, mockCtx, mockAS)
	bs := NewBookSender(mc, br, pr, mr)
	bm := service.NewBookManager(mockPDF, br, cr, mockBlob, t.TempDir())
	orch := NewBotOrchestrator(mc, ur, br, pr, qh, bs, bm)

	return orch, mc, ur, br, pr, cr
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
	*mockOllamaClient,
	*mockContextBuilder,
	*mockAntiSpoiler,
) {
	t.Helper()

	mockOllama := &mockOllamaClient{Response: "AI response", Available: true}
	mockCtx := &mockContextBuilder{Context: "chapter 1 text"}
	mockAS := &mockAntiSpoiler{IsSpoiler: false}

	qh := NewQueryHandler(mockOllama, mockCtx, mockAS)
	return qh, mockOllama, mockCtx, mockAS
}
