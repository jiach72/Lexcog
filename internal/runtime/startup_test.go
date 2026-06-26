package runtime

import (
	"strings"
	"testing"
)

func TestStartupEnvVarsIncludeTenantAESKey(t *testing.T) {
	for _, spec := range startupEnvVars {
		if spec.name == "TENANT_AES_KEY" {
			if !spec.sensitive {
				t.Fatalf("TENANT_AES_KEY must be logged as sensitive")
			}
			return
		}
	}
	t.Fatalf("TENANT_AES_KEY must be included in startup env summary")
}

func TestStartupAESKeyWarningsIncludeTenantAESKey(t *testing.T) {
	warnings := aesKeyLengthWarnings(map[string]string{
		"SYSTEM_AES_KEY": "01234567890123456789012345678901",
		"TENANT_AES_KEY": "too-short",
	})

	if len(warnings) != 1 {
		t.Fatalf("warnings = %d, want 1: %+v", len(warnings), warnings)
	}
	if !strings.Contains(warnings[0], "TENANT_AES_KEY") || !strings.Contains(warnings[0], "9 bytes") {
		t.Fatalf("unexpected warning: %q", warnings[0])
	}
}

func TestStartupAESKeyWarningsIncludeMissingTenantAESKey(t *testing.T) {
	warnings := aesKeyLengthWarnings(map[string]string{
		"SYSTEM_AES_KEY": "01234567890123456789012345678901",
		"TENANT_AES_KEY": "",
	})

	if len(warnings) != 1 {
		t.Fatalf("warnings = %d, want 1: %+v", len(warnings), warnings)
	}
	if !strings.Contains(warnings[0], "TENANT_AES_KEY") || !strings.Contains(warnings[0], "not set") {
		t.Fatalf("unexpected warning: %q", warnings[0])
	}
}

func TestStartupAESKeyWarningsAcceptValidTenantAESKey(t *testing.T) {
	warnings := aesKeyLengthWarnings(map[string]string{
		"SYSTEM_AES_KEY": "01234567890123456789012345678901",
		"TENANT_AES_KEY": "01234567890123456789012345678901",
	})
	if len(warnings) != 0 {
		t.Fatalf("valid AES keys should not warn: %+v", warnings)
	}
}
