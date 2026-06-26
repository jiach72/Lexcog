package rerank

import (
	"strings"
	"testing"

	"github.com/Tencent/WeKnora/internal/models/provider"
	"github.com/Tencent/WeKnora/internal/types"
)

func TestNewRerankerRejectsMimoUntilProductionAdapterExists(t *testing.T) {
	_, err := newReranker(&RerankerConfig{
		Source:    types.ModelSourceRemote,
		BaseURL:   "https://token-plan-cn.xiaomimimo.com/v1",
		ModelName: "mimo-v2.5-pro",
		Provider:  string(provider.ProviderMimo),
	})

	if err == nil {
		t.Fatal("expected MiMo rerank to be rejected")
	}
	if !strings.Contains(err.Error(), "MiMo") || !strings.Contains(err.Error(), "Rerank") {
		t.Fatalf("unexpected error: %v", err)
	}
}
