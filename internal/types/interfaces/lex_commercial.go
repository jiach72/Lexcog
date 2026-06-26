package interfaces

import (
	"context"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
)

type LexLeadQuery struct {
	Status  string
	Plan    string
	Keyword string
	AfterID uint64
	Limit   int
}

type LexAuditQuery struct {
	TenantID        *uint64
	Action          types.AuditAction
	Outcome         types.AuditOutcome
	ActorUserID     string
	KnowledgeBaseID string
	TargetType      string
	TargetID        string
	StartedAt       *time.Time
	EndedAt         *time.Time
	AfterID         uint64
	Limit           int
}

type LexTenantOverviewQuery struct {
	TenantID uint64
	Keyword  string
	Plan     string
	Status   string
	Period   string
	AfterID  uint64
	Limit    int
}

type LexAnswerFeedbackQuery struct {
	TenantID   uint64
	SessionID  string
	UserID     string
	Rating     string
	IsFallback *bool
	AfterID    uint64
	Limit      int
}

type LexAddonOrderQuery struct {
	TenantID       uint64
	OrderType      string
	ProductCode    string
	TargetPlanCode string
	Status         string
	AfterID        uint64
	Limit          int
}

type LexLeadUpdate struct {
	Status      string
	OwnerUserID string
	Notes       string
}

type LexAnswerFeedbackInput struct {
	SessionID          string
	UserMessageID      string
	AssistantMessageID string
	Rating             string
	Reason             string
	Comment            string
}

type LexSubscriptionUpdate struct {
	PlanCode  string
	Status    string
	ExpiresAt *time.Time
	QuotaJSON types.JSON
	Notes     string
}

type LexDefaultSubscriptionInput struct {
	PlanCode  string
	Status    string
	StartedAt time.Time
	ExpiresAt *time.Time
	QuotaJSON types.JSON
	Notes     string
}

type LexAddonOrderCreateInput struct {
	TenantID        uint64
	OrderType       string
	ProductCode     string
	Quantity        int
	CurrentPlanCode string
	TargetPlanCode  string
	Notes           string
}

type LexOrderRejectInput struct {
	OrderID uint64
	Reason  string
}

type LexOrderRefundInput struct {
	OrderID           uint64
	RefundAmountCents int64
	Reason            string
}

type LexPlanUpgradeRequestInput struct {
	TenantID        uint64
	CurrentPlanCode string
	TargetPlanCode  string
	Notes           string
}

type LexOpsDashboardQuery struct {
	TenantID *uint64
	Period   string
	Limit    int
}

type LexAgentTemplateEnableRequest struct {
	TenantID        uint64
	TemplateCode    string
	KnowledgeBaseID string
	AgentID         string
	Config          types.JSON
}

type LexPermissionDepartmentInput struct {
	ID         uint64
	TenantID   uint64
	ParentID   uint64
	Name       string
	ExternalID string
}

type LexPermissionProjectInput struct {
	ID          uint64
	TenantID    uint64
	Name        string
	Description string
}

type LexPermissionPolicyInput struct {
	ID              uint64
	TenantID        uint64
	SubjectType     string
	SubjectID       string
	ResourceType    string
	ResourceID      string
	Permission      string
	Effect          string
	InheritFromType string
	InheritFromID   string
}

type LexPermissionSubjectMembershipInput struct {
	ID          uint64
	TenantID    uint64
	UserID      string
	SubjectType string
	SubjectID   string
}

type LexPermissionDecision string

const (
	LexPermissionDecisionNone  LexPermissionDecision = "none"
	LexPermissionDecisionAllow LexPermissionDecision = "allow"
	LexPermissionDecisionDeny  LexPermissionDecision = "deny"
)

type LexPermissionPolicyEvaluationInput struct {
	TenantID      uint64
	UserID        string
	TenantRole    types.TenantRole
	DepartmentIDs []string
	ProjectIDs    []string
	ResourceType  string
	ResourceID    string
	Permission    string
}

type LexPermissionPolicyEvaluator interface {
	EvaluatePermissionPolicy(
		ctx context.Context,
		input *LexPermissionPolicyEvaluationInput,
	) (LexPermissionDecision, error)
}

type LexCommercialRepository interface {
	ListPublicPlans(ctx context.Context) ([]*types.LexPlan, error)
	GetPlanByCode(ctx context.Context, code string) (*types.LexPlan, error)
	EnsureDefaultSubscription(ctx context.Context, tenantID uint64, input *LexDefaultSubscriptionInput) error
	ListAddonProducts(ctx context.Context, activeOnly bool) ([]*types.LexAddonProduct, error)
	GetAddonProductByCode(ctx context.Context, code string) (*types.LexAddonProduct, error)
	CreateAddonOrder(ctx context.Context, order *types.LexAddonOrder, audit *types.AuditLog) error
	GetAddonOrder(ctx context.Context, orderID uint64) (*types.LexAddonOrder, error)
	ListAddonOrders(ctx context.Context, q *LexAddonOrderQuery) ([]*types.LexAddonOrder, error)
	UpdateAddonOrder(ctx context.Context, order *types.LexAddonOrder) error
	CancelPendingAddonOrder(ctx context.Context, order *types.LexAddonOrder, audit *types.AuditLog) error
	RejectPendingAddonOrder(ctx context.Context, order *types.LexAddonOrder, audit *types.AuditLog) error
	ActivateAddonOrder(ctx context.Context, order *types.LexAddonOrder, addons []*types.LexTenantQuotaAddon, audit *types.AuditLog) error
	ConfirmPlanUpgradeOrder(ctx context.Context, order *types.LexAddonOrder, sub *types.LexTenantSubscription, audit *types.AuditLog) error
	ConfirmEnterpriseContactOrder(ctx context.Context, order *types.LexAddonOrder, audit *types.AuditLog) error
	RefundAddonOrder(ctx context.Context, order *types.LexAddonOrder, revokedStatus string, audit *types.AuditLog) error
	CreateTenantQuotaAddon(ctx context.Context, addon *types.LexTenantQuotaAddon) error
	ListActiveTenantQuotaAddons(ctx context.Context, tenantID uint64, at time.Time) ([]*types.LexTenantQuotaAddon, error)
	ListTenantOverviews(ctx context.Context, q *LexTenantOverviewQuery) ([]*types.LexTenantOverview, error)
	CreateLead(ctx context.Context, lead *types.LexLead) error
	ListLeads(ctx context.Context, q *LexLeadQuery) ([]*types.LexLead, error)
	ExportLeads(ctx context.Context, q *LexLeadQuery) ([]*types.LexLead, error)
	UpdateLead(ctx context.Context, leadID uint64, patch *LexLeadUpdate) (*types.LexLead, error)
	GetTenantSubscription(ctx context.Context, tenantID uint64) (*types.LexTenantSubscription, error)
	UpsertTenantSubscription(ctx context.Context, sub *types.LexTenantSubscription) error
	ListUsageCounters(ctx context.Context, tenantID uint64, period string) ([]*types.LexUsageCounter, error)
	ListCommercialAudit(ctx context.Context, q *LexAuditQuery) ([]*types.AuditLog, error)
	GetOpsDashboard(ctx context.Context, q *LexOpsDashboardQuery, periodStart time.Time, periodEnd time.Time) (*types.LexOpsDashboard, error)
	CreateAnswerFeedback(ctx context.Context, feedback *types.LexAnswerFeedback) error
	ListAnswerFeedback(ctx context.Context, q *LexAnswerFeedbackQuery) ([]*types.LexAnswerFeedback, error)
	UpsertAgentTemplateEnablement(ctx context.Context, enablement *types.LexAgentTemplateEnablement) error
	ListAgentTemplateEnablements(ctx context.Context, tenantID uint64) ([]*types.LexAgentTemplateEnablement, error)
	UpsertPermissionDepartment(ctx context.Context, department *types.LexPermissionDepartment) error
	ListPermissionDepartments(ctx context.Context, tenantID uint64) ([]*types.LexPermissionDepartment, error)
	UpsertPermissionProject(ctx context.Context, project *types.LexPermissionProject) error
	ListPermissionProjects(ctx context.Context, tenantID uint64) ([]*types.LexPermissionProject, error)
	UpsertPermissionSubjectMembership(ctx context.Context, membership *types.LexPermissionSubjectMembership) error
	ListPermissionSubjectMemberships(ctx context.Context, tenantID uint64, userID string) ([]*types.LexPermissionSubjectMembership, error)
	UpsertPermissionPolicy(ctx context.Context, policy *types.LexPermissionPolicy) error
	ListPermissionPolicies(ctx context.Context, tenantID uint64) ([]*types.LexPermissionPolicy, error)
	ListPermissionPoliciesForResource(
		ctx context.Context,
		tenantID uint64,
		resourceType string,
		resourceID string,
	) ([]*types.LexPermissionPolicy, error)
	GetAssistantMessageForFeedback(
		ctx context.Context,
		tenantID uint64,
		userID string,
		sessionID string,
		assistantMessageID string,
	) (*types.Message, error)
	RecalculateUsageCounters(
		ctx context.Context,
		tenantID uint64,
		period string,
		periodStart time.Time,
		periodEnd time.Time,
		limits map[string]int64,
	) ([]*types.LexUsageCounter, error)
}

type LexCommercialService interface {
	ListPublicPlans(ctx context.Context) ([]*types.LexPlan, error)
	EnsureDefaultSubscription(ctx context.Context, tenantID uint64) error
	GetTenantCapabilities(ctx context.Context, tenantID uint64) (*types.LexTenantCapabilities, error)
	ListAddonProducts(ctx context.Context) ([]*types.LexAddonProduct, error)
	CreateAddonOrder(ctx context.Context, input *LexAddonOrderCreateInput) (*types.LexAddonOrder, error)
	CreateOrder(ctx context.Context, input *LexAddonOrderCreateInput) (*types.LexAddonOrder, error)
	ListAddonOrders(ctx context.Context, q *LexAddonOrderQuery) ([]*types.LexAddonOrder, error)
	ListTenantQuotaAddons(ctx context.Context, tenantID uint64) ([]*types.LexTenantQuotaAddon, error)
	ConfirmAddonOrder(ctx context.Context, orderID uint64, actorUserID string) (*types.LexAddonOrder, error)
	CancelAddonOrder(ctx context.Context, orderID uint64, actorUserID string) (*types.LexAddonOrder, error)
	RejectOrder(ctx context.Context, input *LexOrderRejectInput, actorUserID string) (*types.LexAddonOrder, error)
	RefundOrder(ctx context.Context, input *LexOrderRefundInput, actorUserID string) (*types.LexAddonOrder, error)
	ListTenantOverviews(ctx context.Context, q *LexTenantOverviewQuery) ([]*types.LexTenantOverview, error)
	SubmitLead(ctx context.Context, input *types.LexLead) (*types.LexLead, error)
	SubmitPlanUpgradeRequest(ctx context.Context, input *LexPlanUpgradeRequestInput) (*types.LexLead, error)
	ListLeads(ctx context.Context, q *LexLeadQuery) ([]*types.LexLead, error)
	ExportLeads(ctx context.Context, q *LexLeadQuery) ([]*types.LexLead, error)
	UpdateLead(ctx context.Context, leadID uint64, patch *LexLeadUpdate) (*types.LexLead, error)
	GetTenantSubscription(ctx context.Context, tenantID uint64) (*types.LexTenantSubscription, error)
	UpdateTenantSubscription(ctx context.Context, tenantID uint64, patch *LexSubscriptionUpdate) (*types.LexTenantSubscription, error)
	ListUsageCounters(ctx context.Context, tenantID uint64, period string) ([]*types.LexUsageCounter, error)
	ListCommercialAudit(ctx context.Context, q *LexAuditQuery) ([]*types.AuditLog, error)
	GetOpsDashboard(ctx context.Context, q *LexOpsDashboardQuery) (*types.LexOpsDashboard, error)
	ListAgentTemplates(ctx context.Context) ([]types.LexAgentTemplate, error)
	EnableAgentTemplate(ctx context.Context, input *LexAgentTemplateEnableRequest) (*types.LexAgentTemplateEnablement, error)
	ListAgentTemplateEnablements(ctx context.Context, tenantID uint64) ([]*types.LexAgentTemplateEnablement, error)
	UpsertPermissionDepartment(ctx context.Context, input *LexPermissionDepartmentInput) (*types.LexPermissionDepartment, error)
	ListPermissionDepartments(ctx context.Context, tenantID uint64) ([]*types.LexPermissionDepartment, error)
	UpsertPermissionProject(ctx context.Context, input *LexPermissionProjectInput) (*types.LexPermissionProject, error)
	ListPermissionProjects(ctx context.Context, tenantID uint64) ([]*types.LexPermissionProject, error)
	UpsertPermissionSubjectMembership(ctx context.Context, input *LexPermissionSubjectMembershipInput) (*types.LexPermissionSubjectMembership, error)
	ListPermissionSubjectMemberships(ctx context.Context, tenantID uint64, userID string) ([]*types.LexPermissionSubjectMembership, error)
	UpsertPermissionPolicy(ctx context.Context, input *LexPermissionPolicyInput) (*types.LexPermissionPolicy, error)
	ListPermissionPolicies(ctx context.Context, tenantID uint64) ([]*types.LexPermissionPolicy, error)
	SubmitAnswerFeedback(ctx context.Context, input *LexAnswerFeedbackInput) (*types.LexAnswerFeedback, error)
	ListAnswerFeedback(ctx context.Context, q *LexAnswerFeedbackQuery) ([]*types.LexAnswerFeedback, error)
	RecalculateUsage(ctx context.Context, tenantID uint64, period string) ([]*types.LexUsageCounter, error)
	CheckUserQuota(ctx context.Context, tenantID uint64, nextUsers int64) error
	CheckKnowledgeBaseQuota(ctx context.Context, tenantID uint64, currentCount int64) error
	CheckQAQuota(ctx context.Context, tenantID uint64) error
	CheckModelCallQuota(ctx context.Context, tenantID uint64) error
	CheckDocumentQuota(ctx context.Context, tenantID uint64) error
	CheckAgentQuota(ctx context.Context, tenantID uint64, currentCount int64) error
	RequireEnterpriseSharing(ctx context.Context, tenantID uint64) error
	CheckStorageQuota(ctx context.Context, tenantID uint64, additionalBytes int64) error
}
