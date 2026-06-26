package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/gin-gonic/gin"
)

type authAuditCapture struct {
	interfaces.AuditLogService
	entries []*types.AuditLog
}

func (a *authAuditCapture) Log(_ context.Context, entry *types.AuditLog) error {
	a.entries = append(a.entries, entry)
	return nil
}

func newAuthAuditContext(t *testing.T, user *types.User, targetTenantID uint64) (*gin.Context, context.Context) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/lex/admin/ops-dashboard", nil)
	ctx := c.Request.Context()
	ctx = context.WithValue(ctx, types.UserContextKey, user)
	ctx = context.WithValue(ctx, types.UserIDContextKey, user.ID)
	ctx = context.WithValue(ctx, types.TenantIDContextKey, targetTenantID)
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleAdmin)
	c.Request = c.Request.WithContext(ctx)
	return c, ctx
}

func TestLogAdminImpersonatedWritesAuditForCrossTenantSuperuser(t *testing.T) {
	user := &types.User{ID: "u-super", TenantID: 1, CanAccessAllTenants: true}
	c, ctx := newAuthAuditContext(t, user, 99)
	audit := &authAuditCapture{}

	logAdminImpersonated(ctx, c, audit, user, 99, 1, "99", true, cfgCrossTenant(true))

	if len(audit.entries) != 1 {
		t.Fatalf("expected one audit entry, got %d", len(audit.entries))
	}
	got := audit.entries[0]
	if got.Action != types.AuditActionLexAdminImpersonated ||
		got.TenantID != 99 ||
		got.ActorUserID != "u-super" ||
		got.ActorRole != string(types.TenantRoleAdmin) ||
		got.TargetType != "tenant" ||
		got.TargetID != "99" ||
		got.TargetUserID != "u-super" ||
		got.Outcome != types.AuditOutcomeSuccess {
		t.Fatalf("unexpected audit entry: %+v", got)
	}
	var details map[string]any
	if err := json.Unmarshal(got.Details, &details); err != nil {
		t.Fatalf("details should be JSON: %v", err)
	}
	if details["home_tenant_id"].(float64) != 1 ||
		details["target_tenant_id"].(float64) != 99 ||
		details["tenant_header"] != "99" ||
		details["cross_tenant_mode"] != "superuser" {
		t.Fatalf("unexpected details: %+v", details)
	}
}

func TestLogAdminImpersonatedSkipsOrdinaryTenantSwitch(t *testing.T) {
	user := &types.User{ID: "u-member", TenantID: 1}
	c, ctx := newAuthAuditContext(t, user, 99)
	audit := &authAuditCapture{}

	logAdminImpersonated(ctx, c, audit, user, 99, 1, "99", true, cfgCrossTenant(true))

	if len(audit.entries) != 0 {
		t.Fatalf("ordinary multi-tenant switch must not log impersonation, got %+v", audit.entries)
	}
}

func TestLogAdminImpersonatedSkipsHomeTenant(t *testing.T) {
	user := &types.User{ID: "u-super", TenantID: 1, CanAccessAllTenants: true}
	c, ctx := newAuthAuditContext(t, user, 1)
	audit := &authAuditCapture{}

	logAdminImpersonated(ctx, c, audit, user, 1, 1, "", false, cfgCrossTenant(true))

	if len(audit.entries) != 0 {
		t.Fatalf("home tenant access must not log impersonation, got %+v", audit.entries)
	}
}
