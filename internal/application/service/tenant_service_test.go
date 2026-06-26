package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
)

type tenantServiceRepoStub struct {
	tenant *types.Tenant
}

func (s *tenantServiceRepoStub) CreateTenant(_ context.Context, tenant *types.Tenant) error {
	if tenant.ID == 0 {
		tenant.ID = 1
	}
	s.tenant = tenant
	return nil
}

func (s *tenantServiceRepoStub) GetTenantByID(_ context.Context, id uint64) (*types.Tenant, error) {
	if s.tenant != nil && s.tenant.ID == id {
		cp := *s.tenant
		return &cp, nil
	}
	return &types.Tenant{ID: id, Name: "tenant"}, nil
}

func (s *tenantServiceRepoStub) GetTenantsByIDs(_ context.Context, ids []uint64) (map[uint64]*types.Tenant, error) {
	out := make(map[uint64]*types.Tenant, len(ids))
	for _, id := range ids {
		out[id] = &types.Tenant{ID: id, Name: "tenant"}
	}
	return out, nil
}

func (s *tenantServiceRepoStub) ListTenants(context.Context) ([]*types.Tenant, error) {
	return nil, nil
}

func (s *tenantServiceRepoStub) SearchTenants(context.Context, string, uint64, int, int) ([]*types.Tenant, int64, error) {
	return nil, 0, nil
}

func (s *tenantServiceRepoStub) UpdateTenant(_ context.Context, tenant *types.Tenant) error {
	s.tenant = tenant
	return nil
}

func (s *tenantServiceRepoStub) DeleteTenant(context.Context, uint64) error {
	return nil
}

func (s *tenantServiceRepoStub) AdjustStorageUsed(context.Context, uint64, int64) error {
	return nil
}

func (s *tenantServiceRepoStub) BulkSetStorageQuota(context.Context, int64) (int64, error) {
	return 0, nil
}

func TestTenantServiceUpdateAPIKeyRejectsInvalidTenantAESKeyWithoutPanic(t *testing.T) {
	tests := []struct {
		name string
		key  string
	}{
		{name: "missing key", key: ""},
		{name: "wrong length", key: "too-short"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TENANT_AES_KEY", tt.key)
			svc := NewTenantService(&tenantServiceRepoStub{
				tenant: &types.Tenant{ID: 42, Name: "tenant", APIKey: "old"},
			}, nil)

			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("UpdateAPIKey must return an error for invalid TENANT_AES_KEY, not panic: %v", r)
				}
			}()
			if _, err := svc.UpdateAPIKey(context.Background(), 42); err == nil {
				t.Fatalf("expected invalid TENANT_AES_KEY to return an error")
			}
		})
	}
}

func TestTenantServiceUpdateAPIKeyGeneratesKeyWithTenantID(t *testing.T) {
	t.Setenv("TENANT_AES_KEY", "weknorarag-api-key-secret-secret")
	svc := NewTenantService(&tenantServiceRepoStub{
		tenant: &types.Tenant{ID: 42, Name: "tenant", APIKey: "old"},
	}, nil)

	apiKey, err := svc.UpdateAPIKey(context.Background(), 42)
	if err != nil {
		t.Fatalf("UpdateAPIKey returned error: %v", err)
	}
	tenantID, err := svc.ExtractTenantIDFromAPIKey(apiKey)
	if err != nil {
		t.Fatalf("generated API key should be parseable: %v", err)
	}
	if tenantID != 42 {
		t.Fatalf("tenant id = %d, want 42", tenantID)
	}
}

func TestTenantServiceExtractTenantIDRejectsWrongPlaintextLengthWithoutPanic(t *testing.T) {
	t.Setenv("TENANT_AES_KEY", "weknorarag-api-key-secret-secret")
	block, err := aes.NewCipher([]byte("weknorarag-api-key-secret-secret"))
	if err != nil {
		t.Fatalf("cipher setup: %v", err)
	}
	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatalf("gcm setup: %v", err)
	}
	nonce := make([]byte, aesgcm.NonceSize())
	ciphertext := aesgcm.Seal(nil, nonce, []byte{1}, nil)
	apiKey := "sk-" + base64.RawURLEncoding.EncodeToString(append(nonce, ciphertext...))
	svc := NewTenantService(&tenantServiceRepoStub{}, nil)

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("ExtractTenantIDFromAPIKey must return an error for malformed plaintext, not panic: %v", r)
		}
	}()
	if _, err := svc.ExtractTenantIDFromAPIKey(apiKey); err == nil {
		t.Fatalf("expected malformed API key plaintext length to return an error")
	}
}
