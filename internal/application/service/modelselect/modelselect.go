package modelselect

import (
	"sort"
	"strings"

	"github.com/Tencent/WeKnora/internal/types"
)

// PreferredPlatformModelID selects a deterministic platform-managed model.
// Explicit defaults win; otherwise prefer the platform tenant's Zhipu models
// and avoid transient verification rows such as codex-mimo-*.
func PreferredPlatformModelID(models []*types.Model, modelType types.ModelType) string {
	candidates := PreferredPlatformModelIDs(models, modelType)
	if len(candidates) == 0 {
		return ""
	}
	return candidates[0]
}

// PreferredPlatformModelIDs returns platform-managed models in deterministic
// failover order. The first ID is the primary route; later IDs are fallback
// candidates for provider outages or open model-gateway circuits.
func PreferredPlatformModelIDs(models []*types.Model, modelType types.ModelType) []string {
	var candidates []*types.Model
	for _, model := range models {
		if model == nil || model.Type != modelType || model.Status != types.ModelStatusActive {
			continue
		}
		candidates = append(candidates, model)
	}
	if len(candidates) == 0 {
		return nil
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].IsDefault != candidates[j].IsDefault {
			return candidates[i].IsDefault
		}
		left := platformModelPreferenceScore(candidates[i], modelType)
		right := platformModelPreferenceScore(candidates[j], modelType)
		if left != right {
			return left > right
		}
		if candidates[i].TenantID != candidates[j].TenantID {
			return candidates[i].TenantID == types.DefaultBuiltinModelTenantID
		}
		if candidates[i].IsBuiltin != candidates[j].IsBuiltin {
			return candidates[i].IsBuiltin
		}
		leftName := strings.ToLower(strings.TrimSpace(candidates[i].Name))
		rightName := strings.ToLower(strings.TrimSpace(candidates[j].Name))
		if leftName != rightName {
			return leftName < rightName
		}
		return candidates[i].ID < candidates[j].ID
	})
	ids := make([]string, 0, len(candidates))
	seenProviders := make(map[string]struct{}, len(candidates))
	for _, model := range candidates {
		providerKey := strings.ToLower(strings.TrimSpace(model.Parameters.Provider))
		if providerKey == "" {
			providerKey = strings.ToLower(strings.TrimSpace(string(model.Source)))
		}
		if providerKey == "" {
			providerKey = strings.ToLower(strings.TrimSpace(model.ID))
		}
		if _, ok := seenProviders[providerKey]; ok {
			continue
		}
		seenProviders[providerKey] = struct{}{}
		ids = append(ids, model.ID)
	}
	return ids
}

func platformModelPreferenceScore(model *types.Model, modelType types.ModelType) int {
	if model == nil {
		return 0
	}
	score := 0
	provider := strings.ToLower(strings.TrimSpace(model.Parameters.Provider))
	source := strings.ToLower(strings.TrimSpace(string(model.Source)))
	name := strings.ToLower(strings.TrimSpace(model.Name))
	displayName := strings.ToLower(strings.TrimSpace(model.DisplayName))
	id := strings.ToLower(strings.TrimSpace(model.ID))
	identity := strings.Join([]string{provider, source, name, displayName, id}, " ")

	if model.TenantID == types.DefaultBuiltinModelTenantID {
		score += 100
	}
	if model.IsBuiltin {
		score += 50
	}
	if source == string(types.ModelSourceRemote) {
		score += 10
	}
	if provider == "zhipu" || source == string(types.ModelSourceZhipu) {
		score += 500
	} else if strings.Contains(identity, "zhipu") || strings.Contains(identity, "bigmodel") {
		score += 450
	}
	if strings.Contains(identity, "codex-mimo-") {
		score -= 200
	}
	if strings.Contains(identity, "-test") || strings.Contains(identity, "test-") {
		score -= 100
	}

	switch modelType {
	case types.ModelTypeEmbedding:
		score += preferredModelNameScore(name, []string{"embedding-3"})
		if strings.Contains(name, "embedding") {
			score += 20
		}
	case types.ModelTypeKnowledgeQA:
		score += preferredModelNameScore(name, []string{
			"glm-4.7",
			"glm-4.7-flash",
			"glm-4.5-air",
			"glm-5",
			"glm-5.2",
		})
		if strings.Contains(name, "glm") {
			score += 20
		}
	case types.ModelTypeRerank:
		score += preferredModelNameScore(name, []string{"rerank"})
	case types.ModelTypeVLLM:
		score += preferredModelNameScore(name, []string{
			"glm-5v-turbo",
			"glm-4.6v",
			"glm-4.6v-flashx",
		})
	case types.ModelTypeASR:
		score += preferredModelNameScore(name, []string{"asr"})
	}
	return score
}

func preferredModelNameScore(name string, preferredNames []string) int {
	for index, preferred := range preferredNames {
		preferred = strings.ToLower(strings.TrimSpace(preferred))
		if preferred == "" {
			continue
		}
		weight := 300 - index*20
		if name == preferred {
			return weight
		}
		if strings.Contains(name, preferred) {
			return weight - 5
		}
	}
	return 0
}
