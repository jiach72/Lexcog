package utils

import (
	"strings"
	"testing"
)

func TestGenerateNonceUsesExpectedLengthAndAlphabet(t *testing.T) {
	nonce, err := generateNonce(nonceLength)
	if err != nil {
		t.Fatalf("generateNonce: %v", err)
	}
	if len(nonce) != nonceLength {
		t.Fatalf("nonce length = %d, want %d", len(nonce), nonceLength)
	}
	for _, ch := range nonce {
		if !strings.ContainsRune(nonceChars, ch) {
			t.Fatalf("nonce contains unexpected character %q in %q", ch, nonce)
		}
	}
}

func TestSignIncludesNonce(t *testing.T) {
	headers := Sign("app", "secret", "request-1", `{"hello":"world"}`)
	nonce := headers["X-Nonce"]
	if len(nonce) != nonceLength {
		t.Fatalf("X-Nonce length = %d, want %d", len(nonce), nonceLength)
	}
}
