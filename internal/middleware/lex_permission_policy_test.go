package middleware

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestRequireLexPermissionPolicyDenyAborts(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Params = gin.Params{{Key: "id", Value: "agent-1"}}
	req := httptest.NewRequest("PUT", "/agents/agent-1", nil)
	ctx := context.WithValue(req.Context(), types.TenantIDContextKey, uint64(42))
	ctx = context.WithValue(ctx, types.UserIDContextKey, "u-denied")
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleContributor)
	ctx = context.WithValue(ctx, types.DepartmentIDsContextKey, []string{"dept-legal"})
	ctx = context.WithValue(ctx, types.ProjectIDsContextKey, []string{"project-secret"})
	c.Request = req.WithContext(ctx)

	evaluator := &stubLexPermissionPolicyEvaluator{decision: interfaces.LexPermissionDecisionDeny}
	guard := RequireLexPermissionPolicy(
		"agent",
		"write",
		LexPermissionResourceIDFromParam("id"),
		evaluator,
		cfgRBAC(true),
	)

	guard(c)

	require.True(t, c.IsAborted(), "enterprise policy deny must block the resource action")
	require.Len(t, evaluator.inputs, 1)
	got := evaluator.inputs[0]
	require.Equal(t, uint64(42), got.TenantID)
	require.Equal(t, "u-denied", got.UserID)
	require.Equal(t, types.TenantRoleContributor, got.TenantRole)
	require.Equal(t, "agent", got.ResourceType)
	require.Equal(t, "agent-1", got.ResourceID)
	require.Equal(t, "write", got.Permission)
	require.Equal(t, []string{"dept-legal"}, got.DepartmentIDs)
	require.Equal(t, []string{"project-secret"}, got.ProjectIDs)
}
