package service

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/application/repository"
	apperrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

type stubLexCommercialRepo struct {
	interfaces.LexCommercialRepository
	created             []*types.LexLead
	defaultPlanCode     string
	defaultTenantID     uint64
	defaultInput        *interfaces.LexDefaultSubscriptionInput
	plan                *types.LexPlan
	plans               map[string]*types.LexPlan
	sub                 *types.LexTenantSubscription
	counters            []*types.LexUsageCounter
	usage               map[string]int64
	addonProducts       map[string]*types.LexAddonProduct
	addonOrders         map[uint64]*types.LexAddonOrder
	quotaAddons         []*types.LexTenantQuotaAddon
	activatedOrder      *types.LexAddonOrder
	activatedAddons     []*types.LexTenantQuotaAddon
	transactionAudits   []*types.AuditLog
	refundedOrder       *types.LexAddonOrder
	refundAudit         *types.AuditLog
	feedback            *types.LexAnswerFeedback
	feedbackRows        []*types.LexAnswerFeedback
	assistantMsg        *types.Message
	assistantErr        error
	updateErr           error
	tenantOverviewQuery *interfaces.LexTenantOverviewQuery
	opsDashboardQuery   *interfaces.LexOpsDashboardQuery
	enablement          *types.LexAgentTemplateEnablement
	enablements         []*types.LexAgentTemplateEnablement
	department          *types.LexPermissionDepartment
	project             *types.LexPermissionProject
	policy              *types.LexPermissionPolicy
	policies            []*types.LexPermissionPolicy
	policyTenantID      uint64
	memberships         []*types.LexPermissionSubjectMembership
}

func defaultLitePlanForQuotaTest() *types.LexPlan {
	return &types.LexPlan{
		Code:              "lite",
		Name:              "Lite",
		MaxUsers:          1,
		MaxKnowledgeBases: 1,
		MaxStorageBytes:   104857600,
		MonthlyQAQuota:    200,
		MonthlyModelCalls: 600,
		Features:          types.JSON(`{"monthly_documents":50,"max_agents":1}`),
		IsPublic:          true,
	}
}

func (s *stubLexCommercialRepo) EnsureDefaultSubscription(
	_ context.Context,
	tenantID uint64,
	input *interfaces.LexDefaultSubscriptionInput,
) error {
	s.defaultTenantID = tenantID
	if input != nil {
		cp := *input
		s.defaultInput = &cp
		s.defaultPlanCode = input.PlanCode
	}
	return nil
}

func (s *stubLexCommercialRepo) ListAddonProducts(_ context.Context, activeOnly bool) ([]*types.LexAddonProduct, error) {
	rows := make([]*types.LexAddonProduct, 0, len(s.addonProducts))
	for _, product := range s.addonProducts {
		if product == nil {
			continue
		}
		if activeOnly && !product.IsActive {
			continue
		}
		rows = append(rows, product)
	}
	return rows, nil
}

func (s *stubLexCommercialRepo) GetAddonProductByCode(_ context.Context, code string) (*types.LexAddonProduct, error) {
	if product := s.addonProducts[code]; product != nil {
		return product, nil
	}
	return nil, repository.ErrLexAddonProductNotFound
}

func (s *stubLexCommercialRepo) CreateAddonOrder(_ context.Context, order *types.LexAddonOrder, audit *types.AuditLog) error {
	if s.addonOrders == nil {
		s.addonOrders = map[uint64]*types.LexAddonOrder{}
	}
	if order.ID == 0 {
		order.ID = uint64(len(s.addonOrders) + 1)
	}
	cp := *order
	s.addonOrders[order.ID] = &cp
	if audit != nil {
		if audit.TargetID == "" {
			audit.TargetID = fmt.Sprintf("%d", order.ID)
		}
		s.transactionAudits = append(s.transactionAudits, audit)
	}
	return nil
}

func (s *stubLexCommercialRepo) GetAddonOrder(_ context.Context, orderID uint64) (*types.LexAddonOrder, error) {
	if order := s.addonOrders[orderID]; order != nil {
		cp := *order
		return &cp, nil
	}
	return nil, repository.ErrLexAddonOrderNotFound
}

func (s *stubLexCommercialRepo) ListAddonOrders(_ context.Context, q *interfaces.LexAddonOrderQuery) ([]*types.LexAddonOrder, error) {
	rows := make([]*types.LexAddonOrder, 0, len(s.addonOrders))
	for _, order := range s.addonOrders {
		if order == nil {
			continue
		}
		if q != nil {
			if q.TenantID > 0 && order.TenantID != q.TenantID {
				continue
			}
			if q.ProductCode != "" && order.ProductCode != q.ProductCode {
				continue
			}
			if q.OrderType != "" && order.OrderType != q.OrderType {
				continue
			}
			if q.TargetPlanCode != "" && order.TargetPlanCode != q.TargetPlanCode {
				continue
			}
			if q.Status != "" && order.Status != q.Status {
				continue
			}
		}
		cp := *order
		rows = append(rows, &cp)
	}
	return rows, nil
}

func (s *stubLexCommercialRepo) UpdateAddonOrder(_ context.Context, order *types.LexAddonOrder) error {
	if s.updateErr != nil {
		return s.updateErr
	}
	if order == nil || order.ID == 0 {
		return repository.ErrLexAddonOrderNotFound
	}
	if s.addonOrders == nil || s.addonOrders[order.ID] == nil {
		return repository.ErrLexAddonOrderNotFound
	}
	cp := *order
	s.addonOrders[order.ID] = &cp
	return nil
}

func (s *stubLexCommercialRepo) CancelPendingAddonOrder(ctx context.Context, order *types.LexAddonOrder, audit *types.AuditLog) error {
	if err := s.UpdateAddonOrder(ctx, order); err != nil {
		return err
	}
	if audit != nil {
		s.transactionAudits = append(s.transactionAudits, audit)
	}
	return nil
}

func (s *stubLexCommercialRepo) RejectPendingAddonOrder(ctx context.Context, order *types.LexAddonOrder, audit *types.AuditLog) error {
	if err := s.UpdateAddonOrder(ctx, order); err != nil {
		return err
	}
	if audit != nil {
		s.transactionAudits = append(s.transactionAudits, audit)
	}
	return nil
}

func (s *stubLexCommercialRepo) ActivateAddonOrder(
	_ context.Context,
	order *types.LexAddonOrder,
	addons []*types.LexTenantQuotaAddon,
	audit *types.AuditLog,
) error {
	if err := s.UpdateAddonOrder(context.Background(), order); err != nil {
		return err
	}
	s.activatedOrder = order
	s.activatedAddons = addons
	s.quotaAddons = append(s.quotaAddons, addons...)
	if audit != nil {
		s.transactionAudits = append(s.transactionAudits, audit)
	}
	return nil
}

func (s *stubLexCommercialRepo) ConfirmPlanUpgradeOrder(
	ctx context.Context,
	order *types.LexAddonOrder,
	sub *types.LexTenantSubscription,
	audit *types.AuditLog,
) error {
	if err := s.UpdateAddonOrder(ctx, order); err != nil {
		return err
	}
	s.sub = sub
	if audit != nil {
		s.transactionAudits = append(s.transactionAudits, audit)
	}
	return nil
}

func (s *stubLexCommercialRepo) ConfirmEnterpriseContactOrder(ctx context.Context, order *types.LexAddonOrder, audit *types.AuditLog) error {
	if err := s.UpdateAddonOrder(ctx, order); err != nil {
		return err
	}
	if audit != nil {
		s.transactionAudits = append(s.transactionAudits, audit)
	}
	return nil
}

func (s *stubLexCommercialRepo) RefundAddonOrder(
	ctx context.Context,
	order *types.LexAddonOrder,
	revokedStatus string,
	audit *types.AuditLog,
) error {
	if err := s.UpdateAddonOrder(ctx, order); err != nil {
		return err
	}
	for _, addon := range s.quotaAddons {
		if addon != nil && addon.SourceOrderID == order.ID && addon.Status == "active" {
			addon.Status = revokedStatus
			addon.UpdatedAt = order.UpdatedAt
		}
	}
	s.refundedOrder = order
	s.refundAudit = audit
	return nil
}

func (s *stubLexCommercialRepo) CreateTenantQuotaAddon(_ context.Context, addon *types.LexTenantQuotaAddon) error {
	s.quotaAddons = append(s.quotaAddons, addon)
	return nil
}

func (s *stubLexCommercialRepo) ListActiveTenantQuotaAddons(
	_ context.Context,
	tenantID uint64,
	at time.Time,
) ([]*types.LexTenantQuotaAddon, error) {
	rows := make([]*types.LexTenantQuotaAddon, 0, len(s.quotaAddons))
	for _, addon := range s.quotaAddons {
		if addon == nil || addon.TenantID != tenantID || addon.Status != "active" {
			continue
		}
		if addon.StartsAt.After(at) {
			continue
		}
		if addon.ExpiresAt != nil && !addon.ExpiresAt.After(at) {
			continue
		}
		rows = append(rows, addon)
	}
	return rows, nil
}

func (s *stubLexCommercialRepo) CreateLead(_ context.Context, lead *types.LexLead) error {
	lead.ID = 77
	s.created = append(s.created, lead)
	return nil
}

func (s *stubLexCommercialRepo) ListTenantOverviews(
	_ context.Context,
	q *interfaces.LexTenantOverviewQuery,
) ([]*types.LexTenantOverview, error) {
	if q != nil {
		cp := *q
		s.tenantOverviewQuery = &cp
	}
	return []*types.LexTenantOverview{{TenantID: 42, TenantName: "Alpha", PlanCode: "pro"}}, nil
}

func (s *stubLexCommercialRepo) GetPlanByCode(_ context.Context, code string) (*types.LexPlan, error) {
	if plan := s.plans[code]; plan != nil {
		return plan, nil
	}
	if s.plan != nil && s.plan.Code == code {
		return s.plan, nil
	}
	return nil, repository.ErrLexPlanNotFound
}

func (s *stubLexCommercialRepo) GetTenantSubscription(_ context.Context, tenantID uint64) (*types.LexTenantSubscription, error) {
	if s.sub != nil && s.sub.TenantID == tenantID {
		return s.sub, nil
	}
	return nil, repository.ErrLexTenantSubscriptionNotFound
}

func (s *stubLexCommercialRepo) UpsertTenantSubscription(_ context.Context, sub *types.LexTenantSubscription) error {
	sub.ID = 88
	s.sub = sub
	return nil
}

func (s *stubLexCommercialRepo) RecalculateUsageCounters(
	_ context.Context,
	tenantID uint64,
	period string,
	_ time.Time,
	_ time.Time,
	limits map[string]int64,
) ([]*types.LexUsageCounter, error) {
	if s.usage != nil {
		s.counters = make([]*types.LexUsageCounter, 0, len(s.usage))
		for metric, used := range s.usage {
			s.counters = append(s.counters, &types.LexUsageCounter{
				TenantID: tenantID,
				Period:   period,
				Metric:   metric,
				Used:     used,
				Limit:    limits[metric],
			})
		}
		return s.counters, nil
	}
	s.counters = []*types.LexUsageCounter{
		{TenantID: tenantID, Period: period, Metric: "users", Used: 2, Limit: limits["users"]},
		{TenantID: tenantID, Period: period, Metric: "qa_count", Used: 3, Limit: limits["qa_count"]},
	}
	return s.counters, nil
}

func (s *stubLexCommercialRepo) ListUsageCounters(_ context.Context, tenantID uint64, period string) ([]*types.LexUsageCounter, error) {
	return []*types.LexUsageCounter{{TenantID: tenantID, Period: period, Metric: "users", Used: 2, Limit: 10}}, nil
}

func (s *stubLexCommercialRepo) GetOpsDashboard(
	_ context.Context,
	q *interfaces.LexOpsDashboardQuery,
	periodStart time.Time,
	periodEnd time.Time,
) (*types.LexOpsDashboard, error) {
	if q != nil {
		cp := *q
		s.opsDashboardQuery = &cp
	}
	return &types.LexOpsDashboard{
		Period:    q.Period,
		StartedAt: periodStart,
		EndedAt:   periodEnd,
		Summary:   types.LexOpsDashboardSummary{QuestionCount: 3},
	}, nil
}

func (s *stubLexCommercialRepo) CreateAnswerFeedback(_ context.Context, feedback *types.LexAnswerFeedback) error {
	feedback.ID = 66
	s.feedback = feedback
	return nil
}

func (s *stubLexCommercialRepo) ListAnswerFeedback(_ context.Context, q *interfaces.LexAnswerFeedbackQuery) ([]*types.LexAnswerFeedback, error) {
	return s.feedbackRows, nil
}

func (s *stubLexCommercialRepo) UpsertAgentTemplateEnablement(_ context.Context, enablement *types.LexAgentTemplateEnablement) error {
	enablement.ID = 99
	s.enablement = enablement
	return nil
}

func (s *stubLexCommercialRepo) ListAgentTemplateEnablements(_ context.Context, tenantID uint64) ([]*types.LexAgentTemplateEnablement, error) {
	if s.enablements != nil {
		return s.enablements, nil
	}
	return []*types.LexAgentTemplateEnablement{{TenantID: tenantID, TemplateCode: "rd_assistant", Status: "enabled"}}, nil
}

func (s *stubLexCommercialRepo) UpsertPermissionDepartment(_ context.Context, department *types.LexPermissionDepartment) error {
	if department.ID == 0 {
		department.ID = 101
	}
	s.department = department
	return nil
}

func (s *stubLexCommercialRepo) ListPermissionDepartments(_ context.Context, tenantID uint64) ([]*types.LexPermissionDepartment, error) {
	return []*types.LexPermissionDepartment{{ID: 101, TenantID: tenantID, Name: "R&D"}}, nil
}

func (s *stubLexCommercialRepo) UpsertPermissionProject(_ context.Context, project *types.LexPermissionProject) error {
	if project.ID == 0 {
		project.ID = 202
	}
	s.project = project
	return nil
}

func (s *stubLexCommercialRepo) ListPermissionProjects(_ context.Context, tenantID uint64) ([]*types.LexPermissionProject, error) {
	return []*types.LexPermissionProject{{ID: 202, TenantID: tenantID, Name: "Apollo"}}, nil
}

func (s *stubLexCommercialRepo) UpsertPermissionPolicy(_ context.Context, policy *types.LexPermissionPolicy) error {
	if policy.ID == 0 {
		policy.ID = 303
	}
	s.policy = policy
	return nil
}

func (s *stubLexCommercialRepo) ListPermissionPolicies(_ context.Context, tenantID uint64) ([]*types.LexPermissionPolicy, error) {
	s.policyTenantID = tenantID
	if s.policies != nil {
		return s.policies, nil
	}
	return []*types.LexPermissionPolicy{{ID: 303, TenantID: tenantID, SubjectType: "department", SubjectID: "101", ResourceType: "knowledge_base", ResourceID: "kb-1", Permission: "read", Effect: "allow"}}, nil
}

func (s *stubLexCommercialRepo) ListPermissionPoliciesForResource(
	_ context.Context,
	tenantID uint64,
	_ string,
	_ string,
) ([]*types.LexPermissionPolicy, error) {
	return s.ListPermissionPolicies(context.Background(), tenantID)
}

func (s *stubLexCommercialRepo) UpsertPermissionSubjectMembership(_ context.Context, membership *types.LexPermissionSubjectMembership) error {
	if membership.ID == 0 {
		membership.ID = uint64(len(s.memberships) + 1)
	}
	s.memberships = append(s.memberships, membership)
	return nil
}

func (s *stubLexCommercialRepo) ListPermissionSubjectMemberships(
	_ context.Context,
	tenantID uint64,
	userID string,
) ([]*types.LexPermissionSubjectMembership, error) {
	rows := make([]*types.LexPermissionSubjectMembership, 0, len(s.memberships))
	for _, row := range s.memberships {
		if row != nil && row.TenantID == tenantID && row.UserID == userID {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

func (s *stubLexCommercialRepo) GetAssistantMessageForFeedback(
	context.Context,
	uint64,
	string,
	string,
	string,
) (*types.Message, error) {
	if s.assistantErr != nil {
		return nil, s.assistantErr
	}
	if s.assistantMsg != nil {
		return s.assistantMsg, nil
	}
	return &types.Message{ID: "a-1", SessionID: "s-1", Role: "assistant"}, nil
}

type stubLexAuditService struct {
	interfaces.AuditLogService
	entries []*types.AuditLog
}

func (s *stubLexAuditService) Log(_ context.Context, entry *types.AuditLog) error {
	s.entries = append(s.entries, entry)
	return nil
}

type stubCustomAgentRepo struct {
	interfaces.CustomAgentRepository
	created []*types.CustomAgent
	agents  []*types.CustomAgent
}

func (s *stubCustomAgentRepo) CreateAgent(_ context.Context, agent *types.CustomAgent) error {
	s.created = append(s.created, agent)
	s.agents = append(s.agents, agent)
	return nil
}

func (s *stubCustomAgentRepo) ListAgentsByTenantID(_ context.Context, tenantID uint64) ([]*types.CustomAgent, error) {
	rows := make([]*types.CustomAgent, 0, len(s.agents))
	for _, agent := range s.agents {
		if agent != nil && agent.TenantID == tenantID {
			rows = append(rows, agent)
		}
	}
	return rows, nil
}

func TestLexCommercialServiceSubmitLeadNormalizesAndAudits(t *testing.T) {
	repo := &stubLexCommercialRepo{}
	audit := &stubLexAuditService{}
	svc := &lexCommercialService{
		repo:  repo,
		audit: audit,
		now: func() time.Time {
			return time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
		},
	}

	lead, err := svc.SubmitLead(context.Background(), &types.LexLead{
		Name:           "  Alice  ",
		Company:        "  Example Corp ",
		Email:          " TRIAL@Example.COM ",
		InterestedPlan: " Pro ",
		DeployMode:     "saas",
	})
	if err != nil {
		t.Fatalf("SubmitLead: %v", err)
	}
	if lead.ID != 77 || lead.Status != "new" || lead.Source != "web" {
		t.Fatalf("unexpected lead defaults: %+v", lead)
	}
	if lead.Email != "trial@example.com" || lead.InterestedPlan != "pro" {
		t.Fatalf("lead was not normalized: %+v", lead)
	}
	if len(audit.entries) != 1 {
		t.Fatalf("expected one audit entry, got %d", len(audit.entries))
	}
	got := audit.entries[0]
	if got.Action != types.AuditActionLexLeadSubmitted || got.TargetID != "77" || got.TenantID != 0 {
		t.Fatalf("unexpected audit entry: %+v", got)
	}
}

func TestLexCommercialServiceEnsureDefaultSubscriptionUsesLitePlan(t *testing.T) {
	repo := &stubLexCommercialRepo{}
	now := time.Date(2026, 6, 23, 9, 0, 0, 0, time.UTC)
	svc := &lexCommercialService{repo: repo, now: func() time.Time { return now }}

	if err := svc.EnsureDefaultSubscription(context.Background(), 42); err != nil {
		t.Fatalf("EnsureDefaultSubscription: %v", err)
	}
	if repo.defaultTenantID != 42 || repo.defaultPlanCode != "lite" {
		t.Fatalf("unexpected default subscription args tenant=%d plan=%q", repo.defaultTenantID, repo.defaultPlanCode)
	}
	if repo.defaultInput == nil {
		t.Fatalf("expected default subscription input")
	}
	if repo.defaultInput.Status != "trialing" || repo.defaultInput.StartedAt != now {
		t.Fatalf("unexpected default subscription input: %+v", repo.defaultInput)
	}
	if repo.defaultInput.ExpiresAt == nil || !repo.defaultInput.ExpiresAt.Equal(now.AddDate(0, 3, 0)) {
		t.Fatalf("expected 3-month free period, got %+v", repo.defaultInput.ExpiresAt)
	}
}

func TestLexCommercialServiceGetTenantCapabilities(t *testing.T) {
	repo := &stubLexCommercialRepo{
		plan: &types.LexPlan{
			Code:              "standard",
			MaxUsers:          5,
			MaxKnowledgeBases: 5,
			MaxStorageBytes:   5 << 30,
			MonthlyQAQuota:    2000,
			MonthlyModelCalls: 6000,
			Features:          types.JSON(`{"monthly_documents":1000}`),
		},
		sub: &types.LexTenantSubscription{
			TenantID: 42,
			PlanCode: "standard",
			Status:   "active",
		},
		addonProducts: map[string]*types.LexAddonProduct{
			"seat_1": {
				Code:     "seat_1",
				Metric:   "users",
				IsActive: true,
				Features: types.JSON(`{"scope":["lite","standard","pro"]}`),
			},
			"enterprise_only": {
				Code:     "enterprise_only",
				Metric:   "users",
				IsActive: true,
				Features: types.JSON(`{"scope":["enterprise"]}`),
			},
		},
		quotaAddons: []*types.LexTenantQuotaAddon{
			{
				TenantID: 42,
				Metric:   "qa_count",
				Amount:   1000,
				StartsAt: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
				Status:   "active",
			},
		},
	}
	svc := &lexCommercialService{repo: repo, now: func() time.Time {
		return time.Date(2026, 6, 23, 9, 0, 0, 0, time.UTC)
	}}
	caps, err := svc.GetTenantCapabilities(context.Background(), 42)
	if err != nil {
		t.Fatalf("GetTenantCapabilities: %v", err)
	}
	if caps.PlanCode != "standard" || caps.MaxAgents != 3 {
		t.Fatalf("unexpected plan capabilities: %+v", caps)
	}
	if caps.MonthlyQAQuota != 3000 || caps.MonthlyDocumentQuota != 1000 {
		t.Fatalf("unexpected quotas: %+v", caps)
	}
	if !caps.PlatformManagedModels || !caps.PlatformManagedVectorStore || !caps.PlatformManagedExternalAPIs {
		t.Fatalf("platform managed flags must be true: %+v", caps)
	}
	if caps.ModelConcurrentRequests != 3 ||
		caps.ModelQueueDepth != 20 ||
		caps.ModelQueuePriority != "normal" ||
		caps.BatchEmbeddingWorkers != 2 ||
		caps.BatchEmbeddingChunksPerMinute != 120 {
		t.Fatalf("unexpected runtime entitlements: %+v", caps)
	}
	if caps.EnterpriseSharingEnabled {
		t.Fatalf("standard must not enable enterprise sharing")
	}
	if len(caps.AddonProducts) != 1 || caps.AddonProducts[0].Code != "seat_1" {
		t.Fatalf("unexpected addon products: %+v", caps.AddonProducts)
	}
}

func TestLexCommercialServiceGetTenantCapabilitiesUsesPlanRuntimeFeatureOverrides(t *testing.T) {
	repo := &stubLexCommercialRepo{
		plan: &types.LexPlan{
			Code:              "standard",
			MaxUsers:          5,
			MaxKnowledgeBases: 5,
			MaxStorageBytes:   5 << 30,
			MonthlyQAQuota:    2000,
			MonthlyModelCalls: 6000,
			Features: types.JSON(`{
				"monthly_documents":1000,
				"model_concurrent_requests":4,
				"model_queue_depth":24,
				"model_queue_priority":"high",
				"batch_embedding_workers":3,
				"batch_embedding_chunks_per_minute":180
			}`),
		},
		sub: &types.LexTenantSubscription{
			TenantID: 42,
			PlanCode: "standard",
			Status:   "active",
		},
		addonProducts: map[string]*types.LexAddonProduct{},
	}
	svc := &lexCommercialService{repo: repo, now: func() time.Time {
		return time.Date(2026, 6, 23, 9, 0, 0, 0, time.UTC)
	}}

	caps, err := svc.GetTenantCapabilities(context.Background(), 42)
	if err != nil {
		t.Fatalf("GetTenantCapabilities: %v", err)
	}

	if caps.ModelConcurrentRequests != 4 ||
		caps.ModelQueueDepth != 24 ||
		caps.ModelQueuePriority != "high" ||
		caps.BatchEmbeddingWorkers != 3 ||
		caps.BatchEmbeddingChunksPerMinute != 180 {
		t.Fatalf("runtime feature overrides were not applied: %+v", caps)
	}
}

func TestLexCommercialServiceSubmitLeadRejectsInvalidEmail(t *testing.T) {
	svc := &lexCommercialService{repo: &stubLexCommercialRepo{}}
	_, err := svc.SubmitLead(context.Background(), &types.LexLead{
		Name:    "Alice",
		Company: "Example Corp",
		Email:   "not-an-email",
	})
	if err == nil {
		t.Fatalf("expected invalid email error")
	}
}

func TestLexCommercialServiceSubmitPlanUpgradeRequestCreatesLead(t *testing.T) {
	repo := &stubLexCommercialRepo{
		plans: map[string]*types.LexPlan{
			"lite":     {Code: "lite", IsPublic: true},
			"standard": {Code: "standard", IsPublic: true},
			"pro":      {Code: "pro", IsPublic: true},
		},
		plan: &types.LexPlan{Code: "lite", IsPublic: true},
		sub:  &types.LexTenantSubscription{TenantID: 42, PlanCode: "lite", Status: "trialing"},
	}
	audit := &stubLexAuditService{}
	svc := &lexCommercialService{repo: repo, audit: audit}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
	ctx = context.WithValue(ctx, types.UserIDContextKey, "u-owner")
	ctx = context.WithValue(ctx, types.UserContextKey, &types.User{
		ID:       "u-owner",
		Username: "Alice",
		Email:    "alice@example.com",
	})
	ctx = context.WithValue(ctx, types.TenantInfoContextKey, &types.Tenant{ID: 42, Name: "Alpha"})

	lead, err := svc.SubmitPlanUpgradeRequest(ctx, &interfaces.LexPlanUpgradeRequestInput{
		TargetPlanCode:  " Standard ",
		CurrentPlanCode: "pro",
		Notes:           "need more seats",
	})
	if err != nil {
		t.Fatalf("SubmitPlanUpgradeRequest: %v", err)
	}
	if lead.InterestedPlan != "standard" || lead.Source != "tenant_billing" || lead.Scenario != "tenant_plan_upgrade" {
		t.Fatalf("unexpected upgrade lead: %+v", lead)
	}
	if lead.Name != "Alice" || lead.Company != "Alpha" || lead.Email != "alice@example.com" {
		t.Fatalf("unexpected lead identity: %+v", lead)
	}
	if !strings.Contains(lead.Message, "tenant_id=42") ||
		!strings.Contains(lead.Message, "current_plan=lite") ||
		!strings.Contains(lead.Message, "target_plan=standard") ||
		!strings.Contains(lead.Message, "notes=need more seats") {
		t.Fatalf("upgrade details missing from lead message: %q", lead.Message)
	}
	if len(audit.entries) != 1 || audit.entries[0].Action != types.AuditActionLexLeadSubmitted {
		t.Fatalf("expected lead audit, got %+v", audit.entries)
	}
}

func TestLexCommercialServiceSubmitPlanUpgradeRequestRejectsNonUpgrade(t *testing.T) {
	repo := &stubLexCommercialRepo{
		plans: map[string]*types.LexPlan{
			"standard": {Code: "standard", IsPublic: true},
			"pro":      {Code: "pro", IsPublic: true},
		},
		plan: &types.LexPlan{Code: "pro", IsPublic: true},
		sub:  &types.LexTenantSubscription{TenantID: 42, PlanCode: "pro", Status: "active"},
	}
	svc := &lexCommercialService{repo: repo}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))

	_, err := svc.SubmitPlanUpgradeRequest(ctx, &interfaces.LexPlanUpgradeRequestInput{
		TargetPlanCode:  "standard",
		CurrentPlanCode: "lite",
	})
	if err == nil || err.Error() != "target plan must be higher than current plan" {
		t.Fatalf("expected non-upgrade rejection, got %v", err)
	}
	if len(repo.created) != 0 {
		t.Fatalf("non-upgrade request must not create lead: %+v", repo.created)
	}
}

func TestLexCommercialServiceListTenantOverviewsNormalizesQuery(t *testing.T) {
	repo := &stubLexCommercialRepo{}
	svc := &lexCommercialService{repo: repo, now: func() time.Time {
		return time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
	}}

	rows, err := svc.ListTenantOverviews(context.Background(), &interfaces.LexTenantOverviewQuery{
		Keyword: "  Alpha ",
		Plan:    " Pro ",
		Status:  " Trialing ",
	})
	if err != nil {
		t.Fatalf("ListTenantOverviews: %v", err)
	}
	if len(rows) != 1 || rows[0].TenantID != 42 {
		t.Fatalf("unexpected rows: %+v", rows)
	}
	if repo.tenantOverviewQuery == nil {
		t.Fatalf("expected normalized query to reach repository")
	}
	if repo.tenantOverviewQuery.Keyword != "Alpha" ||
		repo.tenantOverviewQuery.Plan != "pro" ||
		repo.tenantOverviewQuery.Status != "trialing" ||
		repo.tenantOverviewQuery.Period != "2026-06" {
		t.Fatalf("query was not normalized: %+v", repo.tenantOverviewQuery)
	}
}

func TestLexCommercialServiceSubmitAnswerFeedbackNormalizesAndAudits(t *testing.T) {
	repo := &stubLexCommercialRepo{
		assistantMsg: &types.Message{ID: "a-1", SessionID: "s-1", Role: "assistant", IsFallback: true},
	}
	audit := &stubLexAuditService{}
	svc := &lexCommercialService{
		repo:  repo,
		audit: audit,
		now: func() time.Time {
			return time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
		},
	}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
	ctx = context.WithValue(ctx, types.UserIDContextKey, "u-1")

	feedback, err := svc.SubmitAnswerFeedback(ctx, &interfaces.LexAnswerFeedbackInput{
		SessionID:          " s-1 ",
		UserMessageID:      " u-msg ",
		AssistantMessageID: " a-1 ",
		Rating:             "LIKE",
		Reason:             "  useful_citation ",
		Comment:            "  thanks ",
	})
	if err != nil {
		t.Fatalf("SubmitAnswerFeedback: %v", err)
	}
	if feedback.ID != 66 || feedback.TenantID != 42 || feedback.UserID != "u-1" {
		t.Fatalf("unexpected feedback identity: %+v", feedback)
	}
	if feedback.Rating != "helpful" || feedback.Reason != "useful_citation" || feedback.Comment != "thanks" {
		t.Fatalf("feedback was not normalized: %+v", feedback)
	}
	if !feedback.IsFallback {
		t.Fatalf("fallback flag should be copied from assistant message")
	}
	if len(audit.entries) != 1 {
		t.Fatalf("expected one audit entry, got %d", len(audit.entries))
	}
	if audit.entries[0].Action != types.AuditActionLexAnswerFeedbackSubmitted ||
		audit.entries[0].TenantID != 42 ||
		audit.entries[0].ActorUserID != "u-1" {
		t.Fatalf("unexpected audit entry: %+v", audit.entries[0])
	}
}

func TestLexCommercialServiceUpdateSubscriptionAuditsPlanChange(t *testing.T) {
	repo := &stubLexCommercialRepo{
		plan: &types.LexPlan{
			Code:              "pro",
			Name:              "Pro",
			MaxUsers:          10,
			MaxKnowledgeBases: 20,
			MaxStorageBytes:   30,
			MonthlyQAQuota:    40,
			MonthlyModelCalls: 50,
		},
	}
	audit := &stubLexAuditService{}
	svc := &lexCommercialService{
		repo:  repo,
		audit: audit,
		now: func() time.Time {
			return time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
		},
	}
	ctx := context.WithValue(context.Background(), types.UserIDContextKey, "u-admin")

	sub, err := svc.UpdateTenantSubscription(ctx, 42, &interfaces.LexSubscriptionUpdate{
		PlanCode:  " Pro ",
		Status:    " trial ",
		QuotaJSON: types.JSON(`{"monthly_qa_quota":99}`),
		Notes:     "  upgraded by sales ",
	})
	if err != nil {
		t.Fatalf("UpdateTenantSubscription: %v", err)
	}
	if sub.TenantID != 42 || sub.PlanCode != "pro" || sub.Status != "trial" || sub.Notes != "upgraded by sales" {
		t.Fatalf("unexpected subscription: %+v", sub)
	}
	if len(audit.entries) != 1 {
		t.Fatalf("expected one audit entry, got %d", len(audit.entries))
	}
	got := audit.entries[0]
	if got.Action != types.AuditActionLexPlanChanged || got.TenantID != 42 || got.ActorUserID != "u-admin" {
		t.Fatalf("unexpected audit entry: %+v", got)
	}
}

func TestLexCommercialServiceAddonOrderLifecycle(t *testing.T) {
	now := time.Date(2026, 6, 23, 9, 0, 0, 0, time.UTC)
	repo := &stubLexCommercialRepo{
		plan: &types.LexPlan{Code: "standard"},
		sub: &types.LexTenantSubscription{
			TenantID: 42,
			PlanCode: "standard",
			Status:   "active",
		},
		addonProducts: map[string]*types.LexAddonProduct{
			"qa_1000": {
				Code:              "qa_1000",
				Name:              "问答扩容包",
				Metric:            "qa_count",
				UnitAmount:        1000,
				MonthlyPriceCents: 9900,
				IsActive:          true,
				Features:          types.JSON(`{"scope":["lite","standard","pro"],"model_calls_amount":3000}`),
			},
		},
	}
	audit := &stubLexAuditService{}
	svc := &lexCommercialService{repo: repo, audit: audit, now: func() time.Time { return now }}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
	ctx = context.WithValue(ctx, types.UserIDContextKey, "u-admin")
	ctx = context.WithValue(ctx, types.SystemAdminContextKey, true)
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleAdmin)

	order, err := svc.CreateAddonOrder(ctx, &interfaces.LexAddonOrderCreateInput{
		ProductCode: " QA_1000 ",
		Quantity:    2,
	})
	if err != nil {
		t.Fatalf("CreateAddonOrder: %v", err)
	}
	if order.TenantID != 42 || order.ProductCode != "qa_1000" || order.Quantity != 2 || order.AmountCents != 19800 {
		t.Fatalf("unexpected order: %+v", order)
	}

	confirmed, err := svc.ConfirmAddonOrder(ctx, order.ID, "system-admin")
	if err != nil {
		t.Fatalf("ConfirmAddonOrder: %v", err)
	}
	if confirmed.Status != "confirmed" || confirmed.ConfirmedByUserID != "system-admin" {
		t.Fatalf("unexpected confirmed order: %+v", confirmed)
	}
	if len(repo.activatedAddons) != 2 {
		t.Fatalf("expected qa and model call quota addons, got %+v", repo.activatedAddons)
	}
	got := map[string]int64{}
	for _, addon := range repo.activatedAddons {
		got[addon.Metric] = addon.Amount
		if addon.ExpiresAt == nil || !addon.ExpiresAt.Equal(now.AddDate(0, 1, 0)) {
			t.Fatalf("unexpected addon expiry: %+v", addon)
		}
	}
	if got["qa_count"] != 2000 || got["model_calls"] != 6000 {
		t.Fatalf("unexpected activated addon amounts: %+v", got)
	}
	if len(audit.entries) != 0 {
		t.Fatalf("order audit must be written by repository transaction, got service entries: %+v", audit.entries)
	}
	if len(repo.transactionAudits) != 2 ||
		repo.transactionAudits[0].Action != types.AuditActionLexAddonOrderCreated ||
		repo.transactionAudits[1].Action != types.AuditActionLexAddonOrderConfirmed {
		t.Fatalf("unexpected transactional audit entries: %+v", repo.transactionAudits)
	}
}

func TestLexCommercialServiceCreateOrderRejectsAPIKeyAuth(t *testing.T) {
	repo := &stubLexCommercialRepo{
		plan: &types.LexPlan{Code: "standard"},
		sub:  &types.LexTenantSubscription{TenantID: 42, PlanCode: "standard", Status: "active"},
		addonProducts: map[string]*types.LexAddonProduct{
			"seat_1": {
				Code:              "seat_1",
				Metric:            "users",
				UnitAmount:        1,
				MonthlyPriceCents: 7900,
				IsActive:          true,
				Features:          types.JSON(`{"scope":["lite","standard","pro"]}`),
			},
		},
	}
	svc := &lexCommercialService{repo: repo}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
	ctx = context.WithValue(ctx, types.AuthMethodContextKey, "api_key")
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleAdmin)

	_, err := svc.CreateOrder(ctx, &interfaces.LexAddonOrderCreateInput{
		OrderType:   "addon",
		ProductCode: "seat_1",
		Quantity:    1,
	})
	if err == nil || !strings.Contains(err.Error(), "interactive user authentication") {
		t.Fatalf("expected api-key order creation rejection, got %v", err)
	}
}

func TestLexCommercialServiceCreateAndConfirmPlanUpgradeOrder(t *testing.T) {
	now := time.Date(2026, 6, 24, 9, 0, 0, 0, time.UTC)
	repo := &stubLexCommercialRepo{
		plans: map[string]*types.LexPlan{
			"lite":     {Code: "lite", IsPublic: true},
			"standard": {Code: "standard", IsPublic: true, MonthlyPriceCents: 39900},
			"pro":      {Code: "pro", IsPublic: true, MonthlyPriceCents: 149900},
		},
		plan: &types.LexPlan{Code: "lite", IsPublic: true},
		sub:  &types.LexTenantSubscription{TenantID: 42, PlanCode: "lite", Status: "trialing"},
	}
	audit := &stubLexAuditService{}
	svc := &lexCommercialService{repo: repo, audit: audit, now: func() time.Time { return now }}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
	ctx = context.WithValue(ctx, types.UserIDContextKey, "u-owner")
	ctx = context.WithValue(ctx, types.SystemAdminContextKey, true)
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleAdmin)

	order, err := svc.CreateOrder(ctx, &interfaces.LexAddonOrderCreateInput{
		OrderType:      "plan_upgrade",
		TargetPlanCode: " Standard ",
		Notes:          "need seats",
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if order.OrderType != "plan_upgrade" || order.CurrentPlanCode != "lite" ||
		order.TargetPlanCode != "standard" || order.AmountCents != 39900 {
		t.Fatalf("unexpected upgrade order: %+v", order)
	}

	confirmed, err := svc.ConfirmAddonOrder(ctx, order.ID, "system-admin")
	if err != nil {
		t.Fatalf("ConfirmAddonOrder: %v", err)
	}
	if confirmed.Status != "confirmed" || confirmed.ConfirmedByUserID != "system-admin" {
		t.Fatalf("unexpected confirmed order: %+v", confirmed)
	}
	if repo.sub == nil || repo.sub.PlanCode != "standard" || repo.sub.Status != "active" {
		t.Fatalf("subscription was not upgraded: %+v", repo.sub)
	}
	if len(audit.entries) != 0 {
		t.Fatalf("order audit must be written by repository transaction, got service entries: %+v", audit.entries)
	}
	if len(repo.transactionAudits) != 2 ||
		repo.transactionAudits[0].Action != types.AuditActionLexAddonOrderCreated ||
		repo.transactionAudits[1].Action != types.AuditActionLexPlanUpgradeConfirmed {
		t.Fatalf("unexpected transactional audit entries: %+v", repo.transactionAudits)
	}
}

func TestLexCommercialServiceCreatePlanOrderReturnsExistingPendingOrder(t *testing.T) {
	now := time.Date(2026, 6, 24, 9, 0, 0, 0, time.UTC)
	existing := &types.LexAddonOrder{
		ID:              77,
		TenantID:        42,
		OrderType:       "plan_upgrade",
		Quantity:        1,
		Status:          "pending",
		AmountCents:     39900,
		CurrentPlanCode: "lite",
		TargetPlanCode:  "standard",
		CreatedByUserID: "u-owner",
		CreatedAt:       now.Add(-time.Hour),
		UpdatedAt:       now.Add(-time.Hour),
	}
	repo := &stubLexCommercialRepo{
		plans: map[string]*types.LexPlan{
			"lite":     {Code: "lite", IsPublic: true},
			"standard": {Code: "standard", IsPublic: true, MonthlyPriceCents: 39900},
			"pro":      {Code: "pro", IsPublic: true, MonthlyPriceCents: 149900},
		},
		plan: &types.LexPlan{Code: "lite", IsPublic: true},
		sub:  &types.LexTenantSubscription{TenantID: 42, PlanCode: "lite", Status: "trialing"},
		addonOrders: map[uint64]*types.LexAddonOrder{
			existing.ID: existing,
		},
	}
	svc := &lexCommercialService{repo: repo, now: func() time.Time { return now }}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
	ctx = context.WithValue(ctx, types.UserIDContextKey, "u-owner")
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleAdmin)

	order, err := svc.CreateOrder(ctx, &interfaces.LexAddonOrderCreateInput{
		OrderType:      "plan_upgrade",
		TargetPlanCode: " Standard ",
		Notes:          "clicked again",
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if order.ID != existing.ID {
		t.Fatalf("expected existing pending order %d, got %+v", existing.ID, order)
	}
	if len(repo.addonOrders) != 1 {
		t.Fatalf("duplicate pending order was created: %+v", repo.addonOrders)
	}
	if len(repo.transactionAudits) != 0 {
		t.Fatalf("idempotent duplicate submit must not write a new audit entry: %+v", repo.transactionAudits)
	}
}

func TestLexCommercialServiceCreateOrderRejectsDowngrade(t *testing.T) {
	repo := &stubLexCommercialRepo{
		plans: map[string]*types.LexPlan{
			"standard": {Code: "standard", IsPublic: true},
			"pro":      {Code: "pro", IsPublic: true},
		},
		plan: &types.LexPlan{Code: "pro", IsPublic: true},
		sub:  &types.LexTenantSubscription{TenantID: 42, PlanCode: "pro", Status: "active"},
	}
	svc := &lexCommercialService{repo: repo}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleAdmin)

	_, err := svc.CreateOrder(ctx, &interfaces.LexAddonOrderCreateInput{
		OrderType:      "plan_upgrade",
		TargetPlanCode: "standard",
	})
	if err == nil || err.Error() != "target plan must be higher than current plan" {
		t.Fatalf("expected downgrade rejection, got %v", err)
	}
}

func TestLexCommercialServiceEnterpriseOrderDoesNotChangeSubscription(t *testing.T) {
	now := time.Date(2026, 6, 24, 9, 0, 0, 0, time.UTC)
	repo := &stubLexCommercialRepo{
		plans: map[string]*types.LexPlan{
			"pro":        {Code: "pro", IsPublic: true},
			"enterprise": {Code: "enterprise", IsPublic: true},
		},
		plan: &types.LexPlan{Code: "pro", IsPublic: true},
		sub:  &types.LexTenantSubscription{TenantID: 42, PlanCode: "pro", Status: "active"},
	}
	svc := &lexCommercialService{repo: repo, now: func() time.Time { return now }}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
	ctx = context.WithValue(ctx, types.SystemAdminContextKey, true)
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleAdmin)

	order, err := svc.CreateOrder(ctx, &interfaces.LexAddonOrderCreateInput{
		OrderType:      "plan_upgrade",
		TargetPlanCode: "enterprise",
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if order.OrderType != "enterprise_contact" || order.TargetPlanCode != "enterprise" {
		t.Fatalf("enterprise upgrade should become advisor order: %+v", order)
	}
	confirmed, err := svc.ConfirmAddonOrder(ctx, order.ID, "system-admin")
	if err != nil {
		t.Fatalf("ConfirmAddonOrder: %v", err)
	}
	if confirmed.Status != "confirmed" || repo.sub.PlanCode != "pro" {
		t.Fatalf("enterprise confirmation must not auto-change subscription order=%+v sub=%+v", confirmed, repo.sub)
	}
}

func TestLexCommercialServiceRejectAndRefundOrders(t *testing.T) {
	now := time.Date(2026, 6, 24, 9, 0, 0, 0, time.UTC)
	repo := &stubLexCommercialRepo{
		plan: &types.LexPlan{Code: "standard"},
		sub:  &types.LexTenantSubscription{TenantID: 42, PlanCode: "standard", Status: "active"},
		addonProducts: map[string]*types.LexAddonProduct{
			"seat_1": {
				Code:              "seat_1",
				Metric:            "users",
				UnitAmount:        1,
				MonthlyPriceCents: 7900,
				IsActive:          true,
				Features:          types.JSON(`{"scope":["lite","standard","pro"]}`),
			},
		},
	}
	audit := &stubLexAuditService{}
	svc := &lexCommercialService{repo: repo, audit: audit, now: func() time.Time { return now }}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
	ctx = context.WithValue(ctx, types.SystemAdminContextKey, true)
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleAdmin)

	pending, err := svc.CreateOrder(ctx, &interfaces.LexAddonOrderCreateInput{
		OrderType:   "addon",
		ProductCode: "seat_1",
		Quantity:    1,
	})
	if err != nil {
		t.Fatalf("CreateOrder pending: %v", err)
	}
	rejected, err := svc.RejectOrder(ctx, &interfaces.LexOrderRejectInput{OrderID: pending.ID, Reason: "offline payment failed"}, "ops-1")
	if err != nil {
		t.Fatalf("RejectOrder: %v", err)
	}
	if rejected.Status != "rejected" || rejected.RejectedByUserID != "ops-1" || rejected.RejectionReason == "" {
		t.Fatalf("unexpected rejected order: %+v", rejected)
	}

	order, err := svc.CreateOrder(ctx, &interfaces.LexAddonOrderCreateInput{
		OrderType:   "addon",
		ProductCode: "seat_1",
		Quantity:    2,
	})
	if err != nil {
		t.Fatalf("CreateOrder refund target: %v", err)
	}
	confirmed, err := svc.ConfirmAddonOrder(ctx, order.ID, "system-admin")
	if err != nil {
		t.Fatalf("ConfirmAddonOrder: %v", err)
	}
	refunded, err := svc.RefundOrder(ctx, &interfaces.LexOrderRefundInput{OrderID: confirmed.ID, Reason: "offline refund done"}, "ops-2")
	if err != nil {
		t.Fatalf("RefundOrder: %v", err)
	}
	if refunded.Status != "refunded" || refunded.RefundAmountCents != 15800 || refunded.RefundedByUserID != "ops-2" {
		t.Fatalf("unexpected refunded order: %+v", refunded)
	}
	for _, addon := range repo.quotaAddons {
		if addon.SourceOrderID == refunded.ID && addon.Status != "refunded" {
			t.Fatalf("linked quota addon was not revoked: %+v", addon)
		}
	}
	if repo.refundAudit == nil || repo.refundAudit.Action != types.AuditActionLexOrderRefunded {
		t.Fatalf("refund audit must be prepared for repository transaction: %+v", repo.refundAudit)
	}
}

func TestLexCommercialServiceCancelOrderRequiresCreatorForTenantUser(t *testing.T) {
	now := time.Date(2026, 6, 24, 9, 0, 0, 0, time.UTC)
	repo := &stubLexCommercialRepo{
		addonOrders: map[uint64]*types.LexAddonOrder{
			9: {
				ID:              9,
				TenantID:        42,
				OrderType:       "addon",
				ProductCode:     "seat_1",
				Quantity:        1,
				Status:          "pending",
				CreatedByUserID: "u-owner",
				CreatedAt:       now,
				UpdatedAt:       now,
			},
		},
	}
	svc := &lexCommercialService{repo: repo, now: func() time.Time { return now }}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
	ctx = context.WithValue(ctx, types.UserIDContextKey, "u-admin")
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleAdmin)

	_, err := svc.CancelAddonOrder(ctx, 9, "u-admin")
	if err == nil || !strings.Contains(err.Error(), "only the order creator can cancel") {
		t.Fatalf("expected creator-only cancellation rejection, got %v", err)
	}
	if repo.addonOrders[9].Status != "pending" {
		t.Fatalf("non-creator cancel must leave order pending: %+v", repo.addonOrders[9])
	}
}

func TestLexCommercialServiceCancelOrderRequiresAuditableCreatorForTenantUser(t *testing.T) {
	now := time.Date(2026, 6, 24, 9, 0, 0, 0, time.UTC)
	repo := &stubLexCommercialRepo{
		addonOrders: map[uint64]*types.LexAddonOrder{
			9: {
				ID:          9,
				TenantID:    42,
				OrderType:   "addon",
				ProductCode: "seat_1",
				Quantity:    1,
				Status:      "pending",
				CreatedAt:   now,
				UpdatedAt:   now,
			},
		},
	}
	svc := &lexCommercialService{repo: repo, now: func() time.Time { return now }}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
	ctx = context.WithValue(ctx, types.UserIDContextKey, "u-admin")
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleAdmin)

	_, err := svc.CancelAddonOrder(ctx, 9, "u-admin")
	if err == nil || !strings.Contains(err.Error(), "only the order creator can cancel") {
		t.Fatalf("expected creator-only cancellation rejection for unauditable order, got %v", err)
	}
	if repo.addonOrders[9].Status != "pending" {
		t.Fatalf("unauditable cancel must leave order pending: %+v", repo.addonOrders[9])
	}
}

func TestLexCommercialServiceCancelOrderAllowsSystemAdminOverride(t *testing.T) {
	now := time.Date(2026, 6, 24, 9, 0, 0, 0, time.UTC)
	repo := &stubLexCommercialRepo{
		addonOrders: map[uint64]*types.LexAddonOrder{
			9: {
				ID:              9,
				TenantID:        42,
				OrderType:       "addon",
				ProductCode:     "seat_1",
				Quantity:        1,
				Status:          "pending",
				CreatedByUserID: "u-owner",
				CreatedAt:       now,
				UpdatedAt:       now,
			},
		},
	}
	svc := &lexCommercialService{repo: repo, now: func() time.Time { return now }}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(7))
	ctx = context.WithValue(ctx, types.UserIDContextKey, "ops-1")
	ctx = context.WithValue(ctx, types.SystemAdminContextKey, true)
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleAdmin)

	cancelled, err := svc.CancelAddonOrder(ctx, 9, "ops-1")
	if err != nil {
		t.Fatalf("system admin cancel should be allowed: %v", err)
	}
	if cancelled.Status != "cancelled" {
		t.Fatalf("unexpected cancelled order: %+v", cancelled)
	}
}

func TestLexCommercialServiceRefundOrderRequiresReason(t *testing.T) {
	now := time.Date(2026, 6, 24, 9, 0, 0, 0, time.UTC)
	repo := &stubLexCommercialRepo{
		addonOrders: map[uint64]*types.LexAddonOrder{
			9: {
				ID:          9,
				TenantID:    42,
				OrderType:   "addon",
				ProductCode: "seat_1",
				Quantity:    1,
				Status:      "confirmed",
				AmountCents: 7900,
				CreatedAt:   now,
				UpdatedAt:   now,
			},
		},
	}
	svc := &lexCommercialService{repo: repo, now: func() time.Time { return now }}
	ctx := context.WithValue(context.Background(), types.SystemAdminContextKey, true)
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleAdmin)

	_, err := svc.RefundOrder(ctx, &interfaces.LexOrderRefundInput{OrderID: 9}, "ops-1")
	if err == nil || !strings.Contains(err.Error(), "refund_reason is required") {
		t.Fatalf("expected refund reason rejection, got %v", err)
	}
	if repo.addonOrders[9].Status != "confirmed" {
		t.Fatalf("refund without reason must not mutate order: %+v", repo.addonOrders[9])
	}
}

func TestLexCommercialServiceRefundOrderRejectsPartialRefund(t *testing.T) {
	now := time.Date(2026, 6, 24, 9, 0, 0, 0, time.UTC)
	repo := &stubLexCommercialRepo{
		addonOrders: map[uint64]*types.LexAddonOrder{
			9: {
				ID:          9,
				TenantID:    42,
				OrderType:   "addon",
				ProductCode: "seat_1",
				Quantity:    1,
				Status:      "confirmed",
				AmountCents: 7900,
				CreatedAt:   now,
				UpdatedAt:   now,
			},
		},
	}
	svc := &lexCommercialService{repo: repo, now: func() time.Time { return now }}
	ctx := context.WithValue(context.Background(), types.SystemAdminContextKey, true)
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleAdmin)

	_, err := svc.RefundOrder(ctx, &interfaces.LexOrderRefundInput{
		OrderID:           9,
		RefundAmountCents: 3900,
		Reason:            "offline refund done",
	}, "ops-1")
	if err == nil || !strings.Contains(err.Error(), "仅支持全额退款") {
		t.Fatalf("expected full-refund-only rejection, got %v", err)
	}
	if repo.addonOrders[9].Status != "confirmed" {
		t.Fatalf("non-full refund must not mutate order: %+v", repo.addonOrders[9])
	}
}

func TestLexCommercialServiceRejectOrderRequiresReason(t *testing.T) {
	now := time.Date(2026, 6, 24, 9, 0, 0, 0, time.UTC)
	repo := &stubLexCommercialRepo{
		addonOrders: map[uint64]*types.LexAddonOrder{
			9: {
				ID:          9,
				TenantID:    42,
				OrderType:   "plan_upgrade",
				Quantity:    1,
				Status:      "pending",
				AmountCents: 39900,
				CreatedAt:   now,
				UpdatedAt:   now,
			},
		},
	}
	svc := &lexCommercialService{repo: repo, now: func() time.Time { return now }}
	ctx := context.WithValue(context.Background(), types.SystemAdminContextKey, true)
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleAdmin)

	_, err := svc.RejectOrder(ctx, &interfaces.LexOrderRejectInput{OrderID: 9}, "ops-1")
	if err == nil || !strings.Contains(err.Error(), "rejection_reason is required") {
		t.Fatalf("expected rejection reason error, got %v", err)
	}
	if repo.addonOrders[9].Status != "pending" {
		t.Fatalf("reject without reason must not mutate order: %+v", repo.addonOrders[9])
	}
}

func TestLexCommercialServiceOrderActionsAreIdempotentAfterTargetState(t *testing.T) {
	now := time.Date(2026, 6, 24, 9, 0, 0, 0, time.UTC)
	repo := &stubLexCommercialRepo{
		plan: &types.LexPlan{Code: "standard"},
		sub:  &types.LexTenantSubscription{TenantID: 42, PlanCode: "standard", Status: "active"},
		addonProducts: map[string]*types.LexAddonProduct{
			"seat_1": {
				Code:              "seat_1",
				Metric:            "users",
				UnitAmount:        1,
				MonthlyPriceCents: 7900,
				IsActive:          true,
				Features:          types.JSON(`{"scope":["lite","standard","pro"]}`),
			},
		},
		addonOrders: map[uint64]*types.LexAddonOrder{
			9: {
				ID:          9,
				TenantID:    42,
				OrderType:   "addon",
				ProductCode: "seat_1",
				Quantity:    1,
				Status:      "confirmed",
				AmountCents: 7900,
				CreatedAt:   now,
				UpdatedAt:   now,
			},
			10: {
				ID:              10,
				TenantID:        42,
				OrderType:       "addon",
				ProductCode:     "seat_1",
				Quantity:        1,
				Status:          "cancelled",
				CreatedByUserID: "u-owner",
				CreatedAt:       now,
				UpdatedAt:       now,
			},
			11: {
				ID:          11,
				TenantID:    42,
				OrderType:   "plan_upgrade",
				Quantity:    1,
				Status:      "rejected",
				AmountCents: 39900,
				CreatedAt:   now,
				UpdatedAt:   now,
			},
			12: {
				ID:          12,
				TenantID:    42,
				OrderType:   "addon",
				ProductCode: "seat_1",
				Quantity:    1,
				Status:      "refunded",
				AmountCents: 7900,
				CreatedAt:   now,
				UpdatedAt:   now,
			},
		},
	}
	svc := &lexCommercialService{repo: repo, now: func() time.Time { return now }}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
	ctx = context.WithValue(ctx, types.UserIDContextKey, "u-owner")
	ctx = context.WithValue(ctx, types.SystemAdminContextKey, true)
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleAdmin)

	confirmed, err := svc.ConfirmAddonOrder(ctx, 9, "ops-1")
	if err != nil || confirmed.Status != "confirmed" {
		t.Fatalf("confirmed repeat should return current order: order=%+v err=%v", confirmed, err)
	}
	if len(repo.quotaAddons) != 0 {
		t.Fatalf("idempotent confirm must not create quota addons: %+v", repo.quotaAddons)
	}

	cancelled, err := svc.CancelAddonOrder(ctx, 10, "ops-1")
	if err != nil || cancelled.Status != "cancelled" {
		t.Fatalf("cancel repeat should return current order: order=%+v err=%v", cancelled, err)
	}

	rejected, err := svc.RejectOrder(ctx, &interfaces.LexOrderRejectInput{OrderID: 11}, "ops-1")
	if err != nil || rejected.Status != "rejected" {
		t.Fatalf("reject repeat should return current order without a new reason: order=%+v err=%v", rejected, err)
	}

	refunded, err := svc.RefundOrder(ctx, &interfaces.LexOrderRefundInput{OrderID: 12}, "ops-1")
	if err != nil || refunded.Status != "refunded" {
		t.Fatalf("refund repeat should return current order without a new reason: order=%+v err=%v", refunded, err)
	}
}

func TestLexCommercialServiceConfirmOrderSurfacesConcurrentMutation(t *testing.T) {
	now := time.Date(2026, 6, 24, 9, 0, 0, 0, time.UTC)
	repo := &stubLexCommercialRepo{
		plan: &types.LexPlan{Code: "standard"},
		sub:  &types.LexTenantSubscription{TenantID: 42, PlanCode: "standard", Status: "active"},
		addonProducts: map[string]*types.LexAddonProduct{
			"seat_1": {
				Code:              "seat_1",
				Metric:            "users",
				UnitAmount:        1,
				MonthlyPriceCents: 7900,
				IsActive:          true,
				Features:          types.JSON(`{"scope":["lite","standard","pro"]}`),
			},
		},
		addonOrders: map[uint64]*types.LexAddonOrder{
			9: {
				ID:          9,
				TenantID:    42,
				OrderType:   "addon",
				ProductCode: "seat_1",
				Quantity:    1,
				Status:      "pending",
				AmountCents: 7900,
				CreatedAt:   now,
				UpdatedAt:   now,
			},
		},
		updateErr: fmt.Errorf("order status changed concurrently"),
	}
	svc := &lexCommercialService{repo: repo, now: func() time.Time { return now }}
	ctx := context.WithValue(context.Background(), types.SystemAdminContextKey, true)
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleAdmin)

	_, err := svc.ConfirmAddonOrder(ctx, 9, "ops-1")
	if err == nil || !strings.Contains(err.Error(), "concurrently") {
		t.Fatalf("expected concurrent mutation error, got %v", err)
	}
	if len(repo.quotaAddons) != 0 {
		t.Fatalf("failed confirmation must not create quota addons: %+v", repo.quotaAddons)
	}
}

func TestLexCommercialServiceAdminOrderActionsRequireSystemAdmin(t *testing.T) {
	repo := &stubLexCommercialRepo{
		addonOrders: map[uint64]*types.LexAddonOrder{
			9: {
				ID:          9,
				TenantID:    42,
				OrderType:   "addon",
				ProductCode: "seat_1",
				Quantity:    1,
				Status:      "pending",
				AmountCents: 7900,
			},
		},
		addonProducts: map[string]*types.LexAddonProduct{
			"seat_1": {
				Code:              "seat_1",
				Metric:            "users",
				UnitAmount:        1,
				MonthlyPriceCents: 7900,
				IsActive:          true,
				Features:          types.JSON(`{"scope":["lite","standard","pro"]}`),
			},
		},
	}
	svc := &lexCommercialService{repo: repo}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
	ctx = context.WithValue(ctx, types.UserIDContextKey, "tenant-admin")
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleAdmin)

	if _, err := svc.ConfirmAddonOrder(ctx, 9, "tenant-admin"); err == nil ||
		!strings.Contains(err.Error(), "system administrator required") {
		t.Fatalf("expected confirm to require system admin, got %v", err)
	}
	if _, err := svc.RejectOrder(ctx, &interfaces.LexOrderRejectInput{OrderID: 9, Reason: "no payment"}, "tenant-admin"); err == nil ||
		!strings.Contains(err.Error(), "system administrator required") {
		t.Fatalf("expected reject to require system admin, got %v", err)
	}
	repo.addonOrders[9].Status = "confirmed"
	if _, err := svc.RefundOrder(ctx, &interfaces.LexOrderRefundInput{OrderID: 9, Reason: "offline refund done"}, "tenant-admin"); err == nil ||
		!strings.Contains(err.Error(), "system administrator required") {
		t.Fatalf("expected refund to require system admin, got %v", err)
	}
}

func TestLexCommercialServiceCreateAddonOrderRejectsEnterpriseSelfService(t *testing.T) {
	repo := &stubLexCommercialRepo{
		plan: &types.LexPlan{Code: "enterprise"},
		sub: &types.LexTenantSubscription{
			TenantID: 42,
			PlanCode: "enterprise",
			Status:   "active",
		},
		addonProducts: map[string]*types.LexAddonProduct{
			"qa_1000": {
				Code:              "qa_1000",
				Name:              "问答扩容包",
				Metric:            "qa_count",
				UnitAmount:        1000,
				MonthlyPriceCents: 9900,
				IsActive:          true,
				Features:          types.JSON(`{"scope":["lite","standard","pro"],"model_calls_amount":3000}`),
			},
		},
	}
	svc := &lexCommercialService{repo: repo}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleAdmin)

	_, err := svc.CreateAddonOrder(ctx, &interfaces.LexAddonOrderCreateInput{
		ProductCode: "qa_1000",
		Quantity:    1,
	})
	if err == nil || err.Error() != "enterprise addons require advisor quote" {
		t.Fatalf("expected enterprise advisor quote error, got %v", err)
	}
	if len(repo.addonOrders) != 0 {
		t.Fatalf("enterprise self-service order must not be created: %+v", repo.addonOrders)
	}
}

func TestLexCommercialServiceRecalculateUsageUsesPlanLimits(t *testing.T) {
	repo := &stubLexCommercialRepo{
		plan: &types.LexPlan{
			Code:              "standard",
			Name:              "Standard",
			MaxUsers:          10,
			MaxKnowledgeBases: 20,
			MaxStorageBytes:   30,
			MonthlyQAQuota:    40,
			MonthlyModelCalls: 50,
		},
		sub: &types.LexTenantSubscription{TenantID: 42, PlanCode: "standard", Status: "active"},
	}
	svc := &lexCommercialService{repo: repo, now: func() time.Time {
		return time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
	}}

	counters, err := svc.RecalculateUsage(context.Background(), 42, "2026-06")
	if err != nil {
		t.Fatalf("RecalculateUsage: %v", err)
	}
	if len(counters) != 2 || counters[0].Limit != 10 || counters[1].Limit != 40 {
		t.Fatalf("usage limits were not derived from plan: %+v", counters)
	}
}

func TestLexCommercialServiceGetOpsDashboardNormalizesPeriod(t *testing.T) {
	repo := &stubLexCommercialRepo{}
	svc := &lexCommercialService{repo: repo, now: func() time.Time {
		return time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
	}}
	dashboard, err := svc.GetOpsDashboard(context.Background(), &interfaces.LexOpsDashboardQuery{})
	if err != nil {
		t.Fatalf("GetOpsDashboard: %v", err)
	}
	if repo.opsDashboardQuery == nil || repo.opsDashboardQuery.Period != "2026-06" {
		t.Fatalf("period was not normalized: %+v", repo.opsDashboardQuery)
	}
	if dashboard.Period != "2026-06" || dashboard.GeneratedAt.IsZero() {
		t.Fatalf("dashboard response not finalized: %+v", dashboard)
	}
}

func TestLexCommercialServiceAgentTemplateEnablementAudits(t *testing.T) {
	repo := &stubLexCommercialRepo{}
	audit := &stubLexAuditService{}
	svc := &lexCommercialService{
		repo:  repo,
		audit: audit,
		now: func() time.Time {
			return time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
		},
	}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
	ctx = context.WithValue(ctx, types.UserIDContextKey, "u-admin")
	enablement, err := svc.EnableAgentTemplate(ctx, &interfaces.LexAgentTemplateEnableRequest{
		TemplateCode:    " RD_Assistant ",
		KnowledgeBaseID: "kb-1",
		Config:          types.JSON(`{"mode":"strict"}`),
	})
	if err != nil {
		t.Fatalf("EnableAgentTemplate: %v", err)
	}
	if enablement.ID != 99 || enablement.TenantID != 42 || enablement.TemplateCode != "rd_assistant" ||
		enablement.KnowledgeBaseID != "kb-1" || enablement.EnabledByUserID != "u-admin" {
		t.Fatalf("unexpected enablement: %+v", enablement)
	}
	if len(audit.entries) != 1 {
		t.Fatalf("expected one audit entry, got %d", len(audit.entries))
	}
	got := audit.entries[0]
	if got.Action != types.AuditActionLexAgentTemplateEnabled || got.TenantID != 42 || got.TargetID != "rd_assistant" {
		t.Fatalf("unexpected audit entry: %+v", got)
	}
}

func TestLexCommercialServiceAgentTemplateEnablementCreatesAgentWhenMissing(t *testing.T) {
	repo := &stubLexCommercialRepo{plan: defaultLitePlanForQuotaTest()}
	agentRepo := &stubCustomAgentRepo{}
	svc := &lexCommercialService{
		repo:      repo,
		agentRepo: agentRepo,
		now: func() time.Time {
			return time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
		},
	}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
	ctx = context.WithValue(ctx, types.UserIDContextKey, "u-admin")

	enablement, err := svc.EnableAgentTemplate(ctx, &interfaces.LexAgentTemplateEnableRequest{
		TemplateCode:    "rd_assistant",
		KnowledgeBaseID: "kb-1",
	})
	if err != nil {
		t.Fatalf("EnableAgentTemplate: %v", err)
	}
	if len(agentRepo.created) != 1 {
		t.Fatalf("expected one generated agent, got %d", len(agentRepo.created))
	}
	agent := agentRepo.created[0]
	if enablement.AgentID == "" || enablement.AgentID != agent.ID || repo.enablement.AgentID != agent.ID {
		t.Fatalf("enablement was not bound to generated agent: enablement=%+v agent=%+v", enablement, agent)
	}
	if agent.TenantID != 42 || agent.CreatedBy != "u-admin" || !agent.RunnableByViewer {
		t.Fatalf("unexpected generated agent identity: %+v", agent)
	}
	if agent.Name != "研发助手" || agent.Config.AgentMode != types.AgentModeQuickAnswer ||
		agent.Config.SystemPrompt == "" || agent.Config.KBSelectionMode != "selected" {
		t.Fatalf("generated agent did not inherit template defaults: %+v", agent)
	}
	if len(agent.Config.KnowledgeBases) != 1 || agent.Config.KnowledgeBases[0] != "kb-1" {
		t.Fatalf("generated agent did not bind knowledge base: %+v", agent.Config.KnowledgeBases)
	}
	if len(agent.Config.SuggestedPrompts) == 0 {
		t.Fatalf("generated agent should expose template acceptance questions")
	}
	if agent.Config.ModelID != "" ||
		agent.Config.RerankModelID != "" ||
		agent.Config.WebSearchProviderID != "" ||
		agent.Config.MCPSelectionMode != "none" ||
		len(agent.Config.MCPServices) != 0 {
		t.Fatalf("generated agent should not carry tenant-managed runtime config: %+v", agent.Config)
	}
}

func TestLexCommercialServiceAgentTemplateEnablementKeepsProvidedAgentID(t *testing.T) {
	repo := &stubLexCommercialRepo{}
	agentRepo := &stubCustomAgentRepo{}
	svc := &lexCommercialService{
		repo:      repo,
		agentRepo: agentRepo,
		now: func() time.Time {
			return time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
		},
	}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))

	enablement, err := svc.EnableAgentTemplate(ctx, &interfaces.LexAgentTemplateEnableRequest{
		TemplateCode: "rd_assistant",
		AgentID:      "agent-existing",
	})
	if err != nil {
		t.Fatalf("EnableAgentTemplate: %v", err)
	}
	if enablement.AgentID != "agent-existing" || repo.enablement.AgentID != "agent-existing" {
		t.Fatalf("provided agent id should be preserved: %+v", enablement)
	}
	if len(agentRepo.created) != 0 {
		t.Fatalf("provided agent id should not create a new agent")
	}
}

func TestLexCommercialServiceAgentTemplateEnablementReusesExistingAgent(t *testing.T) {
	repo := &stubLexCommercialRepo{
		enablements: []*types.LexAgentTemplateEnablement{
			{TenantID: 42, TemplateCode: "rd_assistant", KnowledgeBaseID: "kb-1", AgentID: "agent-existing"},
		},
	}
	agentRepo := &stubCustomAgentRepo{}
	svc := &lexCommercialService{
		repo:      repo,
		agentRepo: agentRepo,
		now: func() time.Time {
			return time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
		},
	}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))

	enablement, err := svc.EnableAgentTemplate(ctx, &interfaces.LexAgentTemplateEnableRequest{
		TemplateCode:    "rd_assistant",
		KnowledgeBaseID: "kb-1",
	})
	if err != nil {
		t.Fatalf("EnableAgentTemplate: %v", err)
	}
	if enablement.AgentID != "agent-existing" {
		t.Fatalf("expected existing agent to be reused: %+v", enablement)
	}
	if len(agentRepo.created) != 0 {
		t.Fatalf("same template and knowledge base should not create another agent")
	}
}

func TestLexCommercialServiceAgentTemplateEnablementDoesNotReuseDifferentKnowledgeBaseAgent(t *testing.T) {
	repo := &stubLexCommercialRepo{
		plan: defaultLitePlanForQuotaTest(),
		enablements: []*types.LexAgentTemplateEnablement{
			{TenantID: 42, TemplateCode: "rd_assistant", KnowledgeBaseID: "kb-1", AgentID: "agent-kb-1"},
		},
	}
	agentRepo := &stubCustomAgentRepo{}
	svc := &lexCommercialService{
		repo:      repo,
		agentRepo: agentRepo,
		now: func() time.Time {
			return time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
		},
	}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))

	enablement, err := svc.EnableAgentTemplate(ctx, &interfaces.LexAgentTemplateEnableRequest{
		TemplateCode:    "rd_assistant",
		KnowledgeBaseID: "kb-2",
	})
	if err != nil {
		t.Fatalf("EnableAgentTemplate: %v", err)
	}
	if enablement.AgentID == "agent-kb-1" {
		t.Fatalf("different KB binding must not reuse existing agent: %+v", enablement)
	}
	if len(agentRepo.created) != 1 {
		t.Fatalf("different KB binding should create a dedicated agent, got %d", len(agentRepo.created))
	}
	if len(agentRepo.created[0].Config.KnowledgeBases) != 1 || agentRepo.created[0].Config.KnowledgeBases[0] != "kb-2" {
		t.Fatalf("created agent should bind requested KB: %+v", agentRepo.created[0].Config.KnowledgeBases)
	}
}

func TestLexCommercialServiceListAgentTemplatesIncludesProductTemplates(t *testing.T) {
	svc := &lexCommercialService{repo: &stubLexCommercialRepo{}}
	templates, err := svc.ListAgentTemplates(context.Background())
	if err != nil {
		t.Fatalf("ListAgentTemplates: %v", err)
	}
	seen := map[string]bool{}
	for _, template := range templates {
		seen[template.Code] = true
		if template.DefaultPrompt == "" || len(template.AcceptanceQuestions) == 0 {
			t.Fatalf("template missing product fields: %+v", template)
		}
	}
	for _, code := range []string{"bid_assistant", "rd_assistant", "training_assistant", "expert_experience"} {
		if !seen[code] {
			t.Fatalf("expected template %s in %+v", code, templates)
		}
	}
}

func TestLexCommercialServiceEnterprisePermissionUpsertsAudit(t *testing.T) {
	repo := &stubLexCommercialRepo{}
	audit := &stubLexAuditService{}
	svc := &lexCommercialService{
		repo:  repo,
		audit: audit,
		now: func() time.Time {
			return time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
		},
	}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
	ctx = context.WithValue(ctx, types.UserIDContextKey, "u-admin")

	department, err := svc.UpsertPermissionDepartment(ctx, &interfaces.LexPermissionDepartmentInput{
		Name:       "  R&D  ",
		ExternalID: " dept-001 ",
	})
	if err != nil {
		t.Fatalf("UpsertPermissionDepartment: %v", err)
	}
	if department.ID != 101 || department.TenantID != 42 || department.Name != "R&D" || department.ExternalID != "dept-001" {
		t.Fatalf("unexpected department: %+v", department)
	}

	policy, err := svc.UpsertPermissionPolicy(ctx, &interfaces.LexPermissionPolicyInput{
		SubjectType:  " Department ",
		SubjectID:    "101",
		ResourceType: " Knowledge_Base ",
		ResourceID:   "kb-1",
		Permission:   " Read ",
		Effect:       " deny ",
	})
	if err != nil {
		t.Fatalf("UpsertPermissionPolicy: %v", err)
	}
	if policy.ID != 303 || policy.TenantID != 42 || policy.SubjectType != "department" ||
		policy.ResourceType != "knowledge_base" || policy.Permission != "read" || policy.Effect != "deny" ||
		policy.CreatedByUserID != "u-admin" {
		t.Fatalf("unexpected policy: %+v", policy)
	}
	if len(audit.entries) != 2 {
		t.Fatalf("expected two audit entries, got %d", len(audit.entries))
	}
	for _, entry := range audit.entries {
		if entry.Action != types.AuditActionLexPermissionChanged || entry.TenantID != 42 || entry.ActorUserID != "u-admin" {
			t.Fatalf("unexpected audit entry: %+v", entry)
		}
	}
}

func TestLexCommercialServiceEvaluatePermissionPolicy(t *testing.T) {
	t.Run("deny wins over allow", func(t *testing.T) {
		repo := &stubLexCommercialRepo{policies: []*types.LexPermissionPolicy{
			{TenantID: 42, SubjectType: "role", SubjectID: "contributor", ResourceType: "knowledge_base", ResourceID: "kb-1", Permission: "manage", Effect: "allow"},
			{TenantID: 42, SubjectType: "user", SubjectID: "u-denied", ResourceType: "knowledge_base", ResourceID: "kb-1", Permission: "read", Effect: "deny"},
		}}
		svc := &lexCommercialService{repo: repo}
		ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))

		decision, err := svc.EvaluatePermissionPolicy(ctx, &interfaces.LexPermissionPolicyEvaluationInput{
			UserID:       "u-denied",
			TenantRole:   types.TenantRoleContributor,
			ResourceType: " Knowledge_Base ",
			ResourceID:   "kb-1",
			Permission:   "write",
		})

		if err != nil {
			t.Fatalf("EvaluatePermissionPolicy: %v", err)
		}
		if decision != interfaces.LexPermissionDecisionDeny {
			t.Fatalf("expected deny, got %q", decision)
		}
		if repo.policyTenantID != 42 {
			t.Fatalf("expected tenant scoped lookup, got %d", repo.policyTenantID)
		}
	})

	t.Run("role allow can match a lower requested permission", func(t *testing.T) {
		repo := &stubLexCommercialRepo{policies: []*types.LexPermissionPolicy{
			{TenantID: 42, SubjectType: "role", SubjectID: "admin", ResourceType: "knowledge_base", ResourceID: "*", Permission: "manage", Effect: "allow"},
		}}
		svc := &lexCommercialService{repo: repo}

		decision, err := svc.EvaluatePermissionPolicy(context.Background(), &interfaces.LexPermissionPolicyEvaluationInput{
			TenantID:     42,
			TenantRole:   types.TenantRoleAdmin,
			ResourceType: "knowledge_base",
			ResourceID:   "kb-any",
			Permission:   "read",
		})

		if err != nil {
			t.Fatalf("EvaluatePermissionPolicy: %v", err)
		}
		if decision != interfaces.LexPermissionDecisionAllow {
			t.Fatalf("expected allow, got %q", decision)
		}
	})

	t.Run("unsupported subjects and non-covering denies do not decide", func(t *testing.T) {
		repo := &stubLexCommercialRepo{policies: []*types.LexPermissionPolicy{
			{TenantID: 42, SubjectType: "team", SubjectID: "101", ResourceType: "knowledge_base", ResourceID: "kb-1", Permission: "manage", Effect: "allow"},
			{TenantID: 42, SubjectType: "role", SubjectID: "viewer", ResourceType: "knowledge_base", ResourceID: "kb-1", Permission: "write", Effect: "deny"},
		}}
		svc := &lexCommercialService{repo: repo}

		decision, err := svc.EvaluatePermissionPolicy(context.Background(), &interfaces.LexPermissionPolicyEvaluationInput{
			TenantID:     42,
			UserID:       "u-viewer",
			TenantRole:   types.TenantRoleViewer,
			ResourceType: "knowledge_base",
			ResourceID:   "kb-1",
			Permission:   "read",
		})

		if err != nil {
			t.Fatalf("EvaluatePermissionPolicy: %v", err)
		}
		if decision != interfaces.LexPermissionDecisionNone {
			t.Fatalf("expected no decision, got %q", decision)
		}
	})

	t.Run("department and project subjects participate in deny-first evaluation", func(t *testing.T) {
		repo := &stubLexCommercialRepo{policies: []*types.LexPermissionPolicy{
			{TenantID: 42, SubjectType: "department", SubjectID: "dept-legal", ResourceType: "knowledge_base", ResourceID: "kb-1", Permission: "read", Effect: "allow"},
			{TenantID: 42, SubjectType: "project", SubjectID: "project-secret", ResourceType: "knowledge_base", ResourceID: "kb-1", Permission: "read", Effect: "deny"},
			{TenantID: 42, SubjectType: "project", SubjectID: "project-public", ResourceType: "knowledge_base", ResourceID: "kb-1", Permission: "manage", Effect: "allow"},
		}}
		svc := &lexCommercialService{repo: repo}

		decision, err := svc.EvaluatePermissionPolicy(context.Background(), &interfaces.LexPermissionPolicyEvaluationInput{
			TenantID:      42,
			UserID:        "u-legal",
			DepartmentIDs: []string{"dept-legal"},
			ProjectIDs:    []string{"project-secret", "project-public"},
			ResourceType:  "knowledge_base",
			ResourceID:    "kb-1",
			Permission:    "read",
		})
		if err != nil {
			t.Fatalf("EvaluatePermissionPolicy denied: %v", err)
		}
		if decision != interfaces.LexPermissionDecisionDeny {
			t.Fatalf("expected project deny to win over department/project allows, got %q", decision)
		}

		decision, err = svc.EvaluatePermissionPolicy(context.Background(), &interfaces.LexPermissionPolicyEvaluationInput{
			TenantID:      42,
			UserID:        "u-legal",
			DepartmentIDs: []string{"dept-legal"},
			ProjectIDs:    []string{"project-public"},
			ResourceType:  "knowledge_base",
			ResourceID:    "kb-1",
			Permission:    "write",
		})
		if err != nil {
			t.Fatalf("EvaluatePermissionPolicy allowed: %v", err)
		}
		if decision != interfaces.LexPermissionDecisionAllow {
			t.Fatalf("expected project manage allow to cover write, got %q", decision)
		}
	})

	t.Run("user subject memberships are resolved when evaluation input omits them", func(t *testing.T) {
		repo := &stubLexCommercialRepo{
			policies: []*types.LexPermissionPolicy{
				{TenantID: 42, SubjectType: "department", SubjectID: "dept-legal", ResourceType: "knowledge_base", ResourceID: "kb-1", Permission: "read", Effect: "allow"},
				{TenantID: 42, SubjectType: "project", SubjectID: "project-secret", ResourceType: "knowledge_base", ResourceID: "kb-1", Permission: "read", Effect: "deny"},
			},
			memberships: []*types.LexPermissionSubjectMembership{
				{TenantID: 42, UserID: "u-member", SubjectType: "department", SubjectID: "dept-legal"},
				{TenantID: 42, UserID: "u-member", SubjectType: "project", SubjectID: "project-secret"},
				{TenantID: 7, UserID: "u-member", SubjectType: "department", SubjectID: "dept-foreign"},
			},
		}
		svc := &lexCommercialService{repo: repo}

		decision, err := svc.EvaluatePermissionPolicy(context.Background(), &interfaces.LexPermissionPolicyEvaluationInput{
			TenantID:     42,
			UserID:       "u-member",
			ResourceType: "knowledge_base",
			ResourceID:   "kb-1",
			Permission:   "read",
		})
		if err != nil {
			t.Fatalf("EvaluatePermissionPolicy: %v", err)
		}
		if decision != interfaces.LexPermissionDecisionDeny {
			t.Fatalf("expected resolved project membership deny to win, got %q", decision)
		}
	})
}

func TestLexCommercialServiceCheckKnowledgeBaseQuota(t *testing.T) {
	t.Run("blocks when plan limit is reached", func(t *testing.T) {
		repo := &stubLexCommercialRepo{
			plan: &types.LexPlan{
				Code:              "lite",
				Name:              "Lite",
				MaxKnowledgeBases: 1,
			},
			sub: &types.LexTenantSubscription{TenantID: 42, PlanCode: "lite", Status: "active"},
		}
		svc := &lexCommercialService{repo: repo}

		err := svc.CheckKnowledgeBaseQuota(context.Background(), 42, 1)

		if err == nil {
			t.Fatalf("expected quota error")
		}
		appErr, ok := apperrors.IsAppError(err)
		if !ok || appErr.Code != apperrors.ErrTooManyRequests || appErr.HTTPCode != 429 {
			t.Fatalf("unexpected error: %#v", err)
		}
	})

	t.Run("honors subscription override", func(t *testing.T) {
		repo := &stubLexCommercialRepo{
			plan: &types.LexPlan{
				Code:              "lite",
				Name:              "Lite",
				MaxKnowledgeBases: 1,
			},
			sub: &types.LexTenantSubscription{
				TenantID:  42,
				PlanCode:  "lite",
				Status:    "active",
				QuotaJSON: types.JSON(`{"max_knowledge_bases":2}`),
			},
		}
		svc := &lexCommercialService{repo: repo}

		if err := svc.CheckKnowledgeBaseQuota(context.Background(), 42, 1); err != nil {
			t.Fatalf("override should allow second knowledge space: %v", err)
		}
	})

	t.Run("missing subscription falls back to default lite limits", func(t *testing.T) {
		repo := &stubLexCommercialRepo{
			plan: &types.LexPlan{
				Code:              "lite",
				Name:              "Lite",
				MaxKnowledgeBases: 1,
			},
		}
		svc := &lexCommercialService{repo: repo}

		err := svc.CheckKnowledgeBaseQuota(context.Background(), 42, 1)

		if err == nil {
			t.Fatalf("expected default lite quota error")
		}
		appErr, ok := apperrors.IsAppError(err)
		if !ok || appErr.Code != apperrors.ErrTooManyRequests || appErr.HTTPCode != 429 {
			t.Fatalf("unexpected error: %#v", err)
		}
	})
}

func TestLexCommercialServiceCheckQAQuota(t *testing.T) {
	t.Run("blocks when monthly QA quota is reached", func(t *testing.T) {
		repo := &stubLexCommercialRepo{
			plan: &types.LexPlan{
				Code:           "lite",
				Name:           "Lite",
				MonthlyQAQuota: 1,
			},
			sub:   &types.LexTenantSubscription{TenantID: 42, PlanCode: "lite", Status: "active"},
			usage: map[string]int64{"qa_count": 1},
		}
		svc := &lexCommercialService{repo: repo, now: func() time.Time {
			return time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
		}}

		err := svc.CheckQAQuota(context.Background(), 42)

		if err == nil {
			t.Fatalf("expected quota error")
		}
		appErr, ok := apperrors.IsAppError(err)
		if !ok || appErr.Code != apperrors.ErrTooManyRequests || appErr.HTTPCode != 429 {
			t.Fatalf("unexpected error: %#v", err)
		}
	})

	t.Run("honors subscription override", func(t *testing.T) {
		repo := &stubLexCommercialRepo{
			plan: &types.LexPlan{
				Code:           "lite",
				Name:           "Lite",
				MonthlyQAQuota: 1,
			},
			sub: &types.LexTenantSubscription{
				TenantID:  42,
				PlanCode:  "lite",
				Status:    "active",
				QuotaJSON: types.JSON(`{"monthly_qa_quota":2}`),
			},
			usage: map[string]int64{"qa_count": 1},
		}
		svc := &lexCommercialService{repo: repo, now: func() time.Time {
			return time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
		}}

		if err := svc.CheckQAQuota(context.Background(), 42); err != nil {
			t.Fatalf("override should allow second question: %v", err)
		}
	})
}

func TestLexCommercialServiceCheckDocumentQuota(t *testing.T) {
	t.Run("blocks when monthly document quota is reached", func(t *testing.T) {
		repo := &stubLexCommercialRepo{
			plan: &types.LexPlan{
				Code:     "lite",
				Name:     "Lite",
				Features: types.JSON(`{"monthly_documents":1}`),
			},
			sub:   &types.LexTenantSubscription{TenantID: 42, PlanCode: "lite", Status: "active"},
			usage: map[string]int64{"documents_count": 1},
		}
		svc := &lexCommercialService{repo: repo, now: func() time.Time {
			return time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
		}}

		err := svc.CheckDocumentQuota(context.Background(), 42)

		if err == nil {
			t.Fatalf("expected quota error")
		}
		appErr, ok := apperrors.IsAppError(err)
		if !ok || appErr.Code != apperrors.ErrTooManyRequests || appErr.HTTPCode != 429 {
			t.Fatalf("unexpected error: %#v", err)
		}
	})

	t.Run("adds active quota addon before checking", func(t *testing.T) {
		now := time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
		expiresAt := now.AddDate(0, 1, 0)
		repo := &stubLexCommercialRepo{
			plan: &types.LexPlan{
				Code:     "standard",
				Name:     "Standard",
				Features: types.JSON(`{"monthly_documents":1}`),
			},
			sub:   &types.LexTenantSubscription{TenantID: 42, PlanCode: "standard", Status: "active"},
			usage: map[string]int64{"documents_count": 1},
			quotaAddons: []*types.LexTenantQuotaAddon{{
				TenantID:  42,
				Metric:    "documents_count",
				Amount:    1,
				StartsAt:  now.Add(-time.Hour),
				ExpiresAt: &expiresAt,
				Status:    "active",
			}},
		}
		svc := &lexCommercialService{repo: repo, now: func() time.Time { return now }}

		if err := svc.CheckDocumentQuota(context.Background(), 42); err != nil {
			t.Fatalf("active addon should allow next document: %v", err)
		}
	})
}

func TestLexCommercialServiceCheckModelCallQuota(t *testing.T) {
	repo := &stubLexCommercialRepo{
		plan: &types.LexPlan{
			Code:              "lite",
			Name:              "Lite",
			MonthlyModelCalls: 1,
		},
		sub:   &types.LexTenantSubscription{TenantID: 42, PlanCode: "lite", Status: "active"},
		usage: map[string]int64{"model_calls": 1},
	}
	svc := &lexCommercialService{repo: repo, now: func() time.Time {
		return time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
	}}

	err := svc.CheckModelCallQuota(context.Background(), 42)

	if err == nil {
		t.Fatalf("expected quota error")
	}
	appErr, ok := apperrors.IsAppError(err)
	if !ok || appErr.Code != apperrors.ErrTooManyRequests || appErr.HTTPCode != 429 {
		t.Fatalf("unexpected error: %#v", err)
	}
}

func TestLexCommercialServiceCheckUserQuota(t *testing.T) {
	t.Run("blocks when subscribed lite user limit is reached", func(t *testing.T) {
		repo := &stubLexCommercialRepo{
			plan: &types.LexPlan{
				Code:     "lite",
				Name:     "Lite",
				MaxUsers: 1,
			},
			sub: &types.LexTenantSubscription{TenantID: 42, PlanCode: "lite", Status: "active"},
		}
		svc := &lexCommercialService{repo: repo}

		err := svc.CheckUserQuota(context.Background(), 42, 2)

		if err == nil {
			t.Fatalf("expected quota error")
		}
		appErr, ok := apperrors.IsAppError(err)
		if !ok || appErr.Code != apperrors.ErrTooManyRequests || appErr.HTTPCode != 429 {
			t.Fatalf("unexpected error: %#v", err)
		}
	})

	t.Run("missing subscription blocks second member with default lite limit", func(t *testing.T) {
		repo := &stubLexCommercialRepo{
			plan: &types.LexPlan{
				Code:     "lite",
				Name:     "Lite",
				MaxUsers: 1,
			},
		}
		svc := &lexCommercialService{repo: repo}

		err := svc.CheckUserQuota(context.Background(), 42, 2)

		if err == nil {
			t.Fatalf("expected default lite quota error")
		}
		appErr, ok := apperrors.IsAppError(err)
		if !ok || appErr.Code != apperrors.ErrTooManyRequests || appErr.HTTPCode != 429 {
			t.Fatalf("unexpected error: %#v", err)
		}
	})
}

func TestLexCommercialServiceCheckStorageQuota(t *testing.T) {
	t.Run("blocks when storage would exceed plan limit", func(t *testing.T) {
		repo := &stubLexCommercialRepo{
			plan: &types.LexPlan{
				Code:            "lite",
				Name:            "Lite",
				MaxStorageBytes: 10,
			},
			sub:   &types.LexTenantSubscription{TenantID: 42, PlanCode: "lite", Status: "active"},
			usage: map[string]int64{"storage_bytes": 8},
		}
		svc := &lexCommercialService{repo: repo, now: func() time.Time {
			return time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
		}}

		err := svc.CheckStorageQuota(context.Background(), 42, 3)

		if err == nil {
			t.Fatalf("expected quota error")
		}
		appErr, ok := apperrors.IsAppError(err)
		if !ok || appErr.Code != apperrors.ErrTooManyRequests || appErr.HTTPCode != 429 {
			t.Fatalf("unexpected error: %#v", err)
		}
	})

	t.Run("honors subscription override", func(t *testing.T) {
		repo := &stubLexCommercialRepo{
			plan: &types.LexPlan{
				Code:            "lite",
				Name:            "Lite",
				MaxStorageBytes: 10,
			},
			sub: &types.LexTenantSubscription{
				TenantID:  42,
				PlanCode:  "lite",
				Status:    "active",
				QuotaJSON: types.JSON(`{"max_storage_bytes":20}`),
			},
			usage: map[string]int64{"storage_bytes": 15},
		}
		svc := &lexCommercialService{repo: repo, now: func() time.Time {
			return time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
		}}

		if err := svc.CheckStorageQuota(context.Background(), 42, 4); err != nil {
			t.Fatalf("override should allow upload: %v", err)
		}
	})

	t.Run("missing subscription falls back to default lite limit", func(t *testing.T) {
		repo := &stubLexCommercialRepo{
			plan:  defaultLitePlanForQuotaTest(),
			usage: map[string]int64{"storage_bytes": 104857590},
		}
		svc := &lexCommercialService{repo: repo, now: func() time.Time {
			return time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
		}}

		err := svc.CheckStorageQuota(context.Background(), 42, 100)

		if err == nil {
			t.Fatalf("expected default lite quota error")
		}
		appErr, ok := apperrors.IsAppError(err)
		if !ok || appErr.Code != apperrors.ErrTooManyRequests || appErr.HTTPCode != 429 {
			t.Fatalf("unexpected error: %#v", err)
		}
	})
}
