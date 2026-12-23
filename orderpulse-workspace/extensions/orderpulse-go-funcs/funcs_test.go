package orderpulse

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func computeTestSig(body, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(body))
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func TestVerifyWebhookHMAC(t *testing.T) {
	secret := "super-secret-key"
	body := `{"customerId":"cust-1","customerPhone":"+1-415-555-1234"}`
	validSig := computeTestSig(body, secret)

	tests := []struct {
		name      string
		rawBody   string
		sigHeader string
		secret    string
		want      bool
	}{
		{"valid signature", body, validSig, secret, true},
		{"tampered body", `{"customerId":"cust-2"}`, validSig, secret, false},
		{"wrong secret", body, validSig, "wrong-secret", false},
		{"missing sha256 prefix", body, validSig[7:], secret, false},
		{"invalid hex", body, "sha256=zzzz", secret, false},
		{"empty signature", body, "", secret, false},
		{"empty secret", body, validSig, "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := VerifyWebhookHMAC(tc.rawBody, tc.sigHeader, tc.secret)
			if got != tc.want {
				t.Fatalf("VerifyWebhookHMAC() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestMaskSensitiveId(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{"standard US phone", "+1-415-555-1234", "***-***-1234"},
		{"digits only", "9876543210", "***-***-3210"},
		{"exact 4 chars", "1234", "***-***-1234"},
		{"short phone", "123", "***-***-****"},
		{"unicode input", "☎-123-αβγδ", "***-***-αβγδ"},
		{"empty input", "", ""},
		{"whitespace only", "   ", ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := MaskSensitiveId(tc.raw)
			if got != tc.want {
				t.Fatalf("MaskSensitiveId(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}