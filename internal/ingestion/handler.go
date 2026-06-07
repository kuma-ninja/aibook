package ingestion

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// MaxUploadBytes caps multipart bodies the handler will accept.
// 50 MB is generous for typical PDFs and protects against accidental floods.
const MaxUploadBytes = 50 * 1024 * 1024

// NewIngestHandler returns an http.HandlerFunc backed by the given Service.
//
// Expects multipart/form-data with:
//
//	file           : the PDF (required)
//	owner_user_id  : optional, omit for public library
//	title          : optional, defaults to filename without ".pdf"
//	author         : optional, defaults to "Unknown Author"
//	chunk_size     : optional integer
func NewIngestHandler(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, MaxUploadBytes)
		if err := r.ParseMultipartForm(MaxUploadBytes); err != nil {
			http.Error(w, "invalid multipart form: "+err.Error(), http.StatusBadRequest)
			return
		}

		file, header, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "missing 'file' field", http.StatusBadRequest)
			return
		}
		defer func() { _ = file.Close() }()

		tmpPath, err := stashUpload(file, header.Filename)
		if err != nil {
			log.Printf("ingest: stash upload: %v", err)
			http.Error(w, "failed to stash upload", http.StatusInternalServerError)
			return
		}
		defer func() { _ = os.Remove(tmpPath) }()

		title := strings.TrimSpace(r.FormValue("title"))
		if title == "" {
			title = strings.TrimSuffix(header.Filename, filepath.Ext(header.Filename))
		}

		author := strings.TrimSpace(r.FormValue("author"))

		var owner *string
		if v := strings.TrimSpace(r.FormValue("owner_user_id")); v != "" {
			owner = &v
		}

		var chunkSize int
		if v := strings.TrimSpace(r.FormValue("chunk_size")); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 {
				chunkSize = n
			}
		}

		req := Request{
			PDFPath:     tmpPath,
			BlobName:    header.Filename,
			Title:       title,
			Author:      author,
			Category:    strings.TrimSpace(r.FormValue("category")),
			OwnerUserID: owner,
			ChunkSize:   chunkSize,
		}
		result, err := svc.Ingest(r.Context(), req)
		if err != nil {
			log.Printf("ingest: %v", err)
			http.Error(w, "ingestion failed: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(result)
	}
}

// stashUpload writes the multipart file part to a temp file on disk so the PDF
// parser (which reads by path) can use it.
func stashUpload(src io.Reader, suggestedName string) (string, error) {
	ext := filepath.Ext(suggestedName)
	if ext == "" {
		ext = ".pdf"
	}
	tmp, err := os.CreateTemp("", "aibook-ingest-*"+ext)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(tmp, src); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return "", err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmp.Name())
		return "", err
	}
	return tmp.Name(), nil
}
