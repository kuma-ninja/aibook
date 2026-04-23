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

func TestOllamaChat_HappyPath(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/chat", r.URL.Path)
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		var body map[string]interface{}
		err := json.NewDecoder(r.Body).Decode(&body)
		require.NoError(t, err)

		assert.Equal(t, "test-model", body["model"])
		assert.Equal(t, false, body["stream"])
		messages, ok := body["messages"].([]interface{})
		require.True(t, ok)
		assert.Len(t, messages, 2)

		w.Header().Set("Content-Type", "application/json")
		err = json.NewEncoder(w).Encode(map[string]interface{}{
			"message": map[string]string{
				"content": "Hello from AI!",
			},
		})
		require.NoError(t, err)
	}))
	defer server.Close()

	client := NewOllamaClient(server.URL, "test-model")
	ctx := context.Background()

	result, err := client.Chat(ctx, []ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "hi"},
	})

	require.NoError(t, err)
	assert.Equal(t, "Hello from AI!", result)
}

func TestOllamaGenerate(t *testing.T) {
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
			"message": map[string]string{
				"content": "Generated response",
			},
		}))
	}))
	defer server.Close()

	client := NewOllamaClient(server.URL, "test-model")
	ctx := context.Background()

	result, err := client.Generate(ctx, "system prompt", "user question")

	require.NoError(t, err)
	assert.Equal(t, "Generated response", result)
}

func TestOllamaChat_ErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("model not found"))
	}))
	defer server.Close()

	client := NewOllamaClient(server.URL, "test-model")
	ctx := context.Background()

	_, err := client.Chat(ctx, []ChatMessage{{Role: "user", Content: "hi"}})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "status 500")
}

func TestOllamaChat_MalformedJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("not json"))
	}))
	defer server.Close()

	client := NewOllamaClient(server.URL, "test-model")
	ctx := context.Background()

	_, err := client.Chat(ctx, []ChatMessage{{Role: "user", Content: "hi"}})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to decode")
}

func TestOllamaIsAvailable_Up(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/tags", r.URL.Path)
		assert.Equal(t, "GET", r.Method)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewOllamaClient(server.URL, "test-model")
	ctx := context.Background()

	available, err := client.IsAvailable(ctx)

	require.NoError(t, err)
	assert.True(t, available)
}

func TestOllamaIsAvailable_Down(t *testing.T) {
	client := NewOllamaClient("http://localhost:1", "test-model")
	ctx := context.Background()

	available, err := client.IsAvailable(ctx)

	assert.False(t, available)
	assert.Error(t, err)
}

func TestOllamaIsAvailable_NonOK(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client := NewOllamaClient(server.URL, "test-model")
	ctx := context.Background()

	available, err := client.IsAvailable(ctx)

	require.NoError(t, err)
	assert.False(t, available)
}
