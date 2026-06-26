package service

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	chatpipeline "github.com/Tencent/WeKnora/internal/application/service/chat_pipeline"
	"github.com/Tencent/WeKnora/internal/config"
	apperrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/event"
	"github.com/Tencent/WeKnora/internal/models/asr"
	"github.com/Tencent/WeKnora/internal/models/chat"
	"github.com/Tencent/WeKnora/internal/models/embedding"
	modelgateway "github.com/Tencent/WeKnora/internal/models/gateway"
	"github.com/Tencent/WeKnora/internal/models/rerank"
	"github.com/Tencent/WeKnora/internal/models/vlm"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type captureChatModel struct {
	lastMessages []chat.Message
	response     string
	chatCalls    int
}

func (m *captureChatModel) Chat(
	context.Context,
	[]chat.Message,
	*chat.ChatOptions,
) (*types.ChatResponse, error) {
	m.chatCalls++
	content := m.response
	if content == "" {
		content = "ok"
	}
	return &types.ChatResponse{Content: content}, nil
}

func (m *captureChatModel) ChatStream(
	_ context.Context,
	messages []chat.Message,
	_ *chat.ChatOptions,
) (<-chan types.StreamResponse, error) {
	m.lastMessages = append([]chat.Message(nil), messages...)

	ch := make(chan types.StreamResponse, 1)
	ch <- types.StreamResponse{
		ResponseType: types.ResponseTypeAnswer,
		Content:      "ok",
		Done:         true,
	}
	close(ch)
	return ch, nil
}

func (m *captureChatModel) GetModelName() string { return "capture" }
func (m *captureChatModel) GetModelID() string   { return "capture" }

type stubModelService struct {
	chatModel       chat.Chat
	models          []*types.Model
	lastChatModelID string
	chatModelIDs    []string
}

func (s *stubModelService) CreateModel(context.Context, *types.Model) error {
	return nil
}

func (s *stubModelService) GetModelByID(context.Context, string) (*types.Model, error) {
	return nil, nil
}

func (s *stubModelService) ListModels(context.Context) ([]*types.Model, error) {
	if s.models != nil {
		return s.models, nil
	}
	return []*types.Model{{ID: "chat-model", Type: types.ModelTypeKnowledgeQA, Status: types.ModelStatusActive}}, nil
}

func (s *stubModelService) UpdateModel(context.Context, *types.Model) error {
	return nil
}

func (s *stubModelService) DeleteModel(context.Context, string) error {
	return nil
}

func (s *stubModelService) UpdateModelCredentials(
	context.Context, string, *string, *string,
) (*types.Model, error) {
	return nil, nil
}

func (s *stubModelService) ClearModelCredential(context.Context, string, string) error {
	return nil
}

func (s *stubModelService) GetEmbeddingModel(context.Context, string) (embedding.Embedder, error) {
	return nil, nil
}

func (s *stubModelService) GetEmbeddingModelForTenant(context.Context, string, uint64) (embedding.Embedder, error) {
	return nil, nil
}

func (s *stubModelService) GetRerankModel(context.Context, string) (rerank.Reranker, error) {
	return nil, nil
}

func (s *stubModelService) GetChatModel(_ context.Context, modelID string) (chat.Chat, error) {
	s.lastChatModelID = modelID
	s.chatModelIDs = append(s.chatModelIDs, modelID)
	return s.chatModel, nil
}

func (s *stubModelService) GetVLMModel(context.Context, string) (vlm.VLM, error) {
	return nil, nil
}

func (s *stubModelService) GetASRModel(context.Context, string) (asr.ASR, error) {
	return nil, nil
}

type stubAgentService struct {
	seenEntitlements *types.ModelRuntimeEntitlements
	chatModel        chat.Chat
}

func (s *stubAgentService) CreateAgentEngine(
	ctx context.Context,
	config *types.AgentConfig,
	chatModel chat.Chat,
	rerankModel rerank.Reranker,
	eventBus *event.EventBus,
	sessionID string,
) (interfaces.AgentEngine, error) {
	s.chatModel = chatModel
	if entitlements, ok := types.ModelRuntimeEntitlementsFromContext(ctx); ok {
		copy := *entitlements
		s.seenEntitlements = &copy
	}
	return &stubAgentEngine{}, nil
}

func (s *stubAgentService) ValidateConfig(config *types.AgentConfig) error {
	return nil
}

type stubAgentEngine struct{}

func (e *stubAgentEngine) Execute(
	ctx context.Context,
	sessionID, messageID, query string,
	llmContext []chat.Message,
	imageURLs ...[]string,
) (*types.AgentState, error) {
	return &types.AgentState{IsComplete: true}, nil
}

type stubWebSearchProviderRepo struct {
	defaultProvider *types.WebSearchProviderEntity
	lastTenantID    uint64
}

func (s *stubWebSearchProviderRepo) Create(context.Context, *types.WebSearchProviderEntity) error {
	return nil
}

func (s *stubWebSearchProviderRepo) GetByID(context.Context, uint64, string) (*types.WebSearchProviderEntity, error) {
	return nil, nil
}

func (s *stubWebSearchProviderRepo) GetDefault(_ context.Context, tenantID uint64) (*types.WebSearchProviderEntity, error) {
	s.lastTenantID = tenantID
	return s.defaultProvider, nil
}

func (s *stubWebSearchProviderRepo) List(context.Context, uint64) ([]*types.WebSearchProviderEntity, error) {
	return nil, nil
}

func (s *stubWebSearchProviderRepo) Update(context.Context, *types.WebSearchProviderEntity) error {
	return nil
}

func (s *stubWebSearchProviderRepo) Delete(context.Context, uint64, string) error {
	return nil
}

func (s *stubWebSearchProviderRepo) ClearDefault(context.Context, uint64, string) error {
	return nil
}

type stubMessageRepo struct {
	interfaces.MessageRepository
}

func (s *stubMessageRepo) GetRecentMessagesBySession(context.Context, string, int) ([]*types.Message, error) {
	return nil, nil
}

type stubSessionRepo struct {
	interfaces.SessionRepository
	updated *types.Session
}

func (s *stubSessionRepo) Update(_ context.Context, session *types.Session, _ string) (int64, error) {
	cp := *session
	s.updated = &cp
	return 1, nil
}

type stubSessionLexCommercial struct {
	err                error
	called             bool
	tenant             uint64
	caps               *types.LexTenantCapabilities
	capabilitiesCalled bool
	capabilitiesTenant uint64
}

func (s *stubSessionLexCommercial) ListPublicPlans(context.Context) ([]*types.LexPlan, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) EnsureDefaultSubscription(context.Context, uint64) error {
	return nil
}
func (s *stubSessionLexCommercial) ListAddonProducts(context.Context) ([]*types.LexAddonProduct, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) CreateAddonOrder(context.Context, *interfaces.LexAddonOrderCreateInput) (*types.LexAddonOrder, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) CreateOrder(context.Context, *interfaces.LexAddonOrderCreateInput) (*types.LexAddonOrder, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) ListAddonOrders(context.Context, *interfaces.LexAddonOrderQuery) ([]*types.LexAddonOrder, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) ListTenantQuotaAddons(context.Context, uint64) ([]*types.LexTenantQuotaAddon, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) ConfirmAddonOrder(context.Context, uint64, string) (*types.LexAddonOrder, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) CancelAddonOrder(context.Context, uint64, string) (*types.LexAddonOrder, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) RejectOrder(context.Context, *interfaces.LexOrderRejectInput, string) (*types.LexAddonOrder, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) RefundOrder(context.Context, *interfaces.LexOrderRefundInput, string) (*types.LexAddonOrder, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) ListTenantOverviews(context.Context, *interfaces.LexTenantOverviewQuery) ([]*types.LexTenantOverview, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) SubmitLead(context.Context, *types.LexLead) (*types.LexLead, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) SubmitPlanUpgradeRequest(context.Context, *interfaces.LexPlanUpgradeRequestInput) (*types.LexLead, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) ListLeads(context.Context, *interfaces.LexLeadQuery) ([]*types.LexLead, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) ExportLeads(context.Context, *interfaces.LexLeadQuery) ([]*types.LexLead, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) UpdateLead(context.Context, uint64, *interfaces.LexLeadUpdate) (*types.LexLead, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) GetTenantSubscription(context.Context, uint64) (*types.LexTenantSubscription, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) GetTenantCapabilities(_ context.Context, tenantID uint64) (*types.LexTenantCapabilities, error) {
	s.capabilitiesCalled = true
	s.capabilitiesTenant = tenantID
	if s.caps != nil {
		return s.caps, nil
	}
	return &types.LexTenantCapabilities{
		PlanCode:                    "enterprise",
		EnterpriseSharingEnabled:    true,
		PlatformManagedModels:       true,
		PlatformManagedVectorStore:  true,
		PlatformManagedExternalAPIs: true,
	}, nil
}
func (s *stubSessionLexCommercial) UpdateTenantSubscription(context.Context, uint64, *interfaces.LexSubscriptionUpdate) (*types.LexTenantSubscription, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) ListUsageCounters(context.Context, uint64, string) ([]*types.LexUsageCounter, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) ListCommercialAudit(context.Context, *interfaces.LexAuditQuery) ([]*types.AuditLog, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) GetOpsDashboard(context.Context, *interfaces.LexOpsDashboardQuery) (*types.LexOpsDashboard, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) ListAgentTemplates(context.Context) ([]types.LexAgentTemplate, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) EnableAgentTemplate(context.Context, *interfaces.LexAgentTemplateEnableRequest) (*types.LexAgentTemplateEnablement, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) ListAgentTemplateEnablements(context.Context, uint64) ([]*types.LexAgentTemplateEnablement, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) UpsertPermissionDepartment(context.Context, *interfaces.LexPermissionDepartmentInput) (*types.LexPermissionDepartment, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) ListPermissionDepartments(context.Context, uint64) ([]*types.LexPermissionDepartment, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) UpsertPermissionProject(context.Context, *interfaces.LexPermissionProjectInput) (*types.LexPermissionProject, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) ListPermissionProjects(context.Context, uint64) ([]*types.LexPermissionProject, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) UpsertPermissionSubjectMembership(context.Context, *interfaces.LexPermissionSubjectMembershipInput) (*types.LexPermissionSubjectMembership, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) ListPermissionSubjectMemberships(context.Context, uint64, string) ([]*types.LexPermissionSubjectMembership, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) UpsertPermissionPolicy(context.Context, *interfaces.LexPermissionPolicyInput) (*types.LexPermissionPolicy, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) ListPermissionPolicies(context.Context, uint64) ([]*types.LexPermissionPolicy, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) SubmitAnswerFeedback(context.Context, *interfaces.LexAnswerFeedbackInput) (*types.LexAnswerFeedback, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) ListAnswerFeedback(context.Context, *interfaces.LexAnswerFeedbackQuery) ([]*types.LexAnswerFeedback, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) RecalculateUsage(context.Context, uint64, string) ([]*types.LexUsageCounter, error) {
	return nil, nil
}
func (s *stubSessionLexCommercial) CheckUserQuota(context.Context, uint64, int64) error {
	return nil
}
func (s *stubSessionLexCommercial) CheckKnowledgeBaseQuota(context.Context, uint64, int64) error {
	return nil
}
func (s *stubSessionLexCommercial) CheckAgentQuota(context.Context, uint64, int64) error {
	return nil
}
func (s *stubSessionLexCommercial) RequireEnterpriseSharing(context.Context, uint64) error {
	return nil
}
func (s *stubSessionLexCommercial) CheckQAQuota(_ context.Context, tenantID uint64) error {
	s.called = true
	s.tenant = tenantID
	return s.err
}
func (s *stubSessionLexCommercial) CheckModelCallQuota(context.Context, uint64) error {
	return nil
}
func (s *stubSessionLexCommercial) CheckDocumentQuota(context.Context, uint64) error {
	return nil
}
func (s *stubSessionLexCommercial) CheckStorageQuota(context.Context, uint64, int64) error {
	return nil
}

type stubSessionAudit struct {
	interfaces.AuditLogService
	entries []*types.AuditLog
}

func (s *stubSessionAudit) Log(_ context.Context, entry *types.AuditLog) error {
	s.entries = append(s.entries, entry)
	return nil
}

func newKnowledgeQATestService(commercial interfaces.LexCommercialService, audit interfaces.AuditLogService) *sessionService {
	return &sessionService{
		cfg: &config.Config{
			Conversation: &config.ConversationConfig{
				Summary:          &config.SummaryConfig{},
				FallbackStrategy: string(types.FallbackStrategyFixed),
				FallbackResponse: "未找到相关内容",
			},
		},
		modelService:  &stubModelService{},
		eventManager:  chatpipeline.NewEventManager(),
		lexCommercial: commercial,
		audit:         audit,
	}
}

func TestKnowledgeQA_ChecksQAQuotaBeforePipeline(t *testing.T) {
	commercial := &stubSessionLexCommercial{
		err: apperrors.NewTooManyRequestsError("问答次数已达到当前套餐上限"),
	}
	audit := &stubSessionAudit{}
	svc := newKnowledgeQATestService(commercial, audit)

	err := svc.KnowledgeQA(
		context.WithValue(context.Background(), types.UserIDContextKey, "u-1"),
		&types.QARequest{
			Session: &types.Session{ID: "session-1", TenantID: 42},
			Query:   "请总结制度要点",
		},
		event.NewEventBus(),
	)

	require.Error(t, err)
	appErr, ok := apperrors.IsAppError(err)
	require.True(t, ok)
	assert.Equal(t, apperrors.ErrTooManyRequests, appErr.Code)
	assert.True(t, commercial.called)
	assert.Equal(t, uint64(42), commercial.tenant)
	assert.Empty(t, audit.entries)
}

func TestKnowledgeQA_WritesCommercialAuditOnSuccess(t *testing.T) {
	commercial := &stubSessionLexCommercial{}
	audit := &stubSessionAudit{}
	svc := newKnowledgeQATestService(commercial, audit)

	err := svc.KnowledgeQA(
		context.WithValue(context.Background(), types.UserIDContextKey, "u-1"),
		&types.QARequest{
			Session:            &types.Session{ID: "session-1", TenantID: 42},
			Query:              "请总结制度要点",
			UserMessageID:      "msg-user",
			AssistantMessageID: "msg-assistant",
		},
		event.NewEventBus(),
	)

	require.NoError(t, err)
	require.True(t, commercial.called)
	require.Len(t, audit.entries, 2)
	got := audit.entries[0]
	assert.Equal(t, uint64(42), got.TenantID)
	assert.Equal(t, "u-1", got.ActorUserID)
	assert.Equal(t, types.AuditActionLexModelCalled, got.Action)
	assert.Equal(t, types.AuditOutcomeSuccess, got.Outcome)
	assert.Equal(t, "session", got.TargetType)
	assert.Equal(t, "session-1", got.TargetID)
	got = audit.entries[1]
	assert.Equal(t, uint64(42), got.TenantID)
	assert.Equal(t, "u-1", got.ActorUserID)
	assert.Equal(t, types.AuditActionLexQAAsked, got.Action)
	assert.Equal(t, types.AuditOutcomeSuccess, got.Outcome)
	assert.Equal(t, "session", got.TargetType)
	assert.Equal(t, "session-1", got.TargetID)
}

func TestWithModelRuntimeEntitlementsInjectsCommercialCapabilities(t *testing.T) {
	commercial := &stubSessionLexCommercial{
		caps: &types.LexTenantCapabilities{
			PlanCode:                      "pro",
			ModelConcurrentRequests:       8,
			ModelQueueDepth:               80,
			ModelQueuePriority:            "high",
			BatchEmbeddingWorkers:         5,
			BatchEmbeddingChunksPerMinute: 500,
		},
	}
	svc := newKnowledgeQATestService(commercial, nil)

	gotCtx := svc.withModelRuntimeEntitlements(context.Background(), &types.QARequest{
		Session: &types.Session{ID: "session-1", TenantID: 42},
		Query:   "hello",
	})

	got, ok := types.ModelRuntimeEntitlementsFromContext(gotCtx)
	require.True(t, ok)
	assert.Equal(t, uint64(42), got.TenantID)
	assert.Equal(t, "pro", got.PlanCode)
	assert.EqualValues(t, 8, got.ModelConcurrentRequests)
	assert.EqualValues(t, 80, got.ModelQueueDepth)
	assert.Equal(t, "high", got.ModelQueuePriority)
	assert.EqualValues(t, 5, got.BatchEmbeddingWorkers)
	assert.EqualValues(t, 500, got.BatchEmbeddingChunksPerMinute)
	assert.True(t, commercial.capabilitiesCalled)
	assert.Equal(t, uint64(42), commercial.capabilitiesTenant)
}

func TestWithModelRuntimeEntitlementsKeepsExistingContext(t *testing.T) {
	commercial := &stubSessionLexCommercial{}
	svc := newKnowledgeQATestService(commercial, nil)
	ctx := types.WithModelRuntimeEntitlements(context.Background(), &types.ModelRuntimeEntitlements{
		TenantID:                7,
		PlanCode:                "standard",
		ModelConcurrentRequests: 3,
	})

	gotCtx := svc.withModelRuntimeEntitlements(ctx, &types.QARequest{
		Session: &types.Session{ID: "session-1", TenantID: 42},
	})

	got, ok := types.ModelRuntimeEntitlementsFromContext(gotCtx)
	require.True(t, ok)
	assert.Equal(t, uint64(7), got.TenantID)
	assert.Equal(t, "standard", got.PlanCode)
	assert.False(t, commercial.capabilitiesCalled)
}

func TestWithModelGatewayAuditWritesCommercialAudit(t *testing.T) {
	audit := &stubSessionAudit{}
	svc := newKnowledgeQATestService(nil, audit)
	ctx := context.WithValue(context.Background(), types.UserIDContextKey, "u-1")
	ctx = types.WithModelRuntimeEntitlements(ctx, &types.ModelRuntimeEntitlements{
		TenantID:                42,
		PlanCode:                "lite",
		ModelConcurrentRequests: 1,
		ModelQueueDepth:         0,
	})
	req := &types.QARequest{
		Session:            &types.Session{ID: "session-1", TenantID: 42},
		UserMessageID:      "msg-user",
		AssistantMessageID: "msg-assistant",
	}

	ctx = svc.withModelGatewayAudit(ctx, req)
	ctx = modelgateway.WithEventKey(ctx, "tenant:42:zhipu:glm")
	attempts := 0
	resp, err := modelgateway.DoWithRetry(ctx, modelgateway.Policy{
		MaxRetries: 1,
		BaseDelay:  time.Millisecond,
		MaxDelay:   time.Millisecond,
		Sleep:      func(context.Context, time.Duration) error { return nil },
	}, func(context.Context) (*http.Response, error) {
		attempts++
		return &http.Response{StatusCode: http.StatusTooManyRequests, Body: http.NoBody}, nil
	})

	var retryErr *modelgateway.RetryableStatusError
	require.ErrorAs(t, err, &retryErr)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusTooManyRequests, resp.StatusCode)
	require.Len(t, audit.entries, 2)
	got := audit.entries[0]
	assert.Equal(t, uint64(42), got.TenantID)
	assert.Equal(t, "u-1", got.ActorUserID)
	assert.Equal(t, types.AuditActionLexModelGatewayEvent, got.Action)
	assert.Equal(t, types.AuditOutcomeFailed, got.Outcome)
	assert.Equal(t, "session", got.TargetType)
	assert.Equal(t, "session-1", got.TargetID)

	var details map[string]any
	require.NoError(t, json.Unmarshal(got.Details, &details))
	assert.Equal(t, "retry_scheduled", details["event"])
	assert.Equal(t, "zhipu:glm", details["gateway_key"])
	assert.Equal(t, "lite", details["plan_code"])
	assert.Equal(t, "msg-user", details["user_message_id"])
	assert.Equal(t, "msg-assistant", details["assistant_message_id"])
	assert.Equal(t, float64(http.StatusTooManyRequests), details["status_code"])
	assert.Equal(t, 2, attempts)
}

func TestHandleModelFallback_IncludesHistoryMessages(t *testing.T) {
	chatModel := &captureChatModel{}
	svc := &sessionService{
		messageRepo:  &stubMessageRepo{},
		modelService: &stubModelService{chatModel: chatModel},
	}

	bus := event.NewEventBus()
	cm := &types.ChatManage{
		PipelineRequest: types.PipelineRequest{
			SessionID:      "session-1",
			Query:          "现在还能继续讲吗？",
			ChatModelID:    "chat-model",
			FallbackPrompt: "Answer the latest user question: {{query}}",
			SummaryConfig: types.SummaryConfig{
				Temperature: 0.2,
			},
			Language: "zh-CN",
		},
		PipelineState: types.PipelineState{
			History: []*types.History{
				{
					Query:  "先介绍一下 WeKnora",
					Answer: "WeKnora 是一个知识库问答系统。",
				},
			},
		},
		PipelineContext: types.PipelineContext{
			EventBus: bus.AsEventBusInterface(),
		},
	}

	svc.handleModelFallback(context.Background(), cm)

	require.Len(t, chatModel.lastMessages, 3)
	assert.Equal(t, "user", chatModel.lastMessages[0].Role)
	assert.Equal(t, "先介绍一下 WeKnora", chatModel.lastMessages[0].Content)
	assert.Equal(t, "assistant", chatModel.lastMessages[1].Role)
	assert.Equal(t, "WeKnora 是一个知识库问答系统。", chatModel.lastMessages[1].Content)
	assert.Equal(t, "user", chatModel.lastMessages[2].Role)
	assert.Contains(t, chatModel.lastMessages[2].Content, "现在还能继续讲吗？")
}

func TestResolveAgentRerankModelID_FallsBackToTenantRerankModel(t *testing.T) {
	svc := &sessionService{
		messageRepo: &stubMessageRepo{},
		modelService: &stubModelService{models: []*types.Model{
			{ID: "chat-model", Type: types.ModelTypeKnowledgeQA},
			{ID: "rerank-model", Type: types.ModelTypeRerank, Status: types.ModelStatusActive},
		}},
	}

	got := svc.resolveAgentRerankModelID(
		context.Background(),
		&types.CustomAgent{ID: types.BuiltinSmartReasoningID},
		42,
	)

	assert.Equal(t, "rerank-model", got)
}

func TestResolveAgentRerankModelID_PrefersPlatformZhipuRerankWhenNoDefaultFlag(t *testing.T) {
	svc := &sessionService{
		messageRepo: &stubMessageRepo{},
		modelService: &stubModelService{models: []*types.Model{
			{
				ID:       "temp-mimo-rerank",
				TenantID: types.DefaultBuiltinModelTenantID,
				Name:     "codex-mimo-rerank-20260622185943",
				Type:     types.ModelTypeRerank,
				Source:   types.ModelSourceRemote,
				Status:   types.ModelStatusActive,
				Parameters: types.ModelParameters{
					Provider: "mimo",
				},
			},
			{
				ID:       "platform-zhipu-rerank",
				TenantID: types.DefaultBuiltinModelTenantID,
				Name:     "rerank",
				Type:     types.ModelTypeRerank,
				Source:   types.ModelSourceRemote,
				Status:   types.ModelStatusActive,
				Parameters: types.ModelParameters{
					Provider: "zhipu",
				},
			},
		}},
	}

	got := svc.resolveAgentRerankModelID(
		context.Background(),
		&types.CustomAgent{ID: "agent-1"},
		42,
	)

	assert.Equal(t, "platform-zhipu-rerank", got)
}

func TestResolveAgentRerankModelID_AllowsMissingPlatformRerank(t *testing.T) {
	svc := &sessionService{
		messageRepo: &stubMessageRepo{},
		modelService: &stubModelService{models: []*types.Model{
			{ID: "chat-model", Type: types.ModelTypeKnowledgeQA},
		}},
	}

	got := svc.resolveAgentRerankModelID(
		context.Background(),
		&types.CustomAgent{ID: "agent-1"},
		42,
	)

	assert.Equal(t, "", got)
}

func TestGenerateTitleIgnoresProvidedModelID(t *testing.T) {
	chatModel := &captureChatModel{response: "平台默认标题"}
	modelSvc := &stubModelService{
		chatModel: chatModel,
		models: []*types.Model{
			{ID: "inactive-chat", Type: types.ModelTypeKnowledgeQA, Status: types.ModelStatusDownloadFailed},
			{ID: "platform-default-chat", Type: types.ModelTypeKnowledgeQA, Status: types.ModelStatusActive, IsDefault: true},
			{ID: "tenant-picked-model", Type: types.ModelTypeKnowledgeQA, Status: types.ModelStatusActive},
		},
	}
	sessionRepo := &stubSessionRepo{}
	svc := &sessionService{
		cfg: &config.Config{
			Conversation: &config.ConversationConfig{
				GenerateSessionTitlePrompt: "为对话生成标题",
			},
		},
		modelService: modelSvc,
		sessionRepo:  sessionRepo,
	}

	title, err := svc.GenerateTitle(
		context.Background(),
		&types.Session{ID: "session-1", TenantID: 42, UserID: "u-1"},
		[]types.Message{{Role: "user", Content: "测试问题"}},
		"tenant-picked-model",
	)

	require.NoError(t, err)
	assert.Equal(t, "平台默认标题", title)
	require.NotEmpty(t, modelSvc.chatModelIDs)
	assert.Equal(t, "platform-default-chat", modelSvc.chatModelIDs[0])
	assert.Equal(t, 1, chatModel.chatCalls)
	require.NotNil(t, sessionRepo.updated)
	assert.Equal(t, "平台默认标题", sessionRepo.updated.Title)
}

func TestSelectChatModelIDIgnoresKnowledgeBaseModelIDs(t *testing.T) {
	svc := &sessionService{
		messageRepo: &stubMessageRepo{},
		modelService: &stubModelService{models: []*types.Model{
			{ID: "legacy-kb-chat", Type: types.ModelTypeKnowledgeQA, Status: types.ModelStatusActive},
			{ID: "platform-default-chat", Type: types.ModelTypeKnowledgeQA, Status: types.ModelStatusActive, IsDefault: true},
		}},
	}

	got, err := svc.selectChatModelID(
		context.Background(),
		&types.Session{ID: "session-1", TenantID: 42},
		[]string{"kb-with-legacy-model"},
		nil,
	)

	require.NoError(t, err)
	assert.Equal(t, "platform-default-chat", got)
}

func TestSelectChatModelID_PrefersPlatformZhipuChatWhenNoDefaultFlag(t *testing.T) {
	svc := &sessionService{
		messageRepo: &stubMessageRepo{},
		modelService: &stubModelService{models: []*types.Model{
			{
				ID:       "temp-mimo-chat",
				TenantID: types.DefaultBuiltinModelTenantID,
				Name:     "codex-mimo-chat-20260622185943",
				Type:     types.ModelTypeKnowledgeQA,
				Source:   types.ModelSourceRemote,
				Status:   types.ModelStatusActive,
				Parameters: types.ModelParameters{
					Provider: "mimo",
				},
			},
			{
				ID:       "platform-zhipu-chat",
				TenantID: types.DefaultBuiltinModelTenantID,
				Name:     "glm-4.7-flash",
				Type:     types.ModelTypeKnowledgeQA,
				Source:   types.ModelSourceRemote,
				Status:   types.ModelStatusActive,
				Parameters: types.ModelParameters{
					Provider: "zhipu",
				},
			},
		}},
	}

	got, err := svc.selectChatModelID(
		context.Background(),
		&types.Session{ID: "session-1", TenantID: 42},
		nil,
		nil,
	)

	require.NoError(t, err)
	assert.Equal(t, "platform-zhipu-chat", got)
}

func TestResolveWebSearchSettingsIgnoreAgentOverrides(t *testing.T) {
	providerRepo := &stubWebSearchProviderRepo{
		defaultProvider: &types.WebSearchProviderEntity{ID: "platform-web"},
	}
	svc := &sessionService{webSearchProviderRepo: providerRepo}
	req := &types.QARequest{
		CustomAgent: &types.CustomAgent{
			Config: types.CustomAgentConfig{
				WebSearchProviderID: "agent-web",
				WebSearchMaxResults: 99,
				WebFetchEnabled:     true,
			},
		},
	}
	ctx := context.WithValue(context.Background(), types.TenantInfoContextKey, &types.Tenant{
		ID: 42,
		WebSearchConfig: &types.WebSearchConfig{
			MaxResults: 7,
		},
	})

	assert.Equal(t, "platform-web", svc.resolveWebSearchProviderID(ctx, req, 42))
	assert.Equal(t, uint64(42), providerRepo.lastTenantID)
	assert.Equal(t, 7, svc.resolveWebSearchMaxResults(ctx, req))
	assert.False(t, svc.resolveWebFetchEnabled(req))
}

func TestAgentQAInjectsModelRuntimeEntitlements(t *testing.T) {
	commercial := &stubSessionLexCommercial{
		caps: &types.LexTenantCapabilities{
			PlanCode:                "pro",
			ModelConcurrentRequests: 8,
			ModelQueueDepth:         80,
			ModelQueuePriority:      "high",
		},
	}
	agentSvc := &stubAgentService{}
	svc := &sessionService{
		cfg: &config.Config{
			Agent: &config.AgentConfig{},
		},
		messageRepo: &stubMessageRepo{},
		modelService: &stubModelService{
			chatModel: &captureChatModel{},
			models: []*types.Model{
				{ID: "platform-default-chat", Type: types.ModelTypeKnowledgeQA, Status: types.ModelStatusActive, IsDefault: true},
				{ID: "fallback-chat", Type: types.ModelTypeKnowledgeQA, Status: types.ModelStatusActive},
			},
		},
		agentService:          agentSvc,
		webSearchProviderRepo: &stubWebSearchProviderRepo{},
		lexCommercial:         commercial,
	}

	err := svc.AgentQA(
		context.WithValue(context.Background(), types.UserIDContextKey, "u-1"),
		&types.QARequest{
			Session: &types.Session{ID: "session-1", TenantID: 42},
			Query:   "请分析一下",
			CustomAgent: &types.CustomAgent{
				ID:       "agent-1",
				TenantID: 42,
				Config: types.CustomAgentConfig{
					AgentMode:        types.AgentModeSmartReasoning,
					KBSelectionMode:  "none",
					MultiTurnEnabled: false,
				},
			},
		},
		event.NewEventBus(),
	)

	require.NoError(t, err)
	require.NotNil(t, agentSvc.seenEntitlements)
	assert.Equal(t, "pro", agentSvc.seenEntitlements.PlanCode)
	assert.EqualValues(t, 8, agentSvc.seenEntitlements.ModelConcurrentRequests)
	require.NotNil(t, agentSvc.chatModel)
	assert.Equal(t, "capture", agentSvc.chatModel.GetModelID())
}
