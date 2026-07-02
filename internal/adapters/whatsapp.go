package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const graphAPIBaseURL = "https://graph.facebook.com/v21.0"

// whatsAppMaxFileSize caps PDF uploads accepted over WhatsApp. The WhatsApp
// Cloud API allows documents up to 100 MB; we accept up to 50 MB.
const whatsAppMaxFileSize int64 = 50 * 1024 * 1024

// errMediaTooLarge is returned by downloadMedia when an upload exceeds
// whatsAppMaxFileSize, so ProcessWebhook can tell the user instead of silently
// skipping (checked via errors.Is).
var errMediaTooLarge = errors.New("media exceeds size limit")

// msgFileTooLargeF is the user-facing rejection for oversized PDF uploads.
// Shared across adapters (Portuguese, %d = limit in MB).
const msgFileTooLargeF = "📎 Esse PDF é grande demais. O limite é de %d MB — tente comprimir o arquivo e enviar novamente."

// dedupEntry stores the timestamp when a message ID was first seen (for TTL cleanup)
type dedupEntry struct {
	seen time.Time
}

// WhatsAppAdapter implements MessagingClient for WhatsApp Cloud API
type WhatsAppAdapter struct {
	accessToken   string
	phoneNumberID string
	verifyToken   string
	appSecret     string
	apiBaseURL    string // injectable for tests; empty = use graphAPIBaseURL constant
	handler       func(msg IncomingMessage)
	mu            sync.RWMutex
	connected     bool          // lifecycle flag for Connect/Disconnect safety
	seenMessages  sync.Map      // dedup: WhatsApp message ID → dedupEntry (D-05)
	stopCh        chan struct{} // signals cleanupDedup goroutine to exit (D-08)
	ctx           context.Context
}

// Compile-time interface check per CFG-02
var _ MessagingClient = (*WhatsAppAdapter)(nil)

// NewWhatsAppAdapter creates a new WhatsApp adapter.
// All 4 config values are required (validated by config.LoadConfig all-or-nothing check).
func NewWhatsAppAdapter(accessToken, phoneNumberID, verifyToken, appSecret string) (*WhatsAppAdapter, error) {
	if accessToken == "" || phoneNumberID == "" || verifyToken == "" || appSecret == "" {
		return nil, fmt.Errorf("all WhatsApp config values required (accessToken, phoneNumberID, verifyToken, appSecret)")
	}

	return &WhatsAppAdapter{
		accessToken:   accessToken,
		phoneNumberID: phoneNumberID,
		verifyToken:   verifyToken,
		appSecret:     appSecret,
	}, nil
}

// GetPlatform returns PlatformWhatsApp
func (wa *WhatsAppAdapter) GetPlatform() Platform {
	return PlatformWhatsApp
}

// OnMessage registers a handler for incoming messages
func (wa *WhatsAppAdapter) OnMessage(handler func(msg IncomingMessage)) {
	wa.mu.Lock()
	defer wa.mu.Unlock()
	wa.handler = handler
}

// Connect starts the dedup cleanup goroutine (D-08)
func (wa *WhatsAppAdapter) Connect(ctx context.Context) error {
	wa.mu.Lock()
	defer wa.mu.Unlock()

	if wa.connected {
		return fmt.Errorf("already connected")
	}

	wa.ctx = ctx
	wa.stopCh = make(chan struct{})
	go wa.cleanupDedup()
	wa.connected = true
	return nil
}

// Disconnect stops the dedup cleanup goroutine via stopCh (D-08)
func (wa *WhatsAppAdapter) Disconnect(ctx context.Context) error {
	wa.mu.Lock()
	defer wa.mu.Unlock()

	if !wa.connected {
		return fmt.Errorf("not connected")
	}

	close(wa.stopCh)
	wa.connected = false
	return nil
}

// getContext returns wa.ctx if set (after Connect), otherwise context.Background()
// This allows ProcessWebhook to work in tests without calling Connect first
func (wa *WhatsAppAdapter) getContext() context.Context {
	if wa.ctx != nil {
		return wa.ctx
	}
	return context.Background()
}

// graphAPITextRequest is the Graph API payload for sending a text message
type graphAPITextRequest struct {
	MessagingProduct string           `json:"messaging_product"`
	RecipientType    string           `json:"recipient_type"`
	To               string           `json:"to"`
	Type             string           `json:"type"`
	Text             graphAPITextBody `json:"text"`
}

// graphAPITextBody is the text body within a Graph API text message
type graphAPITextBody struct {
	Body string `json:"body"`
}

// graphAPIInteractiveRequest is the Graph API payload for an interactive
// message with reply buttons.
type graphAPIInteractiveRequest struct {
	MessagingProduct string                  `json:"messaging_product"`
	RecipientType    string                  `json:"recipient_type"`
	To               string                  `json:"to"`
	Type             string                  `json:"type"` // always "interactive"
	Interactive      graphAPIInteractiveBody `json:"interactive"`
}

type graphAPIInteractiveBody struct {
	Type   string                      `json:"type"` // "button"
	Body   graphAPIInteractiveBodyText `json:"body"`
	Action graphAPIInteractiveAction   `json:"action"`
}

// graphAPIInteractiveBodyText is the body of an interactive message. Unlike a
// plain text message (which uses "body"), the interactive body uses "text".
type graphAPIInteractiveBodyText struct {
	Text string `json:"text"`
}

type graphAPIInteractiveAction struct {
	Buttons []graphAPIReplyButton `json:"buttons"`
}

type graphAPIReplyButton struct {
	Type  string                   `json:"type"` // "reply"
	Reply graphAPIReplyButtonReply `json:"reply"`
}

type graphAPIReplyButtonReply struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// graphAPIReadRequest is the Graph API payload for marking a message as read
type graphAPIReadRequest struct {
	MessagingProduct string `json:"messaging_product"`
	Status           string `json:"status"`
	MessageID        string `json:"message_id"`
}

// sendGraphAPI POSTs a JSON payload to the Graph API messages endpoint.
// Uses Bearer token auth (D-01), 10s timeout (D-14), and returns wrapped errors with response body (D-12).
func (wa *WhatsAppAdapter) sendGraphAPI(ctx context.Context, payload interface{}) error {
	baseURL := wa.apiBaseURL
	if baseURL == "" {
		baseURL = graphAPIBaseURL
	}
	url := fmt.Sprintf("%s/%s/messages", baseURL, wa.phoneNumberID)

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+wa.accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("graph API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// downloadMedia resolves a WhatsApp media ID and downloads the file to a temp file.
// Returns the populated FileUpload and the temp file path (caller must os.Remove after use).
// Uses 2-step flow per D-01: resolve media ID (D-02) then download from CDN (D-03).
func (wa *WhatsAppAdapter) downloadMedia(ctx context.Context, mediaID, filename, mimeType string) (*FileUpload, string, error) {
	const maxFileSize = whatsAppMaxFileSize

	// Single 30s timeout for both steps (D-06)
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Step 1: Resolve media ID to CDN URL (D-02)
	baseURL := wa.apiBaseURL
	if baseURL == "" {
		baseURL = graphAPIBaseURL
	}
	resolveURL := fmt.Sprintf("%s/%s", baseURL, mediaID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, resolveURL, nil)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create media resolve request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+wa.accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("failed to resolve media ID: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, "", fmt.Errorf("media resolve failed (status %d): %s", resp.StatusCode, string(respBody))
	}

	var mediaInfo struct {
		URL      string `json:"url"`
		MimeType string `json:"mime_type"`
		FileSize int64  `json:"file_size"`
		ID       string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&mediaInfo); err != nil {
		return nil, "", fmt.Errorf("failed to parse media info response: %w", err)
	}

	// Check file size BEFORE downloading (D-05)
	if mediaInfo.FileSize > maxFileSize {
		return nil, "", fmt.Errorf("file too large: %d bytes (max %d): %w", mediaInfo.FileSize, maxFileSize, errMediaTooLarge)
	}

	// Step 2: Download from CDN (D-03)
	req2, err := http.NewRequestWithContext(ctx, http.MethodGet, mediaInfo.URL, nil)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create CDN download request: %w", err)
	}
	req2.Header.Set("Authorization", "Bearer "+wa.accessToken)

	resp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		return nil, "", fmt.Errorf("failed to download from CDN: %w", err)
	}
	defer func() { _ = resp2.Body.Close() }()

	if resp2.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp2.Body)
		return nil, "", fmt.Errorf("CDN download failed (status %d): %s", resp2.StatusCode, string(respBody))
	}

	// Write to temp file with size limit (D-09)
	tmpFile, err := os.CreateTemp("", "aibook-whatsapp-media-*.pdf")
	if err != nil {
		return nil, "", fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()

	limitedReader := io.LimitReader(resp2.Body, maxFileSize+1)
	n, err := io.Copy(tmpFile, limitedReader)
	_ = tmpFile.Close()
	if err != nil {
		_ = os.Remove(tmpPath)
		return nil, "", fmt.Errorf("failed to write temp file: %w", err)
	}
	if n > maxFileSize {
		_ = os.Remove(tmpPath)
		return nil, "", fmt.Errorf("downloaded file exceeds %d byte limit: %w", maxFileSize, errMediaTooLarge)
	}

	return &FileUpload{
		Filename: filename,
		URL:      tmpPath,
		MimeType: mimeType,
		Size:     n,
	}, tmpPath, nil
}

// whatsAppButtonTitleLimit is WhatsApp's max length for a reply button label.
const whatsAppButtonTitleLimit = 20

// SendMessage sends a message to a WhatsApp user via the Graph API (MSG-01, D-03).
// When msg.Buttons is non-empty it sends an interactive reply-button message;
// otherwise a plain text message. Callers must keep the body within WhatsApp's
// ~1024-char interactive limit when attaching buttons.
func (wa *WhatsAppAdapter) SendMessage(ctx context.Context, msg OutgoingMessage) error {
	var payload interface{}
	if len(msg.Buttons) > 0 {
		buttons := make([]graphAPIReplyButton, 0, len(msg.Buttons))
		for _, b := range msg.Buttons {
			buttons = append(buttons, graphAPIReplyButton{
				Type: "reply",
				Reply: graphAPIReplyButtonReply{
					ID:    b.ID,
					Title: truncateRunes(b.Title, whatsAppButtonTitleLimit),
				},
			})
		}
		payload = graphAPIInteractiveRequest{
			MessagingProduct: "whatsapp",
			RecipientType:    "individual",
			To:               msg.ChatID,
			Type:             "interactive",
			Interactive: graphAPIInteractiveBody{
				Type:   "button",
				Body:   graphAPIInteractiveBodyText{Text: msg.Text},
				Action: graphAPIInteractiveAction{Buttons: buttons},
			},
		}
	} else {
		payload = graphAPITextRequest{
			MessagingProduct: "whatsapp",
			RecipientType:    "individual",
			To:               msg.ChatID,
			Type:             "text",
			Text:             graphAPITextBody{Body: msg.Text},
		}
	}
	if err := wa.sendGraphAPI(ctx, payload); err != nil {
		return fmt.Errorf("failed to send whatsapp message: %w", err)
	}
	return nil
}

// truncateRunes shortens s to at most n runes (not bytes), so multibyte labels
// like "📂 Categorias" are cut on rune boundaries.
func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

// SendTyping is a no-op stub in Phase 10 (per D-08)
func (wa *WhatsAppAdapter) SendTyping(ctx context.Context, chatID string) error {
	return nil
}

// GetVerifyToken returns the webhook verification token for GET /webhook challenge-response
func (wa *WhatsAppAdapter) GetVerifyToken() string {
	return wa.verifyToken
}

// ProcessWebhook parses a Meta webhook payload and dispatches text messages
// to the registered OnMessage handler. Called asynchronously from the POST handler (per D-05, D-06).
func (wa *WhatsAppAdapter) ProcessWebhook(body []byte) {
	var payload struct {
		Object string `json:"object"`
		Entry  []struct {
			ID      string `json:"id"`
			Changes []struct {
				Value struct {
					MessagingProduct string `json:"messaging_product"`
					Metadata         struct {
						DisplayPhoneNumber string `json:"display_phone_number"`
						PhoneNumberID      string `json:"phone_number_id"`
					} `json:"metadata"`
					Contacts []struct {
						Profile struct {
							Name string `json:"name"`
						} `json:"profile"`
						WaID string `json:"wa_id"`
					} `json:"contacts"`
					Messages []struct {
						From      string `json:"from"`
						ID        string `json:"id"`
						Timestamp string `json:"timestamp"`
						Type      string `json:"type"`
						Text      struct {
							Body string `json:"body"`
						} `json:"text"`
						Document struct {
							ID       string `json:"id"`       // media_id for Graph API resolve
							Filename string `json:"filename"` // original filename from user
							MimeType string `json:"mime_type"`
							Sha256   string `json:"sha256"`
						} `json:"document"`
						Interactive struct {
							Type        string `json:"type"` // "button_reply" or "list_reply"
							ButtonReply struct {
								ID    string `json:"id"`
								Title string `json:"title"`
							} `json:"button_reply"`
							ListReply struct {
								ID    string `json:"id"`
								Title string `json:"title"`
							} `json:"list_reply"`
						} `json:"interactive"`
					} `json:"messages"`
				} `json:"value"`
				Field string `json:"field"`
			} `json:"changes"`
		} `json:"entry"`
	}

	if err := json.Unmarshal(body, &payload); err != nil {
		log.Printf("⚠️  Failed to parse WhatsApp webhook payload: %v", err)
		return
	}

	for _, entry := range payload.Entry {
		for _, change := range entry.Changes {
			if change.Field != "messages" {
				continue
			}

			for _, msg := range change.Value.Messages {
				if msg.Type == "text" {
					// Dedup check: drop duplicate webhook deliveries (MSG-04, D-05, D-07)
					if _, loaded := wa.seenMessages.LoadOrStore(msg.ID, dedupEntry{seen: time.Now()}); loaded {
						log.Printf("🔇 Duplicate WhatsApp message %s dropped", msg.ID)
						continue
					}

					timestamp, _ := strconv.ParseInt(msg.Timestamp, 10, 64)

					incomingMsg := IncomingMessage{
						ChatID:    msg.From,
						UserID:    msg.From,
						Username:  "",
						Text:      msg.Text.Body,
						Timestamp: time.Unix(timestamp, 0),
						Platform:  PlatformWhatsApp,
						IsCommand: strings.HasPrefix(msg.Text.Body, "!"),
					}

					wa.mu.RLock()
					handler := wa.handler
					wa.mu.RUnlock()

					if handler != nil {
						handler(incomingMsg)

						// Fire-and-forget read receipt (MSG-03, D-09, D-10, D-11)
						go func(msgID string) {
							readPayload := graphAPIReadRequest{
								MessagingProduct: "whatsapp",
								Status:           "read",
								MessageID:        msgID,
							}
							if err := wa.sendGraphAPI(wa.getContext(), readPayload); err != nil {
								log.Printf("⚠️  Failed to mark message %s as read: %v", msgID, err)
							}
						}(msg.ID)
					}
					continue
				}

				if msg.Type == "interactive" {
					// Resolve the tapped element's ID (reply buttons or list rows).
					actionID := msg.Interactive.ButtonReply.ID
					if actionID == "" {
						actionID = msg.Interactive.ListReply.ID
					}
					if actionID == "" {
						continue
					}

					// Dedup check (same seenMessages pattern as text)
					if _, loaded := wa.seenMessages.LoadOrStore(msg.ID, dedupEntry{seen: time.Now()}); loaded {
						log.Printf("🔇 Duplicate WhatsApp message %s dropped", msg.ID)
						continue
					}

					timestamp, _ := strconv.ParseInt(msg.Timestamp, 10, 64)

					incomingMsg := IncomingMessage{
						ChatID:    msg.From,
						UserID:    msg.From,
						Username:  "",
						Text:      "",
						Timestamp: time.Unix(timestamp, 0),
						Platform:  PlatformWhatsApp,
						IsCommand: false,
						Action:    actionID,
					}

					wa.mu.RLock()
					handler := wa.handler
					wa.mu.RUnlock()

					if handler != nil {
						handler(incomingMsg)

						// Fire-and-forget read receipt (same as text)
						go func(msgID string) {
							readPayload := graphAPIReadRequest{
								MessagingProduct: "whatsapp",
								Status:           "read",
								MessageID:        msgID,
							}
							if err := wa.sendGraphAPI(wa.getContext(), readPayload); err != nil {
								log.Printf("⚠️  Failed to mark message %s as read: %v", msgID, err)
							}
						}(msg.ID)
					}
					continue
				}

				if msg.Type == "document" {
					// Filter: only accept PDF files (D-07)
					if msg.Document.MimeType != "application/pdf" {
						log.Printf("⚠️  Non-PDF document ignored: %s (mime: %s)", msg.Document.Filename, msg.Document.MimeType)
						continue
					}

					// Dedup check (same seenMessages pattern as text)
					if _, loaded := wa.seenMessages.LoadOrStore(msg.ID, dedupEntry{seen: time.Now()}); loaded {
						log.Printf("🔇 Duplicate WhatsApp message %s dropped", msg.ID)
						continue
					}

					// Validate required fields
					if msg.Document.ID == "" {
						log.Printf("⚠️  Document message missing media ID, skipping")
						continue
					}

					filename := msg.Document.Filename
					if filename == "" {
						filename = "document.pdf"
					}

					// Download media via 2-step flow (D-01, D-02, D-03)
					fileUpload, tmpPath, err := wa.downloadMedia(wa.getContext(), msg.Document.ID, filename, msg.Document.MimeType)
					if err != nil {
						log.Printf("⚠️  Failed to download WhatsApp media %s: %v", msg.Document.ID, err)
						// Tell the user instead of silently dropping an oversized upload.
						if errors.Is(err, errMediaTooLarge) {
							limitMB := whatsAppMaxFileSize / (1024 * 1024)
							if sendErr := wa.SendMessage(wa.getContext(), OutgoingMessage{
								ChatID: msg.From,
								Text:   fmt.Sprintf(msgFileTooLargeF, limitMB),
							}); sendErr != nil {
								log.Printf("⚠️  Failed to notify user of oversized file: %v", sendErr)
							}
						}
						continue // D-08: other errors: log and skip
					}

					timestamp, _ := strconv.ParseInt(msg.Timestamp, 10, 64)

					incomingMsg := IncomingMessage{
						ChatID:     msg.From,
						UserID:     msg.From,
						Username:   "",
						Text:       "",
						Timestamp:  time.Unix(timestamp, 0),
						Platform:   PlatformWhatsApp,
						IsCommand:  false,
						FileUpload: fileUpload,
					}

					wa.mu.RLock()
					handler := wa.handler
					wa.mu.RUnlock()

					if handler != nil {
						handler(incomingMsg)

						// Cleanup temp file AFTER handler returns synchronously (D-09)
						_ = os.Remove(tmpPath)

						// Fire-and-forget read receipt (same as text)
						go func(msgID string) {
							readPayload := graphAPIReadRequest{
								MessagingProduct: "whatsapp",
								Status:           "read",
								MessageID:        msgID,
							}
							if err := wa.sendGraphAPI(wa.getContext(), readPayload); err != nil {
								log.Printf("⚠️  Failed to mark message %s as read: %v", msgID, err)
							}
						}(msg.ID)
					} else {
						// No handler registered — clean up temp file immediately
						_ = os.Remove(tmpPath)
					}
					continue
				}
			}
		}
	}
}

// cleanupDedup runs in background, removing dedup entries older than 5 minutes (D-06).
// Ticks every 1 minute. Exits when stopCh is closed.
func (wa *WhatsAppAdapter) cleanupDedup() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-wa.stopCh:
			return
		case <-ticker.C:
			cutoff := time.Now().Add(-5 * time.Minute)
			wa.seenMessages.Range(func(key, value interface{}) bool {
				if entry, ok := value.(dedupEntry); ok && entry.seen.Before(cutoff) {
					wa.seenMessages.Delete(key)
				}
				return true
			})
		}
	}
}
