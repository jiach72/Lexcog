package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tencent/WeKnora/internal/config"
	"github.com/Tencent/WeKnora/internal/middleware"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/gin-gonic/gin"
)

type stubKBPolicyService struct {
	interfaces.KnowledgeBaseService
	listCalled bool
}

func (s *stubKBPolicyService) ListKnowledgeBasesByTenantID(context.Context, uint64) ([]*types.KnowledgeBase, error) {
	s.listCalled = true
	return []*types.KnowledgeBase{{ID: "kb-1", TenantID: 42, Name: "KB"}}, nil
}

type stubKBPolicyAgentShareService struct {
	interfaces.AgentShareService
	agent *types.CustomAgent
}

func (s *stubKBPolicyAgentShareService) GetSharedAgentForTenant(
	context.Context,
	uint64,
	types.TenantRole,
	string,
) (*types.CustomAgent, error) {
	return s.agent, nil
}

type stubKBPolicyEvaluator struct {
	denied map[string]bool
	calls  []interfaces.LexPermissionPolicyEvaluationInput
}

func (s *stubKBPolicyEvaluator) EvaluatePermissionPolicy(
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

func TestListKnowledgeBasesWithAgentID_DeniedAgentPolicyBlocksList(t *testing.T) {
	gin.SetMode(gin.TestMode)
	enabled := true
	svc := &stubKBPolicyService{}
	evaluator := &stubKBPolicyEvaluator{denied: map[string]bool{
		"agent:agent-denied:read": true,
	}}
	h := &KnowledgeBaseHandler{
		service: svc,
		agentShareService: &stubKBPolicyAgentShareService{agent: &types.CustomAgent{
			ID:       "agent-denied",
			TenantID: 42,
			Config: types.CustomAgentConfig{
				KBSelectionMode: "all",
			},
		}},
		config:          &config.Config{Tenant: &config.TenantConfig{EnableRBAC: &enabled}},
		policyEvaluator: evaluator,
	}
	r := gin.New()
	r.Use(middleware.ErrorHandler())
	r.Use(func(c *gin.Context) {
		c.Set(types.TenantIDContextKey.String(), uint64(1))
		c.Set(types.UserIDContextKey.String(), "u-policy")
		ctx := c.Request.Context()
		ctx = context.WithValue(ctx, types.TenantIDContextKey, uint64(1))
		ctx = context.WithValue(ctx, types.UserIDContextKey, "u-policy")
		ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleViewer)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	})
	r.GET("/knowledge-bases", h.ListKnowledgeBases)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/knowledge-bases?agent_id=agent-denied", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusForbidden, w.Body.String())
	}
	if svc.listCalled {
		t.Fatalf("knowledge bases must not be listed when enterprise policy denies the agent")
	}
	if len(evaluator.calls) != 1 {
		t.Fatalf("policy calls = %d, want 1", len(evaluator.calls))
	}
	got := evaluator.calls[0]
	if got.TenantID != 42 || got.ResourceType != "agent" || got.ResourceID != "agent-denied" || got.Permission != "read" {
		t.Fatalf("unexpected policy input: %+v", got)
	}
}

var _ interfaces.LexPermissionPolicyEvaluator = (*stubKBPolicyEvaluator)(nil)
