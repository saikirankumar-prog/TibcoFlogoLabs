package orderpulse

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// VerifyWebhookHMAC validates an "sha256=<hex>" header against rawBody using constant-time hmac.Equal.
func VerifyWebhookHMAC(rawBody, sigHeader, secret string) bool {
	if secret == "" || sigHeader == "" {
		return false
	}
	const prefix = "sha256="
	if !strings.HasPrefix(sigHeader, prefix) {
		return false
	}
	sigBytes, err := hex.DecodeString(strings.TrimPrefix(sigHeader, prefix))
	if err != nil || len(sigBytes) == 0 {
		return false
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(rawBody))
	expected := mac.Sum(nil)

	return hmac.Equal(sigBytes, expected)
}

// MaskSensitiveId masks a phone/ID string to "***-***-<last4>", handling short, empty, and unicode inputs safely.
func MaskSensitiveId(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	runes := []rune(trimmed)
	if len(runes) < 4 {
		return "***-***-****"
	}
	last4 := string(runes[len(runes)-4:])
	return "***-***-" + last4
}