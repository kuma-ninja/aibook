package adapters

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// ValidateSignature verifies the X-Hub-Signature-256 header against the request body.
// Per D-03: standalone function in WhatsApp adapter package, called before any processing.
// Per D-04: returns false for invalid signatures (caller returns 403, no body logging).
// Uses hmac.Equal for constant-time comparison to prevent timing attacks.
func (wa *WhatsAppAdapter) ValidateSignature(body []byte, signatureHeader string) bool {
	if !strings.HasPrefix(signatureHeader, "sha256=") {
		return false
	}

	receivedSig := signatureHeader[7:] // Strip "sha256=" prefix

	mac := hmac.New(sha256.New, []byte(wa.appSecret))
	mac.Write(body)
	expectedSig := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(receivedSig), []byte(expectedSig))
}
