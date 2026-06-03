package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// FoundryAgentService invokes Azure AI Foundry agents via the OpenAI Responses API
// using agent_reference. Both the router and the Q&A agent are addressed through
// the same project endpoint; only the agent name + version differ per call.
type FoundryAgentService struct {
	endpoint string
	apiKey   string
	client   *http.Client
}

// NewFoundryAgentService constructs a Foundry client.
// endpoint must be the project endpoint, e.g.
// https://<resource>.services.ai.azure.com/api/projects/<project>
func NewFoundryAgentService(endpoint, apiKey string) *FoundryAgentService {
	return &FoundryAgentService{
		endpoint: strings.TrimRight(endpoint, "/"),
		apiKey:   apiKey,
		client:   &http.Client{Timeout: 60 * time.Second},
	}
}

// AgentResponse is what the model returned for one Responses-API call.
// Exactly one of Text or ToolCall will be set in normal use; both empty means
// the agent produced no actionable output.
type AgentResponse struct {
	Text     string
	ToolCall *ToolCall
}

// InvokeAgent calls the named Foundry agent with a single user message and
// returns either the agent's text reply or the function tool it chose to call.
func (f *FoundryAgentService) InvokeAgent(ctx context.Context, agentName, agentVersion, userInput string) (*AgentResponse, error) {
	agentRef := map[string]any{
		"type": "agent_reference",
		"name": agentName,
	}
	if agentVersion != "" {
		agentRef["version"] = agentVersion
	}

	body := map[string]any{
		"input": []map[string]string{
			{"role": "user", "content": userInput},
		},
		"agent_reference": agentRef,
	}

	jsonData, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	url := f.endpoint + "/openai/v1/responses"
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api-key", f.apiKey)

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("foundry returned status %d: %s", resp.StatusCode, string(raw))
	}

	var parsed struct {
		Output []struct {
			Type      string `json:"type"`
			Name      string `json:"name"`
			Arguments string `json:"arguments"`
			Content   []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	out := &AgentResponse{}
	for _, item := range parsed.Output {
		switch item.Type {
		case "function_call":
			args := map[string]any{}
			if item.Arguments != "" {
				if err := json.Unmarshal([]byte(item.Arguments), &args); err != nil {
					return nil, fmt.Errorf("parse tool arguments %q: %w", item.Arguments, err)
				}
			}
			out.ToolCall = &ToolCall{Name: item.Name, Arguments: args}
			return out, nil
		case "message":
			var sb strings.Builder
			for _, c := range item.Content {
				if c.Type == "output_text" {
					sb.WriteString(c.Text)
				}
			}
			out.Text = sb.String()
		}
	}

	return out, nil
}

// IsAvailable pings the project endpoint to confirm the key is accepted.
func (f *FoundryAgentService) IsAvailable(ctx context.Context) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", f.endpoint+"/openai/v1/models", nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("api-key", f.apiKey)

	resp, err := f.client.Do(req)
	if err != nil {
		return false, err
	}
	defer func() { _ = resp.Body.Close() }()

	return resp.StatusCode == http.StatusOK, nil
}
