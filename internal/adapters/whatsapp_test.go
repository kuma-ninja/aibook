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
}

func TestWhatsAppAdapter_Disconnect(t *testing.T) {
	adapter, err := NewWhatsAppAdapter("token", "phone-id", "verify-token", "app-secret")
	require.NoError(t, err)

	err = adapter.Disconnect(context.Background())
	assert.NoError(t, err)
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
		json.Unmarshal(body, &receivedBody)

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"messaging_product":"whatsapp","messages":[{"id":"wamid.xxx"}]}`))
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

func TestWhatsAppAdapter_SendMessage_APIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":{"message":"Invalid recipient","type":"OAuthException","code":100}}`))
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
		w.Write([]byte(`{"error":{"message":"Internal error"}}`))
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
	adapter, _ := NewWhatsAppAdapter("token", "phone-id", "verify-token", "test-secret")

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
	adapter, _ := NewWhatsAppAdapter("token", "phone-id", "verify-token", "test-secret")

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

// --- GetVerifyToken ---

func TestWhatsAppAdapter_GetVerifyToken(t *testing.T) {
	adapter, _ := NewWhatsAppAdapter("token", "phone-id", "my-verify-token", "app-secret")
	assert.Equal(t, "my-verify-token", adapter.GetVerifyToken())
}
