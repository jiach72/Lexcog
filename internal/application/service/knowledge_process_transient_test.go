package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/Tencent/WeKnora/internal/models/embedding"
	"github.com/Tencent/WeKnora/internal/models/gateway"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/hibiken/asynq"
)

func TestIsLikelyRateLimitErrorClassifiesGatewayQueueFull(t *testing.T) {
	if !isLikelyRateLimitError(gateway.ErrQueueFull) {
		t.Fatalf("expected gateway.ErrQueueFull to be classified as rate-limit/backpressure")
	}
}

func TestIsLikelyRateLimitErrorClassifiesHTTP429(t *testing.T) {
	err := errors.New("upstream returned HTTP 429: too many requests")
	if !isLikelyRateLimitError(err) {
		t.Fatalf("expected HTTP 429 error to be classified as rate-limit/backpressure")
	}
}

func TestIsLikelyRateLimitErrorDoesNotClassifyGenericFailure(t *testing.T) {
	err := errors.New("vector dimension mismatch")
	if isLikelyRateLimitError(err) {
		t.Fatalf("did not expect generic vector error to be classified as rate-limit/backpressure")
	}
}

func TestShouldRetryTransientEmbeddingIndexError(t *testing.T) {
	err := gateway.ErrQueueFull

	if !shouldRetryTransientEmbeddingIndexError(err, ProcessChunksOptions{
		RetryTransientEmbeddingErrors: true,
		IsLastRetry:                   false,
	}) {
		t.Fatalf("expected non-final embedding queue pressure to be retried")
	}

	if shouldRetryTransientEmbeddingIndexError(err, ProcessChunksOptions{
		RetryTransientEmbeddingErrors: true,
		IsLastRetry:                   true,
	}) {
		t.Fatalf("did not expect final retry attempt to be treated as transient")
	}

	if shouldRetryTransientEmbeddingIndexError(errors.New("vector dimension mismatch"), ProcessChunksOptions{
		RetryTransientEmbeddingErrors: true,
	}) {
		t.Fatalf("did not expect non-rate-limit vector errors to be retried")
	}

	if shouldRetryTransientEmbeddingIndexError(err, ProcessChunksOptions{}) {
		t.Fatalf("did not expect sync callers to opt into transient retry by default")
	}
}

func TestTransientEmbeddingRetryMetadata(t *testing.T) {
	meta := transientEmbeddingRetryMetadata(gateway.ErrQueueFull, ProcessChunksOptions{
		RetryCount: 2,
		MaxRetry:   3,
	})

	if meta["retrying"] != true {
		t.Fatalf("retrying = %v, want true", meta["retrying"])
	}
	if meta["reason"] != "model_gateway_backpressure" {
		t.Fatalf("reason = %v", meta["reason"])
	}
	if meta["error_code"] != "EMBEDDING_RATE_LIMIT" {
		t.Fatalf("error_code = %v", meta["error_code"])
	}
	if meta["retry_count"] != 2 || meta["max_retry"] != 3 {
		t.Fatalf("retry tuple = %v/%v, want 2/3", meta["retry_count"], meta["max_retry"])
	}
}

type knowledgeGatewayAuditCapture struct {
	interfaces.AuditLogService
	entries []*types.AuditLog
}

func (c *knowledgeGatewayAuditCapture) Log(_ context.Context, entry *types.AuditLog) error {
	c.entries = append(c.entries, entry)
	return nil
}

func TestWithKnowledgeModelGatewayAuditWritesCommercialAudit(t *testing.T) {
	audit := &knowledgeGatewayAuditCapture{}
	svc := &knowledgeService{audit: audit}
	ctx := context.WithValue(context.Background(), types.UserIDContextKey, "u-1")
	ctx = types.WithModelRuntimeEntitlements(ctx, &types.ModelRuntimeEntitlements{
		TenantID:                42,
		PlanCode:                "lite",
		ModelConcurrentRequests: 1,
		ModelQueueDepth:         0,
		ModelQueuePriority:      "low",
	})
	knowledge := &types.Knowledge{
		ID:              "knowledge-1",
		TenantID:        42,
		KnowledgeBaseID: "kb-1",
		Title:           "合同.docx",
	}

	ctx = svc.withKnowledgeModelGatewayAudit(ctx, knowledge, types.StageEmbedding)
	ctx = gateway.WithEventKey(ctx, "tenant:42:zhipu:embedding-3")
	limiter := gateway.NewLimiter(1)
	release, err := limiter.AcquireWithOptions(ctx, "tenant:42:zhipu:embedding-3", gateway.LimitOptions{
		Concurrency: 1,
		QueueDepth:  0,
		Priority:    "low",
	})
	if err != nil {
		t.Fatalf("first acquire: %v", err)
	}
	defer release()
	_, err = limiter.AcquireWithOptions(ctx, "tenant:42:zhipu:embedding-3", gateway.LimitOptions{
		Concurrency: 1,
		QueueDepth:  0,
		Priority:    "low",
	})
	if !errors.Is(err, gateway.ErrQueueFull) {
		t.Fatalf("second acquire err = %v, want ErrQueueFull", err)
	}

	if len(audit.entries) != 1 {
		t.Fatalf("audit entries = %+v, want 1", audit.entries)
	}
	got := audit.entries[0]
	if got.TenantID != 42 {
		t.Fatalf("tenant = %d, want 42", got.TenantID)
	}
	if got.ActorUserID != "u-1" {
		t.Fatalf("actor = %q, want u-1", got.ActorUserID)
	}
	if got.Action != types.AuditActionLexModelGatewayEvent {
		t.Fatalf("action = %q, want %q", got.Action, types.AuditActionLexModelGatewayEvent)
	}
	if got.Outcome != types.AuditOutcomeDenied {
		t.Fatalf("outcome = %q, want %q", got.Outcome, types.AuditOutcomeDenied)
	}
	if got.TargetType != "knowledge" || got.TargetID != "knowledge-1" {
		t.Fatalf("target = %s/%s, want knowledge/knowledge-1", got.TargetType, got.TargetID)
	}

	var details map[string]any
	if err := json.Unmarshal(got.Details, &details); err != nil {
		t.Fatalf("details json: %v", err)
	}
	if details["event"] != gateway.EventQueueFull {
		t.Fatalf("event = %v, want %s", details["event"], gateway.EventQueueFull)
	}
	if details["gateway_key"] != "zhipu:embedding-3" {
		t.Fatalf("gateway_key = %v, want zhipu:embedding-3", details["gateway_key"])
	}
	if details["plan_code"] != "lite" {
		t.Fatalf("plan_code = %v, want lite", details["plan_code"])
	}
	if details["stage"] != types.StageEmbedding {
		t.Fatalf("stage = %v, want %s", details["stage"], types.StageEmbedding)
	}
	if details["knowledge_base_id"] != "kb-1" {
		t.Fatalf("knowledge_base_id = %v, want kb-1", details["knowledge_base_id"])
	}
}

type processChunksKnowledgeRepoStub struct {
	interfaces.KnowledgeRepository
	knowledge         *types.Knowledge
	updates           []*types.Knowledge
	columnUpdates     map[string]any
	getKnowledgeCalls int
}

func (s *processChunksKnowledgeRepoStub) GetKnowledgeByID(
	_ context.Context,
	_ uint64,
	_ string,
) (*types.Knowledge, error) {
	s.getKnowledgeCalls++
	if s.knowledge == nil {
		return nil, nil
	}
	copy := *s.knowledge
	return &copy, nil
}

func (s *processChunksKnowledgeRepoStub) UpdateKnowledge(_ context.Context, knowledge *types.Knowledge) error {
	if knowledge == nil {
		return nil
	}
	copy := *knowledge
	s.updates = append(s.updates, &copy)
	s.knowledge = &copy
	return nil
}

func (s *processChunksKnowledgeRepoStub) UpdateKnowledgeColumn(
	_ context.Context,
	_ string,
	column string,
	value interface{},
) error {
	if s.columnUpdates == nil {
		s.columnUpdates = map[string]any{}
	}
	s.columnUpdates[column] = value
	return nil
}

type processChunksChunkServiceStub struct {
	interfaces.ChunkService
	createdChunks     []*types.Chunk
	deleteByKnowledge int
}

func (s *processChunksChunkServiceStub) CreateChunks(_ context.Context, chunks []*types.Chunk) error {
	s.createdChunks = append(s.createdChunks, chunks...)
	return nil
}

func (s *processChunksChunkServiceStub) DeleteChunksByKnowledgeID(_ context.Context, _ string) error {
	s.deleteByKnowledge++
	return nil
}

type processChunksTenantRepoStub struct {
	interfaces.TenantRepository
	tenant *types.Tenant
}

func (s *processChunksTenantRepoStub) GetTenantByID(_ context.Context, _ uint64) (*types.Tenant, error) {
	return s.tenant, nil
}

func (s *processChunksTenantRepoStub) AdjustStorageUsed(context.Context, uint64, int64) error {
	return nil
}

type processChunksModelServiceStub struct {
	interfaces.ModelService
	embedder embedding.Embedder
}

func (s *processChunksModelServiceStub) GetEmbeddingModel(context.Context, string) (embedding.Embedder, error) {
	return s.embedder, nil
}

type processChunksKBServiceStub struct {
	interfaces.KnowledgeBaseService
	kb *types.KnowledgeBase
}

func (s *processChunksKBServiceStub) GetKnowledgeBaseByID(context.Context, string) (*types.KnowledgeBase, error) {
	return s.kb, nil
}

func (s *processChunksKBServiceStub) DefaultKnowledgeBaseRuntimeConfig(
	context.Context,
	*types.KnowledgeBase,
) error {
	return nil
}

type processChunksEmbedderStub struct{}

func (processChunksEmbedderStub) Embed(context.Context, string) ([]float32, error) {
	return []float32{0.1, 0.2, 0.3}, nil
}

func (processChunksEmbedderStub) BatchEmbed(_ context.Context, texts []string) ([][]float32, error) {
	result := make([][]float32, len(texts))
	for i := range texts {
		result[i] = []float32{0.1, 0.2, 0.3}
	}
	return result, nil
}

func (processChunksEmbedderStub) GetModelName() string { return "embedding-test" }
func (processChunksEmbedderStub) GetDimensions() int   { return 3 }
func (processChunksEmbedderStub) GetModelID() string   { return "embedding-model-1" }

func (processChunksEmbedderStub) BatchEmbedWithPool(
	ctx context.Context,
	model embedding.Embedder,
	texts []string,
) ([][]float32, error) {
	return model.BatchEmbed(ctx, texts)
}

type processChunksRetrieveEngineStub struct {
	interfaces.RetrieveEngineService
	batchErr                error
	batchIndexCalls         int
	deleteByKnowledgeCalls  int
	estimateStorageSizeCall int
}

func (s *processChunksRetrieveEngineStub) EngineType() types.RetrieverEngineType {
	return types.PostgresRetrieverEngineType
}

func (s *processChunksRetrieveEngineStub) Support() []types.RetrieverType {
	return []types.RetrieverType{types.VectorRetrieverType, types.KeywordsRetrieverType}
}

func (s *processChunksRetrieveEngineStub) Retrieve(
	context.Context,
	types.RetrieveParams,
) ([]*types.RetrieveResult, error) {
	return nil, nil
}

func (s *processChunksRetrieveEngineStub) BatchIndex(
	context.Context,
	embedding.Embedder,
	[]*types.IndexInfo,
	[]types.RetrieverType,
) error {
	s.batchIndexCalls++
	return s.batchErr
}

func (s *processChunksRetrieveEngineStub) EstimateStorageSize(
	context.Context,
	embedding.Embedder,
	[]*types.IndexInfo,
	[]types.RetrieverType,
) int64 {
	s.estimateStorageSizeCall++
	return 0
}

func (s *processChunksRetrieveEngineStub) DeleteByKnowledgeIDList(
	context.Context,
	[]string,
	int,
	string,
) error {
	s.deleteByKnowledgeCalls++
	return nil
}

type processChunksRetrieveRegistryStub struct {
	interfaces.RetrieveEngineRegistry
	engine interfaces.RetrieveEngineService
}

func (s *processChunksRetrieveRegistryStub) GetRetrieveEngineService(
	types.RetrieverEngineType,
) (interfaces.RetrieveEngineService, error) {
	return s.engine, nil
}

func (s *processChunksRetrieveRegistryStub) GetByStoreID(string) (interfaces.RetrieveEngineService, error) {
	return s.engine, nil
}

type processChunksGraphRepoStub struct {
	interfaces.RetrieveGraphRepository
}

func (processChunksGraphRepoStub) DelGraph(context.Context, []types.NameSpace) error {
	return nil
}

func TestProcessChunksRetriesEmbeddingBackpressureWithoutFailingKnowledge(t *testing.T) {
	tenant := &types.Tenant{
		ID:           42,
		StorageQuota: 0,
		RetrieverEngines: types.RetrieverEngines{Engines: []types.RetrieverEngineParams{
			{RetrieverType: types.VectorRetrieverType, RetrieverEngineType: types.PostgresRetrieverEngineType},
			{RetrieverType: types.KeywordsRetrieverType, RetrieverEngineType: types.PostgresRetrieverEngineType},
		}},
	}
	knowledge := &types.Knowledge{
		ID:              "knowledge-queue-full",
		TenantID:        tenant.ID,
		KnowledgeBaseID: "kb-queue-full",
		Title:           "合同.docx",
		FileType:        "docx",
		ParseStatus:     types.ParseStatusProcessing,
	}
	kb := &types.KnowledgeBase{
		ID:               knowledge.KnowledgeBaseID,
		TenantID:         tenant.ID,
		Type:             types.KnowledgeBaseTypeDocument,
		EmbeddingModelID: "embedding-model-1",
		IndexingStrategy: types.IndexingStrategy{VectorEnabled: true, KeywordEnabled: true},
	}
	repo := &processChunksKnowledgeRepoStub{knowledge: knowledge}
	chunkService := &processChunksChunkServiceStub{}
	retrieveEngine := &processChunksRetrieveEngineStub{batchErr: gateway.ErrQueueFull}
	svc := &knowledgeService{
		repo:           repo,
		chunkService:   chunkService,
		tenantRepo:     &processChunksTenantRepoStub{tenant: tenant},
		modelService:   &processChunksModelServiceStub{embedder: processChunksEmbedderStub{}},
		retrieveEngine: &processChunksRetrieveRegistryStub{engine: retrieveEngine},
		graphEngine:    processChunksGraphRepoStub{},
		spanTracker:    noopSpanTracker{},
	}

	ctx := context.WithValue(context.Background(), types.TenantInfoContextKey, tenant)
	ctx = context.WithValue(ctx, types.TenantIDContextKey, tenant.ID)
	err := svc.processChunks(ctx, kb, knowledge, []types.ParsedChunk{{
		Content: "这是一个用于复现 embedding 队列满的文档分片。",
		Seq:     0,
		Start:   0,
		End:     24,
	}}, ProcessChunksOptions{
		RetryTransientEmbeddingErrors: true,
		IsLastRetry:                   false,
		RetryCount:                    1,
		MaxRetry:                      3,
	})

	if !errors.Is(err, ErrModelGatewayBackpressure) {
		t.Fatalf("processChunks err = %v, want ErrModelGatewayBackpressure", err)
	}
	if knowledge.ParseStatus == types.ParseStatusFailed {
		t.Fatalf("knowledge parse status = failed, want non-terminal retry state")
	}
	if knowledge.ParseStatus != types.ParseStatusProcessing {
		t.Fatalf("knowledge parse status = %q, want %q", knowledge.ParseStatus, types.ParseStatusProcessing)
	}
	for _, update := range repo.updates {
		if update.ParseStatus == types.ParseStatusFailed {
			t.Fatalf("UpdateKnowledge wrote failed status during transient retry: %+v", update)
		}
	}
	if len(chunkService.createdChunks) != 1 {
		t.Fatalf("created chunks = %d, want 1", len(chunkService.createdChunks))
	}
	if chunkService.deleteByKnowledge != 1 {
		t.Fatalf("chunk delete calls = %d, want only initial idempotent cleanup", chunkService.deleteByKnowledge)
	}
	if retrieveEngine.batchIndexCalls != 1 {
		t.Fatalf("BatchIndex calls = %d, want 1", retrieveEngine.batchIndexCalls)
	}
	if retrieveEngine.deleteByKnowledgeCalls != 1 {
		t.Fatalf("index delete calls = %d, want only initial idempotent cleanup", retrieveEngine.deleteByKnowledgeCalls)
	}
}

func TestProcessDocumentPassesRetryMetadataToEmbeddingBackpressureHandling(t *testing.T) {
	tenant := &types.Tenant{
		ID:           42,
		StorageQuota: 0,
		RetrieverEngines: types.RetrieverEngines{Engines: []types.RetrieverEngineParams{
			{RetrieverType: types.VectorRetrieverType, RetrieverEngineType: types.PostgresRetrieverEngineType},
			{RetrieverType: types.KeywordsRetrieverType, RetrieverEngineType: types.PostgresRetrieverEngineType},
		}},
	}
	knowledge := &types.Knowledge{
		ID:              "knowledge-process-document-queue-full",
		TenantID:        tenant.ID,
		KnowledgeBaseID: "kb-process-document-queue-full",
		Title:           "段落导入",
		FileType:        "txt",
		ParseStatus:     types.ParseStatusPending,
	}
	kb := &types.KnowledgeBase{
		ID:               knowledge.KnowledgeBaseID,
		TenantID:         tenant.ID,
		Type:             types.KnowledgeBaseTypeDocument,
		EmbeddingModelID: "embedding-model-1",
		IndexingStrategy: types.IndexingStrategy{VectorEnabled: true, KeywordEnabled: true},
	}
	repo := &processChunksKnowledgeRepoStub{knowledge: knowledge}
	retrieveEngine := &processChunksRetrieveEngineStub{batchErr: gateway.ErrQueueFull}
	svc := &knowledgeService{
		repo:           repo,
		kbService:      &processChunksKBServiceStub{kb: kb},
		chunkService:   &processChunksChunkServiceStub{},
		tenantRepo:     &processChunksTenantRepoStub{tenant: tenant},
		modelService:   &processChunksModelServiceStub{embedder: processChunksEmbedderStub{}},
		retrieveEngine: &processChunksRetrieveRegistryStub{engine: retrieveEngine},
		graphEngine:    processChunksGraphRepoStub{},
		spanTracker:    noopSpanTracker{},
	}

	payloadBytes, err := json.Marshal(types.DocumentProcessPayload{
		RequestId:       "req-process-document-queue-full",
		TenantID:        tenant.ID,
		KnowledgeID:     knowledge.ID,
		KnowledgeBaseID: knowledge.KnowledgeBaseID,
		Passages:        []string{"第一段内容用于触发段落导入路径。"},
		Attempt:         1,
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	ctx := types.WithTaskMetadata(context.Background(), types.TaskMetadata{
		ID:         "task-process-document-queue-full",
		Queue:      types.QueueDefault,
		RetryCount: 1,
		MaxRetry:   3,
	})

	err = svc.ProcessDocument(ctx, asynq.NewTask(types.TypeDocumentProcess, payloadBytes))

	if !errors.Is(err, ErrModelGatewayBackpressure) {
		t.Fatalf("ProcessDocument err = %v, want ErrModelGatewayBackpressure", err)
	}
	if repo.knowledge.ParseStatus == types.ParseStatusFailed {
		t.Fatalf("knowledge parse status = failed, want retryable processing state")
	}
	if repo.knowledge.ParseStatus != types.ParseStatusProcessing {
		t.Fatalf("knowledge parse status = %q, want %q", repo.knowledge.ParseStatus, types.ParseStatusProcessing)
	}
	failedUpdates := 0
	for _, update := range repo.updates {
		if update.ParseStatus == types.ParseStatusFailed {
			failedUpdates++
		}
	}
	if failedUpdates != 0 {
		t.Fatalf("failed updates = %d, want 0 during non-final embedding backpressure retry", failedUpdates)
	}
	if retrieveEngine.batchIndexCalls != 1 {
		t.Fatalf("BatchIndex calls = %d, want 1", retrieveEngine.batchIndexCalls)
	}
}
