package session

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/Tencent/WeKnora/internal/config"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/stretchr/testify/require"
)

type sessionAuditCapture struct {
	interfaces.AuditLogService
	entries []*types.AuditLog
}

func (a *sessionAuditCapture) Log(_ context.Context, entry *types.AuditLog) error {
	a.entries = append(a.entries, entry)
	return nil
}

func TestLogModelCalledWritesCommercialAudit(t *testing.T) {
	audit := &sessionAuditCapture{}
	h := &Handler{audit: audit}
	ctx := context.WithValue(context.Background(), types.UserIDContextKey, "u-reader")
	reqCtx := &qaRequestContext{
		session:          &types.Session{ID: "session-1", TenantID: 42},
		knowledgeBaseIDs: []string{"kb-1"},
		knowledgeIDs:     []string{"kn-1"},
		summaryModelID:   "model-1",
		webSearchEnabled: true,
		customAgent:      &types.CustomAgent{ID: "agent-1"},
	}

	h.logModelCalled(ctx, reqCtx, qaModeAgent)

	require.Len(t, audit.entries, 1)
	got := audit.entries[0]
	require.Equal(t, uint64(42), got.TenantID)
	require.Equal(t, "u-reader", got.ActorUserID)
	require.Equal(t, types.AuditActionLexModelCalled, got.Action)
	require.Equal(t, "session", got.TargetType)
	require.Equal(t, "session-1", got.TargetID)
	require.Equal(t, types.AuditOutcomeSuccess, got.Outcome)

	var details map[string]any
	require.NoError(t, json.Unmarshal(got.Details, &details))
	require.Equal(t, "agent", details["mode"])
	require.Equal(t, "model-1", details["model_id"])
	require.Equal(t, "agent-1", details["custom_agent_id"])
	require.Equal(t, true, details["web_search_enabled"])
}

type sessionPolicyEvaluator struct {
	decision interfaces.LexPermissionDecision
	inputs   []interfaces.LexPermissionPolicyEvaluationInput
}

func (s *sessionPolicyEvaluator) EvaluatePermissionPolicy(
	_ context.Context,
	input *interfaces.LexPermissionPolicyEvaluationInput,
) (interfaces.LexPermissionDecision, error) {
	if input != nil {
		s.inputs = append(s.inputs, *input)
	}
	return s.decision, nil
}

func TestRequireAgentReadPolicyBlocksDeniedAgentWhenRBACEnforced(t *testing.T) {
	enabled := true
	evaluator := &sessionPolicyEvaluator{decision: interfaces.LexPermissionDecisionDeny}
	h := &Handler{
		config:          &config.Config{Tenant: &config.TenantConfig{EnableRBAC: &enabled}},
		policyEvaluator: evaluator,
	}

	err := h.requireAgentReadPolicy(newSessionPolicyContext(), &types.CustomAgent{
		ID:       "agent-1",
		TenantID: 42,
	})

	require.Error(t, err)
	require.Contains(t, err.Error(), "Permission denied")
	require.Len(t, evaluator.inputs, 1)
	require.EqualValues(t, 42, evaluator.inputs[0].TenantID)
	require.Equal(t, "agent", evaluator.inputs[0].ResourceType)
	require.Equal(t, "agent-1", evaluator.inputs[0].ResourceID)
	require.Equal(t, "read", evaluator.inputs[0].Permission)
}

func TestRequireAgentReadPolicyAllowsDeniedAgentWhenRBACDisabled(t *testing.T) {
	enabled := false
	h := &Handler{
		config: &config.Config{Tenant: &config.TenantConfig{EnableRBAC: &enabled}},
		policyEvaluator: &sessionPolicyEvaluator{
			decision: interfaces.LexPermissionDecisionDeny,
		},
	}

	err := h.requireAgentReadPolicy(newSessionPolicyContext(), &types.CustomAgent{
		ID:       "agent-1",
		TenantID: 42,
	})

	require.NoError(t, err)
}

func newSessionPolicyContext() context.Context {
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(1))
	ctx = context.WithValue(ctx, types.UserIDContextKey, "user-1")
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleViewer)
	return ctx
}

var _ interfaces.LexPermissionPolicyEvaluator = (*sessionPolicyEvaluator)(nil)
