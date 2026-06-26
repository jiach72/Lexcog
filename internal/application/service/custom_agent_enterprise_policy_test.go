package service

import (
	"context"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/stretchr/testify/require"
)

type fakeCustomAgentRepo struct {
	interfaces.CustomAgentRepository
	rows []*types.CustomAgent
}

func (f *fakeCustomAgentRepo) ListAgentsByTenantID(_ context.Context, tenantID uint64) ([]*types.CustomAgent, error) {
	out := make([]*types.CustomAgent, 0, len(f.rows))
	for _, row := range f.rows {
		if row != nil && row.TenantID == tenantID {
			out = append(out, row)
		}
	}
	return out, nil
}

type fakeAgentPolicyEvaluator struct {
	denied map[string]bool
	inputs []interfaces.LexPermissionPolicyEvaluationInput
}

func (f *fakeAgentPolicyEvaluator) EvaluatePermissionPolicy(
	_ context.Context,
	input *interfaces.LexPermissionPolicyEvaluationInput,
) (interfaces.LexPermissionDecision, error) {
	if input != nil {
		f.inputs = append(f.inputs, *input)
		key := input.ResourceType + ":" + input.ResourceID + ":" + input.Permission
		if f.denied[key] {
			return interfaces.LexPermissionDecisionDeny, nil
		}
	}
	return interfaces.LexPermissionDecisionNone, nil
}

func TestListAgents_FiltersDeniedAgentsByEnterprisePolicy(t *testing.T) {
	evaluator := &fakeAgentPolicyEvaluator{
		denied: map[string]bool{
			"agent:agent-denied:read": true,
		},
	}
	svc := &customAgentService{
		repo: &fakeCustomAgentRepo{rows: []*types.CustomAgent{
			{ID: "agent-visible", TenantID: 1, Name: "Visible"},
			{ID: "agent-denied", TenantID: 1, Name: "Denied"},
			{ID: "agent-other-tenant", TenantID: 2, Name: "Other tenant"},
		}},
		policyEvaluator: evaluator,
	}

	got, err := svc.ListAgents(newCustomAgentPolicyContext())

	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, "agent-visible", got[0].ID)
	require.Len(t, evaluator.inputs, 2)
	require.Equal(t, "agent", evaluator.inputs[0].ResourceType)
	require.Equal(t, "read", evaluator.inputs[0].Permission)
}

func TestFilterAgentsDeniedByEnterprisePolicy_UsesContextTenantForSyntheticBuiltinAgent(t *testing.T) {
	evaluator := &fakeAgentPolicyEvaluator{
		denied: map[string]bool{
			"agent:builtin-quick-answer:read": true,
		},
	}
	svc := &customAgentService{policyEvaluator: evaluator}

	got, err := svc.filterAgentsDeniedByEnterprisePolicy(newCustomAgentPolicyContext(), []*types.CustomAgent{
		{ID: "builtin-quick-answer", IsBuiltin: true, Name: "Quick Answer"},
		{ID: "agent-visible", TenantID: 1, Name: "Visible"},
	}, "read")

	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, "agent-visible", got[0].ID)
	require.EqualValues(t, 1, evaluator.inputs[0].TenantID)
}

func newCustomAgentPolicyContext() context.Context {
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(1))
	ctx = context.WithValue(ctx, types.UserIDContextKey, "user-1")
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleViewer)
	return ctx
}

var _ interfaces.LexPermissionPolicyEvaluator = (*fakeAgentPolicyEvaluator)(nil)
