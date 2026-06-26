package modelselect

import (
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/assert"
)

func TestPreferredPlatformModelIDUsesExplicitDefault(t *testing.T) {
	models := []*types.Model{
		{
			ID:       "platform-zhipu-chat",
			TenantID: types.DefaultBuiltinModelTenantID,
			Name:     "glm-4.7-flash",
			Type:     types.ModelTypeKnowledgeQA,
			Source:   types.ModelSourceRemote,
			Status:   types.ModelStatusActive,
			Parameters: types.ModelParameters{
				Provider: "zhipu",
			},
		},
		{
			ID:        "explicit-default-chat",
			TenantID:  42,
			Name:      "custom-default",
			Type:      types.ModelTypeKnowledgeQA,
			Status:    types.ModelStatusActive,
			IsDefault: true,
		},
	}

	got := PreferredPlatformModelID(models, types.ModelTypeKnowledgeQA)

	assert.Equal(t, "explicit-default-chat", got)
	assert.Equal(t, []string{"explicit-default-chat", "platform-zhipu-chat"}, PreferredPlatformModelIDs(models, types.ModelTypeKnowledgeQA))
}

func TestPreferredPlatformModelIDPrefersPlatformZhipuOverTemporaryMimoRows(t *testing.T) {
	models := []*types.Model{
		{
			ID:       "temp-mimo-embedding",
			TenantID: types.DefaultBuiltinModelTenantID,
			Name:     "codex-mimo-embedding-20260622185943",
			Type:     types.ModelTypeEmbedding,
			Source:   types.ModelSourceRemote,
			Status:   types.ModelStatusActive,
			Parameters: types.ModelParameters{
				Provider: "mimo",
			},
		},
		{
			ID:       "platform-zhipu-embedding",
			TenantID: types.DefaultBuiltinModelTenantID,
			Name:     "embedding-3",
			Type:     types.ModelTypeEmbedding,
			Source:   types.ModelSourceRemote,
			Status:   types.ModelStatusActive,
			Parameters: types.ModelParameters{
				Provider: "zhipu",
			},
		},
		{
			ID:       "temp-mimo-chat",
			TenantID: types.DefaultBuiltinModelTenantID,
			Name:     "codex-mimo-chat-20260622185943",
			Type:     types.ModelTypeKnowledgeQA,
			Source:   types.ModelSourceRemote,
			Status:   types.ModelStatusActive,
			Parameters: types.ModelParameters{
				Provider: "mimo",
			},
		},
		{
			ID:       "platform-zhipu-chat",
			TenantID: types.DefaultBuiltinModelTenantID,
			Name:     "glm-4.7-flash",
			Type:     types.ModelTypeKnowledgeQA,
			Source:   types.ModelSourceRemote,
			Status:   types.ModelStatusActive,
			Parameters: types.ModelParameters{
				Provider: "zhipu",
			},
		},
		{
			ID:       "temp-mimo-rerank",
			TenantID: types.DefaultBuiltinModelTenantID,
			Name:     "codex-mimo-rerank-20260622185943",
			Type:     types.ModelTypeRerank,
			Source:   types.ModelSourceRemote,
			Status:   types.ModelStatusActive,
			Parameters: types.ModelParameters{
				Provider: "mimo",
			},
		},
		{
			ID:       "platform-zhipu-rerank",
			TenantID: types.DefaultBuiltinModelTenantID,
			Name:     "rerank",
			Type:     types.ModelTypeRerank,
			Source:   types.ModelSourceRemote,
			Status:   types.ModelStatusActive,
			Parameters: types.ModelParameters{
				Provider: "zhipu",
			},
		},
	}

	assert.Equal(t, "platform-zhipu-embedding", PreferredPlatformModelID(models, types.ModelTypeEmbedding))
	assert.Equal(t, "platform-zhipu-chat", PreferredPlatformModelID(models, types.ModelTypeKnowledgeQA))
	assert.Equal(t, "platform-zhipu-rerank", PreferredPlatformModelID(models, types.ModelTypeRerank))
}

func TestPreferredPlatformModelIDsDeduplicatesProvidersInFailoverOrder(t *testing.T) {
	models := []*types.Model{
		{
			ID:     "zhipu-secondary",
			Name:   "glm-4.5-air",
			Type:   types.ModelTypeKnowledgeQA,
			Source: types.ModelSourceRemote,
			Status: types.ModelStatusActive,
			Parameters: types.ModelParameters{
				Provider: "zhipu",
			},
		},
		{
			ID:     "deepseek-chat",
			Name:   "deepseek-chat",
			Type:   types.ModelTypeKnowledgeQA,
			Source: types.ModelSourceRemote,
			Status: types.ModelStatusActive,
			Parameters: types.ModelParameters{
				Provider: "deepseek",
			},
		},
		{
			ID:     "minimax-chat",
			Name:   "abab6.5-chat",
			Type:   types.ModelTypeKnowledgeQA,
			Source: types.ModelSourceRemote,
			Status: types.ModelStatusActive,
			Parameters: types.ModelParameters{
				Provider: "minimax",
			},
		},
		{
			ID:     "zhipu-primary",
			Name:   "glm-4.7-flash",
			Type:   types.ModelTypeKnowledgeQA,
			Source: types.ModelSourceRemote,
			Status: types.ModelStatusActive,
			Parameters: types.ModelParameters{
				Provider: "zhipu",
			},
		},
	}

	got := PreferredPlatformModelIDs(models, types.ModelTypeKnowledgeQA)

	assert.Equal(t, []string{"zhipu-primary", "minimax-chat", "deepseek-chat"}, got)
}

func TestPreferredPlatformModelIDIgnoresInactiveModels(t *testing.T) {
	models := []*types.Model{
		{
			ID:     "inactive-zhipu-chat",
			Name:   "glm-4.7-flash",
			Type:   types.ModelTypeKnowledgeQA,
			Source: types.ModelSourceRemote,
			Status: types.ModelStatusDownloadFailed,
			Parameters: types.ModelParameters{
				Provider: "zhipu",
			},
		},
		{
			ID:     "active-generic-chat",
			Name:   "generic-chat",
			Type:   types.ModelTypeKnowledgeQA,
			Status: types.ModelStatusActive,
		},
	}

	got := PreferredPlatformModelID(models, types.ModelTypeKnowledgeQA)

	assert.Equal(t, "active-generic-chat", got)
}
