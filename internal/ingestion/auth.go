package ingestion

import (
	"crypto/subtle"
	"net/http"
)

// APIKeyAuth returns middleware that enforces an X-API-Key (or Authorization:
// ApiKey <key>) header matching the configured key.
//
// Entra ID JWT validation is added in a separate middleware in Phase 4 — this
// middleware is the admin-curl path and the temporary bot path until MI is wired.
func APIKeyAuth(expectedKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if expectedKey == "" {
				http.Error(w, "ingestion api key not configured", http.StatusInternalServerError)
				return
			}
			provided := r.Header.Get("X-API-Key")
			if provided == "" {
				// fallback: Authorization: ApiKey <key>
				if auth := r.Header.Get("Authorization"); len(auth) > 7 && auth[:7] == "ApiKey " {
					provided = auth[7:]
				}
			}
			if subtle.ConstantTimeCompare([]byte(provided), []byte(expectedKey)) != 1 {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
