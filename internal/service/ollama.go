package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// OllamaService implements OllamaClient interface
type OllamaService struct {
	host   string
	model  string
	client *http.Client
}

// NewOllamaClient creates a new Ollama client
func NewOllamaClient(host, model string) *OllamaService {
	return &OllamaService{
		host:  host,
		model: model,
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// Generate sends a prompt to Ollama and gets a response
func (o *OllamaService) Generate(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	messages := []ChatMessage{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}

	return o.Chat(ctx, messages)
}

// Chat sends a conversation to Ollama
func (o *OllamaService) Chat(ctx context.Context, messages []ChatMessage) (string, error) {
	// Convert our ChatMessage to Ollama's format
	ollamaMessages := make([]map[string]string, len(messages))
	for i, msg := range messages {
		ollamaMessages[i] = map[string]string{
			"role":    msg.Role,
			"content": msg.Content,
		}
	}

	requestBody := map[string]interface{}{
		"model":    o.model,
		"messages": ollamaMessages,
		"stream":   false,
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/api/chat", o.host)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := o.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("ollama returned status %d: %s", resp.StatusCode, string(body))
	}

	var response struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return response.Message.Content, nil
}

// IsAvailable checks if Ollama is running and accessible
func (o *OllamaService) IsAvailable(ctx context.Context) (bool, error) {
	url := fmt.Sprintf("%s/api/tags", o.host)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return false, err
	}

	resp, err := o.client.Do(req)
	if err != nil {
		return false, err
	}
	defer func() { _ = resp.Body.Close() }()

	return resp.StatusCode == http.StatusOK, nil
}
