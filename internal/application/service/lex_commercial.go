package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/application/repository"
	apperrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/google/uuid"
	"github.com/looplab/fsm"
)

var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

const defaultLexPlanCode = "lite"
const defaultLexLiteFreeMonths = 3

const (
	lexAddonOrderStatusPending   = "pending"
	lexAddonOrderStatusConfirmed = "confirmed"
	lexAddonOrderStatusCancelled = "cancelled"
	lexAddonOrderStatusRejected  = "rejected"
	lexAddonOrderStatusRefunded  = "refunded"

	lexQuotaAddonStatusActive   = "active"
	lexQuotaAddonStatusRefunded = "refunded"
)

const (
	lexOrderTypeAddon             = "addon"
	lexOrderTypePlanUpgrade       = "plan_upgrade"
	lexOrderTypeEnterpriseContact = "enterprise_contact"
)

const (
	lexMetricUsers           = "users"
	lexMetricKnowledgeSpaces = "knowledge_spaces"
	lexMetricStorageBytes    = "storage_bytes"
	lexMetricQACount         = "qa_count"
	lexMetricModelCalls      = "model_calls"
	lexMetricDocumentsCount  = "documents_count"
	lexMetricAgents          = "agents"
)

const (
	lexOrderEventConfirm = "confirm"
	lexOrderEventCancel  = "cancel"
	lexOrderEventReject  = "reject"
	lexOrderEventRefund  = "refund"
)

var lexPlanRank = map[string]int{
	"lite":       10,
	"standard":   20,
	"pro":        30,
	"enterprise": 40,
}

func lexBillingOrderFSM(status string) *fsm.FSM {
	return fsm.NewFSM(
		strings.ToLower(strings.TrimSpace(status)),
		fsm.Events{
			{Name: lexOrderEventConfirm, Src: []string{lexAddonOrderStatusPending}, Dst: lexAddonOrderStatusConfirmed},
			{Name: lexOrderEventCancel, Src: []string{lexAddonOrderStatusPending}, Dst: lexAddonOrderStatusCancelled},
			{Name: lexOrderEventReject, Src: []string{lexAddonOrderStatusPending}, Dst: lexAddonOrderStatusRejected},
			{Name: lexOrderEventRefund, Src: []string{lexAddonOrderStatusConfirmed}, Dst: lexAddonOrderStatusRefunded},
		},
		fsm.Callbacks{},
	)
}

func applyLexOrderTransition(ctx context.Context, order *types.LexAddonOrder, event string) error {
	if order == nil {
		return fmt.Errorf("order is required")
	}
	machine := lexBillingOrderFSM(order.Status)
	if err := machine.Event(ctx, event); err != nil {
		return fmt.Errorf("invalid order status transition: %s from %s", event, order.Status)
	}
	order.Status = machine.Current()
	return nil
}

type lexBillingOrderProvider interface {
	Kind() string
}

type lexManualBillingProvider struct{}

func (lexManualBillingProvider) Kind() string { return "manual_offline" }

type lexCommercialService struct {
	repo            interfaces.LexCommercialRepository
	agentRepo       interfaces.CustomAgentRepository
	audit           interfaces.AuditLogService
	billingProvider lexBillingOrderProvider
	now             func() time.Time
}

func NewLexCommercialService(
	repo interfaces.LexCommercialRepository,
	audit interfaces.AuditLogService,
	agentRepo interfaces.CustomAgentRepository,
) interfaces.LexCommercialService {
	return &lexCommercialService{
		repo:            repo,
		agentRepo:       agentRepo,
		audit:           audit,
		billingProvider: lexManualBillingProvider{},
		now:             time.Now,
	}
}

func (s *lexCommercialService) timeNow() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

func (s *lexCommercialService) ListPublicPlans(ctx context.Context) ([]*types.LexPlan, error) {
	return s.repo.ListPublicPlans(ctx)
}

func (s *lexCommercialService) GetTenantCapabilities(
	ctx context.Context,
	tenantID uint64,
) (*types.LexTenantCapabilities, error) {
	resolvedTenantID, err := resolveLexTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	sub, plan, ok, err := s.subscriptionPlan(ctx, resolvedTenantID)
	if err != nil {
		return nil, err
	}
	if !ok {
		plan, err = s.repo.GetPlanByCode(ctx, defaultLexPlanCode)
		if err != nil {
			return nil, err
		}
		sub = &types.LexTenantSubscription{
			TenantID: resolvedTenantID,
			PlanCode: defaultLexPlanCode,
			Status:   "trialing",
		}
	}
	limits, err := s.effectiveLimits(ctx, resolvedTenantID, plan, sub)
	if err != nil {
		return nil, err
	}
	addonProducts, err := s.ListAddonProducts(ctx)
	if err != nil {
		return nil, err
	}
	planCode := strings.ToLower(strings.TrimSpace(sub.PlanCode))
	if planCode == "" && plan != nil {
		planCode = strings.ToLower(strings.TrimSpace(plan.Code))
	}
	runtimeEntitlements := planRuntimeEntitlements(planCode, plan)
	return &types.LexTenantCapabilities{
		PlanCode:                      planCode,
		SubscriptionStatus:            strings.ToLower(strings.TrimSpace(sub.Status)),
		ExpiresAt:                     sub.ExpiresAt,
		MaxUsers:                      limits[lexMetricUsers],
		MaxKnowledgeBases:             limits[lexMetricKnowledgeSpaces],
		MaxStorageBytes:               limits[lexMetricStorageBytes],
		MonthlyQAQuota:                limits[lexMetricQACount],
		MonthlyDocumentQuota:          limits[lexMetricDocumentsCount],
		MonthlyModelCalls:             limits[lexMetricModelCalls],
		MaxAgents:                     effectiveAgentLimit(plan, sub),
		ModelConcurrentRequests:       runtimeEntitlements.ModelConcurrentRequests,
		ModelQueueDepth:               runtimeEntitlements.ModelQueueDepth,
		ModelQueuePriority:            runtimeEntitlements.ModelQueuePriority,
		BatchEmbeddingWorkers:         runtimeEntitlements.BatchEmbeddingWorkers,
		BatchEmbeddingChunksPerMinute: runtimeEntitlements.BatchEmbeddingChunksPerMinute,
		EnterpriseSharingEnabled:      strings.EqualFold(planCode, "enterprise"),
		PlatformManagedModels:         true,
		PlatformManagedVectorStore:    true,
		PlatformManagedExternalAPIs:   true,
		AddonProducts:                 filterAddonProductsForPlan(addonProducts, planCode),
		PlanFeatures:                  planFeaturesJSON(plan),
	}, nil
}

func (s *lexCommercialService) EnsureDefaultSubscription(ctx context.Context, tenantID uint64) error {
	if tenantID == 0 {
		return fmt.Errorf("tenant_id is required")
	}
	now := s.timeNow()
	expiresAt := now.AddDate(0, defaultLexLiteFreeMonths, 0)
	return s.repo.EnsureDefaultSubscription(ctx, tenantID, &interfaces.LexDefaultSubscriptionInput{
		PlanCode:  defaultLexPlanCode,
		Status:    "trialing",
		StartedAt: now,
		ExpiresAt: &expiresAt,
		QuotaJSON: types.JSON(`{}`),
		Notes:     "Lite 限时免费 3 个月，第四个月开始收费",
	})
}

func (s *lexCommercialService) ListAddonProducts(ctx context.Context) ([]*types.LexAddonProduct, error) {
	return s.repo.ListAddonProducts(ctx, true)
}

func (s *lexCommercialService) CreateAddonOrder(
	ctx context.Context,
	input *interfaces.LexAddonOrderCreateInput,
) (*types.LexAddonOrder, error) {
	if input == nil {
		return nil, fmt.Errorf("addon order is required")
	}
	request := *input
	request.OrderType = lexOrderTypeAddon
	return s.CreateOrder(ctx, &request)
}

func (s *lexCommercialService) CreateOrder(
	ctx context.Context,
	input *interfaces.LexAddonOrderCreateInput,
) (*types.LexAddonOrder, error) {
	if input == nil {
		return nil, fmt.Errorf("order is required")
	}
	if err := requireTenantBillingManager(ctx, "create"); err != nil {
		return nil, err
	}
	tenantID, err := resolveLexTenantID(ctx, input.TenantID)
	if err != nil {
		return nil, err
	}
	orderType := normalizeLexOrderType(input.OrderType)
	switch orderType {
	case lexOrderTypeAddon:
		return s.createAddonOrder(ctx, tenantID, input)
	case lexOrderTypePlanUpgrade, lexOrderTypeEnterpriseContact:
		return s.createPlanOrder(ctx, tenantID, orderType, input)
	default:
		return nil, fmt.Errorf("order_type is invalid")
	}
}

func requireInteractiveBillingUser(ctx context.Context, action string) error {
	if types.IsAPIKeyAuthFromContext(ctx) {
		return fmt.Errorf("paid order %s requires interactive user authentication", action)
	}
	return nil
}

func requireTenantBillingManager(ctx context.Context, action string) error {
	if err := requireInteractiveBillingUser(ctx, action); err != nil {
		return err
	}
	if types.IsSystemAdminFromContext(ctx) {
		return nil
	}
	if !types.TenantRoleFromContext(ctx).HasPermission(types.TenantRoleAdmin) {
		return fmt.Errorf("tenant owner or admin required to %s paid orders", action)
	}
	return nil
}

func requireSystemAdminBillingActor(ctx context.Context, action string) error {
	if err := requireInteractiveBillingUser(ctx, action); err != nil {
		return err
	}
	if !types.IsSystemAdminFromContext(ctx) {
		return fmt.Errorf("system administrator required to %s paid orders", action)
	}
	return nil
}

func (s *lexCommercialService) createAddonOrder(
	ctx context.Context,
	tenantID uint64,
	input *interfaces.LexAddonOrderCreateInput,
) (*types.LexAddonOrder, error) {
	productCode := strings.ToLower(strings.TrimSpace(input.ProductCode))
	if productCode == "" {
		return nil, fmt.Errorf("product_code is required")
	}
	product, err := s.repo.GetAddonProductByCode(ctx, productCode)
	if err != nil {
		return nil, err
	}
	if product == nil || !product.IsActive {
		return nil, fmt.Errorf("addon product is inactive")
	}
	sub, plan, _, err := s.subscriptionPlan(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	planCode := subscriptionPlanCode(sub, plan)
	if !addonProductAvailableForPlan(product, planCode) {
		if planCode == "enterprise" {
			return nil, fmt.Errorf("enterprise addons require advisor quote")
		}
		return nil, fmt.Errorf("addon product is not available for current plan")
	}
	quantity := input.Quantity
	if quantity <= 0 {
		quantity = 1
	}
	if quantity > 100 {
		return nil, fmt.Errorf("quantity cannot exceed 100")
	}
	actor, _ := types.UserIDFromContext(ctx)
	now := s.timeNow()
	order := &types.LexAddonOrder{
		TenantID:        tenantID,
		OrderType:       lexOrderTypeAddon,
		ProductCode:     product.Code,
		Quantity:        quantity,
		Status:          lexAddonOrderStatusPending,
		AmountCents:     product.MonthlyPriceCents * int64(quantity),
		Notes:           strings.TrimSpace(input.Notes),
		CreatedByUserID: actor,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	audit := s.addonOrderAuditEntry(ctx, order, types.AuditActionLexAddonOrderCreated, now)
	if err := s.repo.CreateAddonOrder(ctx, order, audit); err != nil {
		return nil, err
	}
	return order, nil
}

func (s *lexCommercialService) createPlanOrder(
	ctx context.Context,
	tenantID uint64,
	orderType string,
	input *interfaces.LexAddonOrderCreateInput,
) (*types.LexAddonOrder, error) {
	targetPlanCode := strings.ToLower(strings.TrimSpace(input.TargetPlanCode))
	if targetPlanCode == "" {
		return nil, fmt.Errorf("target_plan_code is required")
	}
	targetPlan, err := s.repo.GetPlanByCode(ctx, targetPlanCode)
	if err != nil {
		return nil, err
	}
	if targetPlan == nil || !targetPlan.IsPublic {
		return nil, fmt.Errorf("target plan is not available")
	}
	sub, plan, _, err := s.subscriptionPlan(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	currentPlanCode := subscriptionPlanCode(sub, plan)
	if currentPlanCode == "" {
		currentPlanCode = defaultLexPlanCode
	}
	if lexPlanRank[targetPlanCode] <= lexPlanRank[currentPlanCode] {
		return nil, fmt.Errorf("target plan must be higher than current plan")
	}
	if targetPlanCode == "enterprise" {
		orderType = lexOrderTypeEnterpriseContact
	} else if orderType == lexOrderTypeEnterpriseContact {
		return nil, fmt.Errorf("enterprise_contact requires enterprise target plan")
	}
	if orderType == lexOrderTypePlanUpgrade {
		if _, ok := map[string]struct{}{"standard": {}, "pro": {}}[targetPlanCode]; !ok {
			return nil, fmt.Errorf("target plan is not available for self-service upgrade")
		}
	}
	if existing, err := s.pendingPlanOrder(ctx, tenantID, orderType, targetPlanCode); err != nil {
		return nil, err
	} else if existing != nil {
		return existing, nil
	}
	actor, _ := types.UserIDFromContext(ctx)
	now := s.timeNow()
	order := &types.LexAddonOrder{
		TenantID:        tenantID,
		OrderType:       orderType,
		ProductCode:     "",
		Quantity:        1,
		Status:          lexAddonOrderStatusPending,
		AmountCents:     targetPlan.MonthlyPriceCents,
		CurrentPlanCode: currentPlanCode,
		TargetPlanCode:  targetPlanCode,
		Notes:           strings.TrimSpace(input.Notes),
		CreatedByUserID: actor,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	audit := s.addonOrderAuditEntry(ctx, order, types.AuditActionLexAddonOrderCreated, now)
	if err := s.repo.CreateAddonOrder(ctx, order, audit); err != nil {
		if isLexPendingPlanOrderConflict(err) {
			if existing, lookupErr := s.pendingPlanOrder(ctx, tenantID, orderType, targetPlanCode); lookupErr == nil && existing != nil {
				return existing, nil
			}
		}
		return nil, err
	}
	return order, nil
}

func (s *lexCommercialService) pendingPlanOrder(
	ctx context.Context,
	tenantID uint64,
	orderType string,
	targetPlanCode string,
) (*types.LexAddonOrder, error) {
	normalizedOrderType := normalizeLexOrderType(orderType)
	normalizedTarget := strings.ToLower(strings.TrimSpace(targetPlanCode))
	if tenantID == 0 || normalizedTarget == "" {
		return nil, nil
	}
	var conflicting *types.LexAddonOrder
	for _, planOrderType := range []string{lexOrderTypePlanUpgrade, lexOrderTypeEnterpriseContact} {
		orders, err := s.repo.ListAddonOrders(ctx, &interfaces.LexAddonOrderQuery{
			TenantID:  tenantID,
			OrderType: planOrderType,
			Status:    lexAddonOrderStatusPending,
			Limit:     50,
		})
		if err != nil {
			return nil, err
		}
		for _, order := range orders {
			if order == nil {
				continue
			}
			existingTarget := strings.ToLower(strings.TrimSpace(order.TargetPlanCode))
			existingType := normalizeLexOrderType(order.OrderType)
			if existingType == normalizedOrderType && existingTarget == normalizedTarget {
				return order, nil
			}
			if conflicting == nil {
				conflicting = order
			}
		}
	}
	if conflicting != nil {
		return nil, fmt.Errorf("pending plan order already exists; cancel it before submitting another plan order")
	}
	return nil, nil
}

func isLexPendingPlanOrderConflict(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "uq_lex_addon_orders_pending_plan_per_tenant") ||
		(strings.Contains(msg, "unique") && strings.Contains(msg, "lex_addon_orders") && strings.Contains(msg, "pending"))
}

func (s *lexCommercialService) ListAddonOrders(
	ctx context.Context,
	q *interfaces.LexAddonOrderQuery,
) ([]*types.LexAddonOrder, error) {
	if q == nil {
		q = &interfaces.LexAddonOrderQuery{}
	}
	normalized := *q
	normalized.OrderType = normalizeLexOrderType(normalized.OrderType)
	normalized.ProductCode = strings.ToLower(strings.TrimSpace(normalized.ProductCode))
	normalized.TargetPlanCode = strings.ToLower(strings.TrimSpace(normalized.TargetPlanCode))
	normalized.Status = strings.ToLower(strings.TrimSpace(normalized.Status))
	return s.repo.ListAddonOrders(ctx, &normalized)
}

func (s *lexCommercialService) ListTenantQuotaAddons(
	ctx context.Context,
	tenantID uint64,
) ([]*types.LexTenantQuotaAddon, error) {
	resolvedTenantID, err := resolveLexTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return s.repo.ListActiveTenantQuotaAddons(ctx, resolvedTenantID, s.timeNow())
}

func (s *lexCommercialService) ConfirmAddonOrder(
	ctx context.Context,
	orderID uint64,
	actorUserID string,
) (*types.LexAddonOrder, error) {
	if orderID == 0 {
		return nil, fmt.Errorf("order_id is required")
	}
	if err := requireSystemAdminBillingActor(ctx, "confirm"); err != nil {
		return nil, err
	}
	order, err := s.repo.GetAddonOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, repository.ErrLexAddonOrderNotFound
	}
	switch normalizeLexOrderType(order.OrderType) {
	case lexOrderTypeAddon:
		if isLexOrderStatus(order, lexAddonOrderStatusConfirmed) {
			return order, nil
		}
		return s.confirmAddonQuotaOrder(ctx, order, actorUserID)
	case lexOrderTypePlanUpgrade:
		if isLexOrderStatus(order, lexAddonOrderStatusConfirmed) {
			return order, nil
		}
		return s.confirmPlanUpgradeOrder(ctx, order, actorUserID)
	case lexOrderTypeEnterpriseContact:
		if isLexOrderStatus(order, lexAddonOrderStatusConfirmed) {
			return order, nil
		}
		return s.confirmEnterpriseContactOrder(ctx, order, actorUserID)
	default:
		return nil, fmt.Errorf("order_type is invalid")
	}
}

func (s *lexCommercialService) confirmAddonQuotaOrder(
	ctx context.Context,
	order *types.LexAddonOrder,
	actorUserID string,
) (*types.LexAddonOrder, error) {
	product, err := s.repo.GetAddonProductByCode(ctx, order.ProductCode)
	if err != nil {
		return nil, err
	}
	if product == nil || !product.IsActive {
		return nil, fmt.Errorf("addon product is inactive")
	}
	if err := applyLexOrderTransition(ctx, order, lexOrderEventConfirm); err != nil {
		return nil, err
	}
	now := s.timeNow()
	startsAt := now
	expiresAt := now.AddDate(0, 1, 0)
	actorUserID = strings.TrimSpace(actorUserID)
	if actorUserID == "" {
		actorUserID, _ = types.UserIDFromContext(ctx)
	}
	order.AmountCents = product.MonthlyPriceCents * int64(order.Quantity)
	order.StartsAt = &startsAt
	order.ExpiresAt = &expiresAt
	order.ConfirmedByUserID = actorUserID
	order.ConfirmedAt = &now
	order.UpdatedAt = now
	addons := []*types.LexTenantQuotaAddon{
		{
			TenantID:      order.TenantID,
			SourceOrderID: order.ID,
			Metric:        product.Metric,
			Amount:        product.UnitAmount * int64(order.Quantity),
			StartsAt:      startsAt,
			ExpiresAt:     &expiresAt,
			Status:        lexQuotaAddonStatusActive,
			CreatedAt:     now,
			UpdatedAt:     now,
		},
	}
	if product.Metric == lexMetricQACount {
		modelCallsAmount := addonProductModelCallsAmount(product)
		if modelCallsAmount > 0 {
			addons = append(addons, &types.LexTenantQuotaAddon{
				TenantID:      order.TenantID,
				SourceOrderID: order.ID,
				Metric:        lexMetricModelCalls,
				Amount:        modelCallsAmount * int64(order.Quantity),
				StartsAt:      startsAt,
				ExpiresAt:     &expiresAt,
				Status:        lexQuotaAddonStatusActive,
				CreatedAt:     now,
				UpdatedAt:     now,
			})
		}
	}
	audit := s.addonOrderAuditEntry(ctx, order, types.AuditActionLexAddonOrderConfirmed, now)
	if err := s.repo.ActivateAddonOrder(ctx, order, addons, audit); err != nil {
		return nil, err
	}
	return order, nil
}

func (s *lexCommercialService) confirmPlanUpgradeOrder(
	ctx context.Context,
	order *types.LexAddonOrder,
	actorUserID string,
) (*types.LexAddonOrder, error) {
	targetPlanCode := strings.ToLower(strings.TrimSpace(order.TargetPlanCode))
	if targetPlanCode == "" {
		return nil, fmt.Errorf("target_plan_code is required")
	}
	targetPlan, err := s.repo.GetPlanByCode(ctx, targetPlanCode)
	if err != nil {
		return nil, err
	}
	if targetPlan == nil || !targetPlan.IsPublic {
		return nil, fmt.Errorf("target plan is not available")
	}
	if targetPlanCode == "enterprise" {
		return nil, fmt.Errorf("enterprise orders require advisor handling")
	}
	if err := applyLexOrderTransition(ctx, order, lexOrderEventConfirm); err != nil {
		return nil, err
	}
	sub, plan, _, err := s.subscriptionPlan(ctx, order.TenantID)
	if err != nil {
		return nil, err
	}
	currentPlanCode := subscriptionPlanCode(sub, plan)
	if lexPlanRank[targetPlanCode] <= lexPlanRank[currentPlanCode] {
		return nil, fmt.Errorf("target plan must be higher than current plan")
	}
	now := s.timeNow()
	actorUserID = strings.TrimSpace(actorUserID)
	if actorUserID == "" {
		actorUserID, _ = types.UserIDFromContext(ctx)
	}
	order.AmountCents = targetPlan.MonthlyPriceCents
	order.CurrentPlanCode = currentPlanCode
	order.TargetPlanCode = targetPlanCode
	order.ConfirmedByUserID = actorUserID
	order.ConfirmedAt = &now
	order.UpdatedAt = now
	subscription := &types.LexTenantSubscription{
		TenantID:  order.TenantID,
		PlanCode:  targetPlanCode,
		Status:    "active",
		StartedAt: now,
		QuotaJSON: types.JSON(`{}`),
		Notes:     billingOrderNote(order, "套餐升级订单确认"),
		UpdatedAt: now,
	}
	audit := s.addonOrderAuditEntry(ctx, order, types.AuditActionLexPlanUpgradeConfirmed, now)
	if err := s.repo.ConfirmPlanUpgradeOrder(ctx, order, subscription, audit); err != nil {
		return nil, err
	}
	return order, nil
}

func (s *lexCommercialService) confirmEnterpriseContactOrder(
	ctx context.Context,
	order *types.LexAddonOrder,
	actorUserID string,
) (*types.LexAddonOrder, error) {
	if err := applyLexOrderTransition(ctx, order, lexOrderEventConfirm); err != nil {
		return nil, err
	}
	now := s.timeNow()
	actorUserID = strings.TrimSpace(actorUserID)
	if actorUserID == "" {
		actorUserID, _ = types.UserIDFromContext(ctx)
	}
	order.ConfirmedByUserID = actorUserID
	order.ConfirmedAt = &now
	order.UpdatedAt = now
	if strings.TrimSpace(order.TargetPlanCode) == "" {
		order.TargetPlanCode = "enterprise"
	}
	audit := s.addonOrderAuditEntry(ctx, order, types.AuditActionLexAddonOrderConfirmed, now)
	if err := s.repo.ConfirmEnterpriseContactOrder(ctx, order, audit); err != nil {
		return nil, err
	}
	return order, nil
}

func (s *lexCommercialService) CancelAddonOrder(
	ctx context.Context,
	orderID uint64,
	actorUserID string,
) (*types.LexAddonOrder, error) {
	if orderID == 0 {
		return nil, fmt.Errorf("order_id is required")
	}
	if err := requireTenantBillingManager(ctx, "cancel"); err != nil {
		return nil, err
	}
	order, err := s.repo.GetAddonOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, repository.ErrLexAddonOrderNotFound
	}
	if tenantID, ok := types.TenantIDFromContext(ctx); ok && tenantID != 0 && order.TenantID != tenantID && !types.IsSystemAdminFromContext(ctx) {
		return nil, fmt.Errorf("order does not belong to current tenant")
	}
	actorUserID = strings.TrimSpace(actorUserID)
	if actorUserID == "" {
		actorUserID, _ = types.UserIDFromContext(ctx)
	}
	if !types.IsSystemAdminFromContext(ctx) {
		creatorUserID := strings.TrimSpace(order.CreatedByUserID)
		if creatorUserID == "" || actorUserID == "" || creatorUserID != actorUserID {
			return nil, fmt.Errorf("only the order creator can cancel pending orders")
		}
	}
	if isLexOrderStatus(order, lexAddonOrderStatusCancelled) {
		return order, nil
	}
	if err := applyLexOrderTransition(ctx, order, lexOrderEventCancel); err != nil {
		return nil, err
	}
	now := s.timeNow()
	order.CancelledAt = &now
	order.UpdatedAt = now
	if actorUserID != "" {
		if strings.TrimSpace(order.Notes) != "" {
			order.Notes = strings.TrimSpace(order.Notes) + "\n"
		}
		order.Notes += "cancelled_by=" + actorUserID
	}
	audit := s.addonOrderAuditEntry(ctx, order, types.AuditActionLexAddonOrderCancelled, now)
	if err := s.repo.CancelPendingAddonOrder(ctx, order, audit); err != nil {
		return nil, err
	}
	return order, nil
}

func (s *lexCommercialService) RejectOrder(
	ctx context.Context,
	input *interfaces.LexOrderRejectInput,
	actorUserID string,
) (*types.LexAddonOrder, error) {
	if input == nil || input.OrderID == 0 {
		return nil, fmt.Errorf("order_id is required")
	}
	if err := requireSystemAdminBillingActor(ctx, "reject"); err != nil {
		return nil, err
	}
	order, err := s.repo.GetAddonOrder(ctx, input.OrderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, repository.ErrLexAddonOrderNotFound
	}
	if isLexOrderStatus(order, lexAddonOrderStatusRejected) {
		return order, nil
	}
	if strings.TrimSpace(input.Reason) == "" {
		return nil, fmt.Errorf("rejection_reason is required")
	}
	if err := applyLexOrderTransition(ctx, order, lexOrderEventReject); err != nil {
		return nil, err
	}
	now := s.timeNow()
	actorUserID = strings.TrimSpace(actorUserID)
	if actorUserID == "" {
		actorUserID, _ = types.UserIDFromContext(ctx)
	}
	order.RejectedAt = &now
	order.RejectedByUserID = actorUserID
	order.RejectionReason = strings.TrimSpace(input.Reason)
	order.UpdatedAt = now
	audit := s.addonOrderAuditEntry(ctx, order, types.AuditActionLexOrderRejected, now)
	if err := s.repo.RejectPendingAddonOrder(ctx, order, audit); err != nil {
		return nil, err
	}
	return order, nil
}

func (s *lexCommercialService) RefundOrder(
	ctx context.Context,
	input *interfaces.LexOrderRefundInput,
	actorUserID string,
) (*types.LexAddonOrder, error) {
	if input == nil || input.OrderID == 0 {
		return nil, fmt.Errorf("order_id is required")
	}
	if err := requireSystemAdminBillingActor(ctx, "refund"); err != nil {
		return nil, err
	}
	order, err := s.repo.GetAddonOrder(ctx, input.OrderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, repository.ErrLexAddonOrderNotFound
	}
	if normalizeLexOrderType(order.OrderType) != lexOrderTypeAddon {
		return nil, fmt.Errorf("only addon orders support automatic refund")
	}
	if isLexOrderStatus(order, lexAddonOrderStatusRefunded) {
		return order, nil
	}
	if strings.TrimSpace(input.Reason) == "" {
		return nil, fmt.Errorf("refund_reason is required")
	}
	if err := applyLexOrderTransition(ctx, order, lexOrderEventRefund); err != nil {
		return nil, err
	}
	now := s.timeNow()
	actorUserID = strings.TrimSpace(actorUserID)
	if actorUserID == "" {
		actorUserID, _ = types.UserIDFromContext(ctx)
	}
	refundAmount := input.RefundAmountCents
	if refundAmount <= 0 {
		refundAmount = order.AmountCents
	}
	if refundAmount != order.AmountCents {
		return nil, fmt.Errorf("当前版本仅支持全额退款记录")
	}
	if refundAmount > order.AmountCents {
		return nil, fmt.Errorf("refund_amount_cents cannot exceed order amount")
	}
	order.RefundAmountCents = refundAmount
	order.RefundReason = strings.TrimSpace(input.Reason)
	order.RefundedAt = &now
	order.RefundedByUserID = actorUserID
	order.UpdatedAt = now
	audit := s.addonOrderAuditEntry(ctx, order, types.AuditActionLexOrderRefunded, now)
	if err := s.repo.RefundAddonOrder(ctx, order, lexQuotaAddonStatusRefunded, audit); err != nil {
		return nil, err
	}
	return order, nil
}

func (s *lexCommercialService) ListTenantOverviews(
	ctx context.Context,
	q *interfaces.LexTenantOverviewQuery,
) ([]*types.LexTenantOverview, error) {
	if q == nil {
		q = &interfaces.LexTenantOverviewQuery{}
	}
	normalized := *q
	normalized.Keyword = strings.TrimSpace(normalized.Keyword)
	normalized.Plan = strings.ToLower(strings.TrimSpace(normalized.Plan))
	normalized.Status = strings.ToLower(strings.TrimSpace(normalized.Status))
	normalized.Period = normalizeUsagePeriod(normalized.Period, s.now)
	return s.repo.ListTenantOverviews(ctx, &normalized)
}

func (s *lexCommercialService) SubmitLead(ctx context.Context, input *types.LexLead) (*types.LexLead, error) {
	if input == nil {
		return nil, fmt.Errorf("lead is required")
	}
	lead := *input
	lead.Name = strings.TrimSpace(lead.Name)
	lead.Company = strings.TrimSpace(lead.Company)
	lead.Email = strings.ToLower(strings.TrimSpace(lead.Email))
	lead.Phone = strings.TrimSpace(lead.Phone)
	lead.InterestedPlan = strings.ToLower(strings.TrimSpace(lead.InterestedPlan))
	lead.DeployMode = strings.TrimSpace(lead.DeployMode)
	lead.Scenario = strings.TrimSpace(lead.Scenario)
	lead.Message = strings.TrimSpace(lead.Message)
	lead.Source = strings.TrimSpace(lead.Source)
	if lead.Source == "" {
		lead.Source = "web"
	}
	if lead.Status == "" {
		lead.Status = "new"
	}
	if lead.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if lead.Company == "" {
		return nil, fmt.Errorf("company is required")
	}
	if !emailPattern.MatchString(lead.Email) {
		return nil, fmt.Errorf("valid email is required")
	}
	if err := s.repo.CreateLead(ctx, &lead); err != nil {
		return nil, err
	}
	s.logLeadSubmitted(ctx, &lead)
	return &lead, nil
}

func (s *lexCommercialService) SubmitPlanUpgradeRequest(
	ctx context.Context,
	input *interfaces.LexPlanUpgradeRequestInput,
) (*types.LexLead, error) {
	if input == nil {
		return nil, fmt.Errorf("upgrade request is required")
	}
	tenantID, err := resolveLexTenantID(ctx, input.TenantID)
	if err != nil {
		return nil, err
	}
	targetPlanCode := strings.ToLower(strings.TrimSpace(input.TargetPlanCode))
	if targetPlanCode == "" {
		return nil, fmt.Errorf("target_plan_code is required")
	}
	targetPlan, err := s.repo.GetPlanByCode(ctx, targetPlanCode)
	if err != nil {
		return nil, err
	}
	if targetPlan == nil || !targetPlan.IsPublic {
		return nil, fmt.Errorf("target plan is not available")
	}
	if targetPlanCode == "lite" {
		return nil, fmt.Errorf("lite is the base plan")
	}
	sub, plan, _, err := s.subscriptionPlan(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	currentPlanCode := subscriptionPlanCode(sub, plan)
	if currentPlanCode == "" {
		currentPlanCode = defaultLexPlanCode
	}
	if lexPlanRank[targetPlanCode] <= lexPlanRank[currentPlanCode] {
		return nil, fmt.Errorf("target plan must be higher than current plan")
	}
	if targetPlanCode == "enterprise" {
		request := *input
		request.CurrentPlanCode = currentPlanCode
		return s.submitPlanUpgradeLead(ctx, tenantID, targetPlanCode, &request)
	}
	if _, ok := map[string]struct{}{"standard": {}, "pro": {}}[targetPlanCode]; !ok {
		return nil, fmt.Errorf("target plan is not available for self-service upgrade")
	}
	request := *input
	request.CurrentPlanCode = currentPlanCode
	return s.submitPlanUpgradeLead(ctx, tenantID, targetPlanCode, &request)
}

func (s *lexCommercialService) submitPlanUpgradeLead(
	ctx context.Context,
	tenantID uint64,
	targetPlanCode string,
	input *interfaces.LexPlanUpgradeRequestInput,
) (*types.LexLead, error) {
	user, _ := ctx.Value(types.UserContextKey).(*types.User)
	tenant, _ := types.TenantInfoFromContext(ctx)
	userID, _ := types.UserIDFromContext(ctx)
	name := strings.TrimSpace(userID)
	email := fmt.Sprintf("tenant-%d@upgrade.local", tenantID)
	if user != nil {
		if strings.TrimSpace(user.Username) != "" {
			name = strings.TrimSpace(user.Username)
		}
		if strings.TrimSpace(user.Email) != "" {
			email = strings.ToLower(strings.TrimSpace(user.Email))
		}
	}
	if name == "" {
		name = fmt.Sprintf("租户 %d", tenantID)
	}
	company := fmt.Sprintf("租户 %d", tenantID)
	if tenant != nil && strings.TrimSpace(tenant.Name) != "" {
		company = strings.TrimSpace(tenant.Name)
	}
	currentPlanCode := strings.ToLower(strings.TrimSpace(input.CurrentPlanCode))
	if currentPlanCode == "" {
		currentPlanCode = defaultLexPlanCode
	}
	noteParts := []string{
		"租户后台提交套餐升级申请",
		"tenant_id=" + strconv.FormatUint(tenantID, 10),
		"current_plan=" + currentPlanCode,
		"target_plan=" + targetPlanCode,
	}
	if userID != "" {
		noteParts = append(noteParts, "request_user_id="+userID)
	}
	if notes := strings.TrimSpace(input.Notes); notes != "" {
		noteParts = append(noteParts, "notes="+notes)
	}
	lead := &types.LexLead{
		Name:           name,
		Company:        company,
		Email:          email,
		InterestedPlan: targetPlanCode,
		DeployMode:     "saas",
		Scenario:       "tenant_plan_upgrade",
		Message:        strings.Join(noteParts, "\n"),
		Source:         "tenant_billing",
		Status:         "new",
	}
	if userID != "" {
		lead.OwnerUserID = userID
	}
	return s.SubmitLead(ctx, lead)
}

func (s *lexCommercialService) ListLeads(ctx context.Context, q *interfaces.LexLeadQuery) ([]*types.LexLead, error) {
	return s.repo.ListLeads(ctx, q)
}

func (s *lexCommercialService) ExportLeads(ctx context.Context, q *interfaces.LexLeadQuery) ([]*types.LexLead, error) {
	return s.repo.ExportLeads(ctx, q)
}

func (s *lexCommercialService) UpdateLead(ctx context.Context, leadID uint64, patch *interfaces.LexLeadUpdate) (*types.LexLead, error) {
	if leadID == 0 {
		return nil, fmt.Errorf("lead_id is required")
	}
	if patch == nil {
		patch = &interfaces.LexLeadUpdate{}
	}
	patch.Status = strings.TrimSpace(patch.Status)
	patch.OwnerUserID = strings.TrimSpace(patch.OwnerUserID)
	patch.Notes = strings.TrimSpace(patch.Notes)
	return s.repo.UpdateLead(ctx, leadID, patch)
}

func (s *lexCommercialService) GetTenantSubscription(ctx context.Context, tenantID uint64) (*types.LexTenantSubscription, error) {
	if tenantID == 0 {
		return nil, fmt.Errorf("tenant_id is required")
	}
	sub, err := s.repo.GetTenantSubscription(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return sub, nil
}

func (s *lexCommercialService) UpdateTenantSubscription(
	ctx context.Context,
	tenantID uint64,
	patch *interfaces.LexSubscriptionUpdate,
) (*types.LexTenantSubscription, error) {
	if tenantID == 0 {
		return nil, fmt.Errorf("tenant_id is required")
	}
	if patch == nil {
		return nil, fmt.Errorf("subscription update is required")
	}
	planCode := strings.ToLower(strings.TrimSpace(patch.PlanCode))
	if planCode == "" {
		return nil, fmt.Errorf("plan_code is required")
	}
	if _, err := s.repo.GetPlanByCode(ctx, planCode); err != nil {
		return nil, err
	}
	status := strings.ToLower(strings.TrimSpace(patch.Status))
	if status == "" {
		status = "active"
	}
	now := s.timeNow()
	sub := &types.LexTenantSubscription{
		TenantID:  tenantID,
		PlanCode:  planCode,
		Status:    status,
		StartedAt: now,
		ExpiresAt: patch.ExpiresAt,
		QuotaJSON: patch.QuotaJSON,
		Notes:     strings.TrimSpace(patch.Notes),
		UpdatedAt: now,
	}
	if err := s.repo.UpsertTenantSubscription(ctx, sub); err != nil {
		return nil, err
	}
	updated, err := s.repo.GetTenantSubscription(ctx, tenantID)
	if err != nil {
		if sub.ID != 0 {
			updated = sub
		} else {
			return nil, err
		}
	}
	s.logPlanChanged(ctx, updated)
	return updated, nil
}

func (s *lexCommercialService) ListUsageCounters(ctx context.Context, tenantID uint64, period string) ([]*types.LexUsageCounter, error) {
	if tenantID == 0 {
		return nil, fmt.Errorf("tenant_id is required")
	}
	period = normalizeUsagePeriod(period, s.now)
	return s.repo.ListUsageCounters(ctx, tenantID, period)
}

func (s *lexCommercialService) ListCommercialAudit(
	ctx context.Context,
	q *interfaces.LexAuditQuery,
) ([]*types.AuditLog, error) {
	if q == nil {
		q = &interfaces.LexAuditQuery{}
	}
	normalized := *q
	normalized.ActorUserID = strings.TrimSpace(normalized.ActorUserID)
	normalized.KnowledgeBaseID = strings.TrimSpace(normalized.KnowledgeBaseID)
	normalized.TargetType = strings.TrimSpace(normalized.TargetType)
	normalized.TargetID = strings.TrimSpace(normalized.TargetID)
	return s.repo.ListCommercialAudit(ctx, &normalized)
}

func (s *lexCommercialService) GetOpsDashboard(
	ctx context.Context,
	q *interfaces.LexOpsDashboardQuery,
) (*types.LexOpsDashboard, error) {
	if q == nil {
		q = &interfaces.LexOpsDashboardQuery{}
	}
	normalized := *q
	normalized.Period = normalizeUsagePeriod(normalized.Period, s.now)
	start, end, err := usagePeriodBounds(normalized.Period)
	if err != nil {
		return nil, err
	}
	dashboard, err := s.repo.GetOpsDashboard(ctx, &normalized, start, end)
	if err != nil {
		return nil, err
	}
	if dashboard != nil {
		dashboard.Period = normalized.Period
		dashboard.StartedAt = start
		dashboard.EndedAt = end
		dashboard.GeneratedAt = s.timeNow()
	}
	return dashboard, nil
}

func (s *lexCommercialService) ListAgentTemplates(ctx context.Context) ([]types.LexAgentTemplate, error) {
	return lexAgentTemplates(), nil
}

func (s *lexCommercialService) EnableAgentTemplate(
	ctx context.Context,
	input *interfaces.LexAgentTemplateEnableRequest,
) (*types.LexAgentTemplateEnablement, error) {
	if input == nil {
		return nil, fmt.Errorf("template enable request is required")
	}
	tenantID := input.TenantID
	if tenantID == 0 {
		if ctxTenantID, ok := types.TenantIDFromContext(ctx); ok {
			tenantID = ctxTenantID
		}
	}
	if tenantID == 0 {
		return nil, fmt.Errorf("tenant_id is required")
	}
	code := strings.ToLower(strings.TrimSpace(input.TemplateCode))
	template, ok := lexAgentTemplateByCode(code)
	if !ok {
		return nil, fmt.Errorf("template_code is invalid")
	}
	actor, _ := types.UserIDFromContext(ctx)
	now := s.timeNow()
	enablement := &types.LexAgentTemplateEnablement{
		TenantID:        tenantID,
		TemplateCode:    template.Code,
		KnowledgeBaseID: strings.TrimSpace(input.KnowledgeBaseID),
		AgentID:         strings.TrimSpace(input.AgentID),
		EnabledByUserID: actor,
		Status:          "enabled",
		Config:          input.Config,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if len(enablement.Config) == 0 {
		enablement.Config = types.JSON(`{}`)
	}
	if enablement.AgentID == "" {
		agentID, err := s.ensureAgentForTemplate(ctx, tenantID, template, enablement.KnowledgeBaseID)
		if err != nil {
			return nil, err
		}
		enablement.AgentID = agentID
	}
	if err := s.repo.UpsertAgentTemplateEnablement(ctx, enablement); err != nil {
		return nil, err
	}
	s.logAgentTemplateEnabled(ctx, enablement)
	return enablement, nil
}

func (s *lexCommercialService) ensureAgentForTemplate(
	ctx context.Context,
	tenantID uint64,
	template types.LexAgentTemplate,
	knowledgeBaseID string,
) (string, error) {
	if s.agentRepo == nil {
		return "", nil
	}
	existingAgentID, err := s.existingTemplateAgentID(ctx, tenantID, template.Code, knowledgeBaseID)
	if err != nil {
		return "", err
	}
	if existingAgentID != "" {
		return existingAgentID, nil
	}
	if err := s.checkAgentQuotaForTemplate(ctx, tenantID); err != nil {
		return "", err
	}
	agent, err := s.createAgentFromTemplate(ctx, tenantID, template, knowledgeBaseID)
	if err != nil {
		return "", err
	}
	return agent.ID, nil
}

func (s *lexCommercialService) existingTemplateAgentID(
	ctx context.Context,
	tenantID uint64,
	templateCode string,
	knowledgeBaseID string,
) (string, error) {
	rows, err := s.repo.ListAgentTemplateEnablements(ctx, tenantID)
	if err != nil {
		return "", err
	}
	knowledgeBaseID = strings.TrimSpace(knowledgeBaseID)
	for _, row := range rows {
		if row == nil {
			continue
		}
		if row.TemplateCode != templateCode || strings.TrimSpace(row.AgentID) == "" {
			continue
		}
		if strings.TrimSpace(row.KnowledgeBaseID) == knowledgeBaseID {
			return strings.TrimSpace(row.AgentID), nil
		}
	}
	return "", nil
}

func (s *lexCommercialService) checkAgentQuotaForTemplate(ctx context.Context, tenantID uint64) error {
	if s.agentRepo == nil {
		return nil
	}
	agents, err := s.agentRepo.ListAgentsByTenantID(ctx, tenantID)
	if err != nil {
		return err
	}
	var count int64
	for _, agent := range agents {
		if agent == nil || agent.IsBuiltin || types.IsBuiltinAgentID(agent.ID) {
			continue
		}
		count++
	}
	return s.CheckAgentQuota(ctx, tenantID, count)
}

func (s *lexCommercialService) createAgentFromTemplate(
	ctx context.Context,
	tenantID uint64,
	template types.LexAgentTemplate,
	knowledgeBaseID string,
) (*types.CustomAgent, error) {
	now := s.timeNow()
	createdBy, _ := types.UserIDFromContext(ctx)
	if types.IsSyntheticUserID(createdBy) {
		createdBy = ""
	}
	kbSelectionMode := "none"
	var knowledgeBases []string
	if knowledgeBaseID != "" {
		kbSelectionMode = "selected"
		knowledgeBases = []string{knowledgeBaseID}
	}
	agent := &types.CustomAgent{
		ID:               uuid.New().String(),
		Name:             template.Name,
		Description:      template.Description,
		Avatar:           template.Icon,
		TenantID:         tenantID,
		CreatedBy:        createdBy,
		RunnableByViewer: true,
		Config: types.CustomAgentConfig{
			AgentMode:        types.AgentModeQuickAnswer,
			SystemPrompt:     template.DefaultPrompt,
			KBSelectionMode:  kbSelectionMode,
			KnowledgeBases:   knowledgeBases,
			MultiTurnEnabled: true,
			SuggestedPrompts: append([]string(nil), template.AcceptanceQuestions...),
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	applyPlatformManagedAgentConfig(&agent.Config)
	agent.EnsureDefaults()
	if err := s.agentRepo.CreateAgent(ctx, agent); err != nil {
		return nil, err
	}
	return agent, nil
}

func (s *lexCommercialService) ListAgentTemplateEnablements(
	ctx context.Context,
	tenantID uint64,
) ([]*types.LexAgentTemplateEnablement, error) {
	if tenantID == 0 {
		if ctxTenantID, ok := types.TenantIDFromContext(ctx); ok {
			tenantID = ctxTenantID
		}
	}
	if tenantID == 0 {
		return nil, fmt.Errorf("tenant_id is required")
	}
	return s.repo.ListAgentTemplateEnablements(ctx, tenantID)
}

func (s *lexCommercialService) UpsertPermissionDepartment(
	ctx context.Context,
	input *interfaces.LexPermissionDepartmentInput,
) (*types.LexPermissionDepartment, error) {
	if input == nil {
		return nil, fmt.Errorf("permission department is required")
	}
	tenantID, err := resolveLexTenantID(ctx, input.TenantID)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	now := s.timeNow()
	department := &types.LexPermissionDepartment{
		ID:         input.ID,
		TenantID:   tenantID,
		ParentID:   input.ParentID,
		Name:       name,
		ExternalID: strings.TrimSpace(input.ExternalID),
		UpdatedAt:  now,
	}
	if department.ID == 0 {
		department.CreatedAt = now
	}
	if err := s.repo.UpsertPermissionDepartment(ctx, department); err != nil {
		return nil, err
	}
	s.logPermissionChanged(ctx, tenantID, "lex_permission_department", fmt.Sprintf("%d", department.ID), map[string]any{
		"name":        department.Name,
		"parent_id":   department.ParentID,
		"external_id": department.ExternalID,
	})
	return department, nil
}

func (s *lexCommercialService) ListPermissionDepartments(
	ctx context.Context,
	tenantID uint64,
) ([]*types.LexPermissionDepartment, error) {
	resolvedTenantID, err := resolveLexTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return s.repo.ListPermissionDepartments(ctx, resolvedTenantID)
}

func (s *lexCommercialService) UpsertPermissionProject(
	ctx context.Context,
	input *interfaces.LexPermissionProjectInput,
) (*types.LexPermissionProject, error) {
	if input == nil {
		return nil, fmt.Errorf("permission project is required")
	}
	tenantID, err := resolveLexTenantID(ctx, input.TenantID)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	now := s.timeNow()
	project := &types.LexPermissionProject{
		ID:          input.ID,
		TenantID:    tenantID,
		Name:        name,
		Description: strings.TrimSpace(input.Description),
		UpdatedAt:   now,
	}
	if project.ID == 0 {
		project.CreatedAt = now
	}
	if err := s.repo.UpsertPermissionProject(ctx, project); err != nil {
		return nil, err
	}
	s.logPermissionChanged(ctx, tenantID, "lex_permission_project", fmt.Sprintf("%d", project.ID), map[string]any{
		"name": project.Name,
	})
	return project, nil
}

func (s *lexCommercialService) ListPermissionProjects(
	ctx context.Context,
	tenantID uint64,
) ([]*types.LexPermissionProject, error) {
	resolvedTenantID, err := resolveLexTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return s.repo.ListPermissionProjects(ctx, resolvedTenantID)
}

func (s *lexCommercialService) UpsertPermissionSubjectMembership(
	ctx context.Context,
	input *interfaces.LexPermissionSubjectMembershipInput,
) (*types.LexPermissionSubjectMembership, error) {
	if input == nil {
		return nil, fmt.Errorf("permission subject membership is required")
	}
	tenantID, err := resolveLexTenantID(ctx, input.TenantID)
	if err != nil {
		return nil, err
	}
	userID := strings.TrimSpace(input.UserID)
	subjectType := normalizePermissionSubjectType(input.SubjectType)
	subjectID := strings.TrimSpace(input.SubjectID)
	if userID == "" || subjectType == "" || subjectID == "" {
		return nil, fmt.Errorf("user, subject and tenant are required")
	}
	now := s.timeNow()
	membership := &types.LexPermissionSubjectMembership{
		ID:          input.ID,
		TenantID:    tenantID,
		UserID:      userID,
		SubjectType: subjectType,
		SubjectID:   subjectID,
		UpdatedAt:   now,
	}
	if membership.ID == 0 {
		membership.CreatedAt = now
	}
	if err := s.repo.UpsertPermissionSubjectMembership(ctx, membership); err != nil {
		return nil, err
	}
	s.logPermissionChanged(ctx, tenantID, "lex_permission_subject_membership", userID, map[string]any{
		"user_id":      userID,
		"subject_type": subjectType,
		"subject_id":   subjectID,
	})
	return membership, nil
}

func (s *lexCommercialService) ListPermissionSubjectMemberships(
	ctx context.Context,
	tenantID uint64,
	userID string,
) ([]*types.LexPermissionSubjectMembership, error) {
	resolvedTenantID, err := resolveLexTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	return s.repo.ListPermissionSubjectMemberships(ctx, resolvedTenantID, userID)
}

func (s *lexCommercialService) UpsertPermissionPolicy(
	ctx context.Context,
	input *interfaces.LexPermissionPolicyInput,
) (*types.LexPermissionPolicy, error) {
	if input == nil {
		return nil, fmt.Errorf("permission policy is required")
	}
	tenantID, err := resolveLexTenantID(ctx, input.TenantID)
	if err != nil {
		return nil, err
	}
	subjectType := normalizePermissionSubjectType(input.SubjectType)
	subjectID := strings.TrimSpace(input.SubjectID)
	resourceType := strings.ToLower(strings.TrimSpace(input.ResourceType))
	resourceID := strings.TrimSpace(input.ResourceID)
	permission := strings.ToLower(strings.TrimSpace(input.Permission))
	effect := normalizePermissionEffect(input.Effect)
	if subjectType == "" || subjectID == "" || resourceType == "" || resourceID == "" || permission == "" {
		return nil, fmt.Errorf("subject, resource and permission are required")
	}
	now := s.timeNow()
	policy := &types.LexPermissionPolicy{
		ID:              input.ID,
		TenantID:        tenantID,
		SubjectType:     subjectType,
		SubjectID:       subjectID,
		ResourceType:    resourceType,
		ResourceID:      resourceID,
		Permission:      permission,
		Effect:          effect,
		InheritFromType: strings.ToLower(strings.TrimSpace(input.InheritFromType)),
		InheritFromID:   strings.TrimSpace(input.InheritFromID),
		UpdatedAt:       now,
	}
	if actor, ok := types.UserIDFromContext(ctx); ok {
		policy.CreatedByUserID = actor
	}
	if policy.ID == 0 {
		policy.CreatedAt = now
	}
	if err := s.repo.UpsertPermissionPolicy(ctx, policy); err != nil {
		return nil, err
	}
	s.logPermissionChanged(ctx, tenantID, "lex_permission_policy", fmt.Sprintf("%d", policy.ID), map[string]any{
		"subject_type":  policy.SubjectType,
		"subject_id":    policy.SubjectID,
		"resource_type": policy.ResourceType,
		"resource_id":   policy.ResourceID,
		"permission":    policy.Permission,
		"effect":        policy.Effect,
	})
	return policy, nil
}

func (s *lexCommercialService) ListPermissionPolicies(
	ctx context.Context,
	tenantID uint64,
) ([]*types.LexPermissionPolicy, error) {
	resolvedTenantID, err := resolveLexTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return s.repo.ListPermissionPolicies(ctx, resolvedTenantID)
}

func (s *lexCommercialService) EvaluatePermissionPolicy(
	ctx context.Context,
	input *interfaces.LexPermissionPolicyEvaluationInput,
) (interfaces.LexPermissionDecision, error) {
	if input == nil {
		return interfaces.LexPermissionDecisionNone, nil
	}
	tenantID, err := resolveLexTenantID(ctx, input.TenantID)
	if err != nil {
		return interfaces.LexPermissionDecisionNone, err
	}
	resourceType := strings.ToLower(strings.TrimSpace(input.ResourceType))
	resourceID := strings.TrimSpace(input.ResourceID)
	permission := normalizeLexPermission(input.Permission)
	if resourceType == "" || resourceID == "" || permission == "" {
		return interfaces.LexPermissionDecisionNone, nil
	}
	enriched := *input
	if err := s.resolvePermissionSubjectMemberships(ctx, tenantID, &enriched); err != nil {
		return interfaces.LexPermissionDecisionNone, err
	}

	policies, err := s.repo.ListPermissionPoliciesForResource(ctx, tenantID, resourceType, resourceID)
	if err != nil {
		return interfaces.LexPermissionDecisionNone, err
	}
	decision := interfaces.LexPermissionDecisionNone
	for _, policy := range policies {
		if policy == nil || !lexPolicyMatchesResource(policy, resourceType, resourceID) {
			continue
		}
		effect := normalizePermissionEffect(policy.Effect)
		if !lexPolicyPermissionMatchesRequest(policy.Permission, permission, effect) {
			continue
		}
		if !lexPolicySubjectMatches(policy, &enriched) {
			continue
		}
		if effect == "deny" {
			return interfaces.LexPermissionDecisionDeny, nil
		}
		decision = interfaces.LexPermissionDecisionAllow
	}
	return decision, nil
}

func (s *lexCommercialService) SubmitAnswerFeedback(
	ctx context.Context,
	input *interfaces.LexAnswerFeedbackInput,
) (*types.LexAnswerFeedback, error) {
	if input == nil {
		return nil, fmt.Errorf("feedback is required")
	}
	tenantID, ok := types.TenantIDFromContext(ctx)
	if !ok || tenantID == 0 {
		return nil, fmt.Errorf("tenant_id is required")
	}
	userID, _ := types.UserIDFromContext(ctx)
	feedback := &types.LexAnswerFeedback{
		TenantID:           tenantID,
		SessionID:          strings.TrimSpace(input.SessionID),
		UserMessageID:      strings.TrimSpace(input.UserMessageID),
		AssistantMessageID: strings.TrimSpace(input.AssistantMessageID),
		UserID:             strings.TrimSpace(userID),
		Rating:             normalizeFeedbackRating(input.Rating),
		Reason:             truncateRunes(strings.TrimSpace(input.Reason), 64),
		Comment:            truncateRunes(strings.TrimSpace(input.Comment), 1000),
		CreatedAt:          s.timeNow(),
		UpdatedAt:          s.timeNow(),
	}
	if feedback.SessionID == "" {
		return nil, fmt.Errorf("session_id is required")
	}
	if feedback.AssistantMessageID == "" {
		return nil, fmt.Errorf("assistant_message_id is required")
	}
	if feedback.Rating == "" {
		return nil, fmt.Errorf("rating must be helpful or unhelpful")
	}
	msg, err := s.repo.GetAssistantMessageForFeedback(
		ctx,
		tenantID,
		feedback.UserID,
		feedback.SessionID,
		feedback.AssistantMessageID,
	)
	if err != nil {
		return nil, err
	}
	if msg != nil {
		feedback.IsFallback = msg.IsFallback
	}
	if err := s.repo.CreateAnswerFeedback(ctx, feedback); err != nil {
		return nil, err
	}
	s.logAnswerFeedbackSubmitted(ctx, feedback)
	return feedback, nil
}

func (s *lexCommercialService) ListAnswerFeedback(
	ctx context.Context,
	q *interfaces.LexAnswerFeedbackQuery,
) ([]*types.LexAnswerFeedback, error) {
	if q == nil {
		q = &interfaces.LexAnswerFeedbackQuery{}
	}
	normalized := *q
	normalized.SessionID = strings.TrimSpace(normalized.SessionID)
	normalized.UserID = strings.TrimSpace(normalized.UserID)
	normalized.Rating = normalizeFeedbackRating(normalized.Rating)
	return s.repo.ListAnswerFeedback(ctx, &normalized)
}

func (s *lexCommercialService) RecalculateUsage(ctx context.Context, tenantID uint64, period string) ([]*types.LexUsageCounter, error) {
	if tenantID == 0 {
		return nil, fmt.Errorf("tenant_id is required")
	}
	period = normalizeUsagePeriod(period, s.timeNow)
	start, end, err := usagePeriodBounds(period)
	if err != nil {
		return nil, err
	}
	sub, err := s.repo.GetTenantSubscription(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	plan, err := s.repo.GetPlanByCode(ctx, sub.PlanCode)
	if err != nil {
		return nil, err
	}
	limits, err := s.effectiveLimits(ctx, tenantID, plan, sub)
	if err != nil {
		return nil, err
	}
	return s.repo.RecalculateUsageCounters(ctx, tenantID, period, start, end, limits)
}

func (s *lexCommercialService) CheckUserQuota(ctx context.Context, tenantID uint64, nextUsers int64) error {
	if tenantID == 0 {
		return fmt.Errorf("tenant_id is required")
	}
	if nextUsers <= 0 {
		nextUsers = 1
	}
	sub, plan, err := s.effectiveSubscriptionPlan(ctx, tenantID)
	if err != nil {
		return err
	}
	if err := s.ensureSubscriptionUsable(sub, plan); err != nil {
		return err
	}
	limits, err := s.effectiveLimits(ctx, tenantID, plan, sub)
	if err != nil {
		return err
	}
	limit := limits[lexMetricUsers]
	if limit <= 0 || nextUsers <= limit {
		return nil
	}
	return apperrors.NewTooManyRequestsError("用户数量已达到当前套餐上限")
}

func (s *lexCommercialService) CheckKnowledgeBaseQuota(ctx context.Context, tenantID uint64, currentCount int64) error {
	if tenantID == 0 {
		return fmt.Errorf("tenant_id is required")
	}
	sub, plan, err := s.effectiveSubscriptionPlan(ctx, tenantID)
	if err != nil {
		return err
	}
	if err := s.ensureSubscriptionUsable(sub, plan); err != nil {
		return err
	}
	limits, err := s.effectiveLimits(ctx, tenantID, plan, sub)
	if err != nil {
		return err
	}
	limit := limits[lexMetricKnowledgeSpaces]
	if limit <= 0 || currentCount < limit {
		return nil
	}
	return apperrors.NewTooManyRequestsError("知识空间数量已达到当前套餐上限")
}

func (s *lexCommercialService) CheckQAQuota(ctx context.Context, tenantID uint64) error {
	if tenantID == 0 {
		return fmt.Errorf("tenant_id is required")
	}
	sub, plan, err := s.effectiveSubscriptionPlan(ctx, tenantID)
	if err != nil {
		return err
	}
	if err := s.ensureSubscriptionUsable(sub, plan); err != nil {
		return err
	}
	limits, err := s.effectiveLimits(ctx, tenantID, plan, sub)
	if err != nil {
		return err
	}
	limit := limits[lexMetricQACount]
	if limit <= 0 {
		return nil
	}
	counters, err := s.currentUsageCounters(ctx, tenantID, limits)
	if err != nil {
		return err
	}
	for _, counter := range counters {
		if counter != nil && counter.Metric == lexMetricQACount && counter.Used >= limit {
			return apperrors.NewTooManyRequestsError("问答次数已达到当前套餐上限")
		}
	}
	return nil
}

func (s *lexCommercialService) CheckModelCallQuota(ctx context.Context, tenantID uint64) error {
	if tenantID == 0 {
		return fmt.Errorf("tenant_id is required")
	}
	sub, plan, err := s.effectiveSubscriptionPlan(ctx, tenantID)
	if err != nil {
		return err
	}
	if err := s.ensureSubscriptionUsable(sub, plan); err != nil {
		return err
	}
	limits, err := s.effectiveLimits(ctx, tenantID, plan, sub)
	if err != nil {
		return err
	}
	limit := limits[lexMetricModelCalls]
	if limit <= 0 {
		return nil
	}
	counters, err := s.currentUsageCounters(ctx, tenantID, limits)
	if err != nil {
		return err
	}
	for _, counter := range counters {
		if counter != nil && counter.Metric == lexMetricModelCalls && counter.Used >= limit {
			return apperrors.NewTooManyRequestsError("模型调用次数已达到当前套餐上限")
		}
	}
	return nil
}

func (s *lexCommercialService) CheckDocumentQuota(ctx context.Context, tenantID uint64) error {
	if tenantID == 0 {
		return fmt.Errorf("tenant_id is required")
	}
	sub, plan, err := s.effectiveSubscriptionPlan(ctx, tenantID)
	if err != nil {
		return err
	}
	if err := s.ensureSubscriptionUsable(sub, plan); err != nil {
		return err
	}
	limits, err := s.effectiveLimits(ctx, tenantID, plan, sub)
	if err != nil {
		return err
	}
	limit := limits[lexMetricDocumentsCount]
	if limit <= 0 {
		return nil
	}
	counters, err := s.currentUsageCounters(ctx, tenantID, limits)
	if err != nil {
		return err
	}
	for _, counter := range counters {
		if counter != nil && counter.Metric == lexMetricDocumentsCount && counter.Used >= limit {
			return apperrors.NewTooManyRequestsError("月文档解析数量已达到当前套餐上限")
		}
	}
	return nil
}

func (s *lexCommercialService) CheckAgentQuota(ctx context.Context, tenantID uint64, currentCount int64) error {
	if tenantID == 0 {
		return fmt.Errorf("tenant_id is required")
	}
	sub, plan, err := s.effectiveSubscriptionPlan(ctx, tenantID)
	if err != nil {
		return err
	}
	if err := s.ensureSubscriptionUsable(sub, plan); err != nil {
		return err
	}
	limit := effectiveAgentLimit(plan, sub)
	if limit <= 0 || currentCount < limit {
		return nil
	}
	return apperrors.NewTooManyRequestsError("智能体数量已达到当前套餐上限")
}

func (s *lexCommercialService) RequireEnterpriseSharing(ctx context.Context, tenantID uint64) error {
	if tenantID == 0 {
		return fmt.Errorf("tenant_id is required")
	}
	sub, plan, ok, err := s.subscriptionPlan(ctx, tenantID)
	if err != nil {
		return err
	}
	if !ok {
		return apperrors.NewForbiddenError("共享空间仅企业版可用")
	}
	if err := s.ensureSubscriptionUsable(sub, plan); err != nil {
		return err
	}
	if plan != nil && strings.EqualFold(plan.Code, "enterprise") {
		return nil
	}
	return apperrors.NewForbiddenError("共享空间仅企业版可用")
}

func (s *lexCommercialService) CheckStorageQuota(ctx context.Context, tenantID uint64, additionalBytes int64) error {
	if tenantID == 0 {
		return fmt.Errorf("tenant_id is required")
	}
	if additionalBytes < 0 {
		additionalBytes = 0
	}
	sub, plan, err := s.effectiveSubscriptionPlan(ctx, tenantID)
	if err != nil {
		return err
	}
	if err := s.ensureSubscriptionUsable(sub, plan); err != nil {
		return err
	}
	limits, err := s.effectiveLimits(ctx, tenantID, plan, sub)
	if err != nil {
		return err
	}
	limit := limits[lexMetricStorageBytes]
	if limit <= 0 {
		return nil
	}
	counters, err := s.currentUsageCounters(ctx, tenantID, limits)
	if err != nil {
		return err
	}
	for _, counter := range counters {
		if counter != nil && counter.Metric == lexMetricStorageBytes && counter.Used+additionalBytes > limit {
			return apperrors.NewTooManyRequestsError("文档容量将超过当前套餐上限")
		}
	}
	return nil
}

func (s *lexCommercialService) effectiveSubscriptionPlan(
	ctx context.Context,
	tenantID uint64,
) (*types.LexTenantSubscription, *types.LexPlan, error) {
	sub, plan, ok, err := s.subscriptionPlan(ctx, tenantID)
	if err != nil {
		return nil, nil, err
	}
	if ok {
		return sub, plan, nil
	}
	plan, err = s.repo.GetPlanByCode(ctx, defaultLexPlanCode)
	if err != nil {
		return nil, nil, err
	}
	return &types.LexTenantSubscription{
		TenantID: tenantID,
		PlanCode: defaultLexPlanCode,
		Status:   "trialing",
	}, plan, nil
}

func (s *lexCommercialService) subscriptionPlan(
	ctx context.Context,
	tenantID uint64,
) (*types.LexTenantSubscription, *types.LexPlan, bool, error) {
	sub, err := s.repo.GetTenantSubscription(ctx, tenantID)
	if err != nil {
		if errors.Is(err, repository.ErrLexTenantSubscriptionNotFound) {
			return nil, nil, false, nil
		}
		return nil, nil, false, err
	}
	if sub == nil {
		return nil, nil, false, nil
	}
	plan, err := s.repo.GetPlanByCode(ctx, sub.PlanCode)
	if err != nil {
		if errors.Is(err, repository.ErrLexPlanNotFound) {
			return sub, nil, false, nil
		}
		return sub, nil, false, err
	}
	return sub, plan, true, nil
}

func (s *lexCommercialService) logLeadSubmitted(ctx context.Context, lead *types.LexLead) {
	if s.audit == nil || lead == nil {
		return
	}
	details, _ := json.Marshal(map[string]any{
		"company":         lead.Company,
		"email":           lead.Email,
		"interested_plan": lead.InterestedPlan,
		"deploy_mode":     lead.DeployMode,
		"source":          lead.Source,
	})
	_ = s.audit.Log(ctx, &types.AuditLog{
		TenantID:   0,
		Action:     types.AuditActionLexLeadSubmitted,
		TargetType: "lex_lead",
		TargetID:   fmt.Sprintf("%d", lead.ID),
		Outcome:    types.AuditOutcomeSuccess,
		Details:    types.JSON(details),
		CreatedAt:  s.timeNow(),
	})
}

func (s *lexCommercialService) logPlanChanged(ctx context.Context, sub *types.LexTenantSubscription) {
	if s.audit == nil || sub == nil {
		return
	}
	actor, _ := types.UserIDFromContext(ctx)
	details, _ := json.Marshal(map[string]any{
		"plan_code":  sub.PlanCode,
		"status":     sub.Status,
		"expires_at": sub.ExpiresAt,
	})
	_ = s.audit.Log(ctx, &types.AuditLog{
		TenantID:    sub.TenantID,
		ActorUserID: actor,
		Action:      types.AuditActionLexPlanChanged,
		TargetType:  "lex_tenant_subscription",
		TargetID:    fmt.Sprintf("%d", sub.ID),
		Outcome:     types.AuditOutcomeSuccess,
		Details:     types.JSON(details),
		CreatedAt:   s.timeNow(),
	})
}

func (s *lexCommercialService) logAddonOrder(
	ctx context.Context,
	order *types.LexAddonOrder,
	action types.AuditAction,
) {
	if s.audit == nil || order == nil {
		return
	}
	_ = s.audit.Log(ctx, s.addonOrderAuditEntry(ctx, order, action, s.timeNow()))
}

func (s *lexCommercialService) addonOrderAuditEntry(
	ctx context.Context,
	order *types.LexAddonOrder,
	action types.AuditAction,
	createdAt time.Time,
) *types.AuditLog {
	if order == nil {
		return nil
	}
	actor, _ := types.UserIDFromContext(ctx)
	if actor == "" && strings.TrimSpace(order.ConfirmedByUserID) != "" {
		actor = strings.TrimSpace(order.ConfirmedByUserID)
	}
	if actor == "" && strings.TrimSpace(order.RejectedByUserID) != "" {
		actor = strings.TrimSpace(order.RejectedByUserID)
	}
	if actor == "" && strings.TrimSpace(order.RefundedByUserID) != "" {
		actor = strings.TrimSpace(order.RefundedByUserID)
	}
	details, _ := json.Marshal(map[string]any{
		"order_type":          normalizeLexOrderType(order.OrderType),
		"product_code":        order.ProductCode,
		"quantity":            order.Quantity,
		"status":              order.Status,
		"amount_cents":        order.AmountCents,
		"current_plan_code":   order.CurrentPlanCode,
		"target_plan_code":    order.TargetPlanCode,
		"refund_amount_cents": order.RefundAmountCents,
		"starts_at":           order.StartsAt,
		"expires_at":          order.ExpiresAt,
	})
	return &types.AuditLog{
		TenantID:    order.TenantID,
		ActorUserID: actor,
		Action:      action,
		TargetType:  "lex_addon_order",
		TargetID:    fmt.Sprintf("%d", order.ID),
		Outcome:     types.AuditOutcomeSuccess,
		Details:     types.JSON(details),
		CreatedAt:   createdAt,
	}
}

func (s *lexCommercialService) logAnswerFeedbackSubmitted(ctx context.Context, feedback *types.LexAnswerFeedback) {
	if s.audit == nil || feedback == nil {
		return
	}
	actor, _ := types.UserIDFromContext(ctx)
	details, _ := json.Marshal(map[string]any{
		"session_id":           feedback.SessionID,
		"user_message_id":      feedback.UserMessageID,
		"assistant_message_id": feedback.AssistantMessageID,
		"rating":               feedback.Rating,
		"reason":               feedback.Reason,
		"is_fallback":          feedback.IsFallback,
	})
	_ = s.audit.Log(ctx, &types.AuditLog{
		TenantID:    feedback.TenantID,
		ActorUserID: actor,
		Action:      types.AuditActionLexAnswerFeedbackSubmitted,
		TargetType:  "lex_answer_feedback",
		TargetID:    fmt.Sprintf("%d", feedback.ID),
		Outcome:     types.AuditOutcomeSuccess,
		Details:     types.JSON(details),
		CreatedAt:   s.timeNow(),
	})
}

func (s *lexCommercialService) logAgentTemplateEnabled(ctx context.Context, enablement *types.LexAgentTemplateEnablement) {
	if s.audit == nil || enablement == nil {
		return
	}
	actor, _ := types.UserIDFromContext(ctx)
	details, _ := json.Marshal(map[string]any{
		"template_code":     enablement.TemplateCode,
		"knowledge_base_id": enablement.KnowledgeBaseID,
		"agent_id":          enablement.AgentID,
		"status":            enablement.Status,
	})
	_ = s.audit.Log(ctx, &types.AuditLog{
		TenantID:    enablement.TenantID,
		ActorUserID: actor,
		Action:      types.AuditActionLexAgentTemplateEnabled,
		TargetType:  "lex_agent_template",
		TargetID:    enablement.TemplateCode,
		Outcome:     types.AuditOutcomeSuccess,
		Details:     types.JSON(details),
		CreatedAt:   s.timeNow(),
	})
}

func (s *lexCommercialService) logPermissionChanged(
	ctx context.Context,
	tenantID uint64,
	targetType string,
	targetID string,
	fields map[string]any,
) {
	if s.audit == nil {
		return
	}
	actor, _ := types.UserIDFromContext(ctx)
	details, _ := json.Marshal(fields)
	_ = s.audit.Log(ctx, &types.AuditLog{
		TenantID:    tenantID,
		ActorUserID: actor,
		Action:      types.AuditActionLexPermissionChanged,
		TargetType:  targetType,
		TargetID:    targetID,
		Outcome:     types.AuditOutcomeSuccess,
		Details:     types.JSON(details),
		CreatedAt:   s.timeNow(),
	})
}

func lexAgentTemplates() []types.LexAgentTemplate {
	return []types.LexAgentTemplate{
		{
			Code:               "bid_assistant",
			Name:               "投标助手",
			Description:        "面向招投标资料、资质文件和方案材料的问答与材料核对助手。",
			Category:           "sales",
			Icon:               "file-checked",
			DefaultPrompt:      "你是企业投标资料助手。回答必须基于授权知识空间，优先列出条款来源、资质依据和待补材料。",
			RecommendedKBTypes: []string{"document"},
			AcceptanceQuestions: []string{
				"本次投标需要准备哪些资质材料？",
				"请核对技术方案中与招标要求不一致的地方。",
				"哪些条款需要商务或法务重点确认？",
			},
		},
		{
			Code:               "rd_assistant",
			Name:               "研发助手",
			Description:        "面向研发规范、接口文档、设计记录和故障复盘的工程知识助手。",
			Category:           "engineering",
			Icon:               "code",
			DefaultPrompt:      "你是研发知识助手。回答应引用设计文档、接口说明或故障复盘，必要时给出风险和待确认项。",
			RecommendedKBTypes: []string{"document", "wiki"},
			AcceptanceQuestions: []string{
				"这个模块的关键接口和依赖是什么？",
				"最近一次故障复盘给出了哪些改进项？",
				"请对比两版设计方案的风险差异。",
			},
		},
		{
			Code:               "training_assistant",
			Name:               "培训助手",
			Description:        "面向制度学习、新员工培训和课程资料的学习问答助手。",
			Category:           "training",
			Icon:               "education",
			DefaultPrompt:      "你是企业培训助手。回答要适合学习场景，必要时输出分步骤解释、检查题和引用来源。",
			RecommendedKBTypes: []string{"document", "faq"},
			AcceptanceQuestions: []string{
				"新人入职第一周需要学习哪些制度？",
				"请根据培训资料生成 5 道测验题。",
				"这个流程中容易出错的步骤有哪些？",
			},
		},
		{
			Code:               "expert_experience",
			Name:               "专家经验助手",
			Description:        "面向专家访谈、项目复盘和经验沉淀的可追溯经验助手。",
			Category:           "knowledge",
			Icon:               "user-talk",
			DefaultPrompt:      "你是专家经验沉淀助手。回答要区分事实、经验判断和适用条件，并保留可核对来源。",
			RecommendedKBTypes: []string{"document", "wiki"},
			AcceptanceQuestions: []string{
				"类似项目有哪些历史经验可以复用？",
				"专家对这个问题的判断依据是什么？",
				"这些经验适用于哪些前提条件？",
			},
		},
	}
}

func lexAgentTemplateByCode(code string) (types.LexAgentTemplate, bool) {
	for _, template := range lexAgentTemplates() {
		if template.Code == code {
			return template, true
		}
	}
	return types.LexAgentTemplate{}, false
}

func normalizeLexOrderType(orderType string) string {
	switch strings.ToLower(strings.TrimSpace(orderType)) {
	case "", lexOrderTypeAddon:
		return lexOrderTypeAddon
	case lexOrderTypePlanUpgrade:
		return lexOrderTypePlanUpgrade
	case lexOrderTypeEnterpriseContact:
		return lexOrderTypeEnterpriseContact
	default:
		return strings.ToLower(strings.TrimSpace(orderType))
	}
}

func isLexOrderStatus(order *types.LexAddonOrder, status string) bool {
	if order == nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(order.Status), strings.TrimSpace(status))
}

func billingOrderNote(order *types.LexAddonOrder, prefix string) string {
	if order == nil {
		return strings.TrimSpace(prefix)
	}
	parts := []string{strings.TrimSpace(prefix)}
	parts = append(parts, "order_id="+strconv.FormatUint(order.ID, 10))
	if current := strings.TrimSpace(order.CurrentPlanCode); current != "" {
		parts = append(parts, "current_plan="+current)
	}
	if target := strings.TrimSpace(order.TargetPlanCode); target != "" {
		parts = append(parts, "target_plan="+target)
	}
	if notes := strings.TrimSpace(order.Notes); notes != "" {
		parts = append(parts, "notes="+notes)
	}
	return strings.Join(parts, "\n")
}

func resolveLexTenantID(ctx context.Context, tenantID uint64) (uint64, error) {
	if tenantID != 0 {
		return tenantID, nil
	}
	if ctxTenantID, ok := types.TenantIDFromContext(ctx); ok && ctxTenantID != 0 {
		return ctxTenantID, nil
	}
	return 0, fmt.Errorf("tenant_id is required")
}

func normalizePermissionEffect(effect string) string {
	switch strings.ToLower(strings.TrimSpace(effect)) {
	case "deny", "denied", "block":
		return "deny"
	default:
		return "allow"
	}
}

func normalizePermissionSubjectType(subjectType string) string {
	switch strings.ToLower(strings.TrimSpace(subjectType)) {
	case "department", "dept":
		return "department"
	case "project":
		return "project"
	case "user":
		return "user"
	case "role", "tenant_role":
		return "role"
	default:
		return ""
	}
}

func lexPolicyMatchesResource(policy *types.LexPermissionPolicy, resourceType string, resourceID string) bool {
	if strings.ToLower(strings.TrimSpace(policy.ResourceType)) != resourceType {
		return false
	}
	policyResourceID := strings.TrimSpace(policy.ResourceID)
	return policyResourceID == resourceID || policyResourceID == "*"
}

func (s *lexCommercialService) resolvePermissionSubjectMemberships(
	ctx context.Context,
	tenantID uint64,
	input *interfaces.LexPermissionPolicyEvaluationInput,
) error {
	if input == nil || strings.TrimSpace(input.UserID) == "" {
		return nil
	}
	if len(input.DepartmentIDs) > 0 && len(input.ProjectIDs) > 0 {
		return nil
	}
	rows, err := s.repo.ListPermissionSubjectMemberships(ctx, tenantID, strings.TrimSpace(input.UserID))
	if err != nil {
		return err
	}
	for _, row := range rows {
		if row == nil {
			continue
		}
		switch normalizePermissionSubjectType(row.SubjectType) {
		case "department":
			input.DepartmentIDs = appendIfMissing(input.DepartmentIDs, row.SubjectID)
		case "project":
			input.ProjectIDs = appendIfMissing(input.ProjectIDs, row.SubjectID)
		}
	}
	return nil
}

func appendIfMissing(values []string, value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return values
	}
	for _, existing := range values {
		if strings.TrimSpace(existing) == value {
			return values
		}
	}
	return append(values, value)
}

func lexPolicySubjectMatches(
	policy *types.LexPermissionPolicy,
	input *interfaces.LexPermissionPolicyEvaluationInput,
) bool {
	subjectType := strings.ToLower(strings.TrimSpace(policy.SubjectType))
	subjectID := strings.TrimSpace(policy.SubjectID)
	switch subjectType {
	case "user":
		return input.UserID != "" && subjectID == input.UserID
	case "role", "tenant_role":
		return subjectID != "" && strings.EqualFold(subjectID, string(input.TenantRole))
	case "department", "dept":
		return lexPolicySubjectIDMatches(subjectID, input.DepartmentIDs)
	case "project":
		return lexPolicySubjectIDMatches(subjectID, input.ProjectIDs)
	default:
		return false
	}
}

func lexPolicySubjectIDMatches(subjectID string, candidates []string) bool {
	subjectID = strings.TrimSpace(subjectID)
	if subjectID == "" || len(candidates) == 0 {
		return false
	}
	for _, candidate := range candidates {
		if strings.TrimSpace(candidate) == subjectID {
			return true
		}
	}
	return false
}

func lexPolicyPermissionMatchesRequest(policyPermission string, requestPermission string, effect string) bool {
	policyLevel := lexPermissionLevel(normalizeLexPermission(policyPermission))
	requestLevel := lexPermissionLevel(normalizeLexPermission(requestPermission))
	if policyLevel == 0 || requestLevel == 0 {
		return false
	}
	if effect == "deny" {
		return requestLevel >= policyLevel
	}
	return policyLevel >= requestLevel
}

func normalizeLexPermission(permission string) string {
	switch strings.ToLower(strings.TrimSpace(permission)) {
	case "manage", "admin", "owner":
		return "manage"
	case "write", "edit", "editor":
		return "write"
	case "read", "view", "viewer":
		return "read"
	default:
		return ""
	}
}

func lexPermissionLevel(permission string) int {
	switch permission {
	case "manage":
		return 3
	case "write":
		return 2
	case "read":
		return 1
	default:
		return 0
	}
}

func normalizeUsagePeriod(period string, now func() time.Time) string {
	period = strings.TrimSpace(period)
	if period != "" {
		return period
	}
	return now().Format("2006-01")
}

func normalizeFeedbackRating(rating string) string {
	switch strings.ToLower(strings.TrimSpace(rating)) {
	case "helpful", "up", "like":
		return "helpful"
	case "unhelpful", "down", "dislike":
		return "unhelpful"
	default:
		return ""
	}
}

func truncateRunes(value string, max int) string {
	if max <= 0 {
		return ""
	}
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return string(runes[:max])
}

func usagePeriodBounds(period string) (time.Time, time.Time, error) {
	start, err := time.Parse("2006-01", period)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("period must use YYYY-MM")
	}
	return start, start.AddDate(0, 1, 0), nil
}

func planLimits(plan *types.LexPlan) map[string]int64 {
	if plan == nil {
		return map[string]int64{}
	}
	limits := map[string]int64{
		lexMetricUsers:           int64(plan.MaxUsers),
		lexMetricKnowledgeSpaces: int64(plan.MaxKnowledgeBases),
		lexMetricStorageBytes:    plan.MaxStorageBytes,
		lexMetricDocumentsCount:  featureInt64(plan.Features, "monthly_documents"),
		lexMetricQACount:         int64(plan.MonthlyQAQuota),
		lexMetricModelCalls:      int64(plan.MonthlyModelCalls),
	}
	return limits
}

func planFeaturesJSON(plan *types.LexPlan) types.JSON {
	if plan == nil || len(plan.Features) == 0 {
		return types.JSON(`{}`)
	}
	return plan.Features
}

type lexPlanRuntimeEntitlements struct {
	ModelConcurrentRequests       int64
	ModelQueueDepth               int64
	ModelQueuePriority            string
	BatchEmbeddingWorkers         int64
	BatchEmbeddingChunksPerMinute int64
}

func planRuntimeEntitlements(planCode string, plan *types.LexPlan) lexPlanRuntimeEntitlements {
	code := strings.ToLower(strings.TrimSpace(planCode))
	entitlements := lexPlanRuntimeEntitlements{
		ModelConcurrentRequests:       1,
		ModelQueueDepth:               3,
		ModelQueuePriority:            "low",
		BatchEmbeddingWorkers:         1,
		BatchEmbeddingChunksPerMinute: 30,
	}
	switch code {
	case "standard":
		entitlements = lexPlanRuntimeEntitlements{
			ModelConcurrentRequests:       3,
			ModelQueueDepth:               20,
			ModelQueuePriority:            "normal",
			BatchEmbeddingWorkers:         2,
			BatchEmbeddingChunksPerMinute: 120,
		}
	case "pro":
		entitlements = lexPlanRuntimeEntitlements{
			ModelConcurrentRequests:       8,
			ModelQueueDepth:               80,
			ModelQueuePriority:            "high",
			BatchEmbeddingWorkers:         5,
			BatchEmbeddingChunksPerMinute: 500,
		}
	case "enterprise":
		entitlements = lexPlanRuntimeEntitlements{
			ModelConcurrentRequests:       16,
			ModelQueueDepth:               200,
			ModelQueuePriority:            "dedicated",
			BatchEmbeddingWorkers:         8,
			BatchEmbeddingChunksPerMinute: 1000,
		}
	}
	if plan == nil || len(plan.Features) == 0 {
		return entitlements
	}
	if n := featureInt64(plan.Features, "model_concurrent_requests"); n > 0 {
		entitlements.ModelConcurrentRequests = n
	}
	if n := featureInt64(plan.Features, "model_queue_depth"); n > 0 {
		entitlements.ModelQueueDepth = n
	}
	if n := featureInt64(plan.Features, "batch_embedding_workers"); n > 0 {
		entitlements.BatchEmbeddingWorkers = n
	}
	if n := featureInt64(plan.Features, "batch_embedding_chunks_per_minute"); n > 0 {
		entitlements.BatchEmbeddingChunksPerMinute = n
	}
	if fields, err := plan.Features.Map(); err == nil {
		if priority, ok := fields["model_queue_priority"].(string); ok && strings.TrimSpace(priority) != "" {
			entitlements.ModelQueuePriority = strings.ToLower(strings.TrimSpace(priority))
		}
	}
	return entitlements
}

func effectiveAgentLimit(plan *types.LexPlan, sub *types.LexTenantSubscription) int64 {
	limit := int64(1)
	planCode := ""
	if plan != nil {
		planCode = strings.ToLower(strings.TrimSpace(plan.Code))
		if featureLimit := featureInt64(plan.Features, "max_agents"); featureLimit > 0 {
			limit = featureLimit
		} else {
			switch planCode {
			case "standard":
				limit = 3
			case "pro":
				limit = 10
			case "enterprise":
				limit = 0
			case "lite":
				limit = 1
			}
		}
	}
	if sub != nil && len(sub.QuotaJSON) > 0 {
		if quota, err := sub.QuotaJSON.Map(); err == nil {
			for _, key := range []string{"max_agents", lexMetricAgents} {
				if override, ok := numericQuotaOverride(quota[key]); ok {
					return override
				}
			}
		}
	}
	return limit
}

func filterAddonProductsForPlan(products []*types.LexAddonProduct, planCode string) []*types.LexAddonProduct {
	planCode = strings.ToLower(strings.TrimSpace(planCode))
	if len(products) == 0 || planCode == "" {
		return products
	}
	filtered := make([]*types.LexAddonProduct, 0, len(products))
	for _, product := range products {
		if product == nil {
			continue
		}
		scope, ok := addonProductScope(product)
		if !ok || len(scope) == 0 {
			filtered = append(filtered, product)
			continue
		}
		for _, allowed := range scope {
			if strings.EqualFold(strings.TrimSpace(allowed), planCode) {
				filtered = append(filtered, product)
				break
			}
		}
	}
	return filtered
}

func addonProductAvailableForPlan(product *types.LexAddonProduct, planCode string) bool {
	planCode = strings.ToLower(strings.TrimSpace(planCode))
	if product == nil || planCode == "" || planCode == "enterprise" {
		return false
	}
	scope, ok := addonProductScope(product)
	if !ok || len(scope) == 0 {
		return true
	}
	for _, allowed := range scope {
		if strings.EqualFold(strings.TrimSpace(allowed), planCode) {
			return true
		}
	}
	return false
}

func addonProductScope(product *types.LexAddonProduct) ([]string, bool) {
	if product == nil || len(product.Features) == 0 {
		return nil, false
	}
	fields, err := product.Features.Map()
	if err != nil {
		return nil, false
	}
	raw, ok := fields["scope"]
	if !ok {
		return nil, false
	}
	switch values := raw.(type) {
	case []any:
		scope := make([]string, 0, len(values))
		for _, value := range values {
			if s, ok := value.(string); ok && strings.TrimSpace(s) != "" {
				scope = append(scope, s)
			}
		}
		return scope, true
	case []string:
		return values, true
	case string:
		if strings.TrimSpace(values) == "" {
			return nil, true
		}
		return strings.Split(values, ","), true
	default:
		return nil, true
	}
}

func subscriptionPlanCode(sub *types.LexTenantSubscription, plan *types.LexPlan) string {
	planCode := ""
	if sub != nil {
		planCode = strings.ToLower(strings.TrimSpace(sub.PlanCode))
	}
	if planCode == "" && plan != nil {
		planCode = strings.ToLower(strings.TrimSpace(plan.Code))
	}
	if planCode == "" {
		planCode = defaultLexPlanCode
	}
	return planCode
}

func (s *lexCommercialService) effectiveLimits(
	ctx context.Context,
	tenantID uint64,
	plan *types.LexPlan,
	sub *types.LexTenantSubscription,
) (map[string]int64, error) {
	limits := planLimits(plan)
	addons, err := s.repo.ListActiveTenantQuotaAddons(ctx, tenantID, s.timeNow())
	if err != nil {
		return nil, err
	}
	for _, addon := range addons {
		if addon == nil || addon.Amount == 0 {
			continue
		}
		metric := strings.ToLower(strings.TrimSpace(addon.Metric))
		if metric == "" {
			continue
		}
		limits[metric] += addon.Amount
	}
	applyQuotaOverrides(limits, sub)
	return limits, nil
}

func applyQuotaOverrides(limits map[string]int64, sub *types.LexTenantSubscription) {
	if limits == nil || sub == nil || len(sub.QuotaJSON) == 0 {
		return
	}
	quota, err := sub.QuotaJSON.Map()
	if err != nil {
		return
	}
	overrideAliases := map[string][]string{
		lexMetricUsers:           {"max_users", lexMetricUsers},
		lexMetricKnowledgeSpaces: {"max_knowledge_bases", lexMetricKnowledgeSpaces},
		lexMetricStorageBytes:    {"max_storage_bytes", lexMetricStorageBytes},
		lexMetricDocumentsCount:  {"monthly_documents", lexMetricDocumentsCount},
		lexMetricQACount:         {"monthly_qa_quota", lexMetricQACount},
		lexMetricModelCalls:      {"monthly_model_calls", lexMetricModelCalls},
	}
	for metric, keys := range overrideAliases {
		for _, key := range keys {
			if override, ok := numericQuotaOverride(quota[key]); ok {
				limits[metric] = override
				break
			}
		}
	}
}

func (s *lexCommercialService) currentUsageCounters(
	ctx context.Context,
	tenantID uint64,
	limits map[string]int64,
) ([]*types.LexUsageCounter, error) {
	period := normalizeUsagePeriod("", s.now)
	start, end, err := usagePeriodBounds(period)
	if err != nil {
		return nil, err
	}
	return s.repo.RecalculateUsageCounters(ctx, tenantID, period, start, end, limits)
}

func (s *lexCommercialService) ensureSubscriptionUsable(
	sub *types.LexTenantSubscription,
	plan *types.LexPlan,
) error {
	if sub == nil {
		return nil
	}
	status := strings.ToLower(strings.TrimSpace(sub.Status))
	switch status {
	case "", "active", "trial", "trialing":
	default:
		return apperrors.NewTooManyRequestsError("当前套餐不可用，请先完成订阅或联系管理员")
	}
	if sub.ExpiresAt == nil || sub.ExpiresAt.IsZero() {
		return nil
	}
	if !s.timeNow().After(*sub.ExpiresAt) {
		return nil
	}
	if plan != nil && strings.EqualFold(plan.Code, defaultLexPlanCode) {
		return apperrors.NewTooManyRequestsError("Lite 免费期已结束，请购买后继续使用")
	}
	return apperrors.NewTooManyRequestsError("当前订阅已到期，请续费后继续使用")
}

func featureInt64(features types.JSON, key string) int64 {
	if len(features) == 0 {
		return 0
	}
	fields, err := features.Map()
	if err != nil {
		return 0
	}
	value, ok := fields[key]
	if !ok {
		return 0
	}
	n, ok := numericQuotaOverride(value)
	if !ok {
		return 0
	}
	return n
}

func addonProductModelCallsAmount(product *types.LexAddonProduct) int64 {
	if product == nil {
		return 0
	}
	if len(product.Features) > 0 {
		fields, err := product.Features.Map()
		if err == nil {
			if amount, ok := numericQuotaOverride(fields["model_calls_amount"]); ok {
				return amount
			}
		}
	}
	return product.UnitAmount * 3
}

func numericQuotaOverride(value any) (int64, bool) {
	switch v := value.(type) {
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, false
		}
		return int64(v), true
	case int:
		return int64(v), true
	case int64:
		return v, true
	case json.Number:
		n, err := v.Int64()
		return n, err == nil
	case string:
		n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		return n, err == nil
	default:
		return 0, false
	}
}
