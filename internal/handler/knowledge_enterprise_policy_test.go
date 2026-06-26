package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"

	"github.com/Tencent/WeKnora/internal/config"
	"github.com/Tencent/WeKnora/internal/middleware"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

type stubKnowledgePolicyKBService struct {
	interfaces.KnowledgeBaseService
	kbs map[string]*types.KnowledgeBase
}

func (s *stubKnowledgePolicyKBService) GetKnowledgeBaseByID(_ context.Context, id string) (*types.KnowledgeBase, error) {
	if kb := s.kbs[id]; kb != nil {
		return kb, nil
	}
	return nil, nil
}

func (s *stubKnowledgePolicyKBService) ListKnowledgeBasesByTenantID(_ context.Context, tenantID uint64) ([]*types.KnowledgeBase, error) {
	out := make([]*types.KnowledgeBase, 0, len(s.kbs))
	for _, kb := range s.kbs {
		if kb != nil && kb.TenantID == tenantID {
			out = append(out, kb)
		}
	}
	return out, nil
}

type stubKnowledgePolicyKGService struct {
	interfaces.KnowledgeService
	knowledges map[string]*types.Knowledge
	updateTags bool
}

func (s *stubKnowledgePolicyKGService) GetKnowledgeByID(_ context.Context, id string) (*types.Knowledge, error) {
	if k := s.knowledges[id]; k != nil {
		return k, nil
	}
	return nil, errKnowledgePolicyNotFound{}
}

func (s *stubKnowledgePolicyKGService) GetKnowledgeBatchWithSharedAccess(_ context.Context, _ uint64, ids []string) ([]*types.Knowledge, error) {
	out := make([]*types.Knowledge, 0, len(ids))
	for _, id := range ids {
		if k := s.knowledges[id]; k != nil {
			out = append(out, k)
		}
	}
	return out, nil
}

func (s *stubKnowledgePolicyKGService) UpdateKnowledgeTagBatch(context.Context, string, map[string]*string) error {
	s.updateTags = true
	return nil
}

func (s *stubKnowledgePolicyKGService) SaveKnowledgeMoveProgress(context.Context, *types.KnowledgeMoveProgress) error {
	return nil
}

type errKnowledgePolicyNotFound struct{}

func (errKnowledgePolicyNotFound) Error() string { return "knowledge not found" }

type stubKnowledgePolicyEvaluator struct {
	denied map[string]bool
	calls  []interfaces.LexPermissionPolicyEvaluationInput
}

func (s *stubKnowledgePolicyEvaluator) EvaluatePermissionPolicy(
	_ context.Context,
	input *interfaces.LexPermissionPolicyEvaluationInput,
) (interfaces.LexPermissionDecision, error) {
	s.calls = append(s.calls, *input)
	key := input.ResourceType + ":" + input.ResourceID + ":" + input.Permission
	if s.denied[key] {
		return interfaces.LexPermissionDecisionDeny, nil
	}
	return interfaces.LexPermissionDecisionNone, nil
}

type stubKnowledgePolicyEnqueuer struct {
	enqueued bool
}

func (s *stubKnowledgePolicyEnqueuer) Enqueue(*asynq.Task, ...asynq.Option) (*asynq.TaskInfo, error) {
	s.enqueued = true
	return &asynq.TaskInfo{ID: "task-id"}, nil
}

type stubKnowledgePolicyAgentShareService struct {
	interfaces.AgentShareService
	agent *types.CustomAgent
}

func (s *stubKnowledgePolicyAgentShareService) GetSharedAgentForTenant(
	context.Context,
	uint64,
	types.TenantRole,
	string,
) (*types.CustomAgent, error) {
	return s.agent, nil
}

func newKnowledgePolicyRouter(
	h *KnowledgeHandler,
	method string,
	path string,
	handler gin.HandlerFunc,
) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.ErrorHandler())
	r.Use(func(c *gin.Context) {
		c.Set(types.TenantIDContextKey.String(), uint64(1))
		c.Set(types.UserIDContextKey.String(), "u-policy")
		ctx := c.Request.Context()
		ctx = context.WithValue(ctx, types.TenantIDContextKey, uint64(1))
		ctx = context.WithValue(ctx, types.UserIDContextKey, "u-policy")
		ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleContributor)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	})
	r.Handle(method, path, handler)
	return r
}

func newKnowledgePolicyHandler(
	kg interfaces.KnowledgeService,
	kb interfaces.KnowledgeBaseService,
	evaluator interfaces.LexPermissionPolicyEvaluator,
	enqueuer interfaces.TaskEnqueuer,
) *KnowledgeHandler {
	enabled := true
	return &KnowledgeHandler{
		kgService:       kg,
		kbService:       kb,
		asynqClient:     enqueuer,
		config:          &config.Config{Tenant: &config.TenantConfig{EnableRBAC: &enabled}},
		policyEvaluator: evaluator,
	}
}

func TestKnowledgeBatchDelete_DeniedKnowledgePolicyBlocksBeforeEnqueue(t *testing.T) {
	kb := &stubKnowledgePolicyKBService{kbs: map[string]*types.KnowledgeBase{
		"kb-1": {ID: "kb-1", TenantID: 1, Type: types.KnowledgeBaseTypeDocument},
	}}
	kg := &stubKnowledgePolicyKGService{knowledges: map[string]*types.Knowledge{
		"k-1": {ID: "k-1", TenantID: 1, KnowledgeBaseID: "kb-1"},
	}}
	evaluator := &stubKnowledgePolicyEvaluator{denied: map[string]bool{
		"knowledge:k-1:write": true,
	}}
	enqueuer := &stubKnowledgePolicyEnqueuer{}
	h := newKnowledgePolicyHandler(kg, kb, evaluator, enqueuer)
	r := newKnowledgePolicyRouter(h, http.MethodPost, "/knowledge/batch-delete", h.BatchDeleteKnowledge)

	body, _ := json.Marshal(map[string]any{"kb_id": "kb-1", "ids": []string{"k-1"}})
	req := httptest.NewRequest(http.MethodPost, "/knowledge/batch-delete", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusForbidden, w.Body.String())
	}
	if enqueuer.enqueued {
		t.Fatalf("batch delete must not enqueue when enterprise policy denies a target knowledge")
	}
}

func TestKnowledgeTags_DeniedKnowledgePolicyBlocksUpdate(t *testing.T) {
	kb := &stubKnowledgePolicyKBService{kbs: map[string]*types.KnowledgeBase{
		"kb-1": {ID: "kb-1", TenantID: 1, Type: types.KnowledgeBaseTypeDocument},
	}}
	kg := &stubKnowledgePolicyKGService{knowledges: map[string]*types.Knowledge{
		"k-1": {ID: "k-1", TenantID: 1, KnowledgeBaseID: "kb-1"},
	}}
	evaluator := &stubKnowledgePolicyEvaluator{denied: map[string]bool{
		"knowledge:k-1:write": true,
	}}
	h := newKnowledgePolicyHandler(kg, kb, evaluator, nil)
	r := newKnowledgePolicyRouter(h, http.MethodPut, "/knowledge/tags", h.UpdateKnowledgeTagBatch)

	body, _ := json.Marshal(map[string]any{"kb_id": "kb-1", "updates": map[string]any{"k-1": nil}})
	req := httptest.NewRequest(http.MethodPut, "/knowledge/tags", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusForbidden, w.Body.String())
	}
	if kg.updateTags {
		t.Fatalf("tag update must not reach service when enterprise policy denies a target knowledge")
	}
}

func TestMoveKnowledge_DeniedKBPolicyBlocksBeforeEnqueue(t *testing.T) {
	kb := &stubKnowledgePolicyKBService{kbs: map[string]*types.KnowledgeBase{
		"kb-src": {ID: "kb-src", TenantID: 1, Type: types.KnowledgeBaseTypeDocument, EmbeddingModelID: "m1"},
		"kb-dst": {ID: "kb-dst", TenantID: 1, Type: types.KnowledgeBaseTypeDocument, EmbeddingModelID: "m1"},
	}}
	kg := &stubKnowledgePolicyKGService{knowledges: map[string]*types.Knowledge{
		"k-1": {ID: "k-1", TenantID: 1, KnowledgeBaseID: "kb-src", ParseStatus: types.ParseStatusCompleted},
	}}
	evaluator := &stubKnowledgePolicyEvaluator{denied: map[string]bool{
		"knowledge_base:kb-dst:write": true,
	}}
	enqueuer := &stubKnowledgePolicyEnqueuer{}
	h := newKnowledgePolicyHandler(kg, kb, evaluator, enqueuer)
	r := newKnowledgePolicyRouter(h, http.MethodPost, "/knowledge/move", h.MoveKnowledge)

	body, _ := json.Marshal(map[string]any{
		"knowledge_ids": []string{"k-1"},
		"source_kb_id":  "kb-src",
		"target_kb_id":  "kb-dst",
		"mode":          "reuse_vectors",
	})
	req := httptest.NewRequest(http.MethodPost, "/knowledge/move", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusForbidden, w.Body.String())
	}
	if enqueuer.enqueued {
		t.Fatalf("move must not enqueue when enterprise policy denies the target KB")
	}
}

func TestKnowledgeHandlerRequireAgentReadPolicyUsesAgentTenant(t *testing.T) {
	evaluator := &stubKnowledgePolicyEvaluator{denied: map[string]bool{
		"agent:agent-denied:read": true,
	}}
	h := newKnowledgePolicyHandler(nil, nil, evaluator, nil)
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(1))
	ctx = context.WithValue(ctx, types.UserIDContextKey, "u-policy")
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleViewer)

	err := h.requireAgentReadPolicy(ctx, &types.CustomAgent{
		ID:       "agent-denied",
		TenantID: 42,
	})

	if err == nil {
		t.Fatalf("expected denied agent read policy to block")
	}
	if len(evaluator.calls) != 1 {
		t.Fatalf("policy calls = %d, want 1", len(evaluator.calls))
	}
	got := evaluator.calls[0]
	if got.TenantID != 42 || got.ResourceType != "agent" || got.ResourceID != "agent-denied" || got.Permission != "read" {
		t.Fatalf("unexpected policy input: %+v", got)
	}
}

func TestGetKnowledgeBatchWithSharedAgentAllModeFiltersIncompatibleKB(t *testing.T) {
	kg := &stubKnowledgePolicyKGService{knowledges: map[string]*types.Knowledge{
		"k-wiki": {ID: "k-wiki", TenantID: 42, KnowledgeBaseID: "kb-wiki"},
	}}
	h := newKnowledgePolicyHandler(kg, nil, nil, nil)
	h.agentShareService = &stubKnowledgePolicyAgentShareService{agent: &types.CustomAgent{
		ID:       "agent-all",
		TenantID: 42,
		Config: types.CustomAgentConfig{
			AgentMode:       types.AgentModeQuickAnswer,
			KBSelectionMode: "all",
		},
	}}
	h.kbService = &stubKnowledgePolicyKBService{kbs: map[string]*types.KnowledgeBase{
		"kb-wiki": {
			ID:       "kb-wiki",
			TenantID: 42,
			Type:     types.KnowledgeBaseTypeWiki,
			IndexingStrategy: types.IndexingStrategy{
				WikiEnabled: true,
			},
		},
	}}
	r := newKnowledgePolicyRouter(h, http.MethodGet, "/knowledge/batch", h.GetKnowledgeBatch)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/knowledge/batch?agent_id=agent-all&ids=k-wiki", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	var resp struct {
		Success bool               `json:"success"`
		Data    []*types.Knowledge `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v; body=%s", err, w.Body.String())
	}
	if len(resp.Data) != 0 {
		t.Fatalf("returned %d knowledge items, want 0 for KB hidden by agent capability filter: %+v", len(resp.Data), resp.Data)
	}
}
