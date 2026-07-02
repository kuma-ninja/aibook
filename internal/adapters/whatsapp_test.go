package adapters

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Constructor tests ---

func TestNewWhatsAppAdapter(t *testing.T) {
	adapter, err := NewWhatsAppAdapter("token", "phone-id", "verify-token", "app-secret")
	require.NoError(t, err)
	assert.NotNil(t, adapter)
}

func TestNewWhatsAppAdapter_EmptyParams(t *testing.T) {
	tests := []struct {
		name        string
		accessToken string
		phoneID     string
		verifyToken string
		appSecret   string
	}{
		{"empty access token", "", "phone-id", "verify-token", "app-secret"},
		{"empty phone ID", "token", "", "verify-token", "app-secret"},
		{"empty verify token", "token", "phone-id", "", "app-secret"},
		{"empty app secret", "token", "phone-id", "verify-token", ""},
		{"all empty", "", "", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			adapter, err := NewWhatsAppAdapter(tt.accessToken, tt.phoneID, tt.verifyToken, tt.appSecret)
			assert.Error(t, err)
			assert.Nil(t, adapter)
			assert.Contains(t, err.Error(), "WhatsApp config values required")
		})
	}
}

// --- Interface compliance ---

func TestWhatsAppAdapter_ImplementsInterface(t *testing.T) {
	var _ MessagingClient = (*WhatsAppAdapter)(nil)
}

// --- GetPlatform ---

func TestWhatsAppAdapter_GetPlatform(t *testing.T) {
	adapter, err := NewWhatsAppAdapter("token", "phone-id", "verify-token", "app-secret")
	require.NoError(t, err)
	assert.Equal(t, PlatformWhatsApp, adapter.GetPlatform())
}

// --- OnMessage ---

func TestWhatsAppAdapter_OnMessage(t *testing.T) {
	adapter, err := NewWhatsAppAdapter("token", "phone-id", "verify-token", "app-secret")
	require.NoError(t, err)

	adapter.mu.RLock()
	assert.Nil(t, adapter.handler)
	adapter.mu.RUnlock()

	called := false
	adapter.OnMessage(func(msg IncomingMessage) {
		called = true
	})
	_ = called

	adapter.mu.RLock()
	assert.NotNil(t, adapter.handler)
	adapter.mu.RUnlock()
}

// --- Connect / Disconnect (no-ops) ---

func TestWhatsAppAdapter_Connect(t *testing.T) {
	adapter, err := NewWhatsAppAdapter("token", "phone-id", "verify-token", "app-secret")
	require.NoError(t, err)

	err = adapter.Connect(context.Background())
	assert.NoError(t, err)
	assert.True(t, adapter.connected)
	assert.NotNil(t, adapter.stopCh)

	// Cleanup: disconnect to stop goroutine
	err = adapter.Disconnect(context.Background())
	assert.NoError(t, err)
}

func TestWhatsAppAdapter_Disconnect(t *testing.T) {
	adapter, err := NewWhatsAppAdapter("token", "phone-id", "verify-token", "app-secret")
	require.NoError(t, err)

	// Must connect first
	err = adapter.Connect(context.Background())
	require.NoError(t, err)

	err = adapter.Disconnect(context.Background())
	assert.NoError(t, err)
	assert.False(t, adapter.connected)
}

// --- SendMessage / SendTyping ---

// createTestWhatsAppAdapter creates an adapter pointing at the given test server URL
func createTestWhatsAppAdapter(t *testing.T, serverURL string) *WhatsAppAdapter {
	t.Helper()
	adapter, err := NewWhatsAppAdapter("test-token", "test-phone-id", "verify-token", "app-secret")
	require.NoError(t, err)
	adapter.apiBaseURL = serverURL
	return adapter
}

func TestWhatsAppAdapter_SendMessage_Success(t *testing.T) {
	var receivedBody map[string]interface{}
	var receivedAuth string
	var receivedContentType string
	var receivedMethod string
	var receivedPath string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedMethod = r.Method
		receivedPath = r.URL.Path
		receivedAuth = r.Header.Get("Authorization")
		receivedContentType = r.Header.Get("Content-Type")

		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &receivedBody)

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"messaging_product":"whatsapp","messages":[{"id":"wamid.xxx"}]}`))
	}))
	defer server.Close()

	adapter := createTestWhatsAppAdapter(t, server.URL)
	err := adapter.SendMessage(context.Background(), OutgoingMessage{
		ChatID: "15559876543",
		Text:   "Hello from bot!",
	})
	require.NoError(t, err)

	assert.Equal(t, "POST", receivedMethod)
	assert.Equal(t, "/test-phone-id/messages", receivedPath)
	assert.Equal(t, "Bearer test-token", receivedAuth)
	assert.Equal(t, "application/json", receivedContentType)
	assert.Equal(t, "whatsapp", receivedBody["messaging_product"])
	assert.Equal(t, "individual", receivedBody["recipient_type"])
	assert.Equal(t, "15559876543", receivedBody["to"])
	assert.Equal(t, "text", receivedBody["type"])
	textMap, ok := receivedBody["text"].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "Hello from bot!", textMap["body"])
}

func TestWhatsAppAdapter_SendMessage_WithButtons(t *testing.T) {
	var receivedBody map[string]interface{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &receivedBody)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"messaging_product":"whatsapp","messages":[{"id":"wamid.xxx"}]}`))
	}))
	defer server.Close()

	adapter := createTestWhatsAppAdapter(t, server.URL)
	err := adapter.SendMessage(context.Background(), OutgoingMessage{
		ChatID: "15559876543",
		Text:   "📚 Livros",
		Buttons: []ReplyButton{
			{ID: "books::2", Title: "Próxima ▶"},
			{ID: "categories", Title: "a-very-long-label-that-exceeds-twenty-chars"},
		},
	})
	require.NoError(t, err)

	assert.Equal(t, "interactive", receivedBody["type"])
	interactive, ok := receivedBody["interactive"].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "button", interactive["type"])
	bodyMap, ok := interactive["body"].(map[string]interface{})
	require.True(t, ok)
	// WhatsApp requires the interactive body under "text" (not "body").
	assert.Equal(t, "📚 Livros", bodyMap["text"])
	assert.NotContains(t, bodyMap, "body")

	action, ok := interactive["action"].(map[string]interface{})
	require.True(t, ok)
	buttons, ok := action["buttons"].([]interface{})
	require.True(t, ok)
	require.Len(t, buttons, 2)

	first, ok := buttons[0].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "reply", first["type"])
	firstReply, ok := first["reply"].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "books::2", firstReply["id"])
	assert.Equal(t, "Próxima ▶", firstReply["title"])

	// Long titles are truncated to WhatsApp's 20-rune limit.
	second, ok := buttons[1].(map[string]interface{})
	require.True(t, ok)
	secondReply, ok := second["reply"].(map[string]interface{})
	require.True(t, ok)
	secondTitle, ok := secondReply["title"].(string)
	require.True(t, ok)
	assert.Equal(t, whatsAppButtonTitleLimit, len([]rune(secondTitle)))
}

func TestWhatsAppAdapter_SendMessage_APIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"message":"Invalid recipient","type":"OAuthException","code":100}}`))
	}))
	defer server.Close()

	adapter := createTestWhatsAppAdapter(t, server.URL)
	err := adapter.SendMessage(context.Background(), OutgoingMessage{
		ChatID: "invalid",
		Text:   "test",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to send whatsapp message")
	assert.Contains(t, err.Error(), "graph API error (status 400)")
	assert.Contains(t, err.Error(), "Invalid recipient")
}

func TestWhatsAppAdapter_SendMessage_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"message":"Internal error"}}`))
	}))
	defer server.Close()

	adapter := createTestWhatsAppAdapter(t, server.URL)
	err := adapter.SendMessage(context.Background(), OutgoingMessage{
		ChatID: "15559876543",
		Text:   "test",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "graph API error (status 500)")
}

func TestWhatsAppAdapter_SendMessage_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Block longer than the test context timeout
		time.Sleep(5 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	adapter := createTestWhatsAppAdapter(t, server.URL)
	// Use a 100ms context to trigger timeout quickly in test (sendGraphAPI applies min of parent ctx and 10s)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	err := adapter.SendMessage(ctx, OutgoingMessage{ChatID: "123", Text: "test"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to send request")
}

func TestWhatsAppAdapter_SendTyping_NoOp(t *testing.T) {
	adapter, err := NewWhatsAppAdapter("token", "phone-id", "verify-token", "app-secret")
	require.NoError(t, err)

	err = adapter.SendTyping(context.Background(), "123")
	assert.NoError(t, err)
}

// --- ValidateSignature tests (WHOOK-03) ---

func computeHMAC(body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func TestWhatsAppAdapter_ValidateSignature_Valid(t *testing.T) {
	adapter, _ := NewWhatsAppAdapter("token", "phone-id", "verify-token", "test-secret")
	body := []byte(`{"object":"whatsapp_business_account","entry":[]}`)
	signature := computeHMAC(body, "test-secret")

	assert.True(t, adapter.ValidateSignature(body, signature))
}

func TestWhatsAppAdapter_ValidateSignature_InvalidSignature(t *testing.T) {
	adapter, _ := NewWhatsAppAdapter("token", "phone-id", "verify-token", "test-secret")
	body := []byte(`{"object":"whatsapp_business_account","entry":[]}`)

	assert.False(t, adapter.ValidateSignature(body, "sha256=deadbeef"))
}

func TestWhatsAppAdapter_ValidateSignature_MissingPrefix(t *testing.T) {
	adapter, _ := NewWhatsAppAdapter("token", "phone-id", "verify-token", "test-secret")
	body := []byte(`{"test":"data"}`)

	assert.False(t, adapter.ValidateSignature(body, "invalid-no-prefix"))
}

func TestWhatsAppAdapter_ValidateSignature_EmptyHeader(t *testing.T) {
	adapter, _ := NewWhatsAppAdapter("token", "phone-id", "verify-token", "test-secret")
	body := []byte(`{"test":"data"}`)

	assert.False(t, adapter.ValidateSignature(body, ""))
}

func TestWhatsAppAdapter_ValidateSignature_WrongSecret(t *testing.T) {
	adapter, _ := NewWhatsAppAdapter("token", "phone-id", "verify-token", "correct-secret")
	body := []byte(`{"test":"data"}`)
	signature := computeHMAC(body, "wrong-secret")

	assert.False(t, adapter.ValidateSignature(body, signature))
}

func TestWhatsAppAdapter_ValidateSignature_TamperedBody(t *testing.T) {
	adapter, _ := NewWhatsAppAdapter("token", "phone-id", "verify-token", "test-secret")
	originalBody := []byte(`{"original":"data"}`)
	signature := computeHMAC(originalBody, "test-secret")

	tamperedBody := []byte(`{"tampered":"data"}`)
	assert.False(t, adapter.ValidateSignature(tamperedBody, signature))
}

// --- ProcessWebhook tests (WHOOK-01) ---

func TestWhatsAppAdapter_ProcessWebhook_TextMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	adapter, _ := NewWhatsAppAdapter("token", "phone-id", "verify-token", "test-secret")
	adapter.apiBaseURL = server.URL

	var received IncomingMessage
	adapter.OnMessage(func(msg IncomingMessage) {
		received = msg
	})

	payload := map[string]interface{}{
		"object": "whatsapp_business_account",
		"entry": []map[string]interface{}{
			{
				"id": "WHATSAPP_BUSINESS_ACCOUNT_ID",
				"changes": []map[string]interface{}{
					{
						"field": "messages",
						"value": map[string]interface{}{
							"messaging_product": "whatsapp",
							"metadata": map[string]interface{}{
								"display_phone_number": "15551234567",
								"phone_number_id":      "PHONE_NUMBER_ID",
							},
							"contacts": []map[string]interface{}{
								{
									"profile": map[string]interface{}{"name": "Test User"},
									"wa_id":   "15559876543",
								},
							},
							"messages": []map[string]interface{}{
								{
									"from":      "15559876543",
									"id":        "wamid.abc123",
									"timestamp": "1700000000",
									"type":      "text",
									"text":      map[string]interface{}{"body": "!start 1"},
								},
							},
						},
					},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	adapter.ProcessWebhook(body)

	assert.Equal(t, "15559876543", received.ChatID)
	assert.Equal(t, "15559876543", received.UserID)
	assert.Equal(t, "!start 1", received.Text)
	assert.Equal(t, PlatformWhatsApp, received.Platform)
	assert.True(t, received.IsCommand)
	assert.Equal(t, time.Unix(1700000000, 0), received.Timestamp)
}

func TestWhatsAppAdapter_ProcessWebhook_InteractiveButtonReply(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	adapter, _ := NewWhatsAppAdapter("token", "phone-id", "verify-token", "test-secret")
	adapter.apiBaseURL = server.URL

	var received IncomingMessage
	adapter.OnMessage(func(msg IncomingMessage) {
		received = msg
	})

	payload := map[string]interface{}{
		"object": "whatsapp_business_account",
		"entry": []map[string]interface{}{
			{
				"id": "WABA_ID",
				"changes": []map[string]interface{}{
					{
						"field": "messages",
						"value": map[string]interface{}{
							"messaging_product": "whatsapp",
							"messages": []map[string]interface{}{
								{
									"from":      "15559876543",
									"id":        "wamid.int123",
									"timestamp": "1700000000",
									"type":      "interactive",
									"interactive": map[string]interface{}{
										"type": "button_reply",
										"button_reply": map[string]interface{}{
											"id":    "books::2",
											"title": "Próxima ▶",
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	adapter.ProcessWebhook(body)

	assert.Equal(t, "15559876543", received.ChatID)
	assert.Equal(t, "books::2", received.Action)
	assert.Empty(t, received.Text)
	assert.Equal(t, PlatformWhatsApp, received.Platform)
}

func TestWhatsAppAdapter_ProcessWebhook_NonTextIgnored(t *testing.T) {
	adapter, _ := NewWhatsAppAdapter("token", "phone-id", "verify-token", "test-secret")

	handlerCalled := false
	adapter.OnMessage(func(msg IncomingMessage) {
		handlerCalled = true
	})

	payload := map[string]interface{}{
		"object": "whatsapp_business_account",
		"entry": []map[string]interface{}{
			{
				"id": "ID",
				"changes": []map[string]interface{}{
					{
						"field": "messages",
						"value": map[string]interface{}{
							"messages": []map[string]interface{}{
								{
									"from":      "15559876543",
									"id":        "wamid.abc456",
									"timestamp": "1700000000",
									"type":      "image",
								},
							},
						},
					},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	adapter.ProcessWebhook(body)

	assert.False(t, handlerCalled, "handler should not be called for non-text messages")
}

func TestWhatsAppAdapter_ProcessWebhook_EmptyMessages(t *testing.T) {
	adapter, _ := NewWhatsAppAdapter("token", "phone-id", "verify-token", "test-secret")

	handlerCalled := false
	adapter.OnMessage(func(msg IncomingMessage) {
		handlerCalled = true
	})

	payload := map[string]interface{}{
		"object": "whatsapp_business_account",
		"entry": []map[string]interface{}{
			{
				"id": "ID",
				"changes": []map[string]interface{}{
					{
						"field": "messages",
						"value": map[string]interface{}{
							"messages": []map[string]interface{}{},
						},
					},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	adapter.ProcessWebhook(body)

	assert.False(t, handlerCalled)
}

func TestWhatsAppAdapter_ProcessWebhook_NoHandler(t *testing.T) {
	adapter, _ := NewWhatsAppAdapter("token", "phone-id", "verify-token", "test-secret")
	// No handler registered — should not panic

	payload := map[string]interface{}{
		"object": "whatsapp_business_account",
		"entry": []map[string]interface{}{
			{
				"id": "ID",
				"changes": []map[string]interface{}{
					{
						"field": "messages",
						"value": map[string]interface{}{
							"messages": []map[string]interface{}{
								{
									"from":      "15559876543",
									"id":        "wamid.abc789",
									"timestamp": "1700000000",
									"type":      "text",
									"text":      map[string]interface{}{"body": "hello"},
								},
							},
						},
					},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	assert.NotPanics(t, func() {
		adapter.ProcessWebhook(body)
	})
}

func TestWhatsAppAdapter_ProcessWebhook_InvalidJSON(t *testing.T) {
	adapter, _ := NewWhatsAppAdapter("token", "phone-id", "verify-token", "test-secret")

	handlerCalled := false
	adapter.OnMessage(func(msg IncomingMessage) {
		handlerCalled = true
	})

	adapter.ProcessWebhook([]byte(`{invalid json`))
	assert.False(t, handlerCalled)
}

func TestWhatsAppAdapter_ProcessWebhook_NonCommandMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	adapter, _ := NewWhatsAppAdapter("token", "phone-id", "verify-token", "test-secret")
	adapter.apiBaseURL = server.URL

	var received IncomingMessage
	adapter.OnMessage(func(msg IncomingMessage) {
		received = msg
	})

	payload := map[string]interface{}{
		"object": "whatsapp_business_account",
		"entry": []map[string]interface{}{
			{
				"id": "ID",
				"changes": []map[string]interface{}{
					{
						"field": "messages",
						"value": map[string]interface{}{
							"messages": []map[string]interface{}{
								{
									"from":      "15559876543",
									"id":        "wamid.abc000",
									"timestamp": "1700000000",
									"type":      "text",
									"text":      map[string]interface{}{"body": "what happens next in the book?"},
								},
							},
						},
					},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	adapter.ProcessWebhook(body)

	assert.Equal(t, "what happens next in the book?", received.Text)
	assert.False(t, received.IsCommand)
}

func TestWhatsAppAdapter_ProcessWebhook_StatusChangeIgnored(t *testing.T) {
	adapter, _ := NewWhatsAppAdapter("token", "phone-id", "verify-token", "test-secret")

	handlerCalled := false
	adapter.OnMessage(func(msg IncomingMessage) {
		handlerCalled = true
	})

	// Status updates have field "statuses", not "messages"
	payload := map[string]interface{}{
		"object": "whatsapp_business_account",
		"entry": []map[string]interface{}{
			{
				"id": "ID",
				"changes": []map[string]interface{}{
					{
						"field": "statuses",
						"value": map[string]interface{}{},
					},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	adapter.ProcessWebhook(body)

	assert.False(t, handlerCalled, "handler should not be called for status change webhooks")
}

// --- Dedup, Read Receipt, and Lifecycle tests ---

// buildWebhookPayload creates a WhatsApp webhook JSON payload with the given message ID and text
func buildWebhookPayload(t *testing.T, msgID, text string) []byte {
	t.Helper()
	payload := map[string]interface{}{
		"object": "whatsapp_business_account",
		"entry": []map[string]interface{}{
			{
				"id": "WHATSAPP_BUSINESS_ACCOUNT_ID",
				"changes": []map[string]interface{}{
					{
						"field": "messages",
						"value": map[string]interface{}{
							"messaging_product": "whatsapp",
							"metadata": map[string]interface{}{
								"display_phone_number": "15551234567",
								"phone_number_id":      "PHONE_NUMBER_ID",
							},
							"messages": []map[string]interface{}{
								{
									"from":      "15559876543",
									"id":        msgID,
									"timestamp": "1700000000",
									"type":      "text",
									"text":      map[string]interface{}{"body": text},
								},
							},
						},
					},
				},
			},
		},
	}
	body, err := json.Marshal(payload)
	require.NoError(t, err)
	return body
}

func TestWhatsAppAdapter_ProcessWebhook_Dedup(t *testing.T) {
	// Use a discard server so read receipt goroutine doesn't hit real API
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	adapter := createTestWhatsAppAdapter(t, server.URL)

	var callCount atomic.Int32
	adapter.OnMessage(func(msg IncomingMessage) {
		callCount.Add(1)
	})

	body := buildWebhookPayload(t, "wamid.duplicate123", "!start 1")

	// Process same message ID twice
	adapter.ProcessWebhook(body)
	adapter.ProcessWebhook(body)

	assert.Equal(t, int32(1), callCount.Load(), "handler should be called exactly once for duplicate message IDs")
}

func TestWhatsAppAdapter_ProcessWebhook_DedupDifferentIDs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	adapter := createTestWhatsAppAdapter(t, server.URL)

	var callCount atomic.Int32
	adapter.OnMessage(func(msg IncomingMessage) {
		callCount.Add(1)
	})

	adapter.ProcessWebhook(buildWebhookPayload(t, "wamid.first", "hello"))
	adapter.ProcessWebhook(buildWebhookPayload(t, "wamid.second", "world"))

	assert.Equal(t, int32(2), callCount.Load(), "handler should be called for each unique message ID")
}

func TestWhatsAppAdapter_DedupCleanup(t *testing.T) {
	adapter, err := NewWhatsAppAdapter("token", "phone-id", "verify-token", "app-secret")
	require.NoError(t, err)

	// Manually store an entry that's already expired (6 minutes old)
	adapter.seenMessages.Store("wamid.old", dedupEntry{seen: time.Now().Add(-6 * time.Minute)})
	// And one that's fresh (1 minute old)
	adapter.seenMessages.Store("wamid.fresh", dedupEntry{seen: time.Now().Add(-1 * time.Minute)})

	// Run cleanup logic directly (simulate what the ticker does)
	cutoff := time.Now().Add(-5 * time.Minute)
	adapter.seenMessages.Range(func(key, value interface{}) bool {
		if entry, ok := value.(dedupEntry); ok && entry.seen.Before(cutoff) {
			adapter.seenMessages.Delete(key)
		}
		return true
	})

	// Verify: old entry deleted, fresh entry remains
	_, oldExists := adapter.seenMessages.Load("wamid.old")
	_, freshExists := adapter.seenMessages.Load("wamid.fresh")
	assert.False(t, oldExists, "expired entry should be cleaned up")
	assert.True(t, freshExists, "fresh entry should remain")
}

func TestWhatsAppAdapter_ProcessWebhook_ReadReceipt(t *testing.T) {
	var readReceiptReceived atomic.Bool
	var receivedMsgID string
	var mu sync.Mutex

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var payload map[string]interface{}
		_ = json.Unmarshal(body, &payload)

		if status, ok := payload["status"]; ok && status == "read" {
			mu.Lock()
			receivedMsgID, _ = payload["message_id"].(string)
			mu.Unlock()
			readReceiptReceived.Store(true)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	adapter := createTestWhatsAppAdapter(t, server.URL)
	adapter.OnMessage(func(msg IncomingMessage) {
		// handler processes message
	})

	adapter.ProcessWebhook(buildWebhookPayload(t, "wamid.readreceipt123", "hello"))

	// Wait for fire-and-forget goroutine to complete (up to 2s)
	assert.Eventually(t, func() bool {
		return readReceiptReceived.Load()
	}, 2*time.Second, 50*time.Millisecond, "read receipt should be sent to Graph API")

	mu.Lock()
	assert.Equal(t, "wamid.readreceipt123", receivedMsgID)
	mu.Unlock()
}

func TestWhatsAppAdapter_ReadReceipt_FailureIgnored(t *testing.T) {
	// Server returns 500 for read receipt — should not affect handler
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"internal"}`))
	}))
	defer server.Close()

	adapter := createTestWhatsAppAdapter(t, server.URL)

	var handlerCalled atomic.Bool
	adapter.OnMessage(func(msg IncomingMessage) {
		handlerCalled.Store(true)
	})

	adapter.ProcessWebhook(buildWebhookPayload(t, "wamid.failreceipt", "!status"))

	assert.True(t, handlerCalled.Load(), "handler should still be called even when read receipt will fail")
}

func TestWhatsAppAdapter_Connect_AlreadyConnected(t *testing.T) {
	adapter, err := NewWhatsAppAdapter("token", "phone-id", "verify-token", "app-secret")
	require.NoError(t, err)

	err = adapter.Connect(context.Background())
	require.NoError(t, err)

	err = adapter.Connect(context.Background())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already connected")

	// Cleanup
	_ = adapter.Disconnect(context.Background())
}

func TestWhatsAppAdapter_Disconnect_NotConnected(t *testing.T) {
	adapter, err := NewWhatsAppAdapter("token", "phone-id", "verify-token", "app-secret")
	require.NoError(t, err)

	err = adapter.Disconnect(context.Background())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not connected")
}

// --- GetVerifyToken ---

func TestWhatsAppAdapter_GetVerifyToken(t *testing.T) {
	adapter, _ := NewWhatsAppAdapter("token", "phone-id", "my-verify-token", "app-secret")
	assert.Equal(t, "my-verify-token", adapter.GetVerifyToken())
}

// --- Document message handling tests ---

func TestWhatsAppAdapter_ProcessWebhook_DocumentMessage(t *testing.T) {
	mediaID := "wamid.media123"

	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		assert.Equal(t, "Bearer test-token", auth)

		switch r.URL.Path {
		case "/" + mediaID:
			// Step 1: Media ID resolution
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"url":       server.URL + "/cdn/test.pdf",
				"mime_type": "application/pdf",
				"file_size": 24,
				"id":        mediaID,
			})
		case "/cdn/test.pdf":
			// Step 2: CDN download
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write([]byte("%PDF-1.4\ntest pdf content"))
		case "/test-phone-id/messages":
			// Read receipt
			w.WriteHeader(http.StatusOK)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	adapter := createTestWhatsAppAdapter(t, server.URL)

	var received IncomingMessage
	adapter.OnMessage(func(msg IncomingMessage) {
		received = msg
	})

	payload := map[string]interface{}{
		"object": "whatsapp_business_account",
		"entry": []map[string]interface{}{
			{
				"id": "WHATSAPP_BUSINESS_ACCOUNT_ID",
				"changes": []map[string]interface{}{
					{
						"field": "messages",
						"value": map[string]interface{}{
							"messaging_product": "whatsapp",
							"metadata": map[string]interface{}{
								"display_phone_number": "15551234567",
								"phone_number_id":      "test-phone-id",
							},
							"messages": []map[string]interface{}{
								{
									"from":      "15559876543",
									"id":        "wamid.msg123",
									"timestamp": "1700000000",
									"type":      "document",
									"document": map[string]interface{}{
										"id":        mediaID,
										"filename":  "my-book.pdf",
										"mime_type": "application/pdf",
										"sha256":    "abc123",
									},
								},
							},
						},
					},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	adapter.ProcessWebhook(body)

	// Wait briefly for read receipt goroutine
	time.Sleep(50 * time.Millisecond)

	// Verify IncomingMessage fields
	assert.Equal(t, "15559876543", received.ChatID)
	assert.Equal(t, "15559876543", received.UserID)
	assert.Equal(t, PlatformWhatsApp, received.Platform)
	assert.False(t, received.IsCommand)
	assert.Empty(t, received.Text)

	// Verify FileUpload populated
	require.NotNil(t, received.FileUpload)
	assert.Equal(t, "my-book.pdf", received.FileUpload.Filename)
	assert.Equal(t, "application/pdf", received.FileUpload.MimeType)
	assert.Greater(t, received.FileUpload.Size, int64(0))

	// Note: temp file is cleaned up by ProcessWebhook after handler returns,
	// so it will already be removed by the time we check here.
	// The fact that FileUpload.URL was set (non-empty) and handler was called
	// with valid data proves the download worked.
	assert.NotEmpty(t, received.FileUpload.URL)
}

func TestWhatsAppAdapter_ProcessWebhook_NonPDFDocumentIgnored(t *testing.T) {
	adapter, _ := NewWhatsAppAdapter("test-token", "test-phone-id", "verify-token", "test-secret")

	handlerCalled := false
	adapter.OnMessage(func(msg IncomingMessage) {
		handlerCalled = true
	})

	payload := map[string]interface{}{
		"object": "whatsapp_business_account",
		"entry": []map[string]interface{}{
			{
				"id": "ID",
				"changes": []map[string]interface{}{
					{
						"field": "messages",
						"value": map[string]interface{}{
							"messages": []map[string]interface{}{
								{
									"from":      "15559876543",
									"id":        "wamid.msg456",
									"timestamp": "1700000000",
									"type":      "document",
									"document": map[string]interface{}{
										"id":        "wamid.media456",
										"filename":  "photo.jpg",
										"mime_type": "image/jpeg",
									},
								},
							},
						},
					},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	adapter.ProcessWebhook(body)

	assert.False(t, handlerCalled, "handler should NOT be called for non-PDF documents")
}

func TestWhatsAppAdapter_ProcessWebhook_DocumentMediaResolveFails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Return 401 for media resolve
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"Invalid token"}}`))
	}))
	defer server.Close()

	adapter := createTestWhatsAppAdapter(t, server.URL)

	handlerCalled := false
	adapter.OnMessage(func(msg IncomingMessage) {
		handlerCalled = true
	})

	payload := map[string]interface{}{
		"object": "whatsapp_business_account",
		"entry": []map[string]interface{}{
			{
				"id": "ID",
				"changes": []map[string]interface{}{
					{
						"field": "messages",
						"value": map[string]interface{}{
							"messages": []map[string]interface{}{
								{
									"from":      "15559876543",
									"id":        "wamid.msg789",
									"timestamp": "1700000000",
									"type":      "document",
									"document": map[string]interface{}{
										"id":        "wamid.media789",
										"filename":  "book.pdf",
										"mime_type": "application/pdf",
									},
								},
							},
						},
					},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	adapter.ProcessWebhook(body)

	assert.False(t, handlerCalled, "handler should NOT be called when media resolve fails")
}

func TestWhatsAppAdapter_ProcessWebhook_DocumentFileTooLarge(t *testing.T) {
	var notifyBody string // captures the user-facing message the adapter sends back
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			// The adapter's SendMessage notification to the user.
			b, _ := io.ReadAll(r.Body)
			notifyBody = string(b)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"messages":[{"id":"wamid.notify"}]}`))
			return
		}
		// Media resolve: return file_size exceeding the 50 MB limit.
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"url":       "https://cdn.example.com/huge.pdf",
			"mime_type": "application/pdf",
			"file_size": 51 * 1024 * 1024, // 51 MB — exceeds 50 MB limit
			"id":        "wamid.media-large",
		})
	}))
	defer server.Close()

	adapter := createTestWhatsAppAdapter(t, server.URL)

	handlerCalled := false
	adapter.OnMessage(func(msg IncomingMessage) {
		handlerCalled = true
	})

	payload := map[string]interface{}{
		"object": "whatsapp_business_account",
		"entry": []map[string]interface{}{
			{
				"id": "ID",
				"changes": []map[string]interface{}{
					{
						"field": "messages",
						"value": map[string]interface{}{
							"messages": []map[string]interface{}{
								{
									"from":      "15559876543",
									"id":        "wamid.msglarge",
									"timestamp": "1700000000",
									"type":      "document",
									"document": map[string]interface{}{
										"id":        "wamid.media-large",
										"filename":  "huge-book.pdf",
										"mime_type": "application/pdf",
									},
								},
							},
						},
					},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	adapter.ProcessWebhook(body)

	assert.False(t, handlerCalled, "handler should NOT be called for oversized files")
	// The user must be told, not silently dropped.
	assert.Contains(t, notifyBody, "grande demais")
	assert.Contains(t, notifyBody, "50 MB")
}

func TestWhatsAppAdapter_ProcessWebhook_DocumentDeduplication(t *testing.T) {
	mediaID := "wamid.media-dedup"

	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/" + mediaID:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"url":       server.URL + "/cdn/dedup.pdf",
				"mime_type": "application/pdf",
				"file_size": 10,
				"id":        mediaID,
			})
		case "/cdn/dedup.pdf":
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write([]byte("%PDF-1.4"))
		case "/test-phone-id/messages":
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	adapter := createTestWhatsAppAdapter(t, server.URL)

	var callCount atomic.Int32
	adapter.OnMessage(func(msg IncomingMessage) {
		callCount.Add(1)
	})

	payload := map[string]interface{}{
		"object": "whatsapp_business_account",
		"entry": []map[string]interface{}{
			{
				"id": "ID",
				"changes": []map[string]interface{}{
					{
						"field": "messages",
						"value": map[string]interface{}{
							"messages": []map[string]interface{}{
								{
									"from":      "15559876543",
									"id":        "wamid.msg-dedup",
									"timestamp": "1700000000",
									"type":      "document",
									"document": map[string]interface{}{
										"id":        mediaID,
										"filename":  "book.pdf",
										"mime_type": "application/pdf",
									},
								},
							},
						},
					},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)

	// Send same webhook twice
	adapter.ProcessWebhook(body)
	time.Sleep(50 * time.Millisecond)
	adapter.ProcessWebhook(body)
	time.Sleep(50 * time.Millisecond)

	assert.Equal(t, int32(1), callCount.Load(), "handler should only be called once (second call deduplicated)")
}

func TestWhatsAppAdapter_ProcessWebhook_DocumentMissingMediaID(t *testing.T) {
	adapter, _ := NewWhatsAppAdapter("test-token", "test-phone-id", "verify-token", "test-secret")

	handlerCalled := false
	adapter.OnMessage(func(msg IncomingMessage) {
		handlerCalled = true
	})

	payload := map[string]interface{}{
		"object": "whatsapp_business_account",
		"entry": []map[string]interface{}{
			{
				"id": "ID",
				"changes": []map[string]interface{}{
					{
						"field": "messages",
						"value": map[string]interface{}{
							"messages": []map[string]interface{}{
								{
									"from":      "15559876543",
									"id":        "wamid.msg-noid",
									"timestamp": "1700000000",
									"type":      "document",
									"document": map[string]interface{}{
										"id":        "",
										"filename":  "book.pdf",
										"mime_type": "application/pdf",
									},
								},
							},
						},
					},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	adapter.ProcessWebhook(body)

	assert.False(t, handlerCalled, "handler should NOT be called when document media ID is empty")
}
