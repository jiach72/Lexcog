package repository

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type lexCommercialRepository struct {
	db *gorm.DB
}

var ErrLexLeadNotFound = errors.New("lex lead not found")
var ErrLexPlanNotFound = errors.New("lex plan not found")
var ErrLexTenantSubscriptionNotFound = errors.New("lex tenant subscription not found")
var ErrLexAddonProductNotFound = errors.New("lex addon product not found")
var ErrLexAddonOrderNotFound = errors.New("lex addon order not found")
var ErrLexAnswerFeedbackMessageNotFound = errors.New("lex answer feedback message not found")
var ErrLexPermissionRecordNotFound = errors.New("lex permission record not found")

func NewLexCommercialRepository(db *gorm.DB) interfaces.LexCommercialRepository {
	return &lexCommercialRepository{db: db}
}

func (r *lexCommercialRepository) ListPublicPlans(ctx context.Context) ([]*types.LexPlan, error) {
	var plans []*types.LexPlan
	if err := r.db.WithContext(ctx).
		Where("is_public = ?", true).
		Order("sort_order ASC, id ASC").
		Find(&plans).Error; err != nil {
		return nil, err
	}
	return plans, nil
}

func (r *lexCommercialRepository) GetPlanByCode(ctx context.Context, code string) (*types.LexPlan, error) {
	var plan types.LexPlan
	if err := r.db.WithContext(ctx).
		Where("code = ?", code).
		First(&plan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrLexPlanNotFound
		}
		return nil, err
	}
	return &plan, nil
}

func (r *lexCommercialRepository) EnsureDefaultSubscription(
	ctx context.Context,
	tenantID uint64,
	input *interfaces.LexDefaultSubscriptionInput,
) error {
	if input == nil {
		input = &interfaces.LexDefaultSubscriptionInput{}
	}
	planCode := strings.ToLower(strings.TrimSpace(input.PlanCode))
	if planCode == "" {
		planCode = "lite"
	}
	status := strings.ToLower(strings.TrimSpace(input.Status))
	if status == "" {
		status = "active"
	}
	startedAt := input.StartedAt
	if startedAt.IsZero() {
		startedAt = time.Now()
	}
	sub := &types.LexTenantSubscription{
		TenantID:  tenantID,
		PlanCode:  planCode,
		Status:    status,
		StartedAt: startedAt,
		ExpiresAt: input.ExpiresAt,
		QuotaJSON: input.QuotaJSON,
		Notes:     strings.TrimSpace(input.Notes),
	}
	if len(sub.QuotaJSON) == 0 {
		sub.QuotaJSON = types.JSON(`{}`)
	}
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "tenant_id"}},
			DoNothing: true,
		}).
		Create(sub).Error
}

func (r *lexCommercialRepository) ListAddonProducts(ctx context.Context, activeOnly bool) ([]*types.LexAddonProduct, error) {
	var products []*types.LexAddonProduct
	tx := r.db.WithContext(ctx).Model(&types.LexAddonProduct{})
	if activeOnly {
		tx = tx.Where("is_active = ?", true)
	}
	if err := tx.Order("sort_order ASC, id ASC").Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

func (r *lexCommercialRepository) GetAddonProductByCode(ctx context.Context, code string) (*types.LexAddonProduct, error) {
	var product types.LexAddonProduct
	if err := r.db.WithContext(ctx).
		Where("code = ?", strings.ToLower(strings.TrimSpace(code))).
		First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrLexAddonProductNotFound
		}
		return nil, err
	}
	return &product, nil
}

func (r *lexCommercialRepository) CreateAddonOrder(
	ctx context.Context,
	order *types.LexAddonOrder,
	audit *types.AuditLog,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return err
		}
		return createLexOrderAuditForOrderInTx(tx, order, audit)
	})
}

func (r *lexCommercialRepository) GetAddonOrder(ctx context.Context, orderID uint64) (*types.LexAddonOrder, error) {
	var order types.LexAddonOrder
	if err := r.db.WithContext(ctx).First(&order, orderID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrLexAddonOrderNotFound
		}
		return nil, err
	}
	return &order, nil
}

func (r *lexCommercialRepository) ListAddonOrders(
	ctx context.Context,
	q *interfaces.LexAddonOrderQuery,
) ([]*types.LexAddonOrder, error) {
	limit := 50
	if q != nil && q.Limit > 0 {
		limit = q.Limit
	}
	if limit > lexAddonOrderLimitMax {
		limit = lexAddonOrderLimitMax
	}
	tx := r.db.WithContext(ctx).Model(&types.LexAddonOrder{})
	if q != nil {
		if q.TenantID > 0 {
			tx = tx.Where("tenant_id = ?", q.TenantID)
		}
		if q.OrderType != "" {
			tx = tx.Where("order_type = ?", strings.ToLower(strings.TrimSpace(q.OrderType)))
		}
		if q.ProductCode != "" {
			tx = tx.Where("product_code = ?", strings.ToLower(strings.TrimSpace(q.ProductCode)))
		}
		if q.TargetPlanCode != "" {
			tx = tx.Where("target_plan_code = ?", strings.ToLower(strings.TrimSpace(q.TargetPlanCode)))
		}
		if q.Status != "" {
			tx = tx.Where("status = ?", strings.ToLower(strings.TrimSpace(q.Status)))
		}
		if q.AfterID > 0 {
			tx = tx.Where("id < ?", q.AfterID)
		}
	}
	var orders []*types.LexAddonOrder
	if err := tx.Order("id DESC").Limit(limit).Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *lexCommercialRepository) UpdateAddonOrder(ctx context.Context, order *types.LexAddonOrder) error {
	if order == nil || order.ID == 0 {
		return ErrLexAddonOrderNotFound
	}
	tx := r.db.WithContext(ctx).
		Model(&types.LexAddonOrder{}).
		Where("id = ?", order.ID).
		Updates(map[string]any{
			"order_type":           order.OrderType,
			"product_code":         order.ProductCode,
			"quantity":             order.Quantity,
			"status":               order.Status,
			"amount_cents":         order.AmountCents,
			"current_plan_code":    order.CurrentPlanCode,
			"target_plan_code":     order.TargetPlanCode,
			"starts_at":            order.StartsAt,
			"expires_at":           order.ExpiresAt,
			"confirmed_by_user_id": order.ConfirmedByUserID,
			"confirmed_at":         order.ConfirmedAt,
			"cancelled_at":         order.CancelledAt,
			"rejected_at":          order.RejectedAt,
			"rejected_by_user_id":  order.RejectedByUserID,
			"rejection_reason":     order.RejectionReason,
			"refund_amount_cents":  order.RefundAmountCents,
			"refund_reason":        order.RefundReason,
			"refunded_at":          order.RefundedAt,
			"refunded_by_user_id":  order.RefundedByUserID,
			"notes":                order.Notes,
			"updated_at":           order.UpdatedAt,
		})
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return ErrLexAddonOrderNotFound
	}
	return nil
}

func (r *lexCommercialRepository) updateAddonOrderIfStatus(
	ctx context.Context,
	order *types.LexAddonOrder,
	fromStatus string,
) error {
	if order == nil || order.ID == 0 {
		return ErrLexAddonOrderNotFound
	}
	tx := r.db.WithContext(ctx).
		Model(&types.LexAddonOrder{}).
		Where("id = ?", order.ID)
	if strings.TrimSpace(fromStatus) != "" {
		tx = tx.Where("status = ?", strings.ToLower(strings.TrimSpace(fromStatus)))
	}
	tx = tx.Updates(map[string]any{
		"order_type":           order.OrderType,
		"product_code":         order.ProductCode,
		"quantity":             order.Quantity,
		"status":               order.Status,
		"amount_cents":         order.AmountCents,
		"current_plan_code":    order.CurrentPlanCode,
		"target_plan_code":     order.TargetPlanCode,
		"starts_at":            order.StartsAt,
		"expires_at":           order.ExpiresAt,
		"confirmed_by_user_id": order.ConfirmedByUserID,
		"confirmed_at":         order.ConfirmedAt,
		"cancelled_at":         order.CancelledAt,
		"rejected_at":          order.RejectedAt,
		"rejected_by_user_id":  order.RejectedByUserID,
		"rejection_reason":     order.RejectionReason,
		"refund_amount_cents":  order.RefundAmountCents,
		"refund_reason":        order.RefundReason,
		"refunded_at":          order.RefundedAt,
		"refunded_by_user_id":  order.RefundedByUserID,
		"notes":                order.Notes,
		"updated_at":           order.UpdatedAt,
	})
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return fmt.Errorf("order status changed concurrently")
	}
	return nil
}

func (r *lexCommercialRepository) CancelPendingAddonOrder(
	ctx context.Context,
	order *types.LexAddonOrder,
	audit *types.AuditLog,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		scoped := &lexCommercialRepository{db: tx}
		if err := scoped.updateAddonOrderIfStatus(ctx, order, "pending"); err != nil {
			return err
		}
		return createLexOrderAuditInTx(tx, audit)
	})
}

func (r *lexCommercialRepository) RejectPendingAddonOrder(
	ctx context.Context,
	order *types.LexAddonOrder,
	audit *types.AuditLog,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		scoped := &lexCommercialRepository{db: tx}
		if err := scoped.updateAddonOrderIfStatus(ctx, order, "pending"); err != nil {
			return err
		}
		return createLexOrderAuditInTx(tx, audit)
	})
}

func (r *lexCommercialRepository) ActivateAddonOrder(
	ctx context.Context,
	order *types.LexAddonOrder,
	addons []*types.LexTenantQuotaAddon,
	audit *types.AuditLog,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		scoped := &lexCommercialRepository{db: tx}
		if err := scoped.updateAddonOrderIfStatus(ctx, order, "pending"); err != nil {
			return err
		}
		for _, addon := range addons {
			if addon == nil {
				continue
			}
			if err := tx.Create(addon).Error; err != nil {
				return err
			}
		}
		return createLexOrderAuditInTx(tx, audit)
	})
}

func (r *lexCommercialRepository) ConfirmPlanUpgradeOrder(
	ctx context.Context,
	order *types.LexAddonOrder,
	sub *types.LexTenantSubscription,
	audit *types.AuditLog,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		scoped := &lexCommercialRepository{db: tx}
		if err := scoped.updateAddonOrderIfStatus(ctx, order, "pending"); err != nil {
			return err
		}
		if err := scoped.UpsertTenantSubscription(ctx, sub); err != nil {
			return err
		}
		return createLexOrderAuditInTx(tx, audit)
	})
}

func (r *lexCommercialRepository) ConfirmEnterpriseContactOrder(
	ctx context.Context,
	order *types.LexAddonOrder,
	audit *types.AuditLog,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		scoped := &lexCommercialRepository{db: tx}
		if err := scoped.updateAddonOrderIfStatus(ctx, order, "pending"); err != nil {
			return err
		}
		return createLexOrderAuditInTx(tx, audit)
	})
}

func (r *lexCommercialRepository) RefundAddonOrder(
	ctx context.Context,
	order *types.LexAddonOrder,
	revokedStatus string,
	audit *types.AuditLog,
) error {
	if revokedStatus == "" {
		revokedStatus = "refunded"
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		scoped := &lexCommercialRepository{db: tx}
		if err := scoped.updateAddonOrderIfStatus(ctx, order, "confirmed"); err != nil {
			return err
		}
		if err := tx.Model(&types.LexTenantQuotaAddon{}).
			Where("source_order_id = ? AND status = ?", order.ID, "active").
			Updates(map[string]any{
				"status":     revokedStatus,
				"updated_at": order.UpdatedAt,
			}).Error; err != nil {
			return err
		}
		if audit != nil {
			if err := tx.Create(audit).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func createLexOrderAuditInTx(tx *gorm.DB, audit *types.AuditLog) error {
	if audit == nil {
		return nil
	}
	return tx.Create(audit).Error
}

func createLexOrderAuditForOrderInTx(tx *gorm.DB, order *types.LexAddonOrder, audit *types.AuditLog) error {
	if audit == nil {
		return nil
	}
	if order != nil && order.ID != 0 {
		audit.TargetID = strconv.FormatUint(order.ID, 10)
	}
	return createLexOrderAuditInTx(tx, audit)
}

func (r *lexCommercialRepository) CreateTenantQuotaAddon(ctx context.Context, addon *types.LexTenantQuotaAddon) error {
	return r.db.WithContext(ctx).Create(addon).Error
}

func (r *lexCommercialRepository) ListActiveTenantQuotaAddons(
	ctx context.Context,
	tenantID uint64,
	at time.Time,
) ([]*types.LexTenantQuotaAddon, error) {
	var addons []*types.LexTenantQuotaAddon
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND status = ?", tenantID, "active").
		Where("starts_at <= ?", at).
		Where("(expires_at IS NULL OR expires_at > ?)", at).
		Order("id ASC").
		Find(&addons).Error; err != nil {
		return nil, err
	}
	return addons, nil
}

func (r *lexCommercialRepository) CreateLead(ctx context.Context, lead *types.LexLead) error {
	return r.db.WithContext(ctx).Create(lead).Error
}

const lexLeadListLimitMax = 100
const lexLeadExportLimitMax = 1000
const lexAuditListLimitMax = 100
const lexTenantOverviewLimitMax = 100
const lexAnswerFeedbackLimitMax = 100
const lexOpsDashboardLimitMax = 50
const lexAddonOrderLimitMax = 100

func (r *lexCommercialRepository) ListTenantOverviews(
	ctx context.Context,
	q *interfaces.LexTenantOverviewQuery,
) ([]*types.LexTenantOverview, error) {
	limit := 50
	period := strings.TrimSpace(time.Now().Format("2006-01"))
	if q != nil {
		if q.Limit > 0 {
			limit = q.Limit
		}
		if q.Period != "" {
			period = strings.TrimSpace(q.Period)
		}
	}
	if limit > lexTenantOverviewLimitMax {
		limit = lexTenantOverviewLimitMax
	}

	tx := r.db.WithContext(ctx).
		Table("tenants").
		Select(`
			tenants.id AS tenant_id,
			tenants.name AS tenant_name,
			tenants.status AS tenant_status,
			COALESCE(lex_tenant_subscriptions.plan_code, '') AS plan_code,
			COALESCE(lex_tenant_subscriptions.status, '') AS subscription_status,
			lex_tenant_subscriptions.expires_at AS expires_at,
			tenants.storage_quota AS storage_quota,
			tenants.storage_used AS storage_used,
			COALESCE(MAX(CASE WHEN lex_usage_counters.metric = 'users' THEN lex_usage_counters.used END), 0) AS users_used,
			COALESCE(MAX(CASE WHEN lex_usage_counters.metric = 'knowledge_spaces' THEN lex_usage_counters.used END), 0) AS knowledge_spaces,
			COALESCE(MAX(CASE WHEN lex_usage_counters.metric = 'storage_bytes' THEN lex_usage_counters.used END), 0) AS storage_bytes,
			COALESCE(MAX(CASE WHEN lex_usage_counters.metric = 'qa_count' THEN lex_usage_counters.used END), 0) AS qa_count,
			COALESCE(MAX(CASE WHEN lex_usage_counters.metric = 'model_calls' THEN lex_usage_counters.used END), 0) AS model_calls,
			COALESCE(MAX(CASE WHEN lex_usage_counters.metric = 'documents_count' THEN lex_usage_counters.used END), 0) AS documents_count,
			tenants.created_at AS created_at,
			tenants.updated_at AS updated_at
		`).
		Joins("LEFT JOIN lex_tenant_subscriptions ON lex_tenant_subscriptions.tenant_id = tenants.id").
		Joins("LEFT JOIN lex_usage_counters ON lex_usage_counters.tenant_id = tenants.id AND lex_usage_counters.period = ?", period).
		Where("tenants.deleted_at IS NULL")
	if q != nil {
		if q.TenantID > 0 {
			tx = tx.Where("tenants.id = ?", q.TenantID)
		}
		if q.AfterID > 0 {
			tx = tx.Where("tenants.id < ?", q.AfterID)
		}
		if q.Keyword != "" {
			keyword := "%" + strings.ReplaceAll(q.Keyword, "%", "\\%") + "%"
			tx = tx.Where("tenants.name LIKE ? OR tenants.description LIKE ?", keyword, keyword)
		}
		if q.Plan != "" {
			tx = tx.Where("lex_tenant_subscriptions.plan_code = ?", q.Plan)
		}
		if q.Status != "" {
			tx = tx.Where("COALESCE(lex_tenant_subscriptions.status, tenants.status) = ?", q.Status)
		}
	}

	var rows []*types.LexTenantOverview
	if err := tx.
		Group(`
			tenants.id,
			tenants.name,
			tenants.status,
			tenants.storage_quota,
			tenants.storage_used,
			tenants.created_at,
			tenants.updated_at,
			lex_tenant_subscriptions.plan_code,
			lex_tenant_subscriptions.status,
			lex_tenant_subscriptions.expires_at
		`).
		Order("tenants.id DESC").
		Limit(limit).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *lexCommercialRepository) ListLeads(ctx context.Context, q *interfaces.LexLeadQuery) ([]*types.LexLead, error) {
	return r.listLeads(ctx, q, 50, lexLeadListLimitMax)
}

func (r *lexCommercialRepository) ExportLeads(ctx context.Context, q *interfaces.LexLeadQuery) ([]*types.LexLead, error) {
	return r.listLeads(ctx, q, 500, lexLeadExportLimitMax)
}

func (r *lexCommercialRepository) listLeads(
	ctx context.Context,
	q *interfaces.LexLeadQuery,
	defaultLimit int,
	maxLimit int,
) ([]*types.LexLead, error) {
	limit := 50
	if defaultLimit > 0 {
		limit = defaultLimit
	}
	if q != nil && q.Limit > 0 {
		limit = q.Limit
	}
	if limit > maxLimit {
		limit = maxLimit
	}

	tx := r.db.WithContext(ctx).Model(&types.LexLead{})
	if q != nil {
		if q.AfterID > 0 {
			tx = tx.Where("id < ?", q.AfterID)
		}
		if q.Status != "" {
			tx = tx.Where("status = ?", q.Status)
		}
		if q.Plan != "" {
			tx = tx.Where("interested_plan = ?", q.Plan)
		}
		if q.Keyword != "" {
			keyword := "%" + strings.ReplaceAll(q.Keyword, "%", "\\%") + "%"
			tx = tx.Where("name LIKE ? OR company LIKE ? OR email LIKE ?", keyword, keyword, keyword)
		}
	}

	var leads []*types.LexLead
	if err := tx.Order("id DESC").Limit(limit).Find(&leads).Error; err != nil {
		return nil, err
	}
	return leads, nil
}

func (r *lexCommercialRepository) UpdateLead(
	ctx context.Context,
	leadID uint64,
	patch *interfaces.LexLeadUpdate,
) (*types.LexLead, error) {
	updates := map[string]any{}
	if patch != nil {
		if patch.Status != "" {
			updates["status"] = patch.Status
		}
		if patch.OwnerUserID != "" {
			updates["owner_user_id"] = patch.OwnerUserID
		}
		if patch.Notes != "" {
			updates["notes"] = patch.Notes
		}
	}
	if len(updates) > 0 {
		if err := r.db.WithContext(ctx).
			Model(&types.LexLead{}).
			Where("id = ?", leadID).
			Updates(updates).Error; err != nil {
			return nil, err
		}
	}
	var lead types.LexLead
	if err := r.db.WithContext(ctx).First(&lead, leadID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrLexLeadNotFound
		}
		return nil, err
	}
	return &lead, nil
}

func (r *lexCommercialRepository) GetTenantSubscription(ctx context.Context, tenantID uint64) (*types.LexTenantSubscription, error) {
	var sub types.LexTenantSubscription
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		First(&sub).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrLexTenantSubscriptionNotFound
		}
		return nil, err
	}
	return &sub, nil
}

func (r *lexCommercialRepository) UpsertTenantSubscription(ctx context.Context, sub *types.LexTenantSubscription) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "tenant_id"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"plan_code",
				"status",
				"started_at",
				"expires_at",
				"quota_json",
				"notes",
				"updated_at",
			}),
		}).
		Create(sub).Error
}

func (r *lexCommercialRepository) ListUsageCounters(ctx context.Context, tenantID uint64, period string) ([]*types.LexUsageCounter, error) {
	var counters []*types.LexUsageCounter
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND period = ?", tenantID, period).
		Order("metric ASC").
		Find(&counters).Error; err != nil {
		return nil, err
	}
	return counters, nil
}

func (r *lexCommercialRepository) ListCommercialAudit(
	ctx context.Context,
	q *interfaces.LexAuditQuery,
) ([]*types.AuditLog, error) {
	limit := 50
	if q != nil && q.Limit > 0 {
		limit = q.Limit
	}
	if limit > lexAuditListLimitMax {
		limit = lexAuditListLimitMax
	}

	tx := r.db.WithContext(ctx).
		Model(&types.AuditLog{}).
		Where("action LIKE ?", "lex.%")
	if q != nil {
		if q.TenantID != nil {
			tx = tx.Where("tenant_id = ?", *q.TenantID)
		}
		if q.Action != "" {
			tx = tx.Where("action = ?", q.Action)
		}
		if q.Outcome != "" {
			tx = tx.Where("outcome = ?", q.Outcome)
		}
		if q.ActorUserID != "" {
			tx = tx.Where("actor_user_id = ?", q.ActorUserID)
		}
		if q.TargetType != "" {
			tx = tx.Where("target_type = ?", q.TargetType)
		}
		if q.TargetID != "" {
			tx = tx.Where("target_id = ?", q.TargetID)
		}
		if q.StartedAt != nil {
			tx = tx.Where("created_at >= ?", *q.StartedAt)
		}
		if q.EndedAt != nil {
			tx = tx.Where("created_at < ?", *q.EndedAt)
		}
		if q.AfterID > 0 && strings.TrimSpace(q.KnowledgeBaseID) == "" {
			tx = tx.Where("id < ?", q.AfterID)
		}
	}

	if q != nil && strings.TrimSpace(q.KnowledgeBaseID) != "" {
		return r.listCommercialAuditByKnowledgeBase(ctx, tx, strings.TrimSpace(q.KnowledgeBaseID), q.AfterID, limit)
	}

	var entries []*types.AuditLog
	if err := tx.Order("id DESC").Limit(limit).Find(&entries).Error; err != nil {
		return nil, err
	}
	return entries, nil
}

func (r *lexCommercialRepository) listCommercialAuditByKnowledgeBase(
	_ context.Context,
	tx *gorm.DB,
	knowledgeBaseID string,
	afterID uint64,
	limit int,
) ([]*types.AuditLog, error) {
	batchLimit := limit * 5
	if batchLimit < 50 {
		batchLimit = 50
	}
	if batchLimit > 500 {
		batchLimit = 500
	}
	entries := make([]*types.AuditLog, 0, limit)
	for len(entries) < limit {
		page := tx.Session(&gorm.Session{})
		if afterID > 0 {
			page = page.Where("id < ?", afterID)
		}
		var batch []*types.AuditLog
		if err := page.Order("id DESC").Limit(batchLimit).Find(&batch).Error; err != nil {
			return nil, err
		}
		if len(batch) == 0 {
			break
		}
		for _, entry := range batch {
			if entry != nil && auditLogMatchesKnowledgeBase(entry, knowledgeBaseID) {
				entries = append(entries, entry)
				if len(entries) == limit {
					break
				}
			}
		}
		afterID = batch[len(batch)-1].ID
		if len(batch) < batchLimit {
			break
		}
	}
	return entries, nil
}

func auditLogMatchesKnowledgeBase(entry *types.AuditLog, knowledgeBaseID string) bool {
	if entry == nil || strings.TrimSpace(knowledgeBaseID) == "" {
		return false
	}
	details, err := entry.Details.Map()
	if err != nil {
		return false
	}
	for _, key := range []string{"knowledge_base_id", "kb_id", "source_kb_id", "target_kb_id"} {
		value, ok := details[key].(string)
		if ok && strings.TrimSpace(value) == knowledgeBaseID {
			return true
		}
	}
	return false
}

func (r *lexCommercialRepository) GetOpsDashboard(
	ctx context.Context,
	q *interfaces.LexOpsDashboardQuery,
	periodStart time.Time,
	periodEnd time.Time,
) (*types.LexOpsDashboard, error) {
	limit := 10
	if q != nil && q.Limit > 0 {
		limit = q.Limit
	}
	if limit > lexOpsDashboardLimitMax {
		limit = lexOpsDashboardLimitMax
	}
	dashboard := &types.LexOpsDashboard{
		StartedAt:        periodStart,
		EndedAt:          periodEnd,
		QuestionTrends:   make([]types.LexOpsQuestionMetric, 0),
		HotDocuments:     make([]types.LexOpsDocumentMetric, 0),
		FeedbackIssues:   make([]types.LexOpsFeedbackMetric, 0),
		ConnectorMetrics: make([]types.LexOpsConnectorMetric, 0),
	}
	if q != nil {
		dashboard.Period = q.Period
	}
	if err := r.fillOpsSummary(ctx, q, periodStart, periodEnd, dashboard); err != nil {
		return nil, err
	}
	if err := r.fillOpsQuestionTrends(ctx, q, periodStart, periodEnd, dashboard); err != nil {
		return nil, err
	}
	if err := r.fillOpsFeedbackIssues(ctx, q, periodStart, periodEnd, limit, dashboard); err != nil {
		return nil, err
	}
	if err := r.fillOpsConnectorMetrics(ctx, q, dashboard); err != nil {
		return nil, err
	}
	if err := r.fillOpsHotDocuments(ctx, q, periodStart, periodEnd, limit, dashboard); err != nil {
		return nil, err
	}
	return dashboard, nil
}

func (r *lexCommercialRepository) fillOpsSummary(
	ctx context.Context,
	q *interfaces.LexOpsDashboardQuery,
	periodStart time.Time,
	periodEnd time.Time,
	dashboard *types.LexOpsDashboard,
) error {
	tenantScoped := func(tx *gorm.DB, column string) *gorm.DB {
		if q != nil && q.TenantID != nil {
			return tx.Where(column+" = ?", *q.TenantID)
		}
		return tx
	}
	count := func(tx *gorm.DB) (int64, error) {
		var n int64
		if err := tx.Count(&n).Error; err != nil {
			return 0, err
		}
		return n, nil
	}
	var err error
	dashboard.Summary.TenantCount, err = count(tenantScoped(
		r.db.WithContext(ctx).Model(&types.Tenant{}).Where("deleted_at IS NULL"),
		"id",
	))
	if err != nil {
		return err
	}
	dashboard.Summary.ActiveSubscriptionCount, err = count(tenantScoped(
		r.db.WithContext(ctx).
			Model(&types.LexTenantSubscription{}).
			Where("status IN ?", []string{"active", "trial", "trialing"}),
		"tenant_id",
	))
	if err != nil {
		return err
	}
	questionScope := tenantScoped(
		r.db.WithContext(ctx).
			Model(&types.Message{}).
			Joins("JOIN sessions ON sessions.id = messages.session_id").
			Where("messages.role = ?", "user").
			Where("messages.created_at >= ? AND messages.created_at < ?", periodStart, periodEnd),
		"sessions.tenant_id",
	)
	dashboard.Summary.QuestionCount, err = count(questionScope)
	if err != nil {
		return err
	}
	noAnswerScope := tenantScoped(
		r.db.WithContext(ctx).
			Model(&types.Message{}).
			Joins("JOIN sessions ON sessions.id = messages.session_id").
			Where("messages.role = ?", "assistant").
			Where("messages.is_fallback = ?", true).
			Where("messages.created_at >= ? AND messages.created_at < ?", periodStart, periodEnd),
		"sessions.tenant_id",
	)
	dashboard.Summary.NoAnswerCount, err = count(noAnswerScope)
	if err != nil {
		return err
	}
	dashboard.Summary.NoAnswerRate = ratio(dashboard.Summary.NoAnswerCount, dashboard.Summary.QuestionCount)
	assistantScope := tenantScoped(
		r.db.WithContext(ctx).
			Model(&types.Message{}).
			Joins("JOIN sessions ON sessions.id = messages.session_id").
			Where("messages.role = ?", "assistant").
			Where("messages.created_at >= ? AND messages.created_at < ?", periodStart, periodEnd),
		"sessions.tenant_id",
	)
	assistantCount, err := count(assistantScope)
	if err != nil {
		return err
	}
	dashboard.Summary.CitationCompletenessRate = ratio(assistantCount-dashboard.Summary.NoAnswerCount, assistantCount)
	feedbackScope := tenantScoped(
		r.db.WithContext(ctx).
			Model(&types.LexAnswerFeedback{}).
			Where("created_at >= ? AND created_at < ?", periodStart, periodEnd),
		"tenant_id",
	)
	dashboard.Summary.AnswerFeedbackCount, err = count(feedbackScope)
	if err != nil {
		return err
	}
	unhelpfulScope := tenantScoped(
		r.db.WithContext(ctx).
			Model(&types.LexAnswerFeedback{}).
			Where("rating = ?", "unhelpful").
			Where("created_at >= ? AND created_at < ?", periodStart, periodEnd),
		"tenant_id",
	)
	dashboard.Summary.UnhelpfulFeedbackCount, err = count(unhelpfulScope)
	if err != nil {
		return err
	}
	knowledgeScope := tenantScoped(
		r.db.WithContext(ctx).
			Model(&types.Knowledge{}).
			Where("deleted_at IS NULL").
			Where("created_at >= ? AND created_at < ?", periodStart, periodEnd),
		"tenant_id",
	)
	dashboard.Summary.KnowledgeCount, err = count(knowledgeScope)
	if err != nil {
		return err
	}
	failedKnowledgeScope := tenantScoped(
		r.db.WithContext(ctx).
			Model(&types.Knowledge{}).
			Where("deleted_at IS NULL").
			Where("parse_status = ?", types.ParseStatusFailed).
			Where("created_at >= ? AND created_at < ?", periodStart, periodEnd),
		"tenant_id",
	)
	dashboard.Summary.ParseFailedCount, err = count(failedKnowledgeScope)
	if err != nil {
		return err
	}
	dashboard.Summary.ParseFailureRate = ratio(dashboard.Summary.ParseFailedCount, dashboard.Summary.KnowledgeCount)
	dataSourceScope := tenantScoped(
		r.db.WithContext(ctx).Model(&types.DataSource{}).Where("deleted_at IS NULL"),
		"tenant_id",
	)
	dashboard.Summary.ConnectorCount, err = count(dataSourceScope)
	if err != nil {
		return err
	}
	failedDataSourceScope := tenantScoped(
		r.db.WithContext(ctx).
			Model(&types.DataSource{}).
			Where("deleted_at IS NULL").
			Where("status = ?", types.DataSourceStatusError),
		"tenant_id",
	)
	dashboard.Summary.ConnectorFailedCount, err = count(failedDataSourceScope)
	if err != nil {
		return err
	}
	runningScope := tenantScoped(
		r.db.WithContext(ctx).
			Model(&types.SyncLog{}).
			Where("status = ?", types.SyncLogStatusRunning),
		"tenant_id",
	)
	dashboard.Summary.ConnectorRunningCount, err = count(runningScope)
	if err != nil {
		return err
	}
	enabledTemplateScope := tenantScoped(
		r.db.WithContext(ctx).
			Model(&types.LexAgentTemplateEnablement{}).
			Where("status = ?", "enabled"),
		"tenant_id",
	)
	dashboard.Summary.EnabledAgentTemplateCount, err = count(enabledTemplateScope)
	return err
}

func (r *lexCommercialRepository) fillOpsQuestionTrends(
	ctx context.Context,
	q *interfaces.LexOpsDashboardQuery,
	periodStart time.Time,
	periodEnd time.Time,
	dashboard *types.LexOpsDashboard,
) error {
	type row struct {
		Period string
		Count  int64
	}
	queryRows := func(role string, fallbackOnly bool) ([]row, error) {
		tx := r.db.WithContext(ctx).
			Table("messages").
			Select("DATE(messages.created_at) AS period, COUNT(*) AS count").
			Joins("JOIN sessions ON sessions.id = messages.session_id").
			Where("messages.role = ?", role).
			Where("messages.created_at >= ? AND messages.created_at < ?", periodStart, periodEnd)
		if fallbackOnly {
			tx = tx.Where("messages.is_fallback = ?", true)
		}
		if q != nil && q.TenantID != nil {
			tx = tx.Where("sessions.tenant_id = ?", *q.TenantID)
		}
		var rows []row
		if err := tx.Group("DATE(messages.created_at)").Order("period ASC").Scan(&rows).Error; err != nil {
			return nil, err
		}
		return rows, nil
	}
	questions, err := queryRows("user", false)
	if err != nil {
		return err
	}
	noAnswers, err := queryRows("assistant", true)
	if err != nil {
		return err
	}
	byPeriod := map[string]*types.LexOpsQuestionMetric{}
	for _, r := range questions {
		metric := byPeriod[r.Period]
		if metric == nil {
			metric = &types.LexOpsQuestionMetric{Period: r.Period}
			byPeriod[r.Period] = metric
		}
		metric.QuestionCount = r.Count
	}
	for _, r := range noAnswers {
		metric := byPeriod[r.Period]
		if metric == nil {
			metric = &types.LexOpsQuestionMetric{Period: r.Period}
			byPeriod[r.Period] = metric
		}
		metric.NoAnswerCount = r.Count
	}
	periods := make([]string, 0, len(byPeriod))
	for period := range byPeriod {
		periods = append(periods, period)
	}
	sort.Strings(periods)
	for _, period := range periods {
		dashboard.QuestionTrends = append(dashboard.QuestionTrends, *byPeriod[period])
	}
	return nil
}

func (r *lexCommercialRepository) fillOpsFeedbackIssues(
	ctx context.Context,
	q *interfaces.LexOpsDashboardQuery,
	periodStart time.Time,
	periodEnd time.Time,
	limit int,
	dashboard *types.LexOpsDashboard,
) error {
	tx := r.db.WithContext(ctx).
		Table("lex_answer_feedback").
		Select("COALESCE(NULLIF(reason, ''), 'unspecified') AS reason, rating, COUNT(*) AS count").
		Where("created_at >= ? AND created_at < ?", periodStart, periodEnd).
		Where("rating = ?", "unhelpful")
	if q != nil && q.TenantID != nil {
		tx = tx.Where("tenant_id = ?", *q.TenantID)
	}
	return tx.Group("COALESCE(NULLIF(reason, ''), 'unspecified'), rating").
		Order("count DESC").
		Limit(limit).
		Scan(&dashboard.FeedbackIssues).Error
}

func (r *lexCommercialRepository) fillOpsConnectorMetrics(
	ctx context.Context,
	q *interfaces.LexOpsDashboardQuery,
	dashboard *types.LexOpsDashboard,
) error {
	tx := r.db.WithContext(ctx).
		Table("data_sources").
		Select("status, COUNT(*) AS count").
		Where("deleted_at IS NULL")
	if q != nil && q.TenantID != nil {
		tx = tx.Where("tenant_id = ?", *q.TenantID)
	}
	return tx.Group("status").Order("status ASC").Scan(&dashboard.ConnectorMetrics).Error
}

func (r *lexCommercialRepository) fillOpsHotDocuments(
	ctx context.Context,
	q *interfaces.LexOpsDashboardQuery,
	periodStart time.Time,
	periodEnd time.Time,
	limit int,
	dashboard *types.LexOpsDashboard,
) error {
	tx := r.db.WithContext(ctx).
		Model(&types.AuditLog{}).
		Where("action = ?", types.AuditActionLexCitationViewed).
		Where("created_at >= ? AND created_at < ?", periodStart, periodEnd).
		Order("id DESC").
		Limit(1000)
	if q != nil && q.TenantID != nil {
		tx = tx.Where("tenant_id = ?", *q.TenantID)
	}
	var entries []*types.AuditLog
	if err := tx.Find(&entries).Error; err != nil {
		return err
	}
	type agg struct {
		kbID  string
		count int64
	}
	counts := map[string]*agg{}
	for _, entry := range entries {
		if entry == nil || len(entry.Details) == 0 {
			continue
		}
		details, err := entry.Details.Map()
		if err != nil {
			continue
		}
		knowledgeID, _ := details["knowledge_id"].(string)
		if knowledgeID == "" {
			continue
		}
		knowledgeBaseID, _ := details["knowledge_base_id"].(string)
		item := counts[knowledgeID]
		if item == nil {
			item = &agg{kbID: knowledgeBaseID}
			counts[knowledgeID] = item
		}
		item.count++
	}
	if len(counts) == 0 {
		return nil
	}
	ids := make([]string, 0, len(counts))
	for id := range counts {
		ids = append(ids, id)
	}
	var knowledges []types.Knowledge
	knowledgeLookup := r.db.WithContext(ctx).
		Model(&types.Knowledge{}).
		Select("id, knowledge_base_id, title, file_name").
		Where("id IN ?", ids)
	if q != nil && q.TenantID != nil {
		knowledgeLookup = knowledgeLookup.Where("tenant_id = ?", *q.TenantID)
	}
	if err := knowledgeLookup.Find(&knowledges).Error; err != nil {
		return err
	}
	titleByID := map[string]string{}
	kbByID := map[string]string{}
	foundByID := map[string]bool{}
	for _, k := range knowledges {
		title := strings.TrimSpace(k.Title)
		if title == "" {
			title = strings.TrimSpace(k.FileName)
		}
		titleByID[k.ID] = title
		kbByID[k.ID] = k.KnowledgeBaseID
		foundByID[k.ID] = true
	}
	rows := make([]types.LexOpsDocumentMetric, 0, len(counts))
	for id, item := range counts {
		if q != nil && q.TenantID != nil && !foundByID[id] {
			continue
		}
		kbID := item.kbID
		if kbByID[id] != "" {
			kbID = kbByID[id]
		}
		rows = append(rows, types.LexOpsDocumentMetric{
			KnowledgeID:     id,
			KnowledgeBaseID: kbID,
			Title:           titleByID[id],
			ViewCount:       item.count,
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].ViewCount == rows[j].ViewCount {
			return rows[i].KnowledgeID < rows[j].KnowledgeID
		}
		return rows[i].ViewCount > rows[j].ViewCount
	})
	if len(rows) > limit {
		rows = rows[:limit]
	}
	dashboard.HotDocuments = rows
	return nil
}

func (r *lexCommercialRepository) UpsertAgentTemplateEnablement(
	ctx context.Context,
	enablement *types.LexAgentTemplateEnablement,
) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "tenant_id"},
				{Name: "template_code"},
				{Name: "knowledge_base_id"},
			},
			DoUpdates: clause.AssignmentColumns([]string{
				"agent_id",
				"enabled_by_user_id",
				"status",
				"config",
				"updated_at",
			}),
		}).
		Create(enablement).Error
}

func (r *lexCommercialRepository) ListAgentTemplateEnablements(
	ctx context.Context,
	tenantID uint64,
) ([]*types.LexAgentTemplateEnablement, error) {
	var rows []*types.LexAgentTemplateEnablement
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("template_code ASC, knowledge_base_id ASC, id ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *lexCommercialRepository) UpsertPermissionDepartment(
	ctx context.Context,
	department *types.LexPermissionDepartment,
) error {
	if department.ID == 0 {
		return r.db.WithContext(ctx).Create(department).Error
	}
	tx := r.db.WithContext(ctx).
		Model(&types.LexPermissionDepartment{}).
		Where("id = ? AND tenant_id = ?", department.ID, department.TenantID).
		Updates(map[string]any{
			"parent_id":   department.ParentID,
			"name":        department.Name,
			"external_id": department.ExternalID,
			"updated_at":  department.UpdatedAt,
		})
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return ErrLexPermissionRecordNotFound
	}
	return nil
}

func (r *lexCommercialRepository) ListPermissionDepartments(
	ctx context.Context,
	tenantID uint64,
) ([]*types.LexPermissionDepartment, error) {
	var rows []*types.LexPermissionDepartment
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("parent_id ASC, id ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *lexCommercialRepository) UpsertPermissionProject(
	ctx context.Context,
	project *types.LexPermissionProject,
) error {
	if project.ID == 0 {
		return r.db.WithContext(ctx).Create(project).Error
	}
	tx := r.db.WithContext(ctx).
		Model(&types.LexPermissionProject{}).
		Where("id = ? AND tenant_id = ?", project.ID, project.TenantID).
		Updates(map[string]any{
			"name":        project.Name,
			"description": project.Description,
			"updated_at":  project.UpdatedAt,
		})
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return ErrLexPermissionRecordNotFound
	}
	return nil
}

func (r *lexCommercialRepository) ListPermissionProjects(
	ctx context.Context,
	tenantID uint64,
) ([]*types.LexPermissionProject, error) {
	var rows []*types.LexPermissionProject
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("id ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *lexCommercialRepository) UpsertPermissionSubjectMembership(
	ctx context.Context,
	membership *types.LexPermissionSubjectMembership,
) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "tenant_id"},
				{Name: "user_id"},
				{Name: "subject_type"},
				{Name: "subject_id"},
			},
			DoUpdates: clause.AssignmentColumns([]string{
				"updated_at",
			}),
		}).
		Create(membership).Error
}

func (r *lexCommercialRepository) ListPermissionSubjectMemberships(
	ctx context.Context,
	tenantID uint64,
	userID string,
) ([]*types.LexPermissionSubjectMembership, error) {
	var rows []*types.LexPermissionSubjectMembership
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Order("subject_type ASC, subject_id ASC, id ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *lexCommercialRepository) UpsertPermissionPolicy(
	ctx context.Context,
	policy *types.LexPermissionPolicy,
) error {
	if policy.ID == 0 {
		return r.db.WithContext(ctx).Create(policy).Error
	}
	tx := r.db.WithContext(ctx).
		Model(&types.LexPermissionPolicy{}).
		Where("id = ? AND tenant_id = ?", policy.ID, policy.TenantID).
		Updates(map[string]any{
			"subject_type":       policy.SubjectType,
			"subject_id":         policy.SubjectID,
			"resource_type":      policy.ResourceType,
			"resource_id":        policy.ResourceID,
			"permission":         policy.Permission,
			"effect":             policy.Effect,
			"inherit_from_type":  policy.InheritFromType,
			"inherit_from_id":    policy.InheritFromID,
			"created_by_user_id": policy.CreatedByUserID,
			"updated_at":         policy.UpdatedAt,
		})
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return ErrLexPermissionRecordNotFound
	}
	return nil
}

func (r *lexCommercialRepository) ListPermissionPolicies(
	ctx context.Context,
	tenantID uint64,
) ([]*types.LexPermissionPolicy, error) {
	var rows []*types.LexPermissionPolicy
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("id ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *lexCommercialRepository) ListPermissionPoliciesForResource(
	ctx context.Context,
	tenantID uint64,
	resourceType string,
	resourceID string,
) ([]*types.LexPermissionPolicy, error) {
	var rows []*types.LexPermissionPolicy
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND resource_type = ? AND (resource_id = ? OR resource_id = ?)",
			tenantID,
			strings.ToLower(strings.TrimSpace(resourceType)),
			strings.TrimSpace(resourceID),
			"*",
		).
		Order("id ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func ratio(numerator int64, denominator int64) float64 {
	if denominator <= 0 || numerator <= 0 {
		return 0
	}
	return float64(numerator) / float64(denominator)
}

func (r *lexCommercialRepository) CreateAnswerFeedback(ctx context.Context, feedback *types.LexAnswerFeedback) error {
	if err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "assistant_message_id"},
				{Name: "user_id"},
			},
			DoUpdates: clause.AssignmentColumns([]string{
				"tenant_id",
				"session_id",
				"user_message_id",
				"rating",
				"reason",
				"comment",
				"is_fallback",
				"updated_at",
			}),
		}).
		Create(feedback).Error; err != nil {
		return err
	}
	if feedback.ID != 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Where("assistant_message_id = ? AND user_id = ?", feedback.AssistantMessageID, feedback.UserID).
		First(feedback).Error
}

func (r *lexCommercialRepository) ListAnswerFeedback(
	ctx context.Context,
	q *interfaces.LexAnswerFeedbackQuery,
) ([]*types.LexAnswerFeedback, error) {
	limit := 50
	if q != nil && q.Limit > 0 {
		limit = q.Limit
	}
	if limit > lexAnswerFeedbackLimitMax {
		limit = lexAnswerFeedbackLimitMax
	}
	tx := r.db.WithContext(ctx).Model(&types.LexAnswerFeedback{})
	if q != nil {
		if q.TenantID > 0 {
			tx = tx.Where("tenant_id = ?", q.TenantID)
		}
		if q.SessionID != "" {
			tx = tx.Where("session_id = ?", q.SessionID)
		}
		if q.UserID != "" {
			tx = tx.Where("user_id = ?", q.UserID)
		}
		if q.Rating != "" {
			tx = tx.Where("rating = ?", q.Rating)
		}
		if q.IsFallback != nil {
			tx = tx.Where("is_fallback = ?", *q.IsFallback)
		}
		if q.AfterID > 0 {
			tx = tx.Where("id < ?", q.AfterID)
		}
	}
	var rows []*types.LexAnswerFeedback
	if err := tx.Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *lexCommercialRepository) GetAssistantMessageForFeedback(
	ctx context.Context,
	tenantID uint64,
	userID string,
	sessionID string,
	assistantMessageID string,
) (*types.Message, error) {
	var msg types.Message
	tx := r.db.WithContext(ctx).
		Model(&types.Message{}).
		Select("messages.*").
		Joins("JOIN sessions ON sessions.id = messages.session_id").
		Where("messages.id = ?", assistantMessageID).
		Where("messages.session_id = ?", sessionID).
		Where("messages.role = ?", "assistant").
		Where("sessions.tenant_id = ?", tenantID)
	if strings.TrimSpace(userID) != "" {
		tx = tx.Where("(sessions.user_id = ? OR sessions.user_id IS NULL OR sessions.user_id = '')", userID)
	}
	if err := tx.First(&msg).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrLexAnswerFeedbackMessageNotFound
		}
		return nil, err
	}
	return &msg, nil
}

func (r *lexCommercialRepository) RecalculateUsageCounters(
	ctx context.Context,
	tenantID uint64,
	period string,
	periodStart time.Time,
	periodEnd time.Time,
	limits map[string]int64,
) ([]*types.LexUsageCounter, error) {
	used, err := r.calculateUsage(ctx, tenantID, periodStart, periodEnd)
	if err != nil {
		return nil, err
	}
	metrics := []string{
		"users",
		"knowledge_spaces",
		"storage_bytes",
		"documents_count",
		"qa_count",
		"model_calls",
	}
	counters := make([]*types.LexUsageCounter, 0, len(metrics))
	for _, metric := range metrics {
		counters = append(counters, &types.LexUsageCounter{
			TenantID: tenantID,
			Period:   period,
			Metric:   metric,
			Used:     used[metric],
			Limit:    limits[metric],
		})
	}
	if len(counters) == 0 {
		return counters, nil
	}
	if err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "tenant_id"},
				{Name: "period"},
				{Name: "metric"},
			},
			DoUpdates: clause.AssignmentColumns([]string{
				"used",
				"limit",
				"updated_at",
			}),
		}).
		Create(&counters).Error; err != nil {
		return nil, err
	}
	return counters, nil
}

func (r *lexCommercialRepository) calculateUsage(
	ctx context.Context,
	tenantID uint64,
	periodStart time.Time,
	periodEnd time.Time,
) (map[string]int64, error) {
	used := map[string]int64{}
	count := func(metric string, tx *gorm.DB) error {
		var n int64
		if err := tx.Count(&n).Error; err != nil {
			return err
		}
		used[metric] = n
		return nil
	}
	if err := count("users", r.db.WithContext(ctx).
		Model(&types.TenantMember{}).
		Where("tenant_id = ? AND status = ?", tenantID, types.TenantMemberStatusActive)); err != nil {
		return nil, err
	}
	if err := count("knowledge_spaces", r.db.WithContext(ctx).
		Model(&types.KnowledgeBase{}).
		Where("tenant_id = ?", tenantID)); err != nil {
		return nil, err
	}
	if err := count("documents_count", r.db.WithContext(ctx).
		Model(&types.Knowledge{}).
		Where("tenant_id = ?", tenantID).
		Where("deleted_at IS NULL").
		Where("created_at >= ? AND created_at < ?", periodStart, periodEnd).
		Where("(parse_status IS NULL OR parse_status NOT IN ?)", []string{types.ParseStatusFailed, types.ParseStatusCancelled})); err != nil {
		return nil, err
	}
	var storageBytes int64
	if err := r.db.WithContext(ctx).
		Model(&types.Knowledge{}).
		Where("tenant_id = ?", tenantID).
		Where("deleted_at IS NULL").
		Select("COALESCE(SUM(storage_size), 0)").
		Scan(&storageBytes).Error; err != nil {
		return nil, err
	}
	used["storage_bytes"] = storageBytes
	qaScope := r.db.WithContext(ctx).
		Model(&types.Message{}).
		Joins("JOIN sessions ON sessions.id = messages.session_id").
		Where("sessions.tenant_id = ?", tenantID).
		Where("messages.created_at >= ? AND messages.created_at < ?", periodStart, periodEnd)
	if err := count("qa_count", qaScope.Session(&gorm.Session{}).Where("messages.role = ?", "user")); err != nil {
		return nil, err
	}
	if err := count("model_calls", qaScope.Session(&gorm.Session{}).Where("messages.role = ?", "assistant")); err != nil {
		return nil, err
	}
	return used, nil
}
