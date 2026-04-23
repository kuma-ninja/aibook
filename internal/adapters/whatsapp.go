package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"
)

// WhatsAppAdapter implements MessagingClient for WhatsApp Cloud API
type WhatsAppAdapter struct {
	accessToken   string
	phoneNumberID string
	verifyToken   string
	appSecret     string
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

// SendMessage is a no-op stub in Phase 10 (per D-08) — Phase 11 adds Graph API
func (wa *WhatsAppAdapter) SendMessage(ctx context.Context, msg OutgoingMessage) error {
	log.Printf("⚠️  WhatsApp SendMessage called but Graph API not yet implemented (Phase 11)")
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
