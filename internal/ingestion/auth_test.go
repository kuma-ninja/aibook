package ingestion

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAPIKeyAuth(t *testing.T) {
	const key = "s3cr3t"

	mw := APIKeyAuth(key)
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))

	cases := []struct {
		name       string
		header     map[string]string
		wantStatus int
	}{
		{
			name:       "matching X-API-Key",
			header:     map[string]string{"X-API-Key": key},
			wantStatus: http.StatusOK,
		},
		{
			name:       "matching Authorization: ApiKey",
			header:     map[string]string{"Authorization": "ApiKey " + key},
			wantStatus: http.StatusOK,
		},
		{
			name:       "wrong key",
			header:     map[string]string{"X-API-Key": "nope"},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "no header",
			header:     nil,
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/ingest", nil)
			for k, v := range tc.header {
				req.Header.Set(k, v)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			assert.Equal(t, tc.wantStatus, rec.Code)
		})
	}
}

func TestAPIKeyAuth_UnconfiguredServer(t *testing.T) {
	// If no key is set we should fail closed.
	mw := APIKeyAuth("")
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/ingest", nil)
	req.Header.Set("X-API-Key", "anything")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code,
		"missing server-side key must not be treated as 'anything goes'")
}
