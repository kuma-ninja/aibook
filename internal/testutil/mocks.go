// Package testutil provides shared mock implementations for testing.
// These hand-rolled mocks implement repository and adapter interfaces
// so test files across packages can import and reuse them.
//
// NOTE: This package must NOT import internal/service to avoid circular
// dependencies when service test files import testutil. Service-interface
// mocks live in the respective test files (e.g., core/test_helpers_test.go).
package testutil

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/repository"
)

// ---------------------------------------------------------------------------
// Compile-time interface checks
// ---------------------------------------------------------------------------

var _ adapters.MessagingClient = (*MockMessagingClient)(nil)
var _ repository.UserRepository = (*MockUserRepo)(nil)
var _ repository.BookRepository = (*MockBookRepo)(nil)
var _ repository.ProgressRepository = (*MockProgressRepo)(nil)
var _ repository.ChunkRepository = (*MockChunkRepo)(nil)
var _ repository.MessageRepository = (*MockMessageRepo)(nil)
var _ repository.FeedbackRepository = (*MockFeedbackRepo)(nil)

// ---------------------------------------------------------------------------
// MockMessagingClient implements adapters.MessagingClient
// ---------------------------------------------------------------------------

// MockMessagingClient records sent messages and typing indicators for assertion.
type MockMessagingClient struct {
	mu               sync.Mutex
	SentMessages     []adapters.OutgoingMessage
	TypingSent       []string
	Platform         adapters.Platform
	ConnectErr       error
	SendErr          error
	FailButtons      bool // when true, sends carrying Buttons fail (simulates interactive-API rejection)
	OnMessageHandler func(adapters.IncomingMessage)
}

func (m *MockMessagingClient) SendMessage(_ context.Context, msg adapters.OutgoingMessage) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.SendErr != nil {
		return m.SendErr
	}
	if m.FailButtons && len(msg.Buttons) > 0 {
		return fmt.Errorf("mock: interactive send rejected")
	}
	m.SentMessages = append(m.SentMessages, msg)
	return nil
}

func (m *MockMessagingClient) SendTyping(_ context.Context, chatID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.TypingSent = append(m.TypingSent, chatID)
	return nil
}

// GetSentMessages returns a snapshot of sent messages (thread-safe).
func (m *MockMessagingClient) GetSentMessages() []adapters.OutgoingMessage {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := make([]adapters.OutgoingMessage, len(m.SentMessages))
	copy(cp, m.SentMessages)
	return cp
}

// SentMessageCount returns the number of sent messages (thread-safe).
func (m *MockMessagingClient) SentMessageCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.SentMessages)
}

func (m *MockMessagingClient) OnMessage(handler func(adapters.IncomingMessage)) {
	m.OnMessageHandler = handler
}

func (m *MockMessagingClient) Connect(_ context.Context) error {
	return m.ConnectErr
}

func (m *MockMessagingClient) Disconnect(_ context.Context) error {
	return nil
}

func (m *MockMessagingClient) GetPlatform() adapters.Platform {
	return m.Platform
}

// ---------------------------------------------------------------------------
// MockUserRepo implements repository.UserRepository
// ---------------------------------------------------------------------------

// MockUserRepo stores users in an in-memory map keyed by user ID.
type MockUserRepo struct {
	Users          map[string]*repository.User
	GetByChatIDUser *repository.User
	GetByChatIDErr error
	CreateErr      error
}

func (m *MockUserRepo) Create(_ context.Context, user *repository.User) error {
	if m.CreateErr != nil {
		return m.CreateErr
	}
	if user.ID == "" {
		user.ID = "test-user-" + user.ChatID
	}
	if m.Users == nil {
		m.Users = make(map[string]*repository.User)
	}
	m.Users[user.ID] = user
	return nil
}

func (m *MockUserRepo) GetByID(_ context.Context, id string) (*repository.User, error) {
	if m.Users == nil {
		return nil, fmt.Errorf("user not found: %s", id)
	}
	u, ok := m.Users[id]
	if !ok {
		return nil, fmt.Errorf("user not found: %s", id)
	}
	return u, nil
}

func (m *MockUserRepo) GetByChatID(_ context.Context, _ string, _ string) (*repository.User, error) {
	return m.GetByChatIDUser, m.GetByChatIDErr
}

func (m *MockUserRepo) Update(_ context.Context, user *repository.User) error {
	if m.Users == nil {
		m.Users = make(map[string]*repository.User)
	}
	m.Users[user.ID] = user
	return nil
}

func (m *MockUserRepo) Delete(_ context.Context, id string) error {
	if m.Users != nil {
		delete(m.Users, id)
	}
	return nil
}

// ---------------------------------------------------------------------------
// MockBookRepo implements repository.BookRepository
// ---------------------------------------------------------------------------

// MockBookRepo stores books in an in-memory map keyed by book ID.
type MockBookRepo struct {
	Books      map[string]*repository.Book
	CreateErr  error
	GetByIDErr error
	DeleteErr  error
	ListBooks  []*repository.Book
}

func (m *MockBookRepo) Create(_ context.Context, book *repository.Book) error {
	if m.CreateErr != nil {
		return m.CreateErr
	}
	if book.ID == "" {
		book.ID = "test-book-id"
	}
	if m.Books == nil {
		m.Books = make(map[string]*repository.Book)
	}
	m.Books[book.ID] = book
	return nil
}

func (m *MockBookRepo) GetByID(_ context.Context, id string) (*repository.Book, error) {
	if m.GetByIDErr != nil {
		return nil, m.GetByIDErr
	}
	if m.Books == nil {
		return nil, fmt.Errorf("book not found: %s", id)
	}
	b, ok := m.Books[id]
	if !ok {
		return nil, fmt.Errorf("book not found: %s", id)
	}
	return b, nil
}

func (m *MockBookRepo) List(_ context.Context) ([]*repository.Book, error) {
	if m.ListBooks != nil {
		return m.ListBooks, nil
	}
	var result []*repository.Book
	for _, b := range m.Books {
		result = append(result, b)
	}
	return result, nil
}

func (m *MockBookRepo) ListVisibleToUser(_ context.Context, userID string) ([]*repository.Book, error) {
	if m.ListBooks != nil {
		return filterVisible(m.ListBooks, userID), nil
	}
	var all []*repository.Book
	for _, b := range m.Books {
		all = append(all, b)
	}
	return filterVisible(all, userID), nil
}

// filterVisible returns public books plus books privately owned by userID.
func filterVisible(books []*repository.Book, userID string) []*repository.Book {
	out := make([]*repository.Book, 0, len(books))
	for _, b := range books {
		if b.OwnerUserID == nil || *b.OwnerUserID == userID {
			out = append(out, b)
		}
	}
	return out
}

func (m *MockBookRepo) Update(_ context.Context, book *repository.Book) error {
	if m.Books == nil {
		m.Books = make(map[string]*repository.Book)
	}
	m.Books[book.ID] = book
	return nil
}

func (m *MockBookRepo) Delete(_ context.Context, id string) error {
	if m.DeleteErr != nil {
		return m.DeleteErr
	}
	if m.Books != nil {
		delete(m.Books, id)
	}
	return nil
}

func (m *MockBookRepo) ListVisibleToUserPaginated(_ context.Context, userID, category string, offset, limit int) ([]*repository.Book, int, error) {
	visible := filterVisible(m.allBooks(), userID)
	if category != "" {
		var filtered []*repository.Book
		for _, b := range visible {
			if b.Category == category {
				filtered = append(filtered, b)
			}
		}
		visible = filtered
	}
	total := len(visible)
	if offset >= total {
		return nil, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return visible[offset:end], total, nil
}

func (m *MockBookRepo) SearchVisibleToUser(_ context.Context, userID, query string, limit int) ([]*repository.Book, error) {
	visible := filterVisible(m.allBooks(), userID)
	q := strings.ToLower(query)
	var results []*repository.Book
	for _, b := range visible {
		if strings.Contains(strings.ToLower(b.Title), q) ||
			strings.Contains(strings.ToLower(b.Author), q) ||
			strings.Contains(strings.ToLower(b.Category), q) {
			results = append(results, b)
			if len(results) >= limit {
				break
			}
		}
	}
	return results, nil
}

func (m *MockBookRepo) ListCategoriesVisibleToUser(_ context.Context, userID string) ([]string, error) {
	visible := filterVisible(m.allBooks(), userID)
	seen := make(map[string]struct{})
	var categories []string
	for _, b := range visible {
		if b.Category == "" {
			continue
		}
		if _, ok := seen[b.Category]; ok {
			continue
		}
		seen[b.Category] = struct{}{}
		categories = append(categories, b.Category)
	}
	sort.Strings(categories)
	return categories, nil
}

func (m *MockBookRepo) allBooks() []*repository.Book {
	if m.ListBooks != nil {
		return m.ListBooks
	}
	var all []*repository.Book
	for _, b := range m.Books {
		all = append(all, b)
	}
	return all
}

// ---------------------------------------------------------------------------
// MockProgressRepo implements repository.ProgressRepository
// ---------------------------------------------------------------------------

// MockProgressRepo stores progress records keyed by "userID:bookID".
type MockProgressRepo struct {
	Progresses      map[string]*repository.ReadingProgress
	ActiveByUser    []*repository.ReadingProgress
	PausedByUser    []*repository.ReadingProgress
	GetErr          error
	CreateErr       error
	UpdateErr       error
	IncrementErr    error
	mu              sync.Mutex // Protect concurrent access for IncrementChunk
}

func progressKey(userID, bookID string) string {
	return userID + ":" + bookID
}

func (m *MockProgressRepo) Create(_ context.Context, progress *repository.ReadingProgress) error {
	if m.CreateErr != nil {
		return m.CreateErr
	}
	if progress.ID == "" {
		progress.ID = "test-progress-" + progress.UserID + "-" + progress.BookID
	}
	if m.Progresses == nil {
		m.Progresses = make(map[string]*repository.ReadingProgress)
	}
	m.Progresses[progressKey(progress.UserID, progress.BookID)] = progress
	return nil
}

func (m *MockProgressRepo) GetByUserAndBook(_ context.Context, userID, bookID string) (*repository.ReadingProgress, error) {
	if m.GetErr != nil {
		return nil, m.GetErr
	}
	if m.Progresses == nil {
		return nil, fmt.Errorf("progress not found for user=%s book=%s", userID, bookID)
	}
	p, ok := m.Progresses[progressKey(userID, bookID)]
	if !ok {
		return nil, fmt.Errorf("progress not found for user=%s book=%s", userID, bookID)
	}
	return p, nil
}

func (m *MockProgressRepo) Update(_ context.Context, progress *repository.ReadingProgress) error {
	if m.UpdateErr != nil {
		return m.UpdateErr
	}
	if m.Progresses == nil {
		m.Progresses = make(map[string]*repository.ReadingProgress)
	}
	m.Progresses[progressKey(progress.UserID, progress.BookID)] = progress
	return nil
}

func (m *MockProgressRepo) IncrementChunk(_ context.Context, userID, bookID string, expectedChunk int, totalChunks int) (*repository.ReadingProgress, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.IncrementErr != nil {
		return nil, m.IncrementErr
	}
	if m.Progresses == nil {
		return nil, fmt.Errorf("progress not found for user=%s book=%s", userID, bookID)
	}
	
	key := progressKey(userID, bookID)
	p, ok := m.Progresses[key]
	if !ok {
		return nil, fmt.Errorf("progress not found for user=%s book=%s", userID, bookID)
	}
	
	// Simulate optimistic locking - only increment if current chunk matches expected
	if p.CurrentChunk != expectedChunk {
		return nil, fmt.Errorf("progress update failed: chunk mismatch (expected %d) or record not found", expectedChunk)
	}
	
	// Increment chunk
	p.CurrentChunk++
	p.LastSentAt = time.Now()
	
	// Mark as completed if done
	if p.CurrentChunk >= totalChunks {
		now := time.Now()
		p.CompletedAt = &now
	}
	
	return p, nil
}

func (m *MockProgressRepo) GetActiveReadings(_ context.Context) ([]*repository.ReadingProgress, error) {
	return m.ActiveByUser, nil
}

func (m *MockProgressRepo) GetActiveReadingsByUser(_ context.Context, _ string) ([]*repository.ReadingProgress, error) {
	return m.ActiveByUser, nil
}

func (m *MockProgressRepo) GetPausedReadingsByUser(_ context.Context, _ string) ([]*repository.ReadingProgress, error) {
	return m.PausedByUser, nil
}

func (m *MockProgressRepo) Delete(_ context.Context, id string) error {
	if m.Progresses != nil {
		for k, p := range m.Progresses {
			if p.ID == id {
				delete(m.Progresses, k)
				break
			}
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// MockChunkRepo implements repository.ChunkRepository
// ---------------------------------------------------------------------------

// MockChunkRepo stores chunks keyed by "bookID:chunkNumber".
type MockChunkRepo struct {
	Chunks         map[string]*repository.BookChunk
	CreateBatchErr error
}

func chunkKey(bookID string, chunkNumber int) string {
	return bookID + ":" + strconv.Itoa(chunkNumber)
}

func (m *MockChunkRepo) CreateBatch(_ context.Context, chunks []*repository.BookChunk) error {
	if m.CreateBatchErr != nil {
		return m.CreateBatchErr
	}
	if m.Chunks == nil {
		m.Chunks = make(map[string]*repository.BookChunk)
	}
	for _, c := range chunks {
		m.Chunks[chunkKey(c.BookID, c.ChunkNumber)] = c
	}
	return nil
}

func (m *MockChunkRepo) GetByBookAndNumber(_ context.Context, bookID string, chunkNumber int) (*repository.BookChunk, error) {
	if m.Chunks == nil {
		return nil, fmt.Errorf("chunk not found: book=%s chunk=%d", bookID, chunkNumber)
	}
	c, ok := m.Chunks[chunkKey(bookID, chunkNumber)]
	if !ok {
		return nil, fmt.Errorf("chunk not found: book=%s chunk=%d", bookID, chunkNumber)
	}
	return c, nil
}

func (m *MockChunkRepo) GetByBookAndNumbers(_ context.Context, bookID string, chunkNumbers []int) ([]*repository.BookChunk, error) {
	var result []*repository.BookChunk
	for _, n := range chunkNumbers {
		if c, ok := m.Chunks[chunkKey(bookID, n)]; ok {
			result = append(result, c)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ChunkNumber < result[j].ChunkNumber
	})
	return result, nil
}

func (m *MockChunkRepo) CountByBook(_ context.Context, bookID string) (int, error) {
	count := 0
	prefix := bookID + ":"
	for k := range m.Chunks {
		if strings.HasPrefix(k, prefix) {
			count++
		}
	}
	return count, nil
}

// ---------------------------------------------------------------------------
// MockMessageRepo implements repository.MessageRepository
// ---------------------------------------------------------------------------

// MockMessageRepo records sent messages for assertion.
type MockMessageRepo struct {
	Messages   []*repository.SentMessage
	ChunksRead []int
	CreateErr  error
}

func (m *MockMessageRepo) Create(_ context.Context, msg *repository.SentMessage) error {
	if m.CreateErr != nil {
		return m.CreateErr
	}
	m.Messages = append(m.Messages, msg)
	return nil
}

func (m *MockMessageRepo) GetByUserAndBook(_ context.Context, _, _ string, _ int) ([]*repository.SentMessage, error) {
	return m.Messages, nil
}

func (m *MockMessageRepo) GetChunksReadByUser(_ context.Context, _, _ string) ([]int, error) {
	return m.ChunksRead, nil
}

// ---------------------------------------------------------------------------
// MockFeedbackRepo implements repository.FeedbackRepository
// ---------------------------------------------------------------------------

// MockFeedbackRepo records feedback in memory for assertion.
type MockFeedbackRepo struct {
	Feedback  []*repository.Feedback
	CreateErr error
}

func (m *MockFeedbackRepo) Create(_ context.Context, fb *repository.Feedback) error {
	if m.CreateErr != nil {
		return m.CreateErr
	}
	m.Feedback = append(m.Feedback, fb)
	return nil
}

func (m *MockFeedbackRepo) List(_ context.Context, limit int) ([]*repository.Feedback, error) {
	if limit > 0 && limit < len(m.Feedback) {
		return m.Feedback[:limit], nil
	}
	return m.Feedback, nil
}
