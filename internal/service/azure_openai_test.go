package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAzureOpenAIChat_HappyPath(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Contains(t, r.URL.Path, "/openai/deployments/test-deploy/chat/completions")
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "test-key", r.Header.Get("api-key"))
		assert.Equal(t, "2024-02-01", r.URL.Query().Get("api-version"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		var body map[string]interface{}
		err := json.NewDecoder(r.Body).Decode(&body)
		require.NoError(t, err)

		messages, ok := body["messages"].([]interface{})
		require.True(t, ok)
		assert.Len(t, messages, 2)

		w.Header().Set("Content-Type", "application/json")
		err = json.NewEncoder(w).Encode(map[string]interface{}{
			"choices": []map[string]interface{}{
				{
					"message": map[string]string{
						"content": "Azure says hello",
					},
				},
			},
		})
		require.NoError(t, err)
	}))
	defer server.Close()

	client := NewAzureOpenAIClient(server.URL, "test-key", "test-deploy", "2024-02-01")
	ctx := context.Background()

	result, err := client.Chat(ctx, []ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "hi"},
	})

	require.NoError(t, err)
	assert.Equal(t, "Azure says hello", result)
}

func TestAzureOpenAIGenerate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))

		messages, ok := body["messages"].([]interface{})
		require.True(t, ok)
		assert.Len(t, messages, 2)

		msg0, ok := messages[0].(map[string]interface{})
		require.True(t, ok)
		msg1, ok := messages[1].(map[string]interface{})
		require.True(t, ok)
		assert.Equal(t, "system", msg0["role"])
		assert.Equal(t, "user", msg1["role"])

		w.Header().Set("Content-Type", "application/json")
		require.NoError(t, json.NewEncoder(w).Encode(map[string]interface{}{
			"choices": []map[string]interface{}{
				{
					"message": map[string]string{
						"content": "Azure generated",
					},
				},
			},
		}))
	}))
	defer server.Close()

	client := NewAzureOpenAIClient(server.URL, "test-key", "test-deploy", "2024-02-01")
	ctx := context.Background()

	result, err := client.Generate(ctx, "sys", "user")

	require.NoError(t, err)
	assert.Equal(t, "Azure generated", result)
}

func TestAzureOpenAIChat_ErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte("rate limited"))
	}))
	defer server.Close()

	client := NewAzureOpenAIClient(server.URL, "test-key", "test-deploy", "2024-02-01")
	ctx := context.Background()

	_, err := client.Chat(ctx, []ChatMessage{{Role: "user", Content: "hi"}})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "status 429")
}

func TestAzureOpenAIChat_EmptyChoices(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		require.NoError(t, json.NewEncoder(w).Encode(map[string]interface{}{
			"choices": []interface{}{},
		}))
	}))
	defer server.Close()

	client := NewAzureOpenAIClient(server.URL, "test-key", "test-deploy", "2024-02-01")
	ctx := context.Background()

	_, err := client.Chat(ctx, []ChatMessage{{Role: "user", Content: "hi"}})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "no choices")
}

func TestAzureOpenAIChat_MalformedJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("broken"))
	}))
	defer server.Close()

	client := NewAzureOpenAIClient(server.URL, "test-key", "test-deploy", "2024-02-01")
	ctx := context.Background()

	_, err := client.Chat(ctx, []ChatMessage{{Role: "user", Content: "hi"}})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to decode")
}

func TestAzureOpenAIIsAvailable_Up(t *testing.T) {
	var receivedAPIKey string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedAPIKey = r.Header.Get("api-key")
		assert.Equal(t, "GET", r.Method)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewAzureOpenAIClient(server.URL, "test-key", "test-deploy", "2024-02-01")
	ctx := context.Background()

	available, err := client.IsAvailable(ctx)

	require.NoError(t, err)
	assert.True(t, available)
	assert.Equal(t, "test-key", receivedAPIKey, "server should receive api-key header")
}

func TestAzureOpenAIIsAvailable_Down(t *testing.T) {
	client := NewAzureOpenAIClient("http://localhost:1", "test-key", "test-deploy", "2024-02-01")
	ctx := context.Background()

	available, err := client.IsAvailable(ctx)

	assert.False(t, available)
	assert.Error(t, err)
}

func TestNewAzureOpenAIClient_TrimsTrailingSlash(t *testing.T) {
	client := NewAzureOpenAIClient("https://example.com/", "key", "deploy", "v1")

	assert.Equal(t, "https://example.com", client.endpoint)
}
