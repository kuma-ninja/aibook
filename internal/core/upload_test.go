package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/kuma-ninja/aibook/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubPDFUpload writes a placeholder file to a temp path and returns a
// matching adapter FileUpload. Mirrors what the WhatsApp adapter hands us.
func stubPDFUpload(t *testing.T, name string) (*adapters.FileUpload, string) {
	t.Helper()
	tmp, err := os.CreateTemp("", "aibook-upload-test-*.pdf")
	require.NoError(t, err)
	_, err = tmp.WriteString("%PDF-1.4 stub")
	require.NoError(t, err)
	require.NoError(t, tmp.Close())

	return &adapters.FileUpload{
		Filename: name,
		URL:      tmp.Name(),
		MimeType: "application/pdf",
		Size:     12,
	}, tmp.Name()
}

func TestHandleFileUpload_HappyPath(t *testing.T) {
	orch, mc, ur, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "whatsapp"}
	ur.Users[user.ID] = user

	ownerCopy := user.ID
	ing := setIngestion(orch, &service.IngestResult{
		BookID:      "book-uuid",
		Title:       "Delegating",
		Chunks:      42,
		BlobURL:     "https://blob/example/file.pdf",
		OwnerUserID: &ownerCopy,
	}, nil)

	fu, tmpPath := stubPDFUpload(t, "delegating.pdf")
	msg := adapters.IncomingMessage{
		ChatID:     "chat1",
		UserID:     user.ID,
		Platform:   adapters.PlatformWhatsApp,
		FileUpload: fu,
	}

	orch.handleFileUpload(ctx, user, msg)

	require.Len(t, ing.Calls, 1, "ingestion client should be called once")
	call := ing.Calls[0]
	assert.Equal(t, tmpPath, call.PDFPath)
	assert.Equal(t, "delegating.pdf", call.Filename)
	assert.Equal(t, "delegating", call.Title)
	require.NotNil(t, call.OwnerUserID)
	assert.Equal(t, user.ID, *call.OwnerUserID, "owner_user_id must match the caller")

	require.NotEmpty(t, mc.SentMessages)
	allMsgs := joinMessages(mc.SentMessages)
	assert.Contains(t, allMsgs, fmt.Sprintf(msgAddingToLibraryF, "delegating"))
	assert.Contains(t, allMsgs, fmt.Sprintf(msgAddedToLibraryF, "Delegating", 42, "Delegating"))

	_, statErr := os.Stat(tmpPath)
	assert.True(t, os.IsNotExist(statErr), "temp PDF must be cleaned up")
}

func TestHandleFileUpload_IngestionDisabled(t *testing.T) {
	orch, mc, ur, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "whatsapp"}
	ur.Users[user.ID] = user

	// no setIngestion → orch.ingestion is nil
	fu, tmpPath := stubPDFUpload(t, "book.pdf")
	msg := adapters.IncomingMessage{ChatID: "chat1", UserID: user.ID, Platform: adapters.PlatformWhatsApp, FileUpload: fu}

	orch.handleFileUpload(ctx, user, msg)

	require.NotEmpty(t, mc.SentMessages)
	assert.Contains(t, mc.SentMessages[0].Text, msgUploadsNotEnabled)

	_, statErr := os.Stat(tmpPath)
	assert.True(t, os.IsNotExist(statErr), "temp PDF must be cleaned up even when ingestion is disabled")
}

func TestHandleFileUpload_NonPDFRejected(t *testing.T) {
	orch, mc, ur, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "whatsapp"}
	ur.Users[user.ID] = user

	ing := setIngestion(orch, &service.IngestResult{}, nil)

	// Use an explicitly non-PDF mime + extension.
	tmp := filepath.Join(t.TempDir(), "image.png")
	require.NoError(t, os.WriteFile(tmp, []byte("not a pdf"), 0o600))
	msg := adapters.IncomingMessage{
		ChatID:   "chat1",
		UserID:   user.ID,
		Platform: adapters.PlatformWhatsApp,
		FileUpload: &adapters.FileUpload{
			Filename: "image.png",
			URL:      tmp,
			MimeType: "image/png",
			Size:     9,
		},
	}

	orch.handleFileUpload(ctx, user, msg)

	require.NotEmpty(t, mc.SentMessages)
	assert.Contains(t, mc.SentMessages[0].Text, msgOnlyPDF)
	assert.Empty(t, ing.Calls, "non-PDF upload must not reach the ingestion service")

	_, statErr := os.Stat(tmp)
	assert.True(t, os.IsNotExist(statErr), "temp file must be cleaned up")
}

func TestHandleFileUpload_IngestionError(t *testing.T) {
	orch, mc, ur, _, _, _ := newTestOrchestrator(t)
	ctx := context.Background()

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "whatsapp"}
	ur.Users[user.ID] = user

	setIngestion(orch, nil, fmt.Errorf("ingestion offline"))

	fu, tmpPath := stubPDFUpload(t, "book.pdf")
	msg := adapters.IncomingMessage{ChatID: "chat1", UserID: user.ID, Platform: adapters.PlatformWhatsApp, FileUpload: fu}

	orch.handleFileUpload(ctx, user, msg)

	require.NotEmpty(t, mc.SentMessages)
	all := joinMessages(mc.SentMessages)
	assert.Contains(t, all, msgErrProcessPDF)

	_, statErr := os.Stat(tmpPath)
	assert.True(t, os.IsNotExist(statErr))
}

func TestHandleMessage_RoutesFileUploadAroundRouter(t *testing.T) {
	orch, mc, ur, _, _, _ := newTestOrchestrator(t)

	user := &repository.User{ID: "u1", ChatID: "chat1", Platform: "whatsapp"}
	ur.GetByChatIDUser = user

	ownerCopy := user.ID
	ing := setIngestion(orch, &service.IngestResult{
		BookID:      "book-uuid",
		Title:       "test",
		Chunks:      1,
		OwnerUserID: &ownerCopy,
	}, nil)
	// Wire a router that would route plain text to ask_book_question — we want
	// to assert the file-upload branch fires BEFORE the router is consulted.
	setRouter(orch, &service.ToolCall{Name: IntentAskQuestion, Arguments: map[string]any{"question": "noise"}})

	fu, _ := stubPDFUpload(t, "book.pdf")
	orch.handleMessage(adapters.IncomingMessage{
		ChatID:     "chat1",
		UserID:     "u1",
		Username:   "tester",
		Text:       "here's a caption that should be ignored",
		Platform:   adapters.PlatformWhatsApp,
		FileUpload: fu,
	})

	require.Len(t, ing.Calls, 1, "router must not be consulted when a file is present")
	require.NotEmpty(t, mc.SentMessages)
}
