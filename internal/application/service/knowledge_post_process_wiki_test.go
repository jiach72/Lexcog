package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/application/repository"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/glebarez/sqlite"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const knowledgePostProcessWikiTestDDL = `
CREATE TABLE IF NOT EXISTS knowledges (
    id VARCHAR(64) PRIMARY KEY,
    tenant_id INTEGER NOT NULL DEFAULT 0,
    knowledge_base_id VARCHAR(64),
    parse_status VARCHAR(32) NOT NULL DEFAULT 'pending',
    summary_status VARCHAR(32) NOT NULL DEFAULT 'none',
    pending_subtasks_count INTEGER NOT NULL DEFAULT 0,
    error_message TEXT,
    processed_at DATETIME,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE TABLE IF NOT EXISTS task_pending_ops (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id   INTEGER NOT NULL,
    task_type   VARCHAR(64) NOT NULL,
    scope       VARCHAR(32) NOT NULL,
    scope_id    VARCHAR(64) NOT NULL,
    op          VARCHAR(32) NOT NULL,
    dedup_key   VARCHAR(128) NOT NULL DEFAULT '',
    payload     TEXT NOT NULL DEFAULT '{}',
    fail_count  INTEGER NOT NULL DEFAULT 0,
    enqueued_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    claimed_at  DATETIME
);
`

type wikiPostProcessKBServiceStub struct {
	interfaces.KnowledgeBaseService
	kb             *types.KnowledgeBase
	runtimeDefault func(*types.KnowledgeBase) error
	runtimeCalls   int
}

func (s *wikiPostProcessKBServiceStub) GetKnowledgeBaseByIDOnly(context.Context, string) (*types.KnowledgeBase, error) {
	return s.kb, nil
}

func (s *wikiPostProcessKBServiceStub) DefaultKnowledgeBaseRuntimeConfig(_ context.Context, kb *types.KnowledgeBase) error {
	s.runtimeCalls++
	if s.runtimeDefault != nil {
		return s.runtimeDefault(kb)
	}
	return nil
}

type wikiPostProcessChunkServiceStub struct {
	interfaces.ChunkService
	chunks []*types.Chunk
}

func (s *wikiPostProcessChunkServiceStub) ListChunksByKnowledgeID(context.Context, string) ([]*types.Chunk, error) {
	return s.chunks, nil
}

type wikiPostProcessTaskEnqueuerStub struct {
	interfaces.TaskEnqueuer
	knowledgeRepo interfaces.KnowledgeRepository
	task          *asynq.Task
}

func (s *wikiPostProcessTaskEnqueuerStub) Enqueue(task *asynq.Task, _ ...asynq.Option) (*asynq.TaskInfo, error) {
	s.task = task
	if task.Type() == types.TypeSummaryGeneration && s.knowledgeRepo != nil {
		var payload types.SummaryGenerationPayload
		if err := json.Unmarshal(task.Payload(), &payload); err == nil {
			_, _, _ = s.knowledgeRepo.FinalizeSubtask(context.Background(), payload.KnowledgeID)
		}
	}
	return &asynq.TaskInfo{ID: "task-1", Queue: "default"}, nil
}

type wikiPostProcessPendingRepoStub struct {
	interfaces.TaskPendingOpsRepository
	err      error
	enqueues int
}

func (s *wikiPostProcessPendingRepoStub) Enqueue(context.Context, *types.TaskPendingOp) error {
	s.enqueues++
	return s.err
}

func (s *wikiPostProcessPendingRepoStub) PeekBatch(context.Context, string, string, string, int) ([]*types.TaskPendingOp, error) {
	return nil, nil
}

func (s *wikiPostProcessPendingRepoStub) DeleteByIDs(context.Context, []int64) error { return nil }
func (s *wikiPostProcessPendingRepoStub) IncrFailCount(context.Context, int64) (int, error) {
	return 0, nil
}
func (s *wikiPostProcessPendingRepoStub) PendingCount(context.Context, string, string, string) (int64, error) {
	return 0, nil
}
func (s *wikiPostProcessPendingRepoStub) DeleteByDedupKey(context.Context, string, string, string, string, string) error {
	return nil
}

type wikiPostProcessFailingEnqueuerStub struct {
	interfaces.TaskEnqueuer
	err error
}

func (s *wikiPostProcessFailingEnqueuerStub) Enqueue(*asynq.Task, ...asynq.Option) (*asynq.TaskInfo, error) {
	return nil, s.err
}

func TestKnowledgePostProcess_DoesNotCountWikiAsBlockingSubtask(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec(knowledgePostProcessWikiTestDDL).Error)

	knowledgeRepo := repository.NewKnowledgeRepository(db)
	pendingRepo := repository.NewTaskPendingOpsRepository(db)

	now := time.Now().UTC()
	require.NoError(t, db.Exec(
		`INSERT INTO knowledges (id, tenant_id, knowledge_base_id, parse_status, summary_status, pending_subtasks_count, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		"kid-1", 1, "kb-1", types.ParseStatusProcessing, types.SummaryStatusNone, 1, now,
	).Error)

	svc := &KnowledgePostProcessService{
		knowledgeRepo: knowledgeRepo,
		kbService:     &wikiPostProcessKBServiceStub{kb: &types.KnowledgeBase{ID: "kb-1", TenantID: 1, IndexingStrategy: types.IndexingStrategy{WikiEnabled: true}, SummaryModelID: "summary-model"}},
		chunkService:  &wikiPostProcessChunkServiceStub{chunks: []*types.Chunk{{ID: "chunk-1", TenantID: 1, KnowledgeID: "kid-1", KnowledgeBaseID: "kb-1", ChunkType: types.ChunkTypeText, Content: "hello wiki", ChunkIndex: 0, IsEnabled: true}}},
		taskEnqueuer:  &wikiPostProcessTaskEnqueuerStub{knowledgeRepo: knowledgeRepo},
		pendingRepo:   pendingRepo,
		spanTracker:   noopSpanTracker{},
	}

	payloadBytes, err := json.Marshal(types.KnowledgePostProcessPayload{
		TenantID:        1,
		KnowledgeID:     "kid-1",
		KnowledgeBaseID: "kb-1",
		Attempt:         1,
	})
	require.NoError(t, err)

	err = svc.Handle(context.Background(), asynq.NewTask(types.TypeKnowledgePostProcess, payloadBytes))
	require.NoError(t, err)

	var updated types.Knowledge
	require.NoError(t, db.First(&updated, "id = ?", "kid-1").Error)
	require.Equal(t, types.ParseStatusCompleted, updated.ParseStatus)
	require.Equal(t, 0, updated.PendingSubtasksCount)
	require.NotNil(t, updated.ProcessedAt)

	rows, err := pendingRepo.PeekBatch(context.Background(), "wiki:ingest", types.TaskScopeKnowledgeBase, "kb-1", 10)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, "kid-1", rows[0].DedupKey)
}

func TestEnqueueWikiIngestReportsPersistedOpWhenTriggerEnqueueFails(t *testing.T) {
	pendingRepo := &wikiPostProcessPendingRepoStub{}
	enqueuer := &wikiPostProcessFailingEnqueuerStub{err: errors.New("redis unavailable")}

	persisted, err := EnqueueWikiIngest(context.Background(), enqueuer, pendingRepo, 1, "kb-1", "kid-1")

	require.Error(t, err)
	require.True(t, persisted)
	require.Equal(t, 1, pendingRepo.enqueues)
}

func TestWikiIngestWorkerAppliesRuntimeDefaultsBeforeCheckingSynthesisModel(t *testing.T) {
	kbStub := &wikiPostProcessKBServiceStub{
		kb: &types.KnowledgeBase{
			ID:               "kb-legacy-wiki",
			TenantID:         1,
			IndexingStrategy: types.IndexingStrategy{WikiEnabled: true},
		},
		runtimeDefault: func(kb *types.KnowledgeBase) error {
			kb.SummaryModelID = "summary-model"
			kb.WikiConfig = &types.WikiConfig{SynthesisModelID: "summary-model"}
			return nil
		},
	}
	modelSvc := &fakeKBModelService{chatErr: errors.New("chat model unavailable")}
	svc := &wikiIngestService{
		kbService:     kbStub,
		modelService:  modelSvc,
		pendingRepo:   &wikiPostProcessPendingRepoStub{},
		spanTracker:   noopSpanTracker{},
		redisClient:   nil,
		knowledgeRepo: nil,
	}

	payloadBytes, err := json.Marshal(WikiIngestPayload{
		TenantID:        1,
		KnowledgeBaseID: "kb-legacy-wiki",
	})
	require.NoError(t, err)

	err = svc.ProcessWikiIngest(context.Background(), asynq.NewTask(types.TypeWikiIngest, payloadBytes))

	require.Error(t, err)
	require.NotContains(t, err.Error(), "no synthesis model configured")
	require.Contains(t, err.Error(), "get chat model")
	require.Equal(t, 1, kbStub.runtimeCalls)
	require.NotNil(t, kbStub.kb.WikiConfig)
	require.Equal(t, "summary-model", kbStub.kb.WikiConfig.SynthesisModelID)
}

func TestEnqueueWikiIngestReturnsErrorWhenTaskEnqueuerIsNil(t *testing.T) {
	pendingRepo := &wikiPostProcessPendingRepoStub{}

	var (
		persisted bool
		err       error
	)
	require.NotPanics(t, func() {
		persisted, err = EnqueueWikiIngest(context.Background(), nil, pendingRepo, 1, "kb-1", "kid-1")
	})

	require.Error(t, err)
	require.True(t, persisted)
	require.Equal(t, 1, pendingRepo.enqueues)
}

func TestEnqueueWikiRetractDoesNotPanicWhenTaskEnqueuerIsNil(t *testing.T) {
	pendingRepo := &wikiPostProcessPendingRepoStub{}

	require.NotPanics(t, func() {
		EnqueueWikiRetract(context.Background(), nil, pendingRepo, WikiRetractPayload{
			TenantID:        1,
			KnowledgeBaseID: "kb-1",
			KnowledgeID:     "kid-1",
			DocTitle:        "doc",
		})
	})

	require.Equal(t, 1, pendingRepo.enqueues)
}
