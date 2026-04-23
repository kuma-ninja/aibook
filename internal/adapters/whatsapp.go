package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const graphAPIBaseURL = "https://graph.facebook.com/v21.0"

// WhatsAppAdapter implements MessagingClient for WhatsApp Cloud API
type WhatsAppAdapter struct {
	accessToken   string
	phoneNumberID string
	verifyToken   string
	appSecret     string
	apiBaseURL    string // injectable for tests; empty = use graphAPIBaseURL constant
	handler       func(msg IncomingMessage)
	mu            sync.RWMutex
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

// Connect is a no-op for webhook-driven adapter (per D-09)
func (wa *WhatsAppAdapter) Connect(ctx context.Context) error {
	return nil
}

// Disconnect is a no-op — no persistent connections to tear down (per D-10)
func (wa *WhatsAppAdapter) Disconnect(ctx context.Context) error {
	return nil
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
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("graph API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// SendMessage sends a text message to a WhatsApp user via the Graph API (MSG-01, D-03)
func (wa *WhatsAppAdapter) SendMessage(ctx context.Context, msg OutgoingMessage) error {
	payload := graphAPITextRequest{
		MessagingProduct: "whatsapp",
		RecipientType:    "individual",
		To:               msg.ChatID,
		Type:             "text",
		Text:             graphAPITextBody{Body: msg.Text},
	}
	if err := wa.sendGraphAPI(ctx, payload); err != nil {
		return fmt.Errorf("failed to send whatsapp message: %w", err)
	}
	return nil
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
				if msg.Type != "text" {
					continue // Phase 10 only handles text messages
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
				}
			}
		}
	}
}
