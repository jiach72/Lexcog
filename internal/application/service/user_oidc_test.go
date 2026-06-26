package service

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/config"
	"github.com/golang-jwt/jwt/v5"
)

func TestOIDCStateStoreConsumesOnce(t *testing.T) {
	store := newOIDCStateStore(time.Minute)
	store.put("state-1", "nonce-1", "http://localhost/callback")

	got, ok := store.consume("state-1")
	if !ok {
		t.Fatal("expected first consume to succeed")
	}
	if got.nonce != "nonce-1" || got.redirectURI != "http://localhost/callback" {
		t.Fatalf("unexpected stored state: %+v", got)
	}
	if _, ok := store.consume("state-1"); ok {
		t.Fatal("expected replay consume to fail")
	}
}

func TestOIDCStateStoreRejectsExpired(t *testing.T) {
	store := newOIDCStateStore(-time.Second)
	store.put("state-1", "nonce-1", "http://localhost/callback")

	if _, ok := store.consume("state-1"); ok {
		t.Fatal("expected expired state to be rejected")
	}
}

func TestVerifyOIDCIDTokenValidatesClaimsAndSignature(t *testing.T) {
	key := mustRSAKey(t)
	jwksServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(oidcJWKSet{Keys: []oidcJWK{rsaJWK("kid-1", &key.PublicKey)}})
	}))
	defer jwksServer.Close()

	svc := &userService{}
	cfg := &config.OIDCAuthConfig{
		IssuerURL: "https://issuer.example.com",
		ClientID:  "lexcog-client",
		JWKSURI:   jwksServer.URL,
	}

	token := signOIDCTestToken(t, key, "kid-1", jwt.MapClaims{
		"iss":   "https://issuer.example.com",
		"aud":   "lexcog-client",
		"sub":   "user-1",
		"email": "alice@example.com",
		"nonce": "nonce-1",
		"iat":   time.Now().Add(-time.Minute).Unix(),
		"exp":   time.Now().Add(time.Hour).Unix(),
	})

	claims, err := svc.verifyOIDCIDToken(context.Background(), cfg, token, "nonce-1")
	if err != nil {
		t.Fatalf("verifyOIDCIDToken returned error: %v", err)
	}
	if claims["email"] != "alice@example.com" {
		t.Fatalf("claims email = %v", claims["email"])
	}
}

func TestVerifyOIDCIDTokenRejectsNonceAudienceIssuerAndExpiry(t *testing.T) {
	key := mustRSAKey(t)
	jwksServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(oidcJWKSet{Keys: []oidcJWK{rsaJWK("kid-1", &key.PublicKey)}})
	}))
	defer jwksServer.Close()

	svc := &userService{}
	cfg := &config.OIDCAuthConfig{
		IssuerURL: "https://issuer.example.com",
		ClientID:  "lexcog-client",
		JWKSURI:   jwksServer.URL,
	}

	cases := []struct {
		name          string
		claims        jwt.MapClaims
		expectedNonce string
	}{
		{
			name: "wrong nonce",
			claims: jwt.MapClaims{
				"iss": "https://issuer.example.com", "aud": "lexcog-client",
				"sub": "user-1", "nonce": "wrong",
				"iat": time.Now().Add(-time.Minute).Unix(), "exp": time.Now().Add(time.Hour).Unix(),
			},
			expectedNonce: "nonce-1",
		},
		{
			name: "wrong audience",
			claims: jwt.MapClaims{
				"iss": "https://issuer.example.com", "aud": "other-client",
				"sub": "user-1", "nonce": "nonce-1",
				"iat": time.Now().Add(-time.Minute).Unix(), "exp": time.Now().Add(time.Hour).Unix(),
			},
			expectedNonce: "nonce-1",
		},
		{
			name: "wrong issuer",
			claims: jwt.MapClaims{
				"iss": "https://evil.example.com", "aud": "lexcog-client",
				"sub": "user-1", "nonce": "nonce-1",
				"iat": time.Now().Add(-time.Minute).Unix(), "exp": time.Now().Add(time.Hour).Unix(),
			},
			expectedNonce: "nonce-1",
		},
		{
			name: "expired",
			claims: jwt.MapClaims{
				"iss": "https://issuer.example.com", "aud": "lexcog-client",
				"sub": "user-1", "nonce": "nonce-1",
				"iat": time.Now().Add(-2 * time.Hour).Unix(), "exp": time.Now().Add(-time.Hour).Unix(),
			},
			expectedNonce: "nonce-1",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			token := signOIDCTestToken(t, key, "kid-1", tc.claims)
			if _, err := svc.verifyOIDCIDToken(context.Background(), cfg, token, tc.expectedNonce); err == nil {
				t.Fatal("expected validation to fail")
			}
		})
	}
}

func mustRSAKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func signOIDCTestToken(t *testing.T, key *rsa.PrivateKey, kid string, claims jwt.MapClaims) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = kid
	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return signed
}

func rsaJWK(kid string, key *rsa.PublicKey) oidcJWK {
	return oidcJWK{
		Kty: "RSA",
		Kid: kid,
		Use: "sig",
		Alg: "RS256",
		N:   base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
		E:   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
	}
}
