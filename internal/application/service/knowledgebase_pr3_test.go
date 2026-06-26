package service

import (
	"context"
	stderrors "errors"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/application/service/retriever"
	apperrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/models/asr"
	"github.com/Tencent/WeKnora/internal/models/chat"
	"github.com/Tencent/WeKnora/internal/models/embedding"
	"github.com/Tencent/WeKnora/internal/models/rerank"
	"github.com/Tencent/WeKnora/internal/models/vlm"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// ---------------------------------------------------------------------------
// Vector-store binding service-level tests
//
// Coverage:
//   - CreateKnowledgeBase: vector_store_id validation matrix (Normalize,
//     malformed UUID, sentinel wrap, error code distinction).
//   - CopyKnowledgeBase: embedding-model + store defenses, new-KB
//     VectorStoreID copy.
//
// These are pure logic tests that drive `validateVectorStoreBinding` and
// `CopyKnowledgeBase` through stubbed dependencies — no DB I/O.
// ---------------------------------------------------------------------------

// validKBStoreUUID is a well-formed UUID used to drive the validation
// branches that survive the uuid.Parse() pre-flight.
const validKBStoreUUID = "0193b8a0-1111-7000-8000-000000000001"

type fakeOwnership struct {
	owned map[string]uint64 // storeID -> tenantID owner
	err   error
}

func (f *fakeOwnership) StoreOwnedBy(_ context.Context, storeID string, tenantID uint64) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	owner, ok := f.owned[storeID]
	return ok && owner == tenantID, nil
}

type fakeRegistry struct {
	registered map[string]struct{}
}

func (f *fakeRegistry) Register(_ interfaces.RetrieveEngineService) error { return nil }
func (f *fakeRegistry) GetRetrieveEngineService(_ types.RetrieverEngineType) (interfaces.RetrieveEngineService, error) {
	return nil, nil
}
func (f *fakeRegistry) GetAllRetrieveEngineServices() []interfaces.RetrieveEngineService { return nil }
func (f *fakeRegistry) GetByStoreID(storeID string) (interfaces.RetrieveEngineService, error) {
	if _, ok := f.registered[storeID]; ok {
		return nil, nil
	}
	return nil, stderrors.New("not registered")
}

// fakeKBRepo is the smallest KnowledgeBaseRepository needed by
// CreateKnowledgeBase + CopyKnowledgeBase tests. It stores rows in a map
// keyed by ID. No tenant scoping is applied — the tested paths already
// enforce that explicitly.
type fakeKBRepo struct {
	rows                  map[string]*types.KnowledgeBase
	createErr             error
	runtimeDefaultUpdates int
}

func newFakeKBRepo() *fakeKBRepo { return &fakeKBRepo{rows: map[string]*types.KnowledgeBase{}} }

func (r *fakeKBRepo) CreateKnowledgeBase(_ context.Context, kb *types.KnowledgeBase) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.rows[kb.ID] = kb
	return nil
}
func (r *fakeKBRepo) GetKnowledgeBaseByID(_ context.Context, id string) (*types.KnowledgeBase, error) {
	return r.rows[id], nil
}
func (r *fakeKBRepo) GetKnowledgeBaseByIDAndTenant(_ context.Context, id string, tenantID uint64) (*types.KnowledgeBase, error) {
	kb := r.rows[id]
	if kb == nil || kb.TenantID != tenantID {
		return nil, stderrors.New("not found")
	}
	return kb, nil
}
func (r *fakeKBRepo) GetKnowledgeBaseByIDs(_ context.Context, _ []string) ([]*types.KnowledgeBase, error) {
	return nil, nil
}
func (r *fakeKBRepo) ListKnowledgeBases(_ context.Context) ([]*types.KnowledgeBase, error) {
	return nil, nil
}
func (r *fakeKBRepo) ListKnowledgeBasesByTenantID(_ context.Context, tenantID uint64) ([]*types.KnowledgeBase, error) {
	out := make([]*types.KnowledgeBase, 0)
	for _, kb := range r.rows {
		if kb != nil && kb.TenantID == tenantID && !kb.IsTemporary {
			out = append(out, kb)
		}
	}
	return out, nil
}
func (r *fakeKBRepo) UpdateKnowledgeBase(_ context.Context, _ *types.KnowledgeBase) error {
	return nil
}
func (r *fakeKBRepo) UpdateKnowledgeBaseRuntimeDefaults(
	_ context.Context,
	id string,
	embeddingModelID string,
	summaryModelID string,
	wikiConfig *types.WikiConfig,
) error {
	r.runtimeDefaultUpdates++
	kb := r.rows[id]
	if kb == nil {
		return stderrors.New("not found")
	}
	if embeddingModelID != "" {
		kb.EmbeddingModelID = embeddingModelID
	}
	if summaryModelID != "" {
		kb.SummaryModelID = summaryModelID
	}
	if wikiConfig != nil {
		kb.WikiConfig = wikiConfig
	}
	return nil
}
func (r *fakeKBRepo) DeleteKnowledgeBase(_ context.Context, _ string) error { return nil }
func (r *fakeKBRepo) TogglePinKnowledgeBase(_ context.Context, _ string, _ uint64) (*types.KnowledgeBase, error) {
	return nil, nil
}
func (r *fakeKBRepo) CountByVectorStoreID(_ context.Context, _ *gorm.DB, _ uint64, _ string) (int64, error) {
	return 0, nil
}
func (r *fakeKBRepo) SetUserKBPin(_ context.Context, _ uint64, _ string, _ string, _ bool) (*time.Time, error) {
	return nil, nil
}
func (r *fakeKBRepo) ListUserKBPinIDs(_ context.Context, _ uint64, _ string) (map[string]time.Time, error) {
	return map[string]time.Time{}, nil
}

// Force compile-time conformance check so any future interface change
// surfaces as a build error here rather than at usage site.
var _ interfaces.KnowledgeBaseRepository = (*fakeKBRepo)(nil)

type fakeLexCommercialService struct {
	maxKnowledgeBases int
}

func (s *fakeLexCommercialService) ListPublicPlans(context.Context) ([]*types.LexPlan, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) EnsureDefaultSubscription(context.Context, uint64) error {
	return nil
}
func (s *fakeLexCommercialService) ListAddonProducts(context.Context) ([]*types.LexAddonProduct, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) CreateAddonOrder(context.Context, *interfaces.LexAddonOrderCreateInput) (*types.LexAddonOrder, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) CreateOrder(context.Context, *interfaces.LexAddonOrderCreateInput) (*types.LexAddonOrder, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) ListAddonOrders(context.Context, *interfaces.LexAddonOrderQuery) ([]*types.LexAddonOrder, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) ListTenantQuotaAddons(context.Context, uint64) ([]*types.LexTenantQuotaAddon, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) ConfirmAddonOrder(context.Context, uint64, string) (*types.LexAddonOrder, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) CancelAddonOrder(context.Context, uint64, string) (*types.LexAddonOrder, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) RejectOrder(context.Context, *interfaces.LexOrderRejectInput, string) (*types.LexAddonOrder, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) RefundOrder(context.Context, *interfaces.LexOrderRefundInput, string) (*types.LexAddonOrder, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) ListTenantOverviews(context.Context, *interfaces.LexTenantOverviewQuery) ([]*types.LexTenantOverview, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) SubmitLead(context.Context, *types.LexLead) (*types.LexLead, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) SubmitPlanUpgradeRequest(context.Context, *interfaces.LexPlanUpgradeRequestInput) (*types.LexLead, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) ListLeads(context.Context, *interfaces.LexLeadQuery) ([]*types.LexLead, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) ExportLeads(context.Context, *interfaces.LexLeadQuery) ([]*types.LexLead, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) UpdateLead(context.Context, uint64, *interfaces.LexLeadUpdate) (*types.LexLead, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) GetTenantSubscription(context.Context, uint64) (*types.LexTenantSubscription, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) GetTenantCapabilities(context.Context, uint64) (*types.LexTenantCapabilities, error) {
	return &types.LexTenantCapabilities{
		PlanCode:                    "enterprise",
		EnterpriseSharingEnabled:    true,
		PlatformManagedModels:       true,
		PlatformManagedVectorStore:  true,
		PlatformManagedExternalAPIs: true,
	}, nil
}
func (s *fakeLexCommercialService) UpdateTenantSubscription(context.Context, uint64, *interfaces.LexSubscriptionUpdate) (*types.LexTenantSubscription, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) ListUsageCounters(context.Context, uint64, string) ([]*types.LexUsageCounter, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) ListCommercialAudit(context.Context, *interfaces.LexAuditQuery) ([]*types.AuditLog, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) GetOpsDashboard(context.Context, *interfaces.LexOpsDashboardQuery) (*types.LexOpsDashboard, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) ListAgentTemplates(context.Context) ([]types.LexAgentTemplate, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) EnableAgentTemplate(context.Context, *interfaces.LexAgentTemplateEnableRequest) (*types.LexAgentTemplateEnablement, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) ListAgentTemplateEnablements(context.Context, uint64) ([]*types.LexAgentTemplateEnablement, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) UpsertPermissionDepartment(context.Context, *interfaces.LexPermissionDepartmentInput) (*types.LexPermissionDepartment, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) ListPermissionDepartments(context.Context, uint64) ([]*types.LexPermissionDepartment, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) UpsertPermissionProject(context.Context, *interfaces.LexPermissionProjectInput) (*types.LexPermissionProject, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) ListPermissionProjects(context.Context, uint64) ([]*types.LexPermissionProject, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) UpsertPermissionSubjectMembership(context.Context, *interfaces.LexPermissionSubjectMembershipInput) (*types.LexPermissionSubjectMembership, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) ListPermissionSubjectMemberships(context.Context, uint64, string) ([]*types.LexPermissionSubjectMembership, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) UpsertPermissionPolicy(context.Context, *interfaces.LexPermissionPolicyInput) (*types.LexPermissionPolicy, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) ListPermissionPolicies(context.Context, uint64) ([]*types.LexPermissionPolicy, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) SubmitAnswerFeedback(context.Context, *interfaces.LexAnswerFeedbackInput) (*types.LexAnswerFeedback, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) ListAnswerFeedback(context.Context, *interfaces.LexAnswerFeedbackQuery) ([]*types.LexAnswerFeedback, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) RecalculateUsage(context.Context, uint64, string) ([]*types.LexUsageCounter, error) {
	return nil, nil
}
func (s *fakeLexCommercialService) CheckUserQuota(context.Context, uint64, int64) error {
	return nil
}
func (s *fakeLexCommercialService) CheckAgentQuota(context.Context, uint64, int64) error {
	return nil
}
func (s *fakeLexCommercialService) RequireEnterpriseSharing(context.Context, uint64) error {
	return nil
}
func (s *fakeLexCommercialService) CheckKnowledgeBaseQuota(_ context.Context, _ uint64, currentCount int64) error {
	if s.maxKnowledgeBases > 0 && currentCount >= int64(s.maxKnowledgeBases) {
		return apperrors.NewTooManyRequestsError("知识空间数量已达到当前套餐上限")
	}
	return nil
}
func (s *fakeLexCommercialService) CheckQAQuota(context.Context, uint64) error {
	return nil
}
func (s *fakeLexCommercialService) CheckModelCallQuota(context.Context, uint64) error {
	return nil
}
func (s *fakeLexCommercialService) CheckDocumentQuota(context.Context, uint64) error {
	return nil
}
func (s *fakeLexCommercialService) CheckStorageQuota(context.Context, uint64, int64) error {
	return nil
}

var _ interfaces.LexCommercialService = (*fakeLexCommercialService)(nil)

type fakeKBModelService struct {
	models  []*types.Model
	chatErr error
}

func (s *fakeKBModelService) CreateModel(context.Context, *types.Model) error { return nil }
func (s *fakeKBModelService) GetModelByID(context.Context, string) (*types.Model, error) {
	return nil, nil
}
func (s *fakeKBModelService) ListModels(context.Context) ([]*types.Model, error) {
	return s.models, nil
}
func (s *fakeKBModelService) UpdateModel(context.Context, *types.Model) error { return nil }
func (s *fakeKBModelService) DeleteModel(context.Context, string) error       { return nil }
func (s *fakeKBModelService) UpdateModelCredentials(context.Context, string, *string, *string) (*types.Model, error) {
	return nil, nil
}
func (s *fakeKBModelService) ClearModelCredential(context.Context, string, string) error { return nil }
func (s *fakeKBModelService) GetEmbeddingModel(context.Context, string) (embedding.Embedder, error) {
	return nil, nil
}
func (s *fakeKBModelService) GetEmbeddingModelForTenant(context.Context, string, uint64) (embedding.Embedder, error) {
	return nil, nil
}
func (s *fakeKBModelService) GetRerankModel(context.Context, string) (rerank.Reranker, error) {
	return nil, nil
}
func (s *fakeKBModelService) GetChatModel(context.Context, string) (chat.Chat, error) {
	if s.chatErr != nil {
		return nil, s.chatErr
	}
	return nil, nil
}
func (s *fakeKBModelService) GetVLMModel(context.Context, string) (vlm.VLM, error) {
	return nil, nil
}
func (s *fakeKBModelService) GetASRModel(context.Context, string) (asr.ASR, error) {
	return nil, nil
}

var _ interfaces.ModelService = (*fakeKBModelService)(nil)

type fakeKBKnowledgeRepo struct {
	interfaces.KnowledgeRepository
}

func (fakeKBKnowledgeRepo) CountKnowledgeByKnowledgeBaseID(context.Context, uint64, string) (int64, error) {
	return 0, nil
}

func (fakeKBKnowledgeRepo) CountKnowledgeByStatus(context.Context, uint64, string, []string) (int64, error) {
	return 0, nil
}

type fakeKBChunkRepo struct {
	interfaces.ChunkRepository
}

func (fakeKBChunkRepo) CountChunksByKnowledgeBaseID(context.Context, uint64, string) (int64, error) {
	return 0, nil
}

func newPR3KBService(repo *fakeKBRepo, registry *fakeRegistry, ownership *fakeOwnership) *knowledgeBaseService {
	return &knowledgeBaseService{
		repo:           repo,
		kgRepo:         fakeKBKnowledgeRepo{},
		chunkRepo:      fakeKBChunkRepo{},
		retrieveEngine: registry,
		ownership:      ownership,
	}
}

func newPR3KBServiceWithCommercial(
	repo *fakeKBRepo,
	registry *fakeRegistry,
	ownership *fakeOwnership,
	commercial interfaces.LexCommercialService,
) *knowledgeBaseService {
	svc := newPR3KBService(repo, registry, ownership)
	svc.lexCommercial = commercial
	return svc
}

func ctxWithTenant(tenantID uint64) context.Context {
	return context.WithValue(context.Background(), types.TenantIDContextKey, tenantID)
}

func ctxWithTenantStorage(tenantID uint64, defaultProvider string) context.Context {
	ctx := ctxWithTenant(tenantID)
	tenant := &types.Tenant{
		ID: tenantID,
		StorageEngineConfig: &types.StorageEngineConfig{
			DefaultProvider: defaultProvider,
		},
	}
	return context.WithValue(ctx, types.TenantInfoContextKey, tenant)
}

func TestCreateKnowledgeBase_DefaultStorageProviderFromTenant(t *testing.T) {
	repo := newFakeKBRepo()
	svc := newPR3KBService(repo, &fakeRegistry{registered: map[string]struct{}{}}, &fakeOwnership{})

	kb, err := svc.CreateKnowledgeBase(ctxWithTenantStorage(1, "minio"), &types.KnowledgeBase{Name: "kb"})
	require.NoError(t, err)
	assert.Equal(t, "minio", kb.GetStorageProvider())

	kbExplicit, err := svc.CreateKnowledgeBase(ctxWithTenantStorage(1, "minio"), &types.KnowledgeBase{
		Name:                  "kb2",
		StorageProviderConfig: &types.StorageProviderConfig{Provider: "cos"},
	})
	require.NoError(t, err)
	assert.Equal(t, "cos", kbExplicit.GetStorageProvider())
}

func TestCreateKnowledgeBase_PlatformManagedModelDefaults(t *testing.T) {
	models := []*types.Model{
		{
			ID:        "platform-embedding",
			TenantID:  types.DefaultBuiltinModelTenantID,
			Name:      "embedding-3",
			Type:      types.ModelTypeEmbedding,
			Source:    types.ModelSourceRemote,
			Status:    types.ModelStatusActive,
			IsDefault: true,
		},
		{
			ID:        "platform-summary",
			TenantID:  types.DefaultBuiltinModelTenantID,
			Name:      "glm-4.7",
			Type:      types.ModelTypeKnowledgeQA,
			Source:    types.ModelSourceRemote,
			Status:    types.ModelStatusActive,
			IsDefault: true,
		},
	}

	t.Run("system admin empty KB gets platform defaults without clearing explicit storage", func(t *testing.T) {
		repo := newFakeKBRepo()
		svc := newPR3KBService(repo, &fakeRegistry{registered: map[string]struct{}{}}, &fakeOwnership{})
		svc.modelService = &fakeKBModelService{models: models}
		ctx := context.WithValue(ctxWithTenantStorage(types.DefaultBuiltinModelTenantID, "minio"),
			types.SystemAdminContextKey, true)

		kb, err := svc.CreateKnowledgeBase(ctx, &types.KnowledgeBase{
			Name:                  "admin-kb",
			StorageProviderConfig: &types.StorageProviderConfig{Provider: "cos"},
		})

		require.NoError(t, err)
		assert.Equal(t, "platform-embedding", kb.EmbeddingModelID)
		assert.Equal(t, "platform-summary", kb.SummaryModelID)
		assert.Equal(t, "cos", kb.GetStorageProvider())
	})

	t.Run("saas tenant gets platform defaults and cannot bind explicit infrastructure", func(t *testing.T) {
		repo := newFakeKBRepo()
		svc := newPR3KBServiceWithCommercial(
			repo,
			&fakeRegistry{registered: map[string]struct{}{validKBStoreUUID: {}}},
			&fakeOwnership{owned: map[string]uint64{validKBStoreUUID: 1}},
			&fakeLexCommercialService{},
		)
		svc.modelService = &fakeKBModelService{models: models}
		storeID := validKBStoreUUID

		kb, err := svc.CreateKnowledgeBase(ctxWithTenantStorage(1, "minio"), &types.KnowledgeBase{
			Name:                  "lite-kb",
			VectorStoreID:         &storeID,
			StorageProviderConfig: &types.StorageProviderConfig{Provider: "cos"},
		})

		require.NoError(t, err)
		assert.Equal(t, "platform-embedding", kb.EmbeddingModelID)
		assert.Equal(t, "platform-summary", kb.SummaryModelID)
		assert.Nil(t, kb.VectorStoreID)
		assert.Equal(t, "minio", kb.GetStorageProvider())
	})
}

func TestDefaultKnowledgeBaseRuntimeConfig_FillsWikiSynthesisModelForLegacyKB(t *testing.T) {
	models := []*types.Model{
		{
			ID:        "platform-embedding",
			TenantID:  types.DefaultBuiltinModelTenantID,
			Name:      "embedding-3",
			Type:      types.ModelTypeEmbedding,
			Source:    types.ModelSourceRemote,
			Status:    types.ModelStatusActive,
			IsDefault: true,
		},
		{
			ID:        "platform-summary",
			TenantID:  types.DefaultBuiltinModelTenantID,
			Name:      "glm-4.7",
			Type:      types.ModelTypeKnowledgeQA,
			Source:    types.ModelSourceRemote,
			Status:    types.ModelStatusActive,
			IsDefault: true,
		},
	}
	svc := newPR3KBService(newFakeKBRepo(), &fakeRegistry{registered: map[string]struct{}{}}, &fakeOwnership{})
	svc.modelService = &fakeKBModelService{models: models}

	kb := &types.KnowledgeBase{
		ID:               "legacy-wiki-kb",
		TenantID:         types.DefaultBuiltinModelTenantID,
		IndexingStrategy: types.IndexingStrategy{WikiEnabled: true, VectorEnabled: true, KeywordEnabled: true},
	}

	require.NoError(t, svc.DefaultKnowledgeBaseRuntimeConfig(ctxWithTenant(types.DefaultBuiltinModelTenantID), kb))
	assert.Equal(t, "platform-embedding", kb.EmbeddingModelID)
	assert.Equal(t, "platform-summary", kb.SummaryModelID)
	require.NotNil(t, kb.WikiConfig)
	assert.Equal(t, "platform-summary", kb.WikiConfig.SynthesisModelID)
}

func TestDefaultKnowledgeBaseRuntimeConfig_PrefersPlatformZhipuModelsWhenNoDefaultFlag(t *testing.T) {
	models := []*types.Model{
		{
			ID:       "temp-mimo-embedding",
			TenantID: types.DefaultBuiltinModelTenantID,
			Name:     "codex-mimo-embedding-20260622185943",
			Type:     types.ModelTypeEmbedding,
			Source:   types.ModelSourceRemote,
			Status:   types.ModelStatusActive,
			Parameters: types.ModelParameters{
				Provider: "mimo",
			},
		},
		{
			ID:       "platform-zhipu-embedding",
			TenantID: types.DefaultBuiltinModelTenantID,
			Name:     "embedding-3",
			Type:     types.ModelTypeEmbedding,
			Source:   types.ModelSourceRemote,
			Status:   types.ModelStatusActive,
			Parameters: types.ModelParameters{
				Provider: "zhipu",
			},
		},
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
	}
	svc := newPR3KBService(newFakeKBRepo(), &fakeRegistry{registered: map[string]struct{}{}}, &fakeOwnership{})
	svc.modelService = &fakeKBModelService{models: models}

	kb := &types.KnowledgeBase{ID: "legacy-kb", TenantID: types.DefaultBuiltinModelTenantID}

	require.NoError(t, svc.DefaultKnowledgeBaseRuntimeConfig(ctxWithTenant(types.DefaultBuiltinModelTenantID), kb))
	assert.Equal(t, "platform-zhipu-embedding", kb.EmbeddingModelID)
	assert.Equal(t, "platform-zhipu-chat", kb.SummaryModelID)
}

func TestReadKnowledgeBaseBackfillsLegacyPlatformDefaults(t *testing.T) {
	models := []*types.Model{
		{
			ID:       "platform-zhipu-embedding",
			TenantID: types.DefaultBuiltinModelTenantID,
			Name:     "embedding-3",
			Type:     types.ModelTypeEmbedding,
			Source:   types.ModelSourceRemote,
			Status:   types.ModelStatusActive,
			Parameters: types.ModelParameters{
				Provider: "zhipu",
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
	}

	t.Run("single KB read returns and persists defaults", func(t *testing.T) {
		repo := newFakeKBRepo()
		repo.rows["legacy-kb"] = &types.KnowledgeBase{
			ID:       "legacy-kb",
			TenantID: 1,
			Name:     "legacy",
		}
		svc := newPR3KBService(repo, &fakeRegistry{registered: map[string]struct{}{}}, &fakeOwnership{})
		svc.modelService = &fakeKBModelService{models: models}

		kb, err := svc.GetKnowledgeBaseByID(ctxWithTenant(1), "legacy-kb")

		require.NoError(t, err)
		assert.Equal(t, "platform-zhipu-embedding", kb.EmbeddingModelID)
		assert.Equal(t, "platform-zhipu-chat", kb.SummaryModelID)
		assert.Equal(t, 1, repo.runtimeDefaultUpdates)
		assert.Equal(t, "platform-zhipu-embedding", repo.rows["legacy-kb"].EmbeddingModelID)
		assert.Equal(t, "platform-zhipu-chat", repo.rows["legacy-kb"].SummaryModelID)
	})

	t.Run("list read also returns defaults for frontend readiness", func(t *testing.T) {
		repo := newFakeKBRepo()
		repo.rows["legacy-kb"] = &types.KnowledgeBase{
			ID:       "legacy-kb",
			TenantID: 1,
			Name:     "legacy",
		}
		svc := newPR3KBService(repo, &fakeRegistry{registered: map[string]struct{}{}}, &fakeOwnership{})
		svc.modelService = &fakeKBModelService{models: models}

		kbs, err := svc.ListKnowledgeBases(ctxWithTenant(1))

		require.NoError(t, err)
		require.Len(t, kbs, 1)
		assert.Equal(t, "platform-zhipu-embedding", kbs[0].EmbeddingModelID)
		assert.Equal(t, "platform-zhipu-chat", kbs[0].SummaryModelID)
		assert.Equal(t, 1, repo.runtimeDefaultUpdates)
	})
}

// ---------------------------------------------------------------------------
// CreateKnowledgeBase — vector_store_id binding validation matrix
// ---------------------------------------------------------------------------

func TestCreateKnowledgeBase_VectorStoreBinding(t *testing.T) {
	registered := map[string]struct{}{validKBStoreUUID: {}}

	t.Run("nil vector_store_id persists unchanged", func(t *testing.T) {
		repo := newFakeKBRepo()
		svc := newPR3KBService(repo,
			&fakeRegistry{registered: registered},
			&fakeOwnership{owned: map[string]uint64{validKBStoreUUID: 1}},
		)
		kb, err := svc.CreateKnowledgeBase(ctxWithTenant(1), &types.KnowledgeBase{Name: "kb"})
		require.NoError(t, err)
		assert.Nil(t, kb.VectorStoreID)
		assert.Len(t, repo.rows, 1)
	})

	t.Run("empty string vector_store_id normalizes to nil", func(t *testing.T) {
		repo := newFakeKBRepo()
		svc := newPR3KBService(repo,
			&fakeRegistry{registered: registered},
			&fakeOwnership{},
		)
		empty := ""
		kb, err := svc.CreateKnowledgeBase(ctxWithTenant(1), &types.KnowledgeBase{Name: "kb", VectorStoreID: &empty})
		require.NoError(t, err)
		assert.Nil(t, kb.VectorStoreID)
	})

	t.Run("malformed UUID rejected with BindingInvalid code", func(t *testing.T) {
		repo := newFakeKBRepo()
		svc := newPR3KBService(repo,
			&fakeRegistry{registered: registered},
			&fakeOwnership{},
		)
		bad := "not-a-uuid"
		_, err := svc.CreateKnowledgeBase(ctxWithTenant(1), &types.KnowledgeBase{Name: "kb", VectorStoreID: &bad})
		require.Error(t, err)
		appErr, ok := apperrors.IsAppError(err)
		require.True(t, ok)
		assert.Equal(t, apperrors.ErrVectorStoreBindingInvalid, appErr.Code)
		assert.NotContains(t, appErr.Message, bad, "UUID must not echo back")
		assert.Empty(t, repo.rows, "must not persist on validation failure")
	})

	t.Run("valid UUID + owned + registered → persist OK", func(t *testing.T) {
		repo := newFakeKBRepo()
		svc := newPR3KBService(repo,
			&fakeRegistry{registered: registered},
			&fakeOwnership{owned: map[string]uint64{validKBStoreUUID: 1}},
		)
		id := validKBStoreUUID
		kb, err := svc.CreateKnowledgeBase(ctxWithTenant(1), &types.KnowledgeBase{Name: "kb", VectorStoreID: &id})
		require.NoError(t, err)
		require.NotNil(t, kb.VectorStoreID)
		assert.Equal(t, validKBStoreUUID, *kb.VectorStoreID)
	})

	t.Run("valid UUID + cross-tenant → BindingInvalid", func(t *testing.T) {
		repo := newFakeKBRepo()
		svc := newPR3KBService(repo,
			&fakeRegistry{registered: registered},
			&fakeOwnership{owned: map[string]uint64{validKBStoreUUID: 2}}, // owned by tenant 2
		)
		id := validKBStoreUUID
		_, err := svc.CreateKnowledgeBase(ctxWithTenant(1), &types.KnowledgeBase{Name: "kb", VectorStoreID: &id})
		require.Error(t, err)
		appErr, ok := apperrors.IsAppError(err)
		require.True(t, ok)
		assert.Equal(t, apperrors.ErrVectorStoreBindingInvalid, appErr.Code)
	})

	t.Run("valid UUID + owned but unregistered → Unavailable", func(t *testing.T) {
		repo := newFakeKBRepo()
		svc := newPR3KBService(repo,
			&fakeRegistry{registered: map[string]struct{}{}}, // not registered
			&fakeOwnership{owned: map[string]uint64{validKBStoreUUID: 1}},
		)
		id := validKBStoreUUID
		_, err := svc.CreateKnowledgeBase(ctxWithTenant(1), &types.KnowledgeBase{Name: "kb", VectorStoreID: &id})
		require.Error(t, err)
		appErr, ok := apperrors.IsAppError(err)
		require.True(t, ok)
		assert.Equal(t, apperrors.ErrVectorStoreUnavailable, appErr.Code)
	})

	t.Run("ownership infra error → 500", func(t *testing.T) {
		repo := newFakeKBRepo()
		svc := newPR3KBService(repo,
			&fakeRegistry{registered: registered},
			&fakeOwnership{err: stderrors.New("db down")},
		)
		id := validKBStoreUUID
		_, err := svc.CreateKnowledgeBase(ctxWithTenant(1), &types.KnowledgeBase{Name: "kb", VectorStoreID: &id})
		require.Error(t, err)
		appErr, ok := apperrors.IsAppError(err)
		require.True(t, ok)
		assert.Equal(t, 500, appErr.HTTPCode)
	})

	// Compile-time check: the retriever sentinels still match what we expect
	// in the wrapper logic. If they are ever renamed or removed, this fails
	// at build time rather than silently degrading the wrap.
	_ = retriever.ErrVectorStoreForbidden
	_ = retriever.ErrVectorStoreNotFound
}

func TestCreateKnowledgeBase_KnowledgeSpaceQuota(t *testing.T) {
	t.Run("blocks paid quota overflow before persisting", func(t *testing.T) {
		repo := newFakeKBRepo()
		repo.rows["existing"] = &types.KnowledgeBase{ID: "existing", TenantID: 1, Name: "existing"}
		svc := newPR3KBServiceWithCommercial(
			repo,
			&fakeRegistry{registered: map[string]struct{}{}},
			&fakeOwnership{},
			&fakeLexCommercialService{maxKnowledgeBases: 1},
		)

		_, err := svc.CreateKnowledgeBase(ctxWithTenant(1), &types.KnowledgeBase{Name: "next"})

		require.Error(t, err)
		appErr, ok := apperrors.IsAppError(err)
		require.True(t, ok)
		assert.Equal(t, apperrors.ErrTooManyRequests, appErr.Code)
		assert.Equal(t, 429, appErr.HTTPCode)
		assert.Contains(t, appErr.Message, "知识空间数量已达到当前套餐上限")
		assert.Len(t, repo.rows, 1, "must not persist when quota is exceeded")
	})

	t.Run("unlimited plan does not block", func(t *testing.T) {
		repo := newFakeKBRepo()
		repo.rows["existing"] = &types.KnowledgeBase{ID: "existing", TenantID: 1, Name: "existing"}
		svc := newPR3KBServiceWithCommercial(
			repo,
			&fakeRegistry{registered: map[string]struct{}{}},
			&fakeOwnership{},
			&fakeLexCommercialService{maxKnowledgeBases: 0},
		)

		_, err := svc.CreateKnowledgeBase(ctxWithTenant(1), &types.KnowledgeBase{Name: "next"})

		require.NoError(t, err)
		assert.Len(t, repo.rows, 2)
	})

	t.Run("commercial service is optional for legacy deployments", func(t *testing.T) {
		repo := newFakeKBRepo()
		repo.rows["existing"] = &types.KnowledgeBase{ID: "existing", TenantID: 1, Name: "existing"}
		svc := newPR3KBService(repo, &fakeRegistry{registered: map[string]struct{}{}}, &fakeOwnership{})

		_, err := svc.CreateKnowledgeBase(ctxWithTenant(1), &types.KnowledgeBase{Name: "next"})

		require.NoError(t, err)
		assert.Len(t, repo.rows, 2)
	})
}

// ---------------------------------------------------------------------------
// CopyKnowledgeBase — embedding model + vector store defenses
// ---------------------------------------------------------------------------

func TestCopyKnowledgeBase_Defenses(t *testing.T) {
	mkKB := func(id string, tenant uint64, embed string, vsid *string) *types.KnowledgeBase {
		return &types.KnowledgeBase{
			ID: id, Name: id, TenantID: tenant, EmbeddingModelID: embed, VectorStoreID: vsid,
		}
	}
	storeA := "store-A"
	storeB := "store-B"

	t.Run("dstKB empty -> new KB inherits VectorStoreID", func(t *testing.T) {
		repo := newFakeKBRepo()
		repo.rows["src"] = mkKB("src", 1, "embed-1", &storeA)
		svc := newPR3KBService(repo, &fakeRegistry{}, &fakeOwnership{})

		src, tgt, err := svc.CopyKnowledgeBase(ctxWithTenant(1), "src", "")
		require.NoError(t, err)
		require.NotNil(t, src.VectorStoreID)
		require.NotNil(t, tgt.VectorStoreID)
		assert.Equal(t, *src.VectorStoreID, *tgt.VectorStoreID, "M17: VectorStoreID preserved")

		// Reload from fake repo and re-verify
		stored := repo.rows[tgt.ID]
		require.NotNil(t, stored)
		require.NotNil(t, stored.VectorStoreID)
		assert.Equal(t, storeA, *stored.VectorStoreID)
	})

	t.Run("dstKB empty + source nil VectorStoreID -> new target nil too", func(t *testing.T) {
		repo := newFakeKBRepo()
		repo.rows["src"] = mkKB("src", 1, "embed-1", nil)
		svc := newPR3KBService(repo, &fakeRegistry{}, &fakeOwnership{})

		_, tgt, err := svc.CopyKnowledgeBase(ctxWithTenant(1), "src", "")
		require.NoError(t, err)
		assert.Nil(t, tgt.VectorStoreID)
	})

	t.Run("dstKB set + same embedding model + both nil stores -> OK", func(t *testing.T) {
		repo := newFakeKBRepo()
		repo.rows["src"] = mkKB("src", 1, "embed-1", nil)
		repo.rows["dst"] = mkKB("dst", 1, "embed-1", nil)
		svc := newPR3KBService(repo, &fakeRegistry{}, &fakeOwnership{})

		_, _, err := svc.CopyKnowledgeBase(ctxWithTenant(1), "src", "dst")
		require.NoError(t, err)
	})

	t.Run("dstKB set + same store UUID -> OK", func(t *testing.T) {
		repo := newFakeKBRepo()
		repo.rows["src"] = mkKB("src", 1, "embed-1", &storeA)
		repo.rows["dst"] = mkKB("dst", 1, "embed-1", &storeA)
		svc := newPR3KBService(repo, &fakeRegistry{}, &fakeOwnership{})

		_, _, err := svc.CopyKnowledgeBase(ctxWithTenant(1), "src", "dst")
		require.NoError(t, err)
	})

	t.Run("dstKB set + different embedding models -> 400", func(t *testing.T) {
		repo := newFakeKBRepo()
		repo.rows["src"] = mkKB("src", 1, "embed-1", &storeA)
		repo.rows["dst"] = mkKB("dst", 1, "embed-2", &storeA)
		svc := newPR3KBService(repo, &fakeRegistry{}, &fakeOwnership{})

		_, _, err := svc.CopyKnowledgeBase(ctxWithTenant(1), "src", "dst")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "different embedding models")
	})

	t.Run("dstKB set + different stores -> 400 (no Phase number)", func(t *testing.T) {
		repo := newFakeKBRepo()
		repo.rows["src"] = mkKB("src", 1, "embed-1", &storeA)
		repo.rows["dst"] = mkKB("dst", 1, "embed-1", &storeB)
		svc := newPR3KBService(repo, &fakeRegistry{}, &fakeOwnership{})

		_, _, err := svc.CopyKnowledgeBase(ctxWithTenant(1), "src", "dst")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "different vector stores")
		assert.NotContains(t, err.Error(), "Phase 4", "internal roadmap labels must not leak to end-user error messages")
	})

	t.Run("dstKB set + one nil + one set -> 400", func(t *testing.T) {
		repo := newFakeKBRepo()
		repo.rows["src"] = mkKB("src", 1, "embed-1", nil)
		repo.rows["dst"] = mkKB("dst", 1, "embed-1", &storeA)
		svc := newPR3KBService(repo, &fakeRegistry{}, &fakeOwnership{})

		_, _, err := svc.CopyKnowledgeBase(ctxWithTenant(1), "src", "dst")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "different vector stores")
	})
}
