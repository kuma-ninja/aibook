package service

import "context"

// IngestRequest describes a single PDF to send through the ingestion pipeline.
type IngestRequest struct {
	PDFPath     string  // local path to the downloaded PDF
	Filename    string  // original filename (becomes the blob name)
	Title       string  // optional; ingestion service falls back to filename
	Author      string  // optional; ingestion service falls back to "Unknown Author"
	Category    string  // optional; e.g. "literatura-brasileira"
	OwnerUserID *string // nil = public, set = private to that user
}

// IngestResult mirrors what the ingestion service returns on success.
type IngestResult struct {
	BookID      string  `json:"book_id"`
	Title       string  `json:"title"`
	Category    string  `json:"category,omitempty"`
	Chunks      int     `json:"chunks"`
	BlobURL     string  `json:"blob_url"`
	OwnerUserID *string `json:"owner_user_id"`
}

// IngestionClient is the abstraction the bot's upload path depends on.
//
// In the single-binary deployment, this is satisfied by LocalIngestionClient
// (in-process call into the ingestion service). The interface is preserved so
// tests can supply a mock without standing up the real pipeline.
type IngestionClient interface {
	Ingest(ctx context.Context, req IngestRequest) (*IngestResult, error)
}
