package embedding

import (
	"strings"
	"testing"

	"github.com/Tencent/WeKnora/internal/models/provider"
	"github.com/Tencent/WeKnora/internal/types"
)

func TestNewEmbedderRejectsMimoUntilProductionAdapterExists(t *testing.T) {
	_, err := newEmbedder(Config{
		Source:    types.ModelSourceRemote,
		BaseURL:   "https://token-plan-cn.xiaomimimo.com/v1",
		ModelName: "mimo-v2.5",
		Provider:  string(provider.ProviderMimo),
	}, nil, nil)

	if err == nil {
		t.Fatal("expected MiMo embedding to be rejected")
	}
	if !strings.Contains(err.Error(), "MiMo") || !strings.Contains(err.Error(), "Embedding") {
		t.Fatalf("unexpected error: %v", err)
	}
}
