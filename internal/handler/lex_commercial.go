package handler

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	stderrors "errors"
	"net/http"
	"strconv"
	"time"

	apprepo "github.com/Tencent/WeKnora/internal/application/repository"
	"github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/gin-gonic/gin"
)

type LexCommercialHandler struct {
	service interfaces.LexCommercialService
}

func NewLexCommercialHandler(service interfaces.LexCommercialService) *LexCommercialHandler {
	return &LexCommercialHandler{service: service}
}

type lexPlansResponse struct {
	Success bool             `json:"success"`
	Data    []*types.LexPlan `json:"data"`
}

type lexLeadResponse struct {
	Success bool           `json:"success"`
	Data    *types.LexLead `json:"data"`
}

type lexLeadListResponse struct {
	Success    bool             `json:"success"`
	Data       []*types.LexLead `json:"data"`
	NextCursor uint64           `json:"next_cursor"`
}

type lexTenantOverviewListResponse struct {
	Success    bool                       `json:"success"`
	Data       []*types.LexTenantOverview `json:"data"`
	NextCursor uint64                     `json:"next_cursor"`
	Period     string                     `json:"period"`
}

type lexSubscriptionResponse struct {
	Success bool                         `json:"success"`
	Data    *types.LexTenantSubscription `json:"data"`
}

type lexCapabilitiesResponse struct {
	Success bool                         `json:"success"`
	Data    *types.LexTenantCapabilities `json:"data"`
}

type lexUsageListResponse struct {
	Success bool                     `json:"success"`
	Data    []*types.LexUsageCounter `json:"data"`
	Period  string                   `json:"period"`
}

type lexAddonProductListResponse struct {
	Success bool                     `json:"success"`
	Data    []*types.LexAddonProduct `json:"data"`
}

type lexAddonOrderResponse struct {
	Success bool                 `json:"success"`
	Data    *types.LexAddonOrder `json:"data"`
}

type lexAddonOrderListResponse struct {
	Success    bool                   `json:"success"`
	Data       []*types.LexAddonOrder `json:"data"`
	NextCursor uint64                 `json:"next_cursor"`
}

type lexTenantQuotaAddonListResponse struct {
	Success bool                         `json:"success"`
	Data    []*types.LexTenantQuotaAddon `json:"data"`
}

type lexAuditListResponse struct {
	Success    bool              `json:"success"`
	Data       []*types.AuditLog `json:"data"`
	NextCursor uint64            `json:"next_cursor"`
}

type lexAnswerFeedbackResponse struct {
	Success bool                     `json:"success"`
	Data    *types.LexAnswerFeedback `json:"data"`
}

type lexAnswerFeedbackListResponse struct {
	Success    bool                       `json:"success"`
	Data       []*types.LexAnswerFeedback `json:"data"`
	NextCursor uint64                     `json:"next_cursor"`
}

type lexOpsDashboardResponse struct {
	Success bool                   `json:"success"`
	Data    *types.LexOpsDashboard `json:"data"`
}

type lexAgentTemplateListResponse struct {
	Success bool                     `json:"success"`
	Data    []types.LexAgentTemplate `json:"data"`
}

type lexAgentTemplateEnablementResponse struct {
	Success bool                              `json:"success"`
	Data    *types.LexAgentTemplateEnablement `json:"data"`
}

type lexAgentTemplateEnablementListResponse struct {
	Success bool                                `json:"success"`
	Data    []*types.LexAgentTemplateEnablement `json:"data"`
}

type lexPermissionDepartmentResponse struct {
	Success bool                           `json:"success"`
	Data    *types.LexPermissionDepartment `json:"data"`
}

type lexPermissionDepartmentListResponse struct {
	Success bool                             `json:"success"`
	Data    []*types.LexPermissionDepartment `json:"data"`
}

type lexPermissionProjectResponse struct {
	Success bool                        `json:"success"`
	Data    *types.LexPermissionProject `json:"data"`
}

type lexPermissionProjectListResponse struct {
	Success bool                          `json:"success"`
	Data    []*types.LexPermissionProject `json:"data"`
}

type lexPermissionSubjectMembershipResponse struct {
	Success bool                                  `json:"success"`
	Data    *types.LexPermissionSubjectMembership `json:"data"`
}

type lexPermissionSubjectMembershipListResponse struct {
	Success bool                                    `json:"success"`
	Data    []*types.LexPermissionSubjectMembership `json:"data"`
}

type lexPermissionPolicyResponse struct {
	Success bool                       `json:"success"`
	Data    *types.LexPermissionPolicy `json:"data"`
}

type lexPermissionPolicyListResponse struct {
	Success bool                         `json:"success"`
	Data    []*types.LexPermissionPolicy `json:"data"`
}

type submitLexLeadRequest struct {
	Name           string `json:"name" binding:"required"`
	Company        string `json:"company" binding:"required"`
	Email          string `json:"email" binding:"required"`
	Phone          string `json:"phone"`
	InterestedPlan string `json:"interested_plan"`
	DeployMode     string `json:"deploy_mode"`
	Scenario       string `json:"scenario"`
	Message        string `json:"message"`
	Source         string `json:"source"`
}

type updateLexLeadRequest struct {
	Status      string `json:"status"`
	OwnerUserID string `json:"owner_user_id"`
	Notes       string `json:"notes"`
}

type updateLexSubscriptionRequest struct {
	PlanCode  string          `json:"plan_code" binding:"required"`
	Status    string          `json:"status"`
	ExpiresAt *time.Time      `json:"expires_at"`
	QuotaJSON json.RawMessage `json:"quota_json"`
	Notes     string          `json:"notes"`
}

type createLexAddonOrderRequest struct {
	TenantID        uint64 `json:"tenant_id"`
	OrderType       string `json:"order_type"`
	ProductCode     string `json:"product_code"`
	Quantity        int    `json:"quantity"`
	CurrentPlanCode string `json:"current_plan_code"`
	TargetPlanCode  string `json:"target_plan_code"`
	Notes           string `json:"notes"`
}

type rejectLexOrderRequest struct {
	Reason string `json:"reason"`
}

type refundLexOrderRequest struct {
	RefundAmountCents int64  `json:"refund_amount_cents"`
	Reason            string `json:"reason"`
}

type submitLexPlanUpgradeRequest struct {
	TargetPlanCode  string `json:"target_plan_code" binding:"required"`
	CurrentPlanCode string `json:"current_plan_code"`
	Notes           string `json:"notes"`
}

type submitLexAnswerFeedbackRequest struct {
	SessionID          string `json:"session_id" binding:"required"`
	UserMessageID      string `json:"user_message_id"`
	AssistantMessageID string `json:"assistant_message_id" binding:"required"`
	Rating             string `json:"rating" binding:"required"`
	Reason             string `json:"reason"`
	Comment            string `json:"comment"`
}

type enableLexAgentTemplateRequest struct {
	TenantID        uint64          `json:"tenant_id"`
	TemplateCode    string          `json:"template_code" binding:"required"`
	KnowledgeBaseID string          `json:"knowledge_base_id"`
	AgentID         string          `json:"agent_id"`
	Config          json.RawMessage `json:"config"`
}

type upsertLexPermissionDepartmentRequest struct {
	ID         uint64 `json:"id"`
	TenantID   uint64 `json:"tenant_id"`
	ParentID   uint64 `json:"parent_id"`
	Name       string `json:"name" binding:"required"`
	ExternalID string `json:"external_id"`
}

type upsertLexPermissionProjectRequest struct {
	ID          uint64 `json:"id"`
	TenantID    uint64 `json:"tenant_id"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type upsertLexPermissionSubjectMembershipRequest struct {
	ID          uint64 `json:"id"`
	TenantID    uint64 `json:"tenant_id"`
	UserID      string `json:"user_id" binding:"required"`
	SubjectType string `json:"subject_type" binding:"required"`
	SubjectID   string `json:"subject_id" binding:"required"`
}

type upsertLexPermissionPolicyRequest struct {
	ID              uint64 `json:"id"`
	TenantID        uint64 `json:"tenant_id"`
	SubjectType     string `json:"subject_type" binding:"required"`
	SubjectID       string `json:"subject_id" binding:"required"`
	ResourceType    string `json:"resource_type" binding:"required"`
	ResourceID      string `json:"resource_id" binding:"required"`
	Permission      string `json:"permission" binding:"required"`
	Effect          string `json:"effect"`
	InheritFromType string `json:"inherit_from_type"`
	InheritFromID   string `json:"inherit_from_id"`
}

func (h *LexCommercialHandler) ListPublicPlans(c *gin.Context) {
	plans, err := h.service.ListPublicPlans(c.Request.Context())
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexPlansResponse{Success: true, Data: plans})
}

func (h *LexCommercialHandler) SubmitLead(c *gin.Context) {
	var req submitLexLeadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid lead parameters").WithDetails(err.Error()))
		return
	}
	lead, err := h.service.SubmitLead(c.Request.Context(), &types.LexLead{
		Name:           req.Name,
		Company:        req.Company,
		Email:          req.Email,
		Phone:          req.Phone,
		InterestedPlan: req.InterestedPlan,
		DeployMode:     req.DeployMode,
		Scenario:       req.Scenario,
		Message:        req.Message,
		Source:         req.Source,
	})
	if err != nil {
		c.Error(errors.NewValidationError(err.Error()))
		return
	}
	c.JSON(http.StatusCreated, lexLeadResponse{Success: true, Data: lead})
}

func (h *LexCommercialHandler) SubmitCurrentTenantPlanUpgradeRequest(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	var req submitLexPlanUpgradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid upgrade request parameters").WithDetails(err.Error()))
		return
	}
	lead, err := h.service.SubmitPlanUpgradeRequest(c.Request.Context(), &interfaces.LexPlanUpgradeRequestInput{
		TenantID:        tenantID,
		CurrentPlanCode: req.CurrentPlanCode,
		TargetPlanCode:  req.TargetPlanCode,
		Notes:           req.Notes,
	})
	if err != nil {
		if stderrors.Is(err, apprepo.ErrLexPlanNotFound) {
			c.Error(errors.NewValidationError("plan not found"))
			return
		}
		c.Error(errors.NewValidationError(err.Error()))
		return
	}
	c.JSON(http.StatusCreated, lexLeadResponse{Success: true, Data: lead})
}

func (h *LexCommercialHandler) ListTenantOverviews(c *gin.Context) {
	q, ok := parseLexTenantOverviewQuery(c)
	if !ok {
		return
	}
	rows, err := h.service.ListTenantOverviews(c.Request.Context(), q)
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	var nextCursor uint64
	if n := len(rows); n > 0 {
		nextCursor = rows[n-1].TenantID
	}
	c.JSON(http.StatusOK, lexTenantOverviewListResponse{
		Success:    true,
		Data:       rows,
		NextCursor: nextCursor,
		Period:     q.Period,
	})
}

func (h *LexCommercialHandler) ListLeads(c *gin.Context) {
	q := parseLexLeadQuery(c)
	leads, err := h.service.ListLeads(c.Request.Context(), q)
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	var nextCursor uint64
	if n := len(leads); n > 0 {
		nextCursor = leads[n-1].ID
	}
	c.JSON(http.StatusOK, lexLeadListResponse{Success: true, Data: leads, NextCursor: nextCursor})
}

func (h *LexCommercialHandler) ExportLeads(c *gin.Context) {
	q := parseLexLeadQuery(c)
	leads, err := h.service.ExportLeads(c.Request.Context(), q)
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	body, err := encodeLexLeadsCSV(leads)
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	c.Header("Content-Disposition", `attachment; filename="lex-leads.csv"`)
	c.Data(http.StatusOK, "text/csv; charset=utf-8", body)
}

func (h *LexCommercialHandler) UpdateLead(c *gin.Context) {
	leadID, err := strconv.ParseUint(c.Param("lead_id"), 10, 64)
	if err != nil || leadID == 0 {
		c.Error(errors.NewValidationError("invalid lead_id"))
		return
	}
	var req updateLexLeadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid lead update parameters").WithDetails(err.Error()))
		return
	}
	lead, err := h.service.UpdateLead(c.Request.Context(), leadID, &interfaces.LexLeadUpdate{
		Status:      req.Status,
		OwnerUserID: req.OwnerUserID,
		Notes:       req.Notes,
	})
	if err != nil {
		if stderrors.Is(err, apprepo.ErrLexLeadNotFound) {
			c.Error(errors.NewNotFoundError("lead not found"))
			return
		}
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexLeadResponse{Success: true, Data: lead})
}

func (h *LexCommercialHandler) GetTenantSubscription(c *gin.Context) {
	tenantID, ok := parseLexTenantID(c)
	if !ok {
		return
	}
	sub, err := h.service.GetTenantSubscription(c.Request.Context(), tenantID)
	if err != nil {
		if stderrors.Is(err, apprepo.ErrLexTenantSubscriptionNotFound) {
			c.Error(errors.NewNotFoundError("subscription not found"))
			return
		}
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexSubscriptionResponse{Success: true, Data: sub})
}

func (h *LexCommercialHandler) GetCurrentTenantSubscription(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	sub, err := h.service.GetTenantSubscription(c.Request.Context(), tenantID)
	if err != nil {
		if stderrors.Is(err, apprepo.ErrLexTenantSubscriptionNotFound) {
			c.Error(errors.NewNotFoundError("subscription not found"))
			return
		}
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexSubscriptionResponse{Success: true, Data: sub})
}

func (h *LexCommercialHandler) GetCurrentTenantCapabilities(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	caps, err := h.service.GetTenantCapabilities(c.Request.Context(), tenantID)
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexCapabilitiesResponse{Success: true, Data: caps})
}

func (h *LexCommercialHandler) GetTenantCapabilities(c *gin.Context) {
	tenantID, ok := parseLexTenantID(c)
	if !ok {
		return
	}
	caps, err := h.service.GetTenantCapabilities(c.Request.Context(), tenantID)
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexCapabilitiesResponse{Success: true, Data: caps})
}

func (h *LexCommercialHandler) UpdateTenantSubscription(c *gin.Context) {
	tenantID, ok := parseLexTenantID(c)
	if !ok {
		return
	}
	var req updateLexSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid subscription parameters").WithDetails(err.Error()))
		return
	}
	sub, err := h.service.UpdateTenantSubscription(c.Request.Context(), tenantID, &interfaces.LexSubscriptionUpdate{
		PlanCode:  req.PlanCode,
		Status:    req.Status,
		ExpiresAt: req.ExpiresAt,
		QuotaJSON: types.JSON(req.QuotaJSON),
		Notes:     req.Notes,
	})
	if err != nil {
		if stderrors.Is(err, apprepo.ErrLexPlanNotFound) {
			c.Error(errors.NewValidationError("plan not found"))
			return
		}
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexSubscriptionResponse{Success: true, Data: sub})
}

func (h *LexCommercialHandler) ListUsageCounters(c *gin.Context) {
	tenantID, ok := parseLexTenantID(c)
	if !ok {
		return
	}
	period := c.Query("period")
	counters, err := h.service.ListUsageCounters(c.Request.Context(), tenantID, period)
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexUsageListResponse{Success: true, Data: counters, Period: period})
}

func (h *LexCommercialHandler) ListAddonProducts(c *gin.Context) {
	products, err := h.service.ListAddonProducts(c.Request.Context())
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexAddonProductListResponse{Success: true, Data: products})
}

func (h *LexCommercialHandler) CreateCurrentTenantAddonOrder(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	var req createLexAddonOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid addon order parameters").WithDetails(err.Error()))
		return
	}
	h.createAddonOrder(c, &interfaces.LexAddonOrderCreateInput{
		TenantID:    tenantID,
		OrderType:   "addon",
		ProductCode: req.ProductCode,
		Quantity:    req.Quantity,
		Notes:       req.Notes,
	})
}

func (h *LexCommercialHandler) CreateAddonOrder(c *gin.Context) {
	var req createLexAddonOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid addon order parameters").WithDetails(err.Error()))
		return
	}
	h.createAddonOrder(c, &interfaces.LexAddonOrderCreateInput{
		TenantID:    req.TenantID,
		OrderType:   "addon",
		ProductCode: req.ProductCode,
		Quantity:    req.Quantity,
		Notes:       req.Notes,
	})
}

func (h *LexCommercialHandler) createAddonOrder(c *gin.Context, input *interfaces.LexAddonOrderCreateInput) {
	order, err := h.service.CreateAddonOrder(c.Request.Context(), input)
	if err != nil {
		if stderrors.Is(err, apprepo.ErrLexAddonProductNotFound) {
			c.Error(errors.NewValidationError("addon product not found"))
			return
		}
		c.Error(errors.NewValidationError(err.Error()))
		return
	}
	c.JSON(http.StatusCreated, lexAddonOrderResponse{Success: true, Data: order})
}

func (h *LexCommercialHandler) CreateCurrentTenantOrder(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	var req createLexAddonOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid order parameters").WithDetails(err.Error()))
		return
	}
	h.createOrder(c, &interfaces.LexAddonOrderCreateInput{
		TenantID:        tenantID,
		OrderType:       req.OrderType,
		ProductCode:     req.ProductCode,
		Quantity:        req.Quantity,
		CurrentPlanCode: req.CurrentPlanCode,
		TargetPlanCode:  req.TargetPlanCode,
		Notes:           req.Notes,
	})
}

func (h *LexCommercialHandler) CreateOrder(c *gin.Context) {
	var req createLexAddonOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid order parameters").WithDetails(err.Error()))
		return
	}
	h.createOrder(c, &interfaces.LexAddonOrderCreateInput{
		TenantID:        req.TenantID,
		OrderType:       req.OrderType,
		ProductCode:     req.ProductCode,
		Quantity:        req.Quantity,
		CurrentPlanCode: req.CurrentPlanCode,
		TargetPlanCode:  req.TargetPlanCode,
		Notes:           req.Notes,
	})
}

func (h *LexCommercialHandler) createOrder(c *gin.Context, input *interfaces.LexAddonOrderCreateInput) {
	order, err := h.service.CreateOrder(c.Request.Context(), input)
	if err != nil {
		if stderrors.Is(err, apprepo.ErrLexAddonProductNotFound) {
			c.Error(errors.NewValidationError("addon product not found"))
			return
		}
		if stderrors.Is(err, apprepo.ErrLexPlanNotFound) {
			c.Error(errors.NewValidationError("plan not found"))
			return
		}
		c.Error(errors.NewValidationError(err.Error()))
		return
	}
	c.JSON(http.StatusCreated, lexAddonOrderResponse{Success: true, Data: order})
}

func (h *LexCommercialHandler) ListCurrentTenantAddonOrders(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	q, ok := parseLexAddonOrderQuery(c)
	if !ok {
		return
	}
	q.TenantID = tenantID
	h.listAddonOrders(c, q)
}

func (h *LexCommercialHandler) ListCurrentTenantOrders(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	q, ok := parseLexAddonOrderQuery(c)
	if !ok {
		return
	}
	q.TenantID = tenantID
	h.listAddonOrders(c, q)
}

func (h *LexCommercialHandler) ListCurrentTenantQuotaAddons(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	h.listTenantQuotaAddons(c, tenantID)
}

func (h *LexCommercialHandler) ListTenantQuotaAddons(c *gin.Context) {
	tenantID, ok := parseOptionalLexTenantID(c)
	if !ok {
		return
	}
	h.listTenantQuotaAddons(c, tenantID)
}

func (h *LexCommercialHandler) listTenantQuotaAddons(c *gin.Context, tenantID uint64) {
	rows, err := h.service.ListTenantQuotaAddons(c.Request.Context(), tenantID)
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexTenantQuotaAddonListResponse{Success: true, Data: rows})
}

func (h *LexCommercialHandler) ListAddonOrders(c *gin.Context) {
	q, ok := parseLexAddonOrderQuery(c)
	if !ok {
		return
	}
	h.listAddonOrders(c, q)
}

func (h *LexCommercialHandler) ListOrders(c *gin.Context) {
	q, ok := parseLexAddonOrderQuery(c)
	if !ok {
		return
	}
	h.listAddonOrders(c, q)
}

func (h *LexCommercialHandler) listAddonOrders(c *gin.Context, q *interfaces.LexAddonOrderQuery) {
	rows, err := h.service.ListAddonOrders(c.Request.Context(), q)
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	var nextCursor uint64
	if n := len(rows); n > 0 {
		nextCursor = rows[n-1].ID
	}
	c.JSON(http.StatusOK, lexAddonOrderListResponse{Success: true, Data: rows, NextCursor: nextCursor})
}

func (h *LexCommercialHandler) ConfirmAddonOrder(c *gin.Context) {
	orderID, ok := parseLexAddonOrderID(c)
	if !ok {
		return
	}
	actor, _ := types.UserIDFromContext(c.Request.Context())
	order, err := h.service.ConfirmAddonOrder(c.Request.Context(), orderID, actor)
	if err != nil {
		h.handleAddonOrderMutationError(c, err)
		return
	}
	c.JSON(http.StatusOK, lexAddonOrderResponse{Success: true, Data: order})
}

func (h *LexCommercialHandler) CancelAddonOrder(c *gin.Context) {
	orderID, ok := parseLexAddonOrderID(c)
	if !ok {
		return
	}
	actor, _ := types.UserIDFromContext(c.Request.Context())
	order, err := h.service.CancelAddonOrder(c.Request.Context(), orderID, actor)
	if err != nil {
		h.handleAddonOrderMutationError(c, err)
		return
	}
	c.JSON(http.StatusOK, lexAddonOrderResponse{Success: true, Data: order})
}

func (h *LexCommercialHandler) CancelCurrentTenantOrder(c *gin.Context) {
	if _, ok := currentLexTenantID(c); !ok {
		return
	}
	orderID, ok := parseLexAddonOrderID(c)
	if !ok {
		return
	}
	actor, _ := types.UserIDFromContext(c.Request.Context())
	order, err := h.service.CancelAddonOrder(c.Request.Context(), orderID, actor)
	if err != nil {
		h.handleAddonOrderMutationError(c, err)
		return
	}
	c.JSON(http.StatusOK, lexAddonOrderResponse{Success: true, Data: order})
}

func (h *LexCommercialHandler) RejectOrder(c *gin.Context) {
	orderID, ok := parseLexAddonOrderID(c)
	if !ok {
		return
	}
	var req rejectLexOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid reject parameters").WithDetails(err.Error()))
		return
	}
	actor, _ := types.UserIDFromContext(c.Request.Context())
	order, err := h.service.RejectOrder(c.Request.Context(), &interfaces.LexOrderRejectInput{
		OrderID: orderID,
		Reason:  req.Reason,
	}, actor)
	if err != nil {
		h.handleAddonOrderMutationError(c, err)
		return
	}
	c.JSON(http.StatusOK, lexAddonOrderResponse{Success: true, Data: order})
}

func (h *LexCommercialHandler) RefundOrder(c *gin.Context) {
	orderID, ok := parseLexAddonOrderID(c)
	if !ok {
		return
	}
	var req refundLexOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid refund parameters").WithDetails(err.Error()))
		return
	}
	actor, _ := types.UserIDFromContext(c.Request.Context())
	order, err := h.service.RefundOrder(c.Request.Context(), &interfaces.LexOrderRefundInput{
		OrderID:           orderID,
		RefundAmountCents: req.RefundAmountCents,
		Reason:            req.Reason,
	}, actor)
	if err != nil {
		h.handleAddonOrderMutationError(c, err)
		return
	}
	c.JSON(http.StatusOK, lexAddonOrderResponse{Success: true, Data: order})
}

func (h *LexCommercialHandler) handleAddonOrderMutationError(c *gin.Context, err error) {
	if stderrors.Is(err, apprepo.ErrLexAddonOrderNotFound) {
		c.Error(errors.NewNotFoundError("addon order not found"))
		return
	}
	if stderrors.Is(err, apprepo.ErrLexAddonProductNotFound) {
		c.Error(errors.NewValidationError("addon product not found"))
		return
	}
	c.Error(errors.NewValidationError(err.Error()))
}

func (h *LexCommercialHandler) ListCurrentTenantUsageCounters(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	period := c.Query("period")
	counters, err := h.service.ListUsageCounters(c.Request.Context(), tenantID, period)
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexUsageListResponse{Success: true, Data: counters, Period: period})
}

func (h *LexCommercialHandler) RecalculateCurrentTenantUsage(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	h.recalculateUsageForTenant(c, tenantID)
}

func (h *LexCommercialHandler) ListCommercialAudit(c *gin.Context) {
	q, ok := parseLexAuditQuery(c)
	if !ok {
		return
	}
	h.listCommercialAudit(c, q)
}

func (h *LexCommercialHandler) ListCurrentTenantCommercialAudit(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	q, ok := parseLexAuditQuery(c)
	if !ok {
		return
	}
	q.TenantID = &tenantID
	h.listCommercialAudit(c, q)
}

func (h *LexCommercialHandler) listCommercialAudit(c *gin.Context, q *interfaces.LexAuditQuery) {
	entries, err := h.service.ListCommercialAudit(c.Request.Context(), q)
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	var nextCursor uint64
	if n := len(entries); n > 0 {
		nextCursor = entries[n-1].ID
	}
	c.JSON(http.StatusOK, lexAuditListResponse{Success: true, Data: entries, NextCursor: nextCursor})
}

func (h *LexCommercialHandler) GetOpsDashboard(c *gin.Context) {
	q, ok := parseLexOpsDashboardQuery(c)
	if !ok {
		return
	}
	h.getOpsDashboard(c, q)
}

func (h *LexCommercialHandler) GetCurrentTenantOpsDashboard(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	q, ok := parseLexOpsDashboardQuery(c)
	if !ok {
		return
	}
	q.TenantID = &tenantID
	h.getOpsDashboard(c, q)
}

func (h *LexCommercialHandler) getOpsDashboard(c *gin.Context, q *interfaces.LexOpsDashboardQuery) {
	dashboard, err := h.service.GetOpsDashboard(c.Request.Context(), q)
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexOpsDashboardResponse{Success: true, Data: dashboard})
}

func (h *LexCommercialHandler) ListAgentTemplates(c *gin.Context) {
	templates, err := h.service.ListAgentTemplates(c.Request.Context())
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexAgentTemplateListResponse{Success: true, Data: templates})
}

func (h *LexCommercialHandler) EnableAgentTemplate(c *gin.Context) {
	var req enableLexAgentTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid template enable parameters").WithDetails(err.Error()))
		return
	}
	config := types.JSON(req.Config)
	if len(config) == 0 {
		config = types.JSON(`{}`)
	}
	enablement, err := h.service.EnableAgentTemplate(c.Request.Context(), &interfaces.LexAgentTemplateEnableRequest{
		TenantID:        req.TenantID,
		TemplateCode:    req.TemplateCode,
		KnowledgeBaseID: req.KnowledgeBaseID,
		AgentID:         req.AgentID,
		Config:          config,
	})
	if err != nil {
		c.Error(errors.NewValidationError(err.Error()))
		return
	}
	c.JSON(http.StatusCreated, lexAgentTemplateEnablementResponse{Success: true, Data: enablement})
}

func (h *LexCommercialHandler) EnableCurrentTenantAgentTemplate(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	var req enableLexAgentTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid template enable parameters").WithDetails(err.Error()))
		return
	}
	config := types.JSON(req.Config)
	if len(config) == 0 {
		config = types.JSON(`{}`)
	}
	enablement, err := h.service.EnableAgentTemplate(c.Request.Context(), &interfaces.LexAgentTemplateEnableRequest{
		TenantID:        tenantID,
		TemplateCode:    req.TemplateCode,
		KnowledgeBaseID: req.KnowledgeBaseID,
		AgentID:         req.AgentID,
		Config:          config,
	})
	if err != nil {
		c.Error(errors.NewValidationError(err.Error()))
		return
	}
	c.JSON(http.StatusCreated, lexAgentTemplateEnablementResponse{Success: true, Data: enablement})
}

func (h *LexCommercialHandler) ListAgentTemplateEnablements(c *gin.Context) {
	tenantID, ok := parseOptionalLexTenantID(c)
	if !ok {
		return
	}
	h.listAgentTemplateEnablements(c, tenantID)
}

func (h *LexCommercialHandler) ListCurrentTenantAgentTemplateEnablements(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	h.listAgentTemplateEnablements(c, tenantID)
}

func (h *LexCommercialHandler) listAgentTemplateEnablements(c *gin.Context, tenantID uint64) {
	rows, err := h.service.ListAgentTemplateEnablements(c.Request.Context(), tenantID)
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexAgentTemplateEnablementListResponse{Success: true, Data: rows})
}

func (h *LexCommercialHandler) UpsertPermissionDepartment(c *gin.Context) {
	var req upsertLexPermissionDepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid permission department parameters").WithDetails(err.Error()))
		return
	}
	row, err := h.service.UpsertPermissionDepartment(c.Request.Context(), &interfaces.LexPermissionDepartmentInput{
		ID:         req.ID,
		TenantID:   req.TenantID,
		ParentID:   req.ParentID,
		Name:       req.Name,
		ExternalID: req.ExternalID,
	})
	if err != nil {
		c.Error(errors.NewValidationError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexPermissionDepartmentResponse{Success: true, Data: row})
}

func (h *LexCommercialHandler) UpsertCurrentTenantPermissionDepartment(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	var req upsertLexPermissionDepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid permission department parameters").WithDetails(err.Error()))
		return
	}
	req.TenantID = tenantID
	row, err := h.service.UpsertPermissionDepartment(c.Request.Context(), &interfaces.LexPermissionDepartmentInput{
		ID:         req.ID,
		TenantID:   req.TenantID,
		ParentID:   req.ParentID,
		Name:       req.Name,
		ExternalID: req.ExternalID,
	})
	if err != nil {
		c.Error(errors.NewValidationError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexPermissionDepartmentResponse{Success: true, Data: row})
}

func (h *LexCommercialHandler) ListPermissionDepartments(c *gin.Context) {
	tenantID, ok := parseOptionalLexTenantID(c)
	if !ok {
		return
	}
	h.listPermissionDepartments(c, tenantID)
}

func (h *LexCommercialHandler) ListCurrentTenantPermissionDepartments(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	h.listPermissionDepartments(c, tenantID)
}

func (h *LexCommercialHandler) listPermissionDepartments(c *gin.Context, tenantID uint64) {
	rows, err := h.service.ListPermissionDepartments(c.Request.Context(), tenantID)
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexPermissionDepartmentListResponse{Success: true, Data: rows})
}

func (h *LexCommercialHandler) UpsertPermissionProject(c *gin.Context) {
	var req upsertLexPermissionProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid permission project parameters").WithDetails(err.Error()))
		return
	}
	row, err := h.service.UpsertPermissionProject(c.Request.Context(), &interfaces.LexPermissionProjectInput{
		ID:          req.ID,
		TenantID:    req.TenantID,
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		c.Error(errors.NewValidationError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexPermissionProjectResponse{Success: true, Data: row})
}

func (h *LexCommercialHandler) UpsertCurrentTenantPermissionProject(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	var req upsertLexPermissionProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid permission project parameters").WithDetails(err.Error()))
		return
	}
	req.TenantID = tenantID
	row, err := h.service.UpsertPermissionProject(c.Request.Context(), &interfaces.LexPermissionProjectInput{
		ID:          req.ID,
		TenantID:    req.TenantID,
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		c.Error(errors.NewValidationError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexPermissionProjectResponse{Success: true, Data: row})
}

func (h *LexCommercialHandler) ListPermissionProjects(c *gin.Context) {
	tenantID, ok := parseOptionalLexTenantID(c)
	if !ok {
		return
	}
	h.listPermissionProjects(c, tenantID)
}

func (h *LexCommercialHandler) ListCurrentTenantPermissionProjects(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	h.listPermissionProjects(c, tenantID)
}

func (h *LexCommercialHandler) listPermissionProjects(c *gin.Context, tenantID uint64) {
	rows, err := h.service.ListPermissionProjects(c.Request.Context(), tenantID)
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexPermissionProjectListResponse{Success: true, Data: rows})
}

func (h *LexCommercialHandler) UpsertPermissionSubjectMembership(c *gin.Context) {
	var req upsertLexPermissionSubjectMembershipRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid permission membership parameters").WithDetails(err.Error()))
		return
	}
	row, err := h.service.UpsertPermissionSubjectMembership(c.Request.Context(), &interfaces.LexPermissionSubjectMembershipInput{
		ID:          req.ID,
		TenantID:    req.TenantID,
		UserID:      req.UserID,
		SubjectType: req.SubjectType,
		SubjectID:   req.SubjectID,
	})
	if err != nil {
		c.Error(errors.NewValidationError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexPermissionSubjectMembershipResponse{Success: true, Data: row})
}

func (h *LexCommercialHandler) UpsertCurrentTenantPermissionSubjectMembership(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	var req upsertLexPermissionSubjectMembershipRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid permission membership parameters").WithDetails(err.Error()))
		return
	}
	req.TenantID = tenantID
	row, err := h.service.UpsertPermissionSubjectMembership(c.Request.Context(), &interfaces.LexPermissionSubjectMembershipInput{
		ID:          req.ID,
		TenantID:    req.TenantID,
		UserID:      req.UserID,
		SubjectType: req.SubjectType,
		SubjectID:   req.SubjectID,
	})
	if err != nil {
		c.Error(errors.NewValidationError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexPermissionSubjectMembershipResponse{Success: true, Data: row})
}

func (h *LexCommercialHandler) ListPermissionSubjectMemberships(c *gin.Context) {
	tenantID, ok := parseOptionalLexTenantID(c)
	if !ok {
		return
	}
	userID := c.Query("user_id")
	h.listPermissionSubjectMemberships(c, tenantID, userID)
}

func (h *LexCommercialHandler) ListCurrentTenantPermissionSubjectMemberships(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	userID := c.Query("user_id")
	h.listPermissionSubjectMemberships(c, tenantID, userID)
}

func (h *LexCommercialHandler) listPermissionSubjectMemberships(c *gin.Context, tenantID uint64, userID string) {
	rows, err := h.service.ListPermissionSubjectMemberships(c.Request.Context(), tenantID, userID)
	if err != nil {
		c.Error(errors.NewValidationError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexPermissionSubjectMembershipListResponse{Success: true, Data: rows})
}

func (h *LexCommercialHandler) UpsertPermissionPolicy(c *gin.Context) {
	var req upsertLexPermissionPolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid permission policy parameters").WithDetails(err.Error()))
		return
	}
	row, err := h.service.UpsertPermissionPolicy(c.Request.Context(), &interfaces.LexPermissionPolicyInput{
		ID:              req.ID,
		TenantID:        req.TenantID,
		SubjectType:     req.SubjectType,
		SubjectID:       req.SubjectID,
		ResourceType:    req.ResourceType,
		ResourceID:      req.ResourceID,
		Permission:      req.Permission,
		Effect:          req.Effect,
		InheritFromType: req.InheritFromType,
		InheritFromID:   req.InheritFromID,
	})
	if err != nil {
		c.Error(errors.NewValidationError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexPermissionPolicyResponse{Success: true, Data: row})
}

func (h *LexCommercialHandler) UpsertCurrentTenantPermissionPolicy(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	var req upsertLexPermissionPolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid permission policy parameters").WithDetails(err.Error()))
		return
	}
	req.TenantID = tenantID
	row, err := h.service.UpsertPermissionPolicy(c.Request.Context(), &interfaces.LexPermissionPolicyInput{
		ID:              req.ID,
		TenantID:        req.TenantID,
		SubjectType:     req.SubjectType,
		SubjectID:       req.SubjectID,
		ResourceType:    req.ResourceType,
		ResourceID:      req.ResourceID,
		Permission:      req.Permission,
		Effect:          req.Effect,
		InheritFromType: req.InheritFromType,
		InheritFromID:   req.InheritFromID,
	})
	if err != nil {
		c.Error(errors.NewValidationError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexPermissionPolicyResponse{Success: true, Data: row})
}

func (h *LexCommercialHandler) ListPermissionPolicies(c *gin.Context) {
	tenantID, ok := parseOptionalLexTenantID(c)
	if !ok {
		return
	}
	h.listPermissionPolicies(c, tenantID)
}

func (h *LexCommercialHandler) ListCurrentTenantPermissionPolicies(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	h.listPermissionPolicies(c, tenantID)
}

func (h *LexCommercialHandler) listPermissionPolicies(c *gin.Context, tenantID uint64) {
	rows, err := h.service.ListPermissionPolicies(c.Request.Context(), tenantID)
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexPermissionPolicyListResponse{Success: true, Data: rows})
}

func (h *LexCommercialHandler) SubmitAnswerFeedback(c *gin.Context) {
	var req submitLexAnswerFeedbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewValidationError("invalid feedback parameters").WithDetails(err.Error()))
		return
	}
	feedback, err := h.service.SubmitAnswerFeedback(c.Request.Context(), &interfaces.LexAnswerFeedbackInput{
		SessionID:          req.SessionID,
		UserMessageID:      req.UserMessageID,
		AssistantMessageID: req.AssistantMessageID,
		Rating:             req.Rating,
		Reason:             req.Reason,
		Comment:            req.Comment,
	})
	if err != nil {
		if stderrors.Is(err, apprepo.ErrLexAnswerFeedbackMessageNotFound) {
			c.Error(errors.NewNotFoundError("assistant message not found"))
			return
		}
		c.Error(errors.NewValidationError(err.Error()))
		return
	}
	c.JSON(http.StatusCreated, lexAnswerFeedbackResponse{Success: true, Data: feedback})
}

func (h *LexCommercialHandler) ListAnswerFeedback(c *gin.Context) {
	q, ok := parseLexAnswerFeedbackQuery(c)
	if !ok {
		return
	}
	h.listAnswerFeedback(c, q)
}

func (h *LexCommercialHandler) ListCurrentTenantAnswerFeedback(c *gin.Context) {
	tenantID, ok := currentLexTenantID(c)
	if !ok {
		return
	}
	q, ok := parseLexAnswerFeedbackQuery(c)
	if !ok {
		return
	}
	q.TenantID = tenantID
	h.listAnswerFeedback(c, q)
}

func (h *LexCommercialHandler) listAnswerFeedback(c *gin.Context, q *interfaces.LexAnswerFeedbackQuery) {
	rows, err := h.service.ListAnswerFeedback(c.Request.Context(), q)
	if err != nil {
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	var nextCursor uint64
	if n := len(rows); n > 0 {
		nextCursor = rows[n-1].ID
	}
	c.JSON(http.StatusOK, lexAnswerFeedbackListResponse{Success: true, Data: rows, NextCursor: nextCursor})
}

func (h *LexCommercialHandler) RecalculateUsage(c *gin.Context) {
	tenantID, ok := parseLexTenantID(c)
	if !ok {
		return
	}
	h.recalculateUsageForTenant(c, tenantID)
}

func (h *LexCommercialHandler) recalculateUsageForTenant(c *gin.Context, tenantID uint64) {
	period := c.Query("period")
	counters, err := h.service.RecalculateUsage(c.Request.Context(), tenantID, period)
	if err != nil {
		if stderrors.Is(err, apprepo.ErrLexTenantSubscriptionNotFound) {
			c.Error(errors.NewNotFoundError("subscription not found"))
			return
		}
		if stderrors.Is(err, apprepo.ErrLexPlanNotFound) {
			c.Error(errors.NewValidationError("plan not found"))
			return
		}
		logger.Error(c.Request.Context(), err)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, lexUsageListResponse{Success: true, Data: counters, Period: period})
}

func parseLexAnswerFeedbackQuery(c *gin.Context) (*interfaces.LexAnswerFeedbackQuery, bool) {
	q := &interfaces.LexAnswerFeedbackQuery{
		SessionID: c.Query("session_id"),
		UserID:    c.Query("user_id"),
		Rating:    c.Query("rating"),
	}
	if raw := c.Query("tenant_id"); raw != "" {
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			c.Error(errors.NewValidationError("invalid tenant_id"))
			return nil, false
		}
		q.TenantID = v
	}
	if raw := c.Query("is_fallback"); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			c.Error(errors.NewValidationError("invalid is_fallback"))
			return nil, false
		}
		q.IsFallback = &v
	}
	if raw := c.Query("after_id"); raw != "" {
		if v, err := strconv.ParseUint(raw, 10, 64); err == nil {
			q.AfterID = v
		}
	}
	if raw := c.Query("limit"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			q.Limit = v
		}
	}
	return q, true
}

func parseLexTenantOverviewQuery(c *gin.Context) (*interfaces.LexTenantOverviewQuery, bool) {
	q := &interfaces.LexTenantOverviewQuery{
		Keyword: c.Query("keyword"),
		Plan:    c.Query("plan"),
		Status:  c.Query("status"),
		Period:  c.Query("period"),
	}
	if raw := c.Query("tenant_id"); raw != "" {
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			c.Error(errors.NewValidationError("invalid tenant_id"))
			return nil, false
		}
		q.TenantID = v
	}
	if raw := c.Query("after_id"); raw != "" {
		if v, err := strconv.ParseUint(raw, 10, 64); err == nil {
			q.AfterID = v
		}
	}
	if raw := c.Query("limit"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			q.Limit = v
		}
	}
	return q, true
}

func parseLexTenantID(c *gin.Context) (uint64, bool) {
	tenantID, err := strconv.ParseUint(c.Param("tenant_id"), 10, 64)
	if err != nil || tenantID == 0 {
		c.Error(errors.NewValidationError("invalid tenant_id"))
		return 0, false
	}
	return tenantID, true
}

func parseLexAddonOrderID(c *gin.Context) (uint64, bool) {
	orderID, err := strconv.ParseUint(c.Param("order_id"), 10, 64)
	if err != nil || orderID == 0 {
		c.Error(errors.NewValidationError("invalid order_id"))
		return 0, false
	}
	return orderID, true
}

func parseLexAddonOrderQuery(c *gin.Context) (*interfaces.LexAddonOrderQuery, bool) {
	q := &interfaces.LexAddonOrderQuery{
		OrderType:   c.Query("order_type"),
		ProductCode: c.Query("product_code"),
		Status:      c.Query("status"),
	}
	if raw := c.Query("tenant_id"); raw != "" {
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			c.Error(errors.NewValidationError("invalid tenant_id"))
			return nil, false
		}
		q.TenantID = v
	}
	if raw := c.Query("after_id"); raw != "" {
		if v, err := strconv.ParseUint(raw, 10, 64); err == nil {
			q.AfterID = v
		}
	}
	if raw := c.Query("limit"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			q.Limit = v
		}
	}
	return q, true
}

func parseOptionalLexTenantID(c *gin.Context) (uint64, bool) {
	if raw := c.Query("tenant_id"); raw != "" {
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			c.Error(errors.NewValidationError("invalid tenant_id"))
			return 0, false
		}
		return v, true
	}
	return currentLexTenantID(c)
}

func currentLexTenantID(c *gin.Context) (uint64, bool) {
	if tenantID, ok := types.TenantIDFromContext(c.Request.Context()); ok && tenantID != 0 {
		return tenantID, true
	}
	if tenantID := c.GetUint64(types.TenantIDContextKey.String()); tenantID != 0 {
		return tenantID, true
	}
	c.Error(errors.NewUnauthorizedError("tenant context missing"))
	return 0, false
}

func parseLexLeadQuery(c *gin.Context) *interfaces.LexLeadQuery {
	q := &interfaces.LexLeadQuery{
		Status:  c.Query("status"),
		Plan:    c.Query("plan"),
		Keyword: c.Query("keyword"),
	}
	if raw := c.Query("after_id"); raw != "" {
		if v, err := strconv.ParseUint(raw, 10, 64); err == nil {
			q.AfterID = v
		}
	}
	if raw := c.Query("limit"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			q.Limit = v
		}
	}
	return q
}

func parseLexAuditQuery(c *gin.Context) (*interfaces.LexAuditQuery, bool) {
	q := &interfaces.LexAuditQuery{
		Action:          types.AuditAction(c.Query("action")),
		Outcome:         types.AuditOutcome(c.Query("outcome")),
		ActorUserID:     c.Query("actor"),
		KnowledgeBaseID: c.Query("kb_id"),
		TargetType:      c.Query("target_type"),
		TargetID:        c.Query("target_id"),
	}
	if raw := c.Query("tenant_id"); raw != "" {
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			c.Error(errors.NewValidationError("invalid tenant_id"))
			return nil, false
		}
		q.TenantID = &v
	}
	if raw := c.Query("after_id"); raw != "" {
		if v, err := strconv.ParseUint(raw, 10, 64); err == nil {
			q.AfterID = v
		}
	}
	if raw := c.Query("limit"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			q.Limit = v
		}
	}
	if raw := c.Query("started_at"); raw != "" {
		v, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			c.Error(errors.NewValidationError("started_at must use RFC3339"))
			return nil, false
		}
		q.StartedAt = &v
	}
	if raw := c.Query("ended_at"); raw != "" {
		v, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			c.Error(errors.NewValidationError("ended_at must use RFC3339"))
			return nil, false
		}
		q.EndedAt = &v
	}
	return q, true
}

func parseLexOpsDashboardQuery(c *gin.Context) (*interfaces.LexOpsDashboardQuery, bool) {
	q := &interfaces.LexOpsDashboardQuery{
		Period: c.Query("period"),
	}
	if raw := c.Query("tenant_id"); raw != "" {
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			c.Error(errors.NewValidationError("invalid tenant_id"))
			return nil, false
		}
		q.TenantID = &v
	}
	if raw := c.Query("limit"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			q.Limit = v
		}
	}
	return q, true
}

func encodeLexLeadsCSV(leads []*types.LexLead) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("\ufeff")
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{
		"id",
		"name",
		"company",
		"email",
		"phone",
		"interested_plan",
		"deploy_mode",
		"scenario",
		"message",
		"status",
		"owner_user_id",
		"notes",
		"source",
		"created_at",
		"updated_at",
	}); err != nil {
		return nil, err
	}
	for _, lead := range leads {
		if lead == nil {
			continue
		}
		if err := w.Write([]string{
			strconv.FormatUint(lead.ID, 10),
			lead.Name,
			lead.Company,
			lead.Email,
			lead.Phone,
			lead.InterestedPlan,
			lead.DeployMode,
			lead.Scenario,
			lead.Message,
			lead.Status,
			lead.OwnerUserID,
			lead.Notes,
			lead.Source,
			lead.CreatedAt.Format(time.RFC3339),
			lead.UpdatedAt.Format(time.RFC3339),
		}); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
