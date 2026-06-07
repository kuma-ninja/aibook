package service

import (
	"context"
	"path/filepath"

	"github.com/kuma-ninja/aibook/internal/ingestion"
)

// LocalIngestionClient implements IngestionClient by calling the ingestion
// service in-process. Used when the bot and the ingestion code run inside
// the same binary (the default single-process deployment).
type LocalIngestionClient struct {
	svc *ingestion.Service
}

// NewLocalIngestionClient wraps an ingestion.Service so the bot can call it
// without going through HTTP.
func NewLocalIngestionClient(svc *ingestion.Service) *LocalIngestionClient {
	return &LocalIngestionClient{svc: svc}
}

// Ingest forwards to ingestion.Service.Ingest, translating the request and
// result types so callers depend only on the service package.
func (c *LocalIngestionClient) Ingest(ctx context.Context, req IngestRequest) (*IngestResult, error) {
	result, err := c.svc.Ingest(ctx, ingestion.Request{
		PDFPath:     req.PDFPath,
		BlobName:    blobNameFor(req.Filename),
		Title:       req.Title,
		Author:      req.Author,
		Category:    req.Category,
		OwnerUserID: req.OwnerUserID,
	})
	if err != nil {
		return nil, err
	}
	return &IngestResult{
		BookID:      result.BookID,
		Title:       result.Title,
		Category:    result.Category,
		Chunks:      result.Chunks,
		BlobURL:     result.BlobURL,
		OwnerUserID: result.OwnerUserID,
	}, nil
}

// blobNameFor sanitises a filename for use as a blob name (Azure rejects '/'
// and some other separators). For now we just take the basename.
func blobNameFor(filename string) string {
	if filename == "" {
		return "upload.pdf"
	}
	return filepath.Base(filename)
}
