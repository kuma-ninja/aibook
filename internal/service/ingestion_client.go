package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"
)

// IngestRequest describes a single PDF to forward to the ingestion service.
type IngestRequest struct {
	PDFPath     string  // local path to the downloaded PDF
	Filename    string  // original filename (becomes the blob name)
	Title       string  // optional; ingestion service falls back to filename
	Author      string  // optional; ingestion service falls back to "Unknown Author"
	OwnerUserID *string // nil = public, set = private to that user
}

// IngestResult mirrors what the ingestion service returns on success.
type IngestResult struct {
	BookID      string  `json:"book_id"`
	Title       string  `json:"title"`
	Chunks      int     `json:"chunks"`
	BlobURL     string  `json:"blob_url"`
	OwnerUserID *string `json:"owner_user_id"`
}

// IngestionClient calls the ingestion service to register a PDF.
// Implementations are responsible for transport + auth; the bot orchestrator
// depends only on this interface so it can be mocked in tests.
type IngestionClient interface {
	Ingest(ctx context.Context, req IngestRequest) (*IngestResult, error)
}

// HTTPIngestionClient POSTs multipart bodies to /ingest using an X-API-Key header.
//
// Phase 4 uses a shared API key. When Phase 5 introduces a Managed Identity for
// the bot's Container App, this client gains a sibling that swaps the key for a
// bearer token; nothing else has to change.
type HTTPIngestionClient struct {
	BaseURL string
	APIKey  string
	HTTP    *http.Client
}

// NewHTTPIngestionClient constructs a client with a sensible default timeout.
func NewHTTPIngestionClient(baseURL, apiKey string) *HTTPIngestionClient {
	return &HTTPIngestionClient{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  apiKey,
		HTTP:    &http.Client{Timeout: 5 * time.Minute},
	}
}

// Ingest opens the PDF at req.PDFPath and POSTs it to the ingestion service.
func (c *HTTPIngestionClient) Ingest(ctx context.Context, req IngestRequest) (*IngestResult, error) {
	if c.BaseURL == "" {
		return nil, fmt.Errorf("ingestion base URL is empty")
	}
	if c.APIKey == "" {
		return nil, fmt.Errorf("ingestion api key is empty")
	}

	f, err := os.Open(req.PDFPath)
	if err != nil {
		return nil, fmt.Errorf("open pdf: %w", err)
	}
	defer func() { _ = f.Close() }()

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)

	if err := writeField(mw, "title", req.Title); err != nil {
		return nil, err
	}
	if err := writeField(mw, "author", req.Author); err != nil {
		return nil, err
	}
	if req.OwnerUserID != nil {
		if err := writeField(mw, "owner_user_id", *req.OwnerUserID); err != nil {
			return nil, err
		}
	}

	part, err := mw.CreateFormFile("file", req.Filename)
	if err != nil {
		return nil, fmt.Errorf("multipart file part: %w", err)
	}
	if _, err := io.Copy(part, f); err != nil {
		return nil, fmt.Errorf("copy pdf into multipart: %w", err)
	}
	if err := mw.Close(); err != nil {
		return nil, fmt.Errorf("close multipart: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/ingest", &body)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", mw.FormDataContentType())
	httpReq.Header.Set("X-API-Key", c.APIKey)

	resp, err := c.HTTP.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ingestion returned status %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var result IngestResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &result, nil
}

// writeField writes a non-empty form field; empty values are skipped so the
// server side can apply its own defaults.
func writeField(mw *multipart.Writer, name, value string) error {
	if value == "" {
		return nil
	}
	if err := mw.WriteField(name, value); err != nil {
		return fmt.Errorf("write field %q: %w", name, err)
	}
	return nil
}
