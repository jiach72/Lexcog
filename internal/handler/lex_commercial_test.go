package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	appservice "github.com/Tencent/WeKnora/internal/application/service"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/gin-gonic/gin"
)

type stubLexCommercialService struct {
	interfaces.LexCommercialService
	listPlans          func(context.Context) ([]*types.LexPlan, error)
	listAddonProducts  func(context.Context) ([]*types.LexAddonProduct, error)
	createAddonOrder   func(context.Context, *interfaces.LexAddonOrderCreateInput) (*types.LexAddonOrder, error)
	createOrder        func(context.Context, *interfaces.LexAddonOrderCreateInput) (*types.LexAddonOrder, error)
	listAddonOrders    func(context.Context, *interfaces.LexAddonOrderQuery) ([]*types.LexAddonOrder, error)
	listQuotaAddons    func(context.Context, uint64) ([]*types.LexTenantQuotaAddon, error)
	confirmAddonOrder  func(context.Context, uint64, string) (*types.LexAddonOrder, error)
	cancelAddonOrder   func(context.Context, uint64, string) (*types.LexAddonOrder, error)
	rejectOrder        func(context.Context, *interfaces.LexOrderRejectInput, string) (*types.LexAddonOrder, error)
	refundOrder        func(context.Context, *interfaces.LexOrderRefundInput, string) (*types.LexAddonOrder, error)
	listTenants        func(context.Context, *interfaces.LexTenantOverviewQuery) ([]*types.LexTenantOverview, error)
	submitLead         func(context.Context, *types.LexLead) (*types.LexLead, error)
	submitUpgrade      func(context.Context, *interfaces.LexPlanUpgradeRequestInput) (*types.LexLead, error)
	listLeads          func(context.Context, *interfaces.LexLeadQuery) ([]*types.LexLead, error)
	exportLeads        func(context.Context, *interfaces.LexLeadQuery) ([]*types.LexLead, error)
	getSubscription    func(context.Context, uint64) (*types.LexTenantSubscription, error)
	getCapabilities    func(context.Context, uint64) (*types.LexTenantCapabilities, error)
	updateSubscription func(context.Context, uint64, *interfaces.LexSubscriptionUpdate) (*types.LexTenantSubscription, error)
	listUsage          func(context.Context, uint64, string) ([]*types.LexUsageCounter, error)
	listAudit          func(context.Context, *interfaces.LexAuditQuery) ([]*types.AuditLog, error)
	getDashboard       func(context.Context, *interfaces.LexOpsDashboardQuery) (*types.LexOpsDashboard, error)
	listTemplates      func(context.Context) ([]types.LexAgentTemplate, error)
	enableTemplate     func(context.Context, *interfaces.LexAgentTemplateEnableRequest) (*types.LexAgentTemplateEnablement, error)
	listEnablements    func(context.Context, uint64) ([]*types.LexAgentTemplateEnablement, error)
	upsertDepartment   func(context.Context, *interfaces.LexPermissionDepartmentInput) (*types.LexPermissionDepartment, error)
	listDepartments    func(context.Context, uint64) ([]*types.LexPermissionDepartment, error)
	upsertProject      func(context.Context, *interfaces.LexPermissionProjectInput) (*types.LexPermissionProject, error)
	listProjects       func(context.Context, uint64) ([]*types.LexPermissionProject, error)
	upsertMembership   func(context.Context, *interfaces.LexPermissionSubjectMembershipInput) (*types.LexPermissionSubjectMembership, error)
	listMemberships    func(context.Context, uint64, string) ([]*types.LexPermissionSubjectMembership, error)
	upsertPolicy       func(context.Context, *interfaces.LexPermissionPolicyInput) (*types.LexPermissionPolicy, error)
	listPolicies       func(context.Context, uint64) ([]*types.LexPermissionPolicy, error)
	submitFeedback     func(context.Context, *interfaces.LexAnswerFeedbackInput) (*types.LexAnswerFeedback, error)
	listFeedback       func(context.Context, *interfaces.LexAnswerFeedbackQuery) ([]*types.LexAnswerFeedback, error)
	recalculateUsage   func(context.Context, uint64, string) ([]*types.LexUsageCounter, error)
}

func (s *stubLexCommercialService) ListPublicPlans(ctx context.Context) ([]*types.LexPlan, error) {
	return s.listPlans(ctx)
}

func (s *stubLexCommercialService) ListAddonProducts(ctx context.Context) ([]*types.LexAddonProduct, error) {
	return s.listAddonProducts(ctx)
}

func (s *stubLexCommercialService) CreateAddonOrder(
	ctx context.Context,
	input *interfaces.LexAddonOrderCreateInput,
) (*types.LexAddonOrder, error) {
	return s.createAddonOrder(ctx, input)
}

func (s *stubLexCommercialService) CreateOrder(
	ctx context.Context,
	input *interfaces.LexAddonOrderCreateInput,
) (*types.LexAddonOrder, error) {
	return s.createOrder(ctx, input)
}

func (s *stubLexCommercialService) ListAddonOrders(
	ctx context.Context,
	q *interfaces.LexAddonOrderQuery,
) ([]*types.LexAddonOrder, error) {
	return s.listAddonOrders(ctx, q)
}

func (s *stubLexCommercialService) ListTenantQuotaAddons(
	ctx context.Context,
	tenantID uint64,
) ([]*types.LexTenantQuotaAddon, error) {
	return s.listQuotaAddons(ctx, tenantID)
}

func (s *stubLexCommercialService) ConfirmAddonOrder(
	ctx context.Context,
	orderID uint64,
	actorUserID string,
) (*types.LexAddonOrder, error) {
	return s.confirmAddonOrder(ctx, orderID, actorUserID)
}

func (s *stubLexCommercialService) CancelAddonOrder(
	ctx context.Context,
	orderID uint64,
	actorUserID string,
) (*types.LexAddonOrder, error) {
	return s.cancelAddonOrder(ctx, orderID, actorUserID)
}

func (s *stubLexCommercialService) RejectOrder(
	ctx context.Context,
	input *interfaces.LexOrderRejectInput,
	actorUserID string,
) (*types.LexAddonOrder, error) {
	return s.rejectOrder(ctx, input, actorUserID)
}

func (s *stubLexCommercialService) RefundOrder(
	ctx context.Context,
	input *interfaces.LexOrderRefundInput,
	actorUserID string,
) (*types.LexAddonOrder, error) {
	return s.refundOrder(ctx, input, actorUserID)
}

func (s *stubLexCommercialService) ListTenantOverviews(
	ctx context.Context,
	q *interfaces.LexTenantOverviewQuery,
) ([]*types.LexTenantOverview, error) {
	return s.listTenants(ctx, q)
}

func (s *stubLexCommercialService) SubmitLead(ctx context.Context, lead *types.LexLead) (*types.LexLead, error) {
	return s.submitLead(ctx, lead)
}

func (s *stubLexCommercialService) SubmitPlanUpgradeRequest(
	ctx context.Context,
	input *interfaces.LexPlanUpgradeRequestInput,
) (*types.LexLead, error) {
	return s.submitUpgrade(ctx, input)
}

func (s *stubLexCommercialService) ListLeads(ctx context.Context, q *interfaces.LexLeadQuery) ([]*types.LexLead, error) {
	return s.listLeads(ctx, q)
}

func (s *stubLexCommercialService) ExportLeads(ctx context.Context, q *interfaces.LexLeadQuery) ([]*types.LexLead, error) {
	return s.exportLeads(ctx, q)
}

func (s *stubLexCommercialService) GetTenantSubscription(ctx context.Context, tenantID uint64) (*types.LexTenantSubscription, error) {
	return s.getSubscription(ctx, tenantID)
}

func (s *stubLexCommercialService) GetTenantCapabilities(ctx context.Context, tenantID uint64) (*types.LexTenantCapabilities, error) {
	return s.getCapabilities(ctx, tenantID)
}

func (s *stubLexCommercialService) UpdateTenantSubscription(
	ctx context.Context,
	tenantID uint64,
	patch *interfaces.LexSubscriptionUpdate,
) (*types.LexTenantSubscription, error) {
	return s.updateSubscription(ctx, tenantID, patch)
}

func (s *stubLexCommercialService) ListUsageCounters(
	ctx context.Context,
	tenantID uint64,
	period string,
) ([]*types.LexUsageCounter, error) {
	return s.listUsage(ctx, tenantID, period)
}

func (s *stubLexCommercialService) RecalculateUsage(
	ctx context.Context,
	tenantID uint64,
	period string,
) ([]*types.LexUsageCounter, error) {
	return s.recalculateUsage(ctx, tenantID, period)
}

func (s *stubLexCommercialService) ListCommercialAudit(
	ctx context.Context,
	q *interfaces.LexAuditQuery,
) ([]*types.AuditLog, error) {
	return s.listAudit(ctx, q)
}

func (s *stubLexCommercialService) GetOpsDashboard(
	ctx context.Context,
	q *interfaces.LexOpsDashboardQuery,
) (*types.LexOpsDashboard, error) {
	return s.getDashboard(ctx, q)
}

func (s *stubLexCommercialService) ListAgentTemplates(ctx context.Context) ([]types.LexAgentTemplate, error) {
	return s.listTemplates(ctx)
}

func (s *stubLexCommercialService) EnableAgentTemplate(
	ctx context.Context,
	input *interfaces.LexAgentTemplateEnableRequest,
) (*types.LexAgentTemplateEnablement, error) {
	return s.enableTemplate(ctx, input)
}

func (s *stubLexCommercialService) ListAgentTemplateEnablements(
	ctx context.Context,
	tenantID uint64,
) ([]*types.LexAgentTemplateEnablement, error) {
	return s.listEnablements(ctx, tenantID)
}

func (s *stubLexCommercialService) UpsertPermissionDepartment(
	ctx context.Context,
	input *interfaces.LexPermissionDepartmentInput,
) (*types.LexPermissionDepartment, error) {
	return s.upsertDepartment(ctx, input)
}

func (s *stubLexCommercialService) ListPermissionDepartments(
	ctx context.Context,
	tenantID uint64,
) ([]*types.LexPermissionDepartment, error) {
	return s.listDepartments(ctx, tenantID)
}

func (s *stubLexCommercialService) UpsertPermissionProject(
	ctx context.Context,
	input *interfaces.LexPermissionProjectInput,
) (*types.LexPermissionProject, error) {
	return s.upsertProject(ctx, input)
}

func (s *stubLexCommercialService) ListPermissionProjects(
	ctx context.Context,
	tenantID uint64,
) ([]*types.LexPermissionProject, error) {
	return s.listProjects(ctx, tenantID)
}

func (s *stubLexCommercialService) UpsertPermissionSubjectMembership(
	ctx context.Context,
	input *interfaces.LexPermissionSubjectMembershipInput,
) (*types.LexPermissionSubjectMembership, error) {
	return s.upsertMembership(ctx, input)
}

func (s *stubLexCommercialService) ListPermissionSubjectMemberships(
	ctx context.Context,
	tenantID uint64,
	userID string,
) ([]*types.LexPermissionSubjectMembership, error) {
	return s.listMemberships(ctx, tenantID, userID)
}

func (s *stubLexCommercialService) UpsertPermissionPolicy(
	ctx context.Context,
	input *interfaces.LexPermissionPolicyInput,
) (*types.LexPermissionPolicy, error) {
	return s.upsertPolicy(ctx, input)
}

func (s *stubLexCommercialService) ListPermissionPolicies(
	ctx context.Context,
	tenantID uint64,
) ([]*types.LexPermissionPolicy, error) {
	return s.listPolicies(ctx, tenantID)
}

func (s *stubLexCommercialService) SubmitAnswerFeedback(
	ctx context.Context,
	input *interfaces.LexAnswerFeedbackInput,
) (*types.LexAnswerFeedback, error) {
	return s.submitFeedback(ctx, input)
}

func (s *stubLexCommercialService) ListAnswerFeedback(
	ctx context.Context,
	q *interfaces.LexAnswerFeedbackQuery,
) ([]*types.LexAnswerFeedback, error) {
	return s.listFeedback(ctx, q)
}

func (s *stubLexCommercialService) EnsureDefaultSubscription(context.Context, uint64) error {
	return nil
}

func (s *stubLexCommercialService) CheckUserQuota(context.Context, uint64, int64) error {
	return nil
}

func (s *stubLexCommercialService) CheckKnowledgeBaseQuota(context.Context, uint64, int64) error {
	return nil
}

func (s *stubLexCommercialService) CheckQAQuota(context.Context, uint64) error {
	return nil
}

func (s *stubLexCommercialService) CheckModelCallQuota(context.Context, uint64) error {
	return nil
}

func (s *stubLexCommercialService) CheckDocumentQuota(context.Context, uint64) error {
	return nil
}

func (s *stubLexCommercialService) CheckAgentQuota(context.Context, uint64, int64) error {
	return nil
}

func (s *stubLexCommercialService) RequireEnterpriseSharing(context.Context, uint64) error {
	return nil
}

func (s *stubLexCommercialService) CheckStorageQuota(context.Context, uint64, int64) error {
	return nil
}

func newLexCommercialTestRouter(svc interfaces.LexCommercialService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(errorCapture())
	h := NewLexCommercialHandler(svc)
	r.GET("/lex/plans/public", h.ListPublicPlans)
	r.GET("/lex/addons/products", h.ListAddonProducts)
	r.POST("/lex/leads", h.SubmitLead)
	r.GET("/lex/admin/tenants", h.ListTenantOverviews)
	r.GET("/lex/admin/addon-orders", h.ListAddonOrders)
	r.POST("/lex/admin/addon-orders", h.CreateAddonOrder)
	r.GET("/lex/admin/quota-addons", h.ListTenantQuotaAddons)
	r.POST("/lex/admin/addon-orders/:order_id/confirm", withTenantContext(h.ConfirmAddonOrder))
	r.POST("/lex/admin/addon-orders/:order_id/cancel", withTenantContext(h.CancelAddonOrder))
	r.GET("/lex/admin/leads", h.ListLeads)
	r.GET("/lex/admin/leads/export", h.ExportLeads)
	r.GET("/lex/admin/audit-logs", h.ListCommercialAudit)
	r.GET("/lex/admin/ops-dashboard", h.GetOpsDashboard)
	r.GET("/lex/admin/agent-templates", h.ListAgentTemplates)
	r.POST("/lex/admin/agent-templates/enable", h.EnableAgentTemplate)
	r.GET("/lex/admin/agent-template-enablement", h.ListAgentTemplateEnablements)
	r.GET("/lex/admin/permissions/departments", h.ListPermissionDepartments)
	r.POST("/lex/admin/permissions/departments", h.UpsertPermissionDepartment)
	r.GET("/lex/admin/permissions/projects", h.ListPermissionProjects)
	r.POST("/lex/admin/permissions/projects", h.UpsertPermissionProject)
	r.GET("/lex/admin/permissions/memberships", h.ListPermissionSubjectMemberships)
	r.POST("/lex/admin/permissions/memberships", h.UpsertPermissionSubjectMembership)
	r.GET("/lex/admin/permissions/policies", h.ListPermissionPolicies)
	r.POST("/lex/admin/permissions/policies", h.UpsertPermissionPolicy)
	r.GET("/lex/admin/answer-feedback", h.ListAnswerFeedback)
	r.POST("/lex/answer-feedback", h.SubmitAnswerFeedback)
	r.GET("/lex/admin/tenants/:tenant_id/capabilities", h.GetTenantCapabilities)
	r.GET("/lex/admin/tenants/:tenant_id/subscription", h.GetTenantSubscription)
	r.PUT("/lex/admin/tenants/:tenant_id/subscription", h.UpdateTenantSubscription)
	r.GET("/lex/admin/tenants/:tenant_id/usage", h.ListUsageCounters)
	r.POST("/lex/admin/tenants/:tenant_id/usage/recalculate", h.RecalculateUsage)
	r.GET("/lex/me/subscription", h.GetCurrentTenantSubscription)
	r.GET("/lex/me/capabilities", h.GetCurrentTenantCapabilities)
	r.GET("/lex/me/usage", h.ListCurrentTenantUsageCounters)
	r.POST("/lex/me/orders", withTenantContext(h.CreateCurrentTenantOrder))
	r.POST("/lex/me/orders/:order_id/cancel", withTenantContext(h.CancelCurrentTenantOrder))
	r.GET("/lex/ops/subscription", h.GetCurrentTenantSubscription)
	r.GET("/lex/ops/usage", h.ListCurrentTenantUsageCounters)
	r.POST("/lex/ops/usage/recalculate", h.RecalculateCurrentTenantUsage)
	r.GET("/lex/ops/addon-orders", withTenantContext(h.ListCurrentTenantAddonOrders))
	r.POST("/lex/ops/addon-orders", withTenantContext(h.CreateCurrentTenantAddonOrder))
	r.GET("/lex/ops/orders", withTenantContext(h.ListCurrentTenantOrders))
	r.POST("/lex/ops/orders", withTenantContext(h.CreateCurrentTenantOrder))
	r.POST("/lex/ops/orders/:order_id/cancel", withTenantContext(h.CancelCurrentTenantOrder))
	r.POST("/lex/ops/upgrade-requests", withTenantContext(h.SubmitCurrentTenantPlanUpgradeRequest))
	r.GET("/lex/ops/quota-addons", withTenantContext(h.ListCurrentTenantQuotaAddons))
	r.GET("/lex/ops/audit-logs", h.ListCurrentTenantCommercialAudit)
	r.GET("/lex/ops/ops-dashboard", h.GetCurrentTenantOpsDashboard)
	r.GET("/lex/ops/answer-feedback", h.ListCurrentTenantAnswerFeedback)
	r.GET("/lex/ops/agent-templates", h.ListAgentTemplates)
	r.POST("/lex/ops/agent-templates/enable", h.EnableCurrentTenantAgentTemplate)
	r.GET("/lex/ops/agent-template-enablement", h.ListCurrentTenantAgentTemplateEnablements)
	r.GET("/lex/ops/permissions/departments", h.ListCurrentTenantPermissionDepartments)
	r.POST("/lex/ops/permissions/departments", h.UpsertCurrentTenantPermissionDepartment)
	r.GET("/lex/ops/permissions/projects", h.ListCurrentTenantPermissionProjects)
	r.POST("/lex/ops/permissions/projects", h.UpsertCurrentTenantPermissionProject)
	r.GET("/lex/ops/permissions/memberships", h.ListCurrentTenantPermissionSubjectMemberships)
	r.POST("/lex/ops/permissions/memberships", h.UpsertCurrentTenantPermissionSubjectMembership)
	r.GET("/lex/ops/permissions/policies", h.ListCurrentTenantPermissionPolicies)
	r.POST("/lex/ops/permissions/policies", h.UpsertCurrentTenantPermissionPolicy)
	r.GET("/lex/admin/orders", h.ListOrders)
	r.POST("/lex/admin/orders", h.CreateOrder)
	r.POST("/lex/admin/orders/:order_id/confirm", withTenantContext(h.ConfirmAddonOrder))
	r.POST("/lex/admin/orders/:order_id/reject", withTenantContext(h.RejectOrder))
	r.POST("/lex/admin/orders/:order_id/refund", withTenantContext(h.RefundOrder))
	return r
}

func withTenantContext(fn gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := context.WithValue(c.Request.Context(), types.TenantIDContextKey, uint64(42))
		ctx = context.WithValue(ctx, types.UserIDContextKey, "u-1")
		ctx = context.WithValue(ctx, types.AuthMethodContextKey, "jwt")
		ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleAdmin)
		ctx = context.WithValue(ctx, types.SystemAdminContextKey, true)
		c.Request = c.Request.WithContext(ctx)
		c.Set(types.TenantIDContextKey.String(), uint64(42))
		c.Set(types.UserIDContextKey.String(), "u-1")
		c.Set(types.AuthMethodContextKey.String(), "jwt")
		c.Set(types.TenantRoleContextKey.String(), types.TenantRoleAdmin)
		c.Set(types.SystemAdminContextKey.String(), true)
		fn(c)
	}
}

func TestLexCommercialHandler_ListPublicPlans(t *testing.T) {
	svc := &stubLexCommercialService{
		listPlans: func(context.Context) ([]*types.LexPlan, error) {
			return []*types.LexPlan{{Code: "lite", Name: "Lite"}, {Code: "pro", Name: "Pro"}}, nil
		},
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/lex/plans/public", nil)
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var got lexPlansResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !got.Success || len(got.Data) != 2 || got.Data[0].Code != "lite" {
		t.Fatalf("unexpected response: %+v", got)
	}
}

func TestLexCommercialHandler_ListAddonProducts(t *testing.T) {
	svc := &stubLexCommercialService{
		listAddonProducts: func(context.Context) ([]*types.LexAddonProduct, error) {
			return []*types.LexAddonProduct{{
				Code:              "seat_1",
				Name:              "加席位",
				Metric:            "users",
				UnitAmount:        1,
				UnitLabel:         "人",
				MonthlyPriceCents: 7900,
			}}, nil
		},
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/lex/addons/products", nil)
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var got lexAddonProductListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !got.Success || len(got.Data) != 1 || got.Data[0].Code != "seat_1" || got.Data[0].MonthlyPriceCents != 7900 {
		t.Fatalf("unexpected response: %+v", got)
	}
}

func TestLexCommercialHandler_CreateCurrentTenantAddonOrder(t *testing.T) {
	var seen *interfaces.LexAddonOrderCreateInput
	svc := &stubLexCommercialService{
		createAddonOrder: func(_ context.Context, input *interfaces.LexAddonOrderCreateInput) (*types.LexAddonOrder, error) {
			seen = input
			return &types.LexAddonOrder{
				ID:              88,
				TenantID:        input.TenantID,
				ProductCode:     input.ProductCode,
				Quantity:        input.Quantity,
				Status:          "pending",
				AmountCents:     19800,
				Notes:           input.Notes,
				CreatedByUserID: "u-1",
			}, nil
		},
	}
	body := map[string]any{
		"tenant_id":    99,
		"product_code": "qa_1000",
		"quantity":     2,
		"notes":        "need more monthly QA",
	}
	buf, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/lex/ops/addon-orders", bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", w.Code, w.Body.String())
	}
	if seen == nil || seen.TenantID != 42 || seen.ProductCode != "qa_1000" || seen.Quantity != 2 || seen.Notes != "need more monthly QA" {
		t.Fatalf("payload was not passed through: %+v", seen)
	}
	var got lexAddonOrderResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.Data == nil || got.Data.ID != 88 || got.Data.Status != "pending" || got.Data.TenantID != 42 {
		t.Fatalf("unexpected response: %+v", got)
	}
}

func TestLexCommercialHandler_CreateAddonOrderUsesBodyTenant(t *testing.T) {
	var seen *interfaces.LexAddonOrderCreateInput
	svc := &stubLexCommercialService{
		createAddonOrder: func(_ context.Context, input *interfaces.LexAddonOrderCreateInput) (*types.LexAddonOrder, error) {
			seen = input
			return &types.LexAddonOrder{
				ID:          89,
				TenantID:    input.TenantID,
				ProductCode: input.ProductCode,
				Quantity:    input.Quantity,
				Status:      "pending",
				AmountCents: 7900,
			}, nil
		},
	}
	body := map[string]any{
		"tenant_id":    99,
		"product_code": "seat_1",
		"quantity":     1,
	}
	buf, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/lex/admin/addon-orders", bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", w.Code, w.Body.String())
	}
	if seen == nil || seen.TenantID != 99 || seen.ProductCode != "seat_1" || seen.Quantity != 1 {
		t.Fatalf("payload was not passed through: %+v", seen)
	}
}

func TestLexCommercialHandler_CreateCurrentTenantOrder(t *testing.T) {
	var seen *interfaces.LexAddonOrderCreateInput
	svc := &stubLexCommercialService{
		createOrder: func(_ context.Context, input *interfaces.LexAddonOrderCreateInput) (*types.LexAddonOrder, error) {
			cp := *input
			seen = &cp
			return &types.LexAddonOrder{
				ID:              90,
				TenantID:        input.TenantID,
				OrderType:       input.OrderType,
				TargetPlanCode:  input.TargetPlanCode,
				CurrentPlanCode: input.CurrentPlanCode,
				Status:          "pending",
				AmountCents:     39900,
			}, nil
		},
	}
	body := map[string]any{
		"tenant_id":         99,
		"order_type":        "plan_upgrade",
		"current_plan_code": "lite",
		"target_plan_code":  "standard",
		"notes":             "from billing page",
	}
	buf, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/lex/me/orders", bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", w.Code, w.Body.String())
	}
	if seen == nil || seen.TenantID != 42 || seen.OrderType != "plan_upgrade" ||
		seen.CurrentPlanCode != "lite" || seen.TargetPlanCode != "standard" {
		t.Fatalf("unexpected order input: %+v", seen)
	}
}

func TestLexCommercialHandler_ListOrdersPassesOrderType(t *testing.T) {
	svc := &stubLexCommercialService{
		listAddonOrders: func(_ context.Context, q *interfaces.LexAddonOrderQuery) ([]*types.LexAddonOrder, error) {
			if q.TenantID != 42 || q.OrderType != "plan_upgrade" || q.Status != "pending" || q.Limit != 5 {
				t.Fatalf("unexpected query: %+v", q)
			}
			return []*types.LexAddonOrder{{ID: 9, TenantID: 42, OrderType: "plan_upgrade", Status: "pending"}}, nil
		},
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/lex/admin/orders?tenant_id=42&order_type=plan_upgrade&status=pending&limit=5", nil)
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestLexCommercialHandler_SubmitCurrentTenantPlanUpgradeRequest(t *testing.T) {
	var seen *interfaces.LexPlanUpgradeRequestInput
	svc := &stubLexCommercialService{
		submitUpgrade: func(_ context.Context, input *interfaces.LexPlanUpgradeRequestInput) (*types.LexLead, error) {
			cp := *input
			seen = &cp
			return &types.LexLead{ID: 9, InterestedPlan: input.TargetPlanCode, Source: "tenant_billing"}, nil
		},
	}
	body := map[string]any{
		"tenant_id":         99,
		"target_plan_code":  "pro",
		"current_plan_code": "lite",
		"notes":             "upgrade from tenant page",
	}
	buf, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/lex/ops/upgrade-requests", bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", w.Code, w.Body.String())
	}
	if seen == nil || seen.TenantID != 42 || seen.TargetPlanCode != "pro" || seen.CurrentPlanCode != "lite" {
		t.Fatalf("unexpected upgrade request input: %+v", seen)
	}
}

func TestLexCommercialHandler_ConfirmAddonOrder(t *testing.T) {
	svc := &stubLexCommercialService{
		confirmAddonOrder: func(_ context.Context, orderID uint64, actorUserID string) (*types.LexAddonOrder, error) {
			if orderID != 77 || actorUserID != "u-1" {
				t.Fatalf("confirm args not passed through: order_id=%d actor=%s", orderID, actorUserID)
			}
			return &types.LexAddonOrder{
				ID:                orderID,
				TenantID:          42,
				ProductCode:       "storage_10gb",
				Quantity:          1,
				Status:            "confirmed",
				AmountCents:       4900,
				ConfirmedByUserID: actorUserID,
			}, nil
		},
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/lex/admin/addon-orders/77/confirm", nil)
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var got lexAddonOrderResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.Data == nil || got.Data.Status != "confirmed" || got.Data.ConfirmedByUserID != "u-1" {
		t.Fatalf("unexpected response: %+v", got)
	}
}

func TestLexCommercialHandler_CancelCurrentTenantOrderFromMeScope(t *testing.T) {
	svc := &stubLexCommercialService{
		cancelAddonOrder: func(ctx context.Context, orderID uint64, actorUserID string) (*types.LexAddonOrder, error) {
			if orderID != 77 || actorUserID != "u-1" {
				t.Fatalf("cancel args not passed through: order_id=%d actor=%s", orderID, actorUserID)
			}
			if tenantID, ok := types.TenantIDFromContext(ctx); !ok || tenantID != 42 {
				t.Fatalf("tenant context not passed through: tenant_id=%d ok=%v", tenantID, ok)
			}
			return &types.LexAddonOrder{
				ID:              orderID,
				TenantID:        42,
				OrderType:       "addon",
				ProductCode:     "storage_10gb",
				Quantity:        1,
				Status:          "cancelled",
				CreatedByUserID: actorUserID,
			}, nil
		},
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/lex/me/orders/77/cancel", nil)
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var got lexAddonOrderResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.Data == nil || got.Data.Status != "cancelled" {
		t.Fatalf("unexpected response: %+v", got)
	}
}

func TestLexCommercialHandler_RejectAndRefundOrder(t *testing.T) {
	var rejected *interfaces.LexOrderRejectInput
	var refunded *interfaces.LexOrderRefundInput
	svc := &stubLexCommercialService{
		rejectOrder: func(_ context.Context, input *interfaces.LexOrderRejectInput, actorUserID string) (*types.LexAddonOrder, error) {
			if actorUserID != "u-1" {
				t.Fatalf("reject actor not passed through: %s", actorUserID)
			}
			cp := *input
			rejected = &cp
			return &types.LexAddonOrder{
				ID:               input.OrderID,
				TenantID:         42,
				OrderType:        "plan_upgrade",
				Status:           "rejected",
				RejectedByUserID: actorUserID,
				RejectionReason:  input.Reason,
			}, nil
		},
		refundOrder: func(_ context.Context, input *interfaces.LexOrderRefundInput, actorUserID string) (*types.LexAddonOrder, error) {
			if actorUserID != "u-1" {
				t.Fatalf("refund actor not passed through: %s", actorUserID)
			}
			cp := *input
			refunded = &cp
			return &types.LexAddonOrder{
				ID:                input.OrderID,
				TenantID:          42,
				OrderType:         "addon",
				Status:            "refunded",
				RefundAmountCents: input.RefundAmountCents,
				RefundReason:      input.Reason,
				RefundedByUserID:  actorUserID,
			}, nil
		},
	}
	router := newLexCommercialTestRouter(svc)

	body := map[string]any{"reason": "offline payment failed"}
	buf, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/lex/admin/orders/77/reject", bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected reject 200, got %d body=%s", w.Code, w.Body.String())
	}
	if rejected == nil || rejected.OrderID != 77 || rejected.Reason != "offline payment failed" {
		t.Fatalf("unexpected reject input: %+v", rejected)
	}

	body = map[string]any{"refund_amount_cents": 4900, "reason": "offline refund done"}
	buf, _ = json.Marshal(body)
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/lex/admin/orders/88/refund", bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected refund 200, got %d body=%s", w.Code, w.Body.String())
	}
	if refunded == nil || refunded.OrderID != 88 || refunded.RefundAmountCents != 4900 || refunded.Reason != "offline refund done" {
		t.Fatalf("unexpected refund input: %+v", refunded)
	}
}

func TestLexCommercialHandler_ListTenantQuotaAddons(t *testing.T) {
	svc := &stubLexCommercialService{
		listQuotaAddons: func(_ context.Context, tenantID uint64) ([]*types.LexTenantQuotaAddon, error) {
			if tenantID != 42 {
				t.Fatalf("tenant_id not passed through: %d", tenantID)
			}
			return []*types.LexTenantQuotaAddon{{
				ID:       9,
				TenantID: tenantID,
				Metric:   "storage_bytes",
				Amount:   10 * 1024 * 1024 * 1024,
				Status:   "active",
			}}, nil
		},
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/lex/admin/quota-addons?tenant_id=42", nil)
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var got lexTenantQuotaAddonListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !got.Success || len(got.Data) != 1 || got.Data[0].Metric != "storage_bytes" {
		t.Fatalf("unexpected response: %+v", got)
	}
}

func TestLexCommercialHandler_SubmitLeadPassesPayload(t *testing.T) {
	var seen *types.LexLead
	svc := &stubLexCommercialService{
		submitLead: func(_ context.Context, lead *types.LexLead) (*types.LexLead, error) {
			seen = lead
			lead.ID = 9
			lead.Status = "new"
			return lead, nil
		},
	}
	body := map[string]string{
		"name":            "Wang Xiaoming",
		"company":         "Example Tech",
		"email":           "trial@example.com",
		"interested_plan": "pro",
		"deploy_mode":     "saas",
		"scenario":        "contract knowledge base",
	}
	buf, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/lex/leads", bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", w.Code, w.Body.String())
	}
	if seen == nil || seen.Email != "trial@example.com" || seen.Company != "Example Tech" {
		t.Fatalf("payload was not passed through: %+v", seen)
	}
}

func TestLexCommercialHandler_ListTenantOverviewsPassesFiltersAndCursor(t *testing.T) {
	svc := &stubLexCommercialService{
		listTenants: func(_ context.Context, q *interfaces.LexTenantOverviewQuery) ([]*types.LexTenantOverview, error) {
			if q.TenantID != 42 || q.Keyword != "alpha" || q.Plan != "pro" || q.Status != "trialing" ||
				q.Period != "2026-06" || q.AfterID != 20 || q.Limit != 2 {
				t.Fatalf("filters not passed through: %+v", q)
			}
			return []*types.LexTenantOverview{
				{TenantID: 19, TenantName: "Alpha", PlanCode: "pro"},
				{TenantID: 18, TenantName: "Beta", PlanCode: "lite"},
			}, nil
		},
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(
		http.MethodGet,
		"/lex/admin/tenants?tenant_id=42&keyword=alpha&plan=pro&status=trialing&period=2026-06&after_id=20&limit=2",
		nil,
	)
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var got lexTenantOverviewListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.NextCursor != 18 || got.Period != "2026-06" || len(got.Data) != 2 {
		t.Fatalf("unexpected tenant overview response: %+v", got)
	}
}

func TestLexCommercialHandler_ListLeadsPassesFiltersAndCursor(t *testing.T) {
	svc := &stubLexCommercialService{
		listLeads: func(_ context.Context, q *interfaces.LexLeadQuery) ([]*types.LexLead, error) {
			if q.Status != "new" || q.Plan != "pro" || q.Keyword != "acme" || q.AfterID != 20 || q.Limit != 2 {
				t.Fatalf("filters not passed through: %+v", q)
			}
			return []*types.LexLead{{ID: 19, Email: "a@example.com"}, {ID: 18, Email: "b@example.com"}}, nil
		},
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/lex/admin/leads?status=new&plan=pro&keyword=acme&after_id=20&limit=2", nil)
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var got lexLeadListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.NextCursor != 18 {
		t.Fatalf("expected next cursor 18, got %d", got.NextCursor)
	}
}

func TestLexCommercialHandler_ExportLeadsWritesCSV(t *testing.T) {
	createdAt := time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
	svc := &stubLexCommercialService{
		exportLeads: func(_ context.Context, q *interfaces.LexLeadQuery) ([]*types.LexLead, error) {
			if q.Status != "qualified" || q.Plan != "pro" || q.Keyword != "acme" || q.Limit != 25 {
				t.Fatalf("filters not passed through: %+v", q)
			}
			return []*types.LexLead{{
				ID:             7,
				Name:           "Alice",
				Company:        "Acme, Inc.",
				Email:          "alice@example.com",
				InterestedPlan: "pro",
				Status:         "qualified",
				Source:         "landing",
				CreatedAt:      createdAt,
				UpdatedAt:      createdAt,
			}}, nil
		},
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/lex/admin/leads/export?status=qualified&plan=pro&keyword=acme&limit=25", nil)
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); !strings.Contains(ct, "text/csv") {
		t.Fatalf("expected csv content-type, got %q", ct)
	}
	body := w.Body.String()
	if !strings.Contains(body, "id,name,company,email") || !strings.Contains(body, "\"Acme, Inc.\"") {
		t.Fatalf("unexpected csv body: %s", body)
	}
}

func TestLexCommercialHandler_ListCommercialAuditPassesFilters(t *testing.T) {
	var tenantID uint64 = 42
	started := "2026-06-01T00:00:00Z"
	ended := "2026-07-01T00:00:00Z"
	svc := &stubLexCommercialService{
		listAudit: func(_ context.Context, q *interfaces.LexAuditQuery) ([]*types.AuditLog, error) {
			if q.TenantID == nil || *q.TenantID != tenantID {
				t.Fatalf("tenant filter not passed: %+v", q)
			}
			if q.Action != types.AuditActionLexPlanChanged || q.Outcome != types.AuditOutcomeSuccess ||
				q.ActorUserID != "u-admin" || q.KnowledgeBaseID != "kb-1" ||
				q.TargetType != "chunk" || q.TargetID != "c-1" || q.AfterID != 20 || q.Limit != 2 {
				t.Fatalf("filters not passed through: %+v", q)
			}
			if q.StartedAt == nil || q.StartedAt.Format(time.RFC3339) != started {
				t.Fatalf("started_at not parsed: %+v", q.StartedAt)
			}
			if q.EndedAt == nil || q.EndedAt.Format(time.RFC3339) != ended {
				t.Fatalf("ended_at not parsed: %+v", q.EndedAt)
			}
			return []*types.AuditLog{
				{ID: 19, TenantID: tenantID, Action: types.AuditActionLexPlanChanged},
				{ID: 18, TenantID: tenantID, Action: types.AuditActionLexLeadSubmitted},
			}, nil
		},
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(
		http.MethodGet,
		"/lex/admin/audit-logs?tenant_id=42&action=lex.plan_changed&outcome=success&actor=u-admin&kb_id=kb-1&target_type=chunk&target_id=c-1&after_id=20&limit=2&started_at="+started+"&ended_at="+ended,
		nil,
	)
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var got lexAuditListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.NextCursor != 18 || len(got.Data) != 2 {
		t.Fatalf("unexpected audit response: %+v", got)
	}
}

func TestLexCommercialHandler_GetOpsDashboardPassesFilters(t *testing.T) {
	svc := &stubLexCommercialService{
		getDashboard: func(_ context.Context, q *interfaces.LexOpsDashboardQuery) (*types.LexOpsDashboard, error) {
			if q.TenantID == nil || *q.TenantID != 42 || q.Period != "2026-06" || q.Limit != 7 {
				t.Fatalf("filters not passed through: %+v", q)
			}
			return &types.LexOpsDashboard{
				Period:  "2026-06",
				Summary: types.LexOpsDashboardSummary{QuestionCount: 3},
			}, nil
		},
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/lex/admin/ops-dashboard?tenant_id=42&period=2026-06&limit=7", nil)
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var got lexOpsDashboardResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.Data == nil || got.Data.Summary.QuestionCount != 3 {
		t.Fatalf("unexpected dashboard response: %+v", got)
	}
}

func TestLexCommercialHandler_AgentTemplatesAndEnablement(t *testing.T) {
	var seen *interfaces.LexAgentTemplateEnableRequest
	svc := &stubLexCommercialService{
		listTemplates: func(context.Context) ([]types.LexAgentTemplate, error) {
			return []types.LexAgentTemplate{{Code: "rd_assistant", Name: "研发助手"}}, nil
		},
		enableTemplate: func(_ context.Context, input *interfaces.LexAgentTemplateEnableRequest) (*types.LexAgentTemplateEnablement, error) {
			seen = input
			return &types.LexAgentTemplateEnablement{
				ID:              9,
				TenantID:        input.TenantID,
				TemplateCode:    input.TemplateCode,
				KnowledgeBaseID: input.KnowledgeBaseID,
				Status:          "enabled",
			}, nil
		},
		listEnablements: func(_ context.Context, tenantID uint64) ([]*types.LexAgentTemplateEnablement, error) {
			if tenantID != 42 {
				t.Fatalf("tenant_id not passed through: %d", tenantID)
			}
			return []*types.LexAgentTemplateEnablement{{TenantID: tenantID, TemplateCode: "rd_assistant"}}, nil
		},
	}
	router := newLexCommercialTestRouter(svc)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/lex/admin/agent-templates", nil)
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 templates, got %d body=%s", w.Code, w.Body.String())
	}
	var templates lexAgentTemplateListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &templates); err != nil {
		t.Fatalf("unmarshal templates: %v", err)
	}
	if len(templates.Data) != 1 || templates.Data[0].Code != "rd_assistant" {
		t.Fatalf("unexpected templates: %+v", templates)
	}

	body := map[string]any{
		"tenant_id":         42,
		"template_code":     "rd_assistant",
		"knowledge_base_id": "kb-1",
		"config":            map[string]any{"mode": "strict"},
	}
	buf, _ := json.Marshal(body)
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/lex/admin/agent-templates/enable", bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 enablement, got %d body=%s", w.Code, w.Body.String())
	}
	if seen == nil || seen.TenantID != 42 || seen.TemplateCode != "rd_assistant" ||
		seen.KnowledgeBaseID != "kb-1" || !strings.Contains(seen.Config.ToString(), "strict") {
		t.Fatalf("enable payload not passed through: %+v", seen)
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/lex/admin/agent-template-enablement?tenant_id=42", nil)
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 enablement list, got %d body=%s", w.Code, w.Body.String())
	}
	var enablements lexAgentTemplateEnablementListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &enablements); err != nil {
		t.Fatalf("unmarshal enablements: %v", err)
	}
	if len(enablements.Data) != 1 || enablements.Data[0].TemplateCode != "rd_assistant" {
		t.Fatalf("unexpected enablements: %+v", enablements)
	}
}

func TestLexCommercialHandler_AgentTemplatesUseContextTenantWhenOmitted(t *testing.T) {
	repo := &handlerPermissionFlowRepo{}
	router := newLexCommercialTestRouter(appservice.NewLexCommercialService(repo, nil, nil))
	reqCtx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
	reqCtx = context.WithValue(reqCtx, types.UserIDContextKey, "u-admin")

	body := map[string]any{
		"template_code":     "training_assistant",
		"knowledge_base_id": "kb-training",
	}
	buf, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/lex/admin/agent-templates/enable", bytes.NewReader(buf)).
		WithContext(reqCtx)
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 enablement, got %d body=%s", w.Code, w.Body.String())
	}
	if len(repo.enablements) != 1 {
		t.Fatalf("expected one context-tenant enablement, got %+v", repo.enablements)
	}
	enablement := repo.enablements[0]
	if enablement.TenantID != 42 ||
		enablement.TemplateCode != "training_assistant" ||
		enablement.KnowledgeBaseID != "kb-training" ||
		enablement.EnabledByUserID != "u-admin" {
		t.Fatalf("enablement did not use context tenant/user: %+v", enablement)
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/lex/admin/agent-template-enablement", nil).
		WithContext(reqCtx)
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 enablement list, got %d body=%s", w.Code, w.Body.String())
	}
	var got lexAgentTemplateEnablementListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal enablements: %v", err)
	}
	if len(got.Data) != 1 || got.Data[0].TenantID != 42 || got.Data[0].TemplateCode != "training_assistant" {
		t.Fatalf("unexpected context-tenant enablements: %+v", got.Data)
	}
}

func TestLexCommercialHandler_PermissionsPassPayloads(t *testing.T) {
	var seenDepartment *interfaces.LexPermissionDepartmentInput
	var seenProject *interfaces.LexPermissionProjectInput
	var seenMembership *interfaces.LexPermissionSubjectMembershipInput
	var seenPolicy *interfaces.LexPermissionPolicyInput
	svc := &stubLexCommercialService{
		upsertDepartment: func(_ context.Context, input *interfaces.LexPermissionDepartmentInput) (*types.LexPermissionDepartment, error) {
			seenDepartment = input
			return &types.LexPermissionDepartment{
				ID:       11,
				TenantID: input.TenantID,
				Name:     input.Name,
			}, nil
		},
		listDepartments: func(_ context.Context, tenantID uint64) ([]*types.LexPermissionDepartment, error) {
			if tenantID != 42 {
				t.Fatalf("tenant_id not passed through: %d", tenantID)
			}
			return []*types.LexPermissionDepartment{{ID: 11, TenantID: tenantID, Name: "R&D"}}, nil
		},
		upsertProject: func(_ context.Context, input *interfaces.LexPermissionProjectInput) (*types.LexPermissionProject, error) {
			seenProject = input
			return &types.LexPermissionProject{ID: 22, TenantID: input.TenantID, Name: input.Name}, nil
		},
		upsertPolicy: func(_ context.Context, input *interfaces.LexPermissionPolicyInput) (*types.LexPermissionPolicy, error) {
			seenPolicy = input
			return &types.LexPermissionPolicy{
				ID:           33,
				TenantID:     input.TenantID,
				SubjectType:  input.SubjectType,
				SubjectID:    input.SubjectID,
				ResourceType: input.ResourceType,
				ResourceID:   input.ResourceID,
				Permission:   input.Permission,
				Effect:       input.Effect,
			}, nil
		},
		listProjects: func(_ context.Context, tenantID uint64) ([]*types.LexPermissionProject, error) {
			return []*types.LexPermissionProject{{ID: 22, TenantID: tenantID, Name: "Apollo"}}, nil
		},
		upsertMembership: func(_ context.Context, input *interfaces.LexPermissionSubjectMembershipInput) (*types.LexPermissionSubjectMembership, error) {
			seenMembership = input
			return &types.LexPermissionSubjectMembership{
				ID:          44,
				TenantID:    input.TenantID,
				UserID:      input.UserID,
				SubjectType: input.SubjectType,
				SubjectID:   input.SubjectID,
			}, nil
		},
		listMemberships: func(_ context.Context, tenantID uint64, userID string) ([]*types.LexPermissionSubjectMembership, error) {
			if tenantID != 42 || userID != "u-reviewer" {
				t.Fatalf("membership filters not passed through: tenant=%d user=%s", tenantID, userID)
			}
			return []*types.LexPermissionSubjectMembership{{
				ID:          44,
				TenantID:    tenantID,
				UserID:      userID,
				SubjectType: "department",
				SubjectID:   "legal",
			}}, nil
		},
		listPolicies: func(_ context.Context, tenantID uint64) ([]*types.LexPermissionPolicy, error) {
			return []*types.LexPermissionPolicy{{ID: 33, TenantID: tenantID, SubjectType: "department"}}, nil
		},
	}
	router := newLexCommercialTestRouter(svc)

	body := map[string]any{"tenant_id": 42, "parent_id": 7, "name": "R&D", "external_id": "dept-1"}
	buf, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/lex/admin/permissions/departments", bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 department, got %d body=%s", w.Code, w.Body.String())
	}
	if seenDepartment == nil || seenDepartment.TenantID != 42 || seenDepartment.ParentID != 7 || seenDepartment.Name != "R&D" {
		t.Fatalf("department payload not passed through: %+v", seenDepartment)
	}

	body = map[string]any{"tenant_id": 42, "name": "Apollo", "description": "核心项目"}
	buf, _ = json.Marshal(body)
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/lex/admin/permissions/projects", bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 project, got %d body=%s", w.Code, w.Body.String())
	}
	if seenProject == nil || seenProject.TenantID != 42 || seenProject.Description != "核心项目" {
		t.Fatalf("project payload not passed through: %+v", seenProject)
	}

	body = map[string]any{
		"tenant_id":    42,
		"user_id":      "u-reviewer",
		"subject_type": "department",
		"subject_id":   "legal",
	}
	buf, _ = json.Marshal(body)
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/lex/admin/permissions/memberships", bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 membership, got %d body=%s", w.Code, w.Body.String())
	}
	if seenMembership == nil || seenMembership.TenantID != 42 || seenMembership.UserID != "u-reviewer" ||
		seenMembership.SubjectType != "department" || seenMembership.SubjectID != "legal" {
		t.Fatalf("membership payload not passed through: %+v", seenMembership)
	}

	body = map[string]any{
		"tenant_id":     42,
		"subject_type":  "department",
		"subject_id":    "11",
		"resource_type": "knowledge_base",
		"resource_id":   "kb-1",
		"permission":    "read",
		"effect":        "allow",
	}
	buf, _ = json.Marshal(body)
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/lex/admin/permissions/policies", bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 policy, got %d body=%s", w.Code, w.Body.String())
	}
	if seenPolicy == nil || seenPolicy.ResourceID != "kb-1" || seenPolicy.Permission != "read" {
		t.Fatalf("policy payload not passed through: %+v", seenPolicy)
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/lex/admin/permissions/departments?tenant_id=42", nil)
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 department list, got %d body=%s", w.Code, w.Body.String())
	}
	var departments lexPermissionDepartmentListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &departments); err != nil {
		t.Fatalf("unmarshal departments: %v", err)
	}
	if len(departments.Data) != 1 || departments.Data[0].Name != "R&D" {
		t.Fatalf("unexpected departments: %+v", departments)
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/lex/admin/permissions/memberships?tenant_id=42&user_id=u-reviewer", nil)
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 membership list, got %d body=%s", w.Code, w.Body.String())
	}
	var memberships lexPermissionSubjectMembershipListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &memberships); err != nil {
		t.Fatalf("unmarshal memberships: %v", err)
	}
	if len(memberships.Data) != 1 || memberships.Data[0].UserID != "u-reviewer" || memberships.Data[0].SubjectID != "legal" {
		t.Fatalf("unexpected memberships: %+v", memberships)
	}
}

type handlerPermissionFlowRepo struct {
	interfaces.LexCommercialRepository

	nextDepartmentID uint64
	nextProjectID    uint64
	nextMembershipID uint64
	nextPolicyID     uint64
	nextEnablementID uint64
	departments      []*types.LexPermissionDepartment
	projects         []*types.LexPermissionProject
	memberships      []*types.LexPermissionSubjectMembership
	policies         []*types.LexPermissionPolicy
	enablements      []*types.LexAgentTemplateEnablement
}

func (r *handlerPermissionFlowRepo) UpsertAgentTemplateEnablement(
	_ context.Context,
	enablement *types.LexAgentTemplateEnablement,
) error {
	if enablement.ID == 0 {
		r.nextEnablementID++
		enablement.ID = r.nextEnablementID
	}
	for i, row := range r.enablements {
		if row.TenantID == enablement.TenantID &&
			row.TemplateCode == enablement.TemplateCode &&
			row.KnowledgeBaseID == enablement.KnowledgeBaseID {
			r.enablements[i] = enablement
			return nil
		}
	}
	r.enablements = append(r.enablements, enablement)
	return nil
}

func (r *handlerPermissionFlowRepo) ListAgentTemplateEnablements(
	_ context.Context,
	tenantID uint64,
) ([]*types.LexAgentTemplateEnablement, error) {
	rows := make([]*types.LexAgentTemplateEnablement, 0)
	for _, row := range r.enablements {
		if row.TenantID == tenantID {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

func (r *handlerPermissionFlowRepo) UpsertPermissionDepartment(
	_ context.Context,
	department *types.LexPermissionDepartment,
) error {
	if department.ID == 0 {
		r.nextDepartmentID++
		department.ID = r.nextDepartmentID
		r.departments = append(r.departments, department)
		return nil
	}
	for i, row := range r.departments {
		if row.ID == department.ID && row.TenantID == department.TenantID {
			r.departments[i] = department
			return nil
		}
	}
	r.departments = append(r.departments, department)
	return nil
}

func (r *handlerPermissionFlowRepo) ListPermissionDepartments(
	_ context.Context,
	tenantID uint64,
) ([]*types.LexPermissionDepartment, error) {
	rows := make([]*types.LexPermissionDepartment, 0)
	for _, row := range r.departments {
		if row.TenantID == tenantID {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

func (r *handlerPermissionFlowRepo) UpsertPermissionProject(
	_ context.Context,
	project *types.LexPermissionProject,
) error {
	if project.ID == 0 {
		r.nextProjectID++
		project.ID = r.nextProjectID
		r.projects = append(r.projects, project)
		return nil
	}
	for i, row := range r.projects {
		if row.ID == project.ID && row.TenantID == project.TenantID {
			r.projects[i] = project
			return nil
		}
	}
	r.projects = append(r.projects, project)
	return nil
}

func (r *handlerPermissionFlowRepo) ListPermissionProjects(
	_ context.Context,
	tenantID uint64,
) ([]*types.LexPermissionProject, error) {
	rows := make([]*types.LexPermissionProject, 0)
	for _, row := range r.projects {
		if row.TenantID == tenantID {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

func (r *handlerPermissionFlowRepo) UpsertPermissionSubjectMembership(
	_ context.Context,
	membership *types.LexPermissionSubjectMembership,
) error {
	if membership.ID == 0 {
		for i, row := range r.memberships {
			if row.TenantID == membership.TenantID && row.UserID == membership.UserID &&
				row.SubjectType == membership.SubjectType && row.SubjectID == membership.SubjectID {
				membership.ID = row.ID
				membership.CreatedAt = row.CreatedAt
				r.memberships[i] = membership
				return nil
			}
		}
		r.nextMembershipID++
		membership.ID = r.nextMembershipID
		r.memberships = append(r.memberships, membership)
		return nil
	}
	for i, row := range r.memberships {
		if row.ID == membership.ID && row.TenantID == membership.TenantID {
			r.memberships[i] = membership
			return nil
		}
	}
	r.memberships = append(r.memberships, membership)
	return nil
}

func (r *handlerPermissionFlowRepo) ListPermissionSubjectMemberships(
	_ context.Context,
	tenantID uint64,
	userID string,
) ([]*types.LexPermissionSubjectMembership, error) {
	rows := make([]*types.LexPermissionSubjectMembership, 0)
	for _, row := range r.memberships {
		if row.TenantID == tenantID && row.UserID == userID {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

func (r *handlerPermissionFlowRepo) UpsertPermissionPolicy(
	_ context.Context,
	policy *types.LexPermissionPolicy,
) error {
	if policy.ID == 0 {
		r.nextPolicyID++
		policy.ID = r.nextPolicyID
		r.policies = append(r.policies, policy)
		return nil
	}
	for i, row := range r.policies {
		if row.ID == policy.ID && row.TenantID == policy.TenantID {
			r.policies[i] = policy
			return nil
		}
	}
	r.policies = append(r.policies, policy)
	return nil
}

func (r *handlerPermissionFlowRepo) ListPermissionPolicies(
	_ context.Context,
	tenantID uint64,
) ([]*types.LexPermissionPolicy, error) {
	rows := make([]*types.LexPermissionPolicy, 0)
	for _, row := range r.policies {
		if row.TenantID == tenantID {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

func TestLexCommercialHandler_PermissionsUseContextTenantWhenOmitted(t *testing.T) {
	repo := &handlerPermissionFlowRepo{}
	router := newLexCommercialTestRouter(appservice.NewLexCommercialService(repo, nil, nil))
	reqCtx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
	reqCtx = context.WithValue(reqCtx, types.UserIDContextKey, "u-admin")

	body := map[string]any{"name": "Legal", "external_id": "dept-legal"}
	buf, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/lex/admin/permissions/departments", bytes.NewReader(buf)).
		WithContext(reqCtx)
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 department, got %d body=%s", w.Code, w.Body.String())
	}

	body = map[string]any{"name": "Contract Review", "description": "Legal review project"}
	buf, _ = json.Marshal(body)
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/lex/admin/permissions/projects", bytes.NewReader(buf)).
		WithContext(reqCtx)
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 project, got %d body=%s", w.Code, w.Body.String())
	}

	body = map[string]any{
		"user_id":      "u-reviewer",
		"subject_type": "department",
		"subject_id":   "dept-legal",
	}
	buf, _ = json.Marshal(body)
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/lex/admin/permissions/memberships", bytes.NewReader(buf)).
		WithContext(reqCtx)
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 membership, got %d body=%s", w.Code, w.Body.String())
	}

	body = map[string]any{
		"subject_type":  "user",
		"subject_id":    "u-reviewer",
		"resource_type": "knowledge_base",
		"resource_id":   "kb-contract",
		"permission":    "read",
		"effect":        "allow",
	}
	buf, _ = json.Marshal(body)
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/lex/admin/permissions/policies", bytes.NewReader(buf)).
		WithContext(reqCtx)
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 policy, got %d body=%s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/lex/admin/permissions/policies", nil).WithContext(reqCtx)
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 policies, got %d body=%s", w.Code, w.Body.String())
	}
	var policies lexPermissionPolicyListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &policies); err != nil {
		t.Fatalf("unmarshal policies: %v", err)
	}
	if len(policies.Data) != 1 {
		t.Fatalf("expected one context-tenant policy, got %+v", policies.Data)
	}
	policy := policies.Data[0]
	if policy.TenantID != 42 || policy.CreatedByUserID != "u-admin" ||
		policy.SubjectID != "u-reviewer" || policy.ResourceID != "kb-contract" {
		t.Fatalf("unexpected context-tenant policy: %+v", policy)
	}
	if len(repo.departments) != 1 || repo.departments[0].TenantID != 42 || repo.departments[0].Name != "Legal" {
		t.Fatalf("department did not use context tenant: %+v", repo.departments)
	}
	if len(repo.projects) != 1 || repo.projects[0].TenantID != 42 || repo.projects[0].Name != "Contract Review" {
		t.Fatalf("project did not use context tenant: %+v", repo.projects)
	}
	if len(repo.memberships) != 1 || repo.memberships[0].TenantID != 42 ||
		repo.memberships[0].UserID != "u-reviewer" || repo.memberships[0].SubjectID != "dept-legal" {
		t.Fatalf("membership did not use context tenant: %+v", repo.memberships)
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/lex/admin/permissions/memberships?user_id=u-reviewer", nil).WithContext(reqCtx)
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 memberships, got %d body=%s", w.Code, w.Body.String())
	}
	var memberships lexPermissionSubjectMembershipListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &memberships); err != nil {
		t.Fatalf("unmarshal memberships: %v", err)
	}
	if len(memberships.Data) != 1 || memberships.Data[0].TenantID != 42 || memberships.Data[0].SubjectID != "dept-legal" {
		t.Fatalf("unexpected context-tenant memberships: %+v", memberships.Data)
	}
}

func TestLexCommercialHandler_SubmitAnswerFeedbackPassesPayload(t *testing.T) {
	var seen *interfaces.LexAnswerFeedbackInput
	svc := &stubLexCommercialService{
		submitFeedback: func(_ context.Context, input *interfaces.LexAnswerFeedbackInput) (*types.LexAnswerFeedback, error) {
			seen = input
			return &types.LexAnswerFeedback{
				ID:                 9,
				TenantID:           42,
				SessionID:          input.SessionID,
				UserMessageID:      input.UserMessageID,
				AssistantMessageID: input.AssistantMessageID,
				Rating:             input.Rating,
			}, nil
		},
	}
	body := map[string]string{
		"session_id":           "s-1",
		"user_message_id":      "u-1",
		"assistant_message_id": "a-1",
		"rating":               "helpful",
		"reason":               "citation",
		"comment":              "good",
	}
	buf, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/lex/answer-feedback", bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", w.Code, w.Body.String())
	}
	if seen == nil || seen.SessionID != "s-1" || seen.AssistantMessageID != "a-1" || seen.Rating != "helpful" {
		t.Fatalf("payload was not passed through: %+v", seen)
	}
}

func TestLexCommercialHandler_ListAnswerFeedbackPassesFiltersAndCursor(t *testing.T) {
	svc := &stubLexCommercialService{
		listFeedback: func(_ context.Context, q *interfaces.LexAnswerFeedbackQuery) ([]*types.LexAnswerFeedback, error) {
			if q.TenantID != 42 || q.SessionID != "s-1" || q.UserID != "u-1" ||
				q.Rating != "unhelpful" || q.IsFallback == nil || *q.IsFallback != true ||
				q.AfterID != 20 || q.Limit != 2 {
				t.Fatalf("filters not passed through: %+v", q)
			}
			return []*types.LexAnswerFeedback{
				{ID: 19, TenantID: 42, Rating: "unhelpful"},
				{ID: 18, TenantID: 42, Rating: "unhelpful"},
			}, nil
		},
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(
		http.MethodGet,
		"/lex/admin/answer-feedback?tenant_id=42&session_id=s-1&user_id=u-1&rating=unhelpful&is_fallback=true&after_id=20&limit=2",
		nil,
	)
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var got lexAnswerFeedbackListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.NextCursor != 18 || len(got.Data) != 2 {
		t.Fatalf("unexpected feedback response: %+v", got)
	}
}

func TestLexCommercialHandler_GetAndUpdateSubscription(t *testing.T) {
	var seenTenant uint64
	var seenPatch *interfaces.LexSubscriptionUpdate
	svc := &stubLexCommercialService{
		getSubscription: func(_ context.Context, tenantID uint64) (*types.LexTenantSubscription, error) {
			seenTenant = tenantID
			return &types.LexTenantSubscription{TenantID: tenantID, PlanCode: "lite", Status: "trial"}, nil
		},
		updateSubscription: func(_ context.Context, tenantID uint64, patch *interfaces.LexSubscriptionUpdate) (*types.LexTenantSubscription, error) {
			seenTenant = tenantID
			seenPatch = patch
			return &types.LexTenantSubscription{TenantID: tenantID, PlanCode: patch.PlanCode, Status: patch.Status}, nil
		},
	}

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/lex/admin/tenants/42/subscription", nil)
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusOK || seenTenant != 42 {
		t.Fatalf("expected 200 and tenant 42, got code=%d tenant=%d body=%s", w.Code, seenTenant, w.Body.String())
	}

	body := map[string]any{
		"plan_code":  "pro",
		"status":     "active",
		"quota_json": map[string]any{"monthly_qa_quota": 99},
		"notes":      "approved",
	}
	buf, _ := json.Marshal(body)
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/lex/admin/tenants/42/subscription", bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	if seenPatch == nil || seenPatch.PlanCode != "pro" || seenPatch.Status != "active" || seenPatch.Notes != "approved" {
		t.Fatalf("patch was not passed through: %+v", seenPatch)
	}
}

func TestLexCommercialHandler_GetTenantCapabilities(t *testing.T) {
	var seenTenant uint64
	svc := &stubLexCommercialService{
		getCapabilities: func(_ context.Context, tenantID uint64) (*types.LexTenantCapabilities, error) {
			seenTenant = tenantID
			return &types.LexTenantCapabilities{
				PlanCode:                      "pro",
				SubscriptionStatus:            "active",
				ModelConcurrentRequests:       8,
				ModelQueueDepth:               80,
				ModelQueuePriority:            "high",
				BatchEmbeddingChunksPerMinute: 500,
				PlatformManagedModels:         true,
			}, nil
		},
	}

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/lex/admin/tenants/42/capabilities", nil)
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusOK || seenTenant != 42 {
		t.Fatalf("expected 200 and tenant 42, got code=%d tenant=%d body=%s", w.Code, seenTenant, w.Body.String())
	}
	var got lexCapabilitiesResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal capabilities: %v", err)
	}
	if got.Data == nil || got.Data.PlanCode != "pro" ||
		got.Data.ModelConcurrentRequests != 8 ||
		got.Data.ModelQueueDepth != 80 ||
		got.Data.ModelQueuePriority != "high" {
		t.Fatalf("unexpected capabilities response: %+v", got.Data)
	}
}

func TestLexCommercialHandler_UsageListAndRecalculate(t *testing.T) {
	svc := &stubLexCommercialService{
		listUsage: func(_ context.Context, tenantID uint64, period string) ([]*types.LexUsageCounter, error) {
			if tenantID != 42 || period != "2026-06" {
				t.Fatalf("unexpected list usage args tenant=%d period=%s", tenantID, period)
			}
			return []*types.LexUsageCounter{{TenantID: tenantID, Period: period, Metric: "users", Used: 2, Limit: 10}}, nil
		},
		recalculateUsage: func(_ context.Context, tenantID uint64, period string) ([]*types.LexUsageCounter, error) {
			if tenantID != 42 || period != "2026-06" {
				t.Fatalf("unexpected recalculate args tenant=%d period=%s", tenantID, period)
			}
			return []*types.LexUsageCounter{{TenantID: tenantID, Period: period, Metric: "qa_count", Used: 3, Limit: 40}}, nil
		},
	}

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/lex/admin/tenants/42/usage?period=2026-06", nil)
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var listed lexUsageListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &listed); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if len(listed.Data) != 1 || listed.Data[0].Metric != "users" {
		t.Fatalf("unexpected usage list response: %+v", listed)
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/lex/admin/tenants/42/usage/recalculate?period=2026-06", nil)
	newLexCommercialTestRouter(svc).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var recalculated lexUsageListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &recalculated); err != nil {
		t.Fatalf("unmarshal recalculate: %v", err)
	}
	if len(recalculated.Data) != 1 || recalculated.Data[0].Metric != "qa_count" {
		t.Fatalf("unexpected recalculated response: %+v", recalculated)
	}
}

func TestLexCommercialHandler_CurrentTenantCommercialReadModelsUseContextTenant(t *testing.T) {
	svc := &stubLexCommercialService{
		getSubscription: func(_ context.Context, tenantID uint64) (*types.LexTenantSubscription, error) {
			if tenantID != 77 {
				t.Fatalf("subscription should use context tenant 77, got %d", tenantID)
			}
			return &types.LexTenantSubscription{TenantID: tenantID, PlanCode: "standard", Status: "active"}, nil
		},
		listUsage: func(_ context.Context, tenantID uint64, period string) ([]*types.LexUsageCounter, error) {
			if tenantID != 77 || period != "2026-06" {
				t.Fatalf("usage should use context tenant 77 and requested period, got tenant=%d period=%s", tenantID, period)
			}
			return []*types.LexUsageCounter{
				{TenantID: tenantID, Period: period, Metric: "storage_bytes", Used: 1024, Limit: 2048},
			}, nil
		},
	}
	router := newLexCommercialTestRouter(svc)
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(77))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/lex/me/subscription", nil).WithContext(ctx)
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var sub lexSubscriptionResponse
	if err := json.Unmarshal(w.Body.Bytes(), &sub); err != nil {
		t.Fatalf("unmarshal subscription: %v", err)
	}
	if sub.Data == nil || sub.Data.TenantID != 77 || sub.Data.PlanCode != "standard" {
		t.Fatalf("unexpected subscription response: %+v", sub)
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/lex/me/usage?period=2026-06", nil).WithContext(ctx)
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var usage lexUsageListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &usage); err != nil {
		t.Fatalf("unmarshal usage: %v", err)
	}
	if usage.Period != "2026-06" || len(usage.Data) != 1 || usage.Data[0].Metric != "storage_bytes" {
		t.Fatalf("unexpected usage response: %+v", usage)
	}
}

func TestLexCommercialHandler_CurrentTenantOpsReadModelsIgnoreTenantQuery(t *testing.T) {
	var sawAuditTenant *uint64
	var sawDashboardTenant *uint64
	var sawFeedbackTenant uint64
	var sawRecalculateTenant uint64
	svc := &stubLexCommercialService{
		listAudit: func(_ context.Context, q *interfaces.LexAuditQuery) ([]*types.AuditLog, error) {
			sawAuditTenant = q.TenantID
			return []*types.AuditLog{{ID: 11, TenantID: *q.TenantID, Action: types.AuditActionLexPlanChanged}}, nil
		},
		getDashboard: func(_ context.Context, q *interfaces.LexOpsDashboardQuery) (*types.LexOpsDashboard, error) {
			sawDashboardTenant = q.TenantID
			return &types.LexOpsDashboard{Period: q.Period}, nil
		},
		listFeedback: func(_ context.Context, q *interfaces.LexAnswerFeedbackQuery) ([]*types.LexAnswerFeedback, error) {
			sawFeedbackTenant = q.TenantID
			return []*types.LexAnswerFeedback{{ID: 9, TenantID: q.TenantID, Rating: q.Rating}}, nil
		},
		recalculateUsage: func(_ context.Context, tenantID uint64, period string) ([]*types.LexUsageCounter, error) {
			sawRecalculateTenant = tenantID
			return []*types.LexUsageCounter{{TenantID: tenantID, Period: period, Metric: "qa_count", Used: 1, Limit: 10}}, nil
		},
	}
	router := newLexCommercialTestRouter(svc)
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(77))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/lex/ops/audit-logs?tenant_id=42&action=lex.plan_changed", nil).
		WithContext(ctx)
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 audit, got %d body=%s", w.Code, w.Body.String())
	}
	if sawAuditTenant == nil || *sawAuditTenant != 77 {
		t.Fatalf("audit should force tenant 77, got %v", sawAuditTenant)
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/lex/ops/ops-dashboard?tenant_id=42&period=2026-06", nil).
		WithContext(ctx)
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 dashboard, got %d body=%s", w.Code, w.Body.String())
	}
	if sawDashboardTenant == nil || *sawDashboardTenant != 77 {
		t.Fatalf("dashboard should force tenant 77, got %v", sawDashboardTenant)
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(
		http.MethodGet,
		"/lex/ops/answer-feedback?tenant_id=42&rating=unhelpful&is_fallback=true",
		nil,
	).WithContext(ctx)
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 feedback, got %d body=%s", w.Code, w.Body.String())
	}
	if sawFeedbackTenant != 77 {
		t.Fatalf("feedback should force tenant 77, got %d", sawFeedbackTenant)
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/lex/ops/usage/recalculate?period=2026-06", nil).
		WithContext(ctx)
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 recalculate, got %d body=%s", w.Code, w.Body.String())
	}
	if sawRecalculateTenant != 77 {
		t.Fatalf("usage recalculate should force tenant 77, got %d", sawRecalculateTenant)
	}
}

func TestLexCommercialHandler_CurrentTenantOpsWritesIgnoreBodyTenant(t *testing.T) {
	var templateTenant uint64
	var departmentTenant uint64
	var projectTenant uint64
	var membershipTenant uint64
	var policyTenant uint64
	svc := &stubLexCommercialService{
		enableTemplate: func(_ context.Context, input *interfaces.LexAgentTemplateEnableRequest) (*types.LexAgentTemplateEnablement, error) {
			templateTenant = input.TenantID
			return &types.LexAgentTemplateEnablement{TenantID: input.TenantID, TemplateCode: input.TemplateCode}, nil
		},
		upsertDepartment: func(_ context.Context, input *interfaces.LexPermissionDepartmentInput) (*types.LexPermissionDepartment, error) {
			departmentTenant = input.TenantID
			return &types.LexPermissionDepartment{TenantID: input.TenantID, Name: input.Name}, nil
		},
		upsertProject: func(_ context.Context, input *interfaces.LexPermissionProjectInput) (*types.LexPermissionProject, error) {
			projectTenant = input.TenantID
			return &types.LexPermissionProject{TenantID: input.TenantID, Name: input.Name}, nil
		},
		upsertMembership: func(_ context.Context, input *interfaces.LexPermissionSubjectMembershipInput) (*types.LexPermissionSubjectMembership, error) {
			membershipTenant = input.TenantID
			return &types.LexPermissionSubjectMembership{TenantID: input.TenantID, UserID: input.UserID, SubjectID: input.SubjectID}, nil
		},
		upsertPolicy: func(_ context.Context, input *interfaces.LexPermissionPolicyInput) (*types.LexPermissionPolicy, error) {
			policyTenant = input.TenantID
			return &types.LexPermissionPolicy{TenantID: input.TenantID, SubjectType: input.SubjectType, SubjectID: input.SubjectID, ResourceType: input.ResourceType, ResourceID: input.ResourceID, Permission: input.Permission}, nil
		},
	}
	router := newLexCommercialTestRouter(svc)
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(77))

	cases := []struct {
		name string
		path string
		body map[string]any
	}{
		{
			name: "template",
			path: "/lex/ops/agent-templates/enable",
			body: map[string]any{"tenant_id": 42, "template_code": "contract_review"},
		},
		{
			name: "department",
			path: "/lex/ops/permissions/departments",
			body: map[string]any{"tenant_id": 42, "name": "Legal"},
		},
		{
			name: "project",
			path: "/lex/ops/permissions/projects",
			body: map[string]any{"tenant_id": 42, "name": "Project"},
		},
		{
			name: "membership",
			path: "/lex/ops/permissions/memberships",
			body: map[string]any{"tenant_id": 42, "user_id": "u-1", "subject_type": "department", "subject_id": "dept-1"},
		},
		{
			name: "policy",
			path: "/lex/ops/permissions/policies",
			body: map[string]any{
				"tenant_id":     42,
				"subject_type":  "user",
				"subject_id":    "u-1",
				"resource_type": "knowledge_base",
				"resource_id":   "kb-1",
				"permission":    "read",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			buf, _ := json.Marshal(tc.body)
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, tc.path, bytes.NewReader(buf)).WithContext(ctx)
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(w, req)
			if w.Code != http.StatusOK && w.Code != http.StatusCreated {
				t.Fatalf("expected success, got %d body=%s", w.Code, w.Body.String())
			}
		})
	}

	if templateTenant != 77 || departmentTenant != 77 || projectTenant != 77 || membershipTenant != 77 || policyTenant != 77 {
		t.Fatalf(
			"ops writes should force tenant 77, got template=%d department=%d project=%d membership=%d policy=%d",
			templateTenant,
			departmentTenant,
			projectTenant,
			membershipTenant,
			policyTenant,
		)
	}
}
