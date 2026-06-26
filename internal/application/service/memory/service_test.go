package memory

import (
	"context"
	"testing"

	"github.com/Tencent/WeKnora/internal/models/asr"
	"github.com/Tencent/WeKnora/internal/models/chat"
	"github.com/Tencent/WeKnora/internal/models/embedding"
	"github.com/Tencent/WeKnora/internal/models/rerank"
	"github.com/Tencent/WeKnora/internal/models/vlm"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubMemoryModelService struct {
	models          []*types.Model
	chatModel       chat.Chat
	lastChatModelID string
}

func (s *stubMemoryModelService) CreateModel(context.Context, *types.Model) error { return nil }
func (s *stubMemoryModelService) GetModelByID(context.Context, string) (*types.Model, error) {
	return nil, nil
}
func (s *stubMemoryModelService) ListModels(context.Context) ([]*types.Model, error) {
	return s.models, nil
}
func (s *stubMemoryModelService) UpdateModel(context.Context, *types.Model) error { return nil }
func (s *stubMemoryModelService) DeleteModel(context.Context, string) error       { return nil }
func (s *stubMemoryModelService) UpdateModelCredentials(context.Context, string, *string, *string) (*types.Model, error) {
	return nil, nil
}
func (s *stubMemoryModelService) ClearModelCredential(context.Context, string, string) error {
	return nil
}
func (s *stubMemoryModelService) GetEmbeddingModel(context.Context, string) (embedding.Embedder, error) {
	return nil, nil
}
func (s *stubMemoryModelService) GetEmbeddingModelForTenant(context.Context, string, uint64) (embedding.Embedder, error) {
	return nil, nil
}
func (s *stubMemoryModelService) GetRerankModel(context.Context, string) (rerank.Reranker, error) {
	return nil, nil
}
func (s *stubMemoryModelService) GetChatModel(_ context.Context, modelID string) (chat.Chat, error) {
	s.lastChatModelID = modelID
	return s.chatModel, nil
}
func (s *stubMemoryModelService) GetVLMModel(context.Context, string) (vlm.VLM, error) {
	return nil, nil
}
func (s *stubMemoryModelService) GetASRModel(context.Context, string) (asr.ASR, error) {
	return nil, nil
}

type stubMemoryChatModel struct{}

func (m *stubMemoryChatModel) Chat(context.Context, []chat.Message, *chat.ChatOptions) (*types.ChatResponse, error) {
	return &types.ChatResponse{Content: "{}"}, nil
}
func (m *stubMemoryChatModel) ChatStream(context.Context, []chat.Message, *chat.ChatOptions) (<-chan types.StreamResponse, error) {
	ch := make(chan types.StreamResponse)
	close(ch)
	return ch, nil
}
func (m *stubMemoryChatModel) GetModelName() string { return "stub-memory-chat" }
func (m *stubMemoryChatModel) GetModelID() string   { return "stub-memory-chat" }

func TestGetChatModelPrefersPlatformZhipuChatWhenNoDefaultFlag(t *testing.T) {
	modelSvc := &stubMemoryModelService{
		chatModel: &stubMemoryChatModel{},
		models: []*types.Model{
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
		},
	}
	svc := &MemoryService{modelService: modelSvc}

	got, err := svc.getChatModel(context.Background())

	require.NoError(t, err)
	assert.Same(t, modelSvc.chatModel, got)
	assert.Equal(t, "platform-zhipu-chat", modelSvc.lastChatModelID)
}
