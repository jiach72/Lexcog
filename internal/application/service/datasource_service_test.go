package service

import (
	"context"
	"encoding/json"
	"mime/multipart"
	"strings"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type datasourceAuditCapture struct {
	interfaces.AuditLogService
	entries []*types.AuditLog
}

func (a *datasourceAuditCapture) Log(_ context.Context, entry *types.AuditLog) error {
	a.entries = append(a.entries, entry)
	return nil
}

type datasourceRepoStub struct {
	interfaces.DataSourceRepository
	ds          *types.DataSource
	syncUpdated *types.DataSource
}

func (r *datasourceRepoStub) FindByID(context.Context, string) (*types.DataSource, error) {
	return r.ds, nil
}

func (r *datasourceRepoStub) Update(context.Context, *types.DataSource) error {
	return nil
}

func (r *datasourceRepoStub) UpdateSyncState(_ context.Context, ds *types.DataSource) error {
	r.syncUpdated = ds
	r.ds = ds
	return nil
}

type syncLogRepoStub struct {
	interfaces.SyncLogRepository
	created       *types.SyncLog
	byID          map[string]*types.SyncLog
	updatedResult *types.SyncLog
}

func (r *syncLogRepoStub) Create(_ context.Context, log *types.SyncLog) error {
	if log.ID == "" {
		log.ID = "sync-1"
	}
	if log.StartedAt.IsZero() {
		log.StartedAt = time.Now().UTC()
	}
	r.created = log
	return nil
}

func (r *syncLogRepoStub) Update(context.Context, *types.SyncLog) error {
	return nil
}

func (r *syncLogRepoStub) FindByID(_ context.Context, id string) (*types.SyncLog, error) {
	if r.byID != nil {
		if log := r.byID[id]; log != nil {
			return log, nil
		}
	}
	if r.created != nil && r.created.ID == id {
		return r.created, nil
	}
	return nil, datasource.ErrSyncLogNotFound
}

func (r *syncLogRepoStub) UpdateResult(_ context.Context, log *types.SyncLog) error {
	r.updatedResult = log
	r.created = log
	return nil
}

type taskEnqueuerStub struct {
	interfaces.TaskEnqueuer
	task *asynq.Task
}

func (e *taskEnqueuerStub) Enqueue(task *asynq.Task, _ ...asynq.Option) (*asynq.TaskInfo, error) {
	e.task = task
	return &asynq.TaskInfo{ID: "task-1"}, nil
}

type processSyncConnectorStub struct {
	items      []types.FetchedItem
	nextCursor *types.SyncCursor
}

func (c *processSyncConnectorStub) Type() string { return types.ConnectorTypeFileSystem }

func (c *processSyncConnectorStub) Validate(context.Context, *types.DataSourceConfig) error {
	return nil
}

func (c *processSyncConnectorStub) ListResources(context.Context, *types.DataSourceConfig) ([]types.Resource, error) {
	return nil, nil
}

func (c *processSyncConnectorStub) FetchAll(
	context.Context,
	*types.DataSourceConfig,
	[]string,
) ([]types.FetchedItem, error) {
	return c.items, nil
}

func (c *processSyncConnectorStub) FetchIncremental(
	context.Context,
	*types.DataSourceConfig,
	*types.SyncCursor,
) ([]types.FetchedItem, *types.SyncCursor, error) {
	return c.items, c.nextCursor, nil
}

type processSyncKnowledgeRepoStub struct {
	interfaces.KnowledgeRepository
}

func (r *processSyncKnowledgeRepoStub) FindByMetadataKey(
	context.Context,
	uint64,
	string,
	string,
	string,
) (*types.Knowledge, error) {
	return nil, nil
}

type processSyncKnowledgeServiceStub struct {
	interfaces.KnowledgeService
	repo      *processSyncKnowledgeRepoStub
	fileCalls []processSyncFileCall
	deleteIDs []string
}

type processSyncFileCall struct {
	kbID           string
	metadata       map[string]string
	customFileName string
	tagID          string
	channel        string
}

func (s *processSyncKnowledgeServiceStub) GetRepository() interfaces.KnowledgeRepository {
	return s.repo
}

func (s *processSyncKnowledgeServiceStub) CreateKnowledgeFromFile(
	_ context.Context,
	kbID string,
	_ *multipart.FileHeader,
	metadata map[string]string,
	_ *bool,
	customFileName string,
	tagID string,
	channel string,
	_ *types.KnowledgeProcessOverrides,
) (*types.Knowledge, error) {
	cp := map[string]string{}
	for k, v := range metadata {
		cp[k] = v
	}
	s.fileCalls = append(s.fileCalls, processSyncFileCall{
		kbID:           kbID,
		metadata:       cp,
		customFileName: customFileName,
		tagID:          tagID,
		channel:        channel,
	})
	return &types.Knowledge{ID: "k-created", KnowledgeBaseID: kbID}, nil
}

func (s *processSyncKnowledgeServiceStub) DeleteKnowledge(_ context.Context, id string) error {
	s.deleteIDs = append(s.deleteIDs, id)
	return nil
}

type processSyncTenantRepoStub struct {
	interfaces.TenantRepository
	tenant *types.Tenant
}

func (r *processSyncTenantRepoStub) GetTenantByID(_ context.Context, id uint64) (*types.Tenant, error) {
	if r.tenant != nil {
		return r.tenant, nil
	}
	return &types.Tenant{ID: id, Name: "Tenant"}, nil
}

type processSyncTagServiceStub struct {
	interfaces.KnowledgeTagService
	tag *types.KnowledgeTag
}

func (s *processSyncTagServiceStub) FindOrCreateTagByName(_ context.Context, kbID string, name string) (*types.KnowledgeTag, error) {
	if s.tag != nil {
		return s.tag, nil
	}
	return &types.KnowledgeTag{ID: "tag-ds", KnowledgeBaseID: kbID, Name: name}, nil
}

func TestAllFetchedItemsFailedError(t *testing.T) {
	err := allFetchedItemsFailedError(&types.SyncResult{
		Total:  2,
		Failed: 2,
		Errors: []string{"doc one: export failed"},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "all fetched items failed during sync (2/2)")
	assert.Contains(t, err.Error(), "doc one: export failed")
}

func TestAllFetchedItemsFailedErrorIgnoresPartialFailure(t *testing.T) {
	err := allFetchedItemsFailedError(&types.SyncResult{
		Total:   3,
		Created: 1,
		Failed:  2,
	})
	require.NoError(t, err)
}

func TestAllFetchedItemsFailedErrorIgnoresSkippedItems(t *testing.T) {
	err := allFetchedItemsFailedError(&types.SyncResult{
		Total:   3,
		Skipped: 3,
	})
	require.NoError(t, err)
}

func TestAllFetchedItemsFailedErrorTruncatesLongDetail(t *testing.T) {
	err := allFetchedItemsFailedError(&types.SyncResult{
		Total:  1,
		Failed: 1,
		Errors: []string{strings.Repeat("x", 600)},
	})
	require.Error(t, err)
	assert.LessOrEqual(t, len(err.Error()), 560)
	assert.Contains(t, err.Error(), "...")
}

func TestDataSourceManualSyncWritesConnectorSyncedAudit(t *testing.T) {
	audit := &datasourceAuditCapture{}
	svc := &DataSourceService{
		dsRepo: &datasourceRepoStub{ds: &types.DataSource{
			ID:              "ds-1",
			TenantID:        42,
			KnowledgeBaseID: "kb-1",
			Type:            types.ConnectorTypeFileSystem,
			Status:          types.DataSourceStatusActive,
		}},
		syncLogRepo:  &syncLogRepoStub{},
		taskEnqueuer: &taskEnqueuerStub{},
		audit:        audit,
	}
	ctx := context.WithValue(context.Background(), types.UserIDContextKey, "u-admin")

	syncLog, err := svc.ManualSync(ctx, "ds-1")

	require.NoError(t, err)
	require.NotNil(t, syncLog)
	require.Len(t, audit.entries, 1)
	got := audit.entries[0]
	assert.Equal(t, uint64(42), got.TenantID)
	assert.Equal(t, "u-admin", got.ActorUserID)
	assert.Equal(t, types.AuditActionLexConnectorSynced, got.Action)
	assert.Equal(t, "data_source", got.TargetType)
	assert.Equal(t, "ds-1", got.TargetID)
	assert.Equal(t, types.AuditOutcomeSuccess, got.Outcome)

	var details map[string]any
	require.NoError(t, json.Unmarshal(got.Details, &details))
	assert.Equal(t, "enqueued", details["status"])
	assert.Equal(t, "ds-1", details["data_source_id"])
	assert.Equal(t, "sync-1", details["sync_log_id"])
	assert.Equal(t, types.ConnectorTypeFileSystem, details["connector_type"])
	assert.Equal(t, "kb-1", details["knowledge_base_id"])
}

func TestDataSourceRetrySyncLogRequeuesFailedSync(t *testing.T) {
	audit := &datasourceAuditCapture{}
	enqueuer := &taskEnqueuerStub{}
	syncLogRepo := &syncLogRepoStub{
		byID: map[string]*types.SyncLog{
			"failed-sync": {
				ID:           "failed-sync",
				DataSourceID: "ds-1",
				TenantID:     42,
				Status:       types.SyncLogStatusFailed,
				ErrorMessage: "fetch failed",
			},
		},
	}
	svc := &DataSourceService{
		dsRepo: &datasourceRepoStub{ds: &types.DataSource{
			ID:              "ds-1",
			TenantID:        42,
			KnowledgeBaseID: "kb-1",
			Type:            types.ConnectorTypeFileSystem,
			Status:          types.DataSourceStatusError,
		}},
		syncLogRepo:  syncLogRepo,
		taskEnqueuer: enqueuer,
		audit:        audit,
	}

	syncLog, err := svc.RetrySyncLog(context.Background(), "failed-sync")

	require.NoError(t, err)
	require.NotNil(t, syncLog)
	assert.Equal(t, "sync-1", syncLog.ID)
	assert.Equal(t, "ds-1", syncLog.DataSourceID)
	assert.Equal(t, uint64(42), syncLog.TenantID)
	require.NotNil(t, enqueuer.task)
	var payload types.DataSourceSyncPayload
	require.NoError(t, json.Unmarshal(enqueuer.task.Payload(), &payload))
	assert.Equal(t, "ds-1", payload.DataSourceID)
	assert.Equal(t, uint64(42), payload.TenantID)
	assert.Equal(t, "sync-1", payload.SyncLogID)
	assert.False(t, payload.ForceFull)
	require.Len(t, audit.entries, 1)
	assert.Equal(t, types.AuditActionLexConnectorSynced, audit.entries[0].Action)
	assert.Equal(t, types.AuditOutcomeSuccess, audit.entries[0].Outcome)
}

func TestDataSourceRetrySyncLogRejectsSuccessfulSync(t *testing.T) {
	svc := &DataSourceService{
		syncLogRepo: &syncLogRepoStub{
			byID: map[string]*types.SyncLog{
				"sync-ok": {
					ID:           "sync-ok",
					DataSourceID: "ds-1",
					TenantID:     42,
					Status:       types.SyncLogStatusSuccess,
				},
			},
		},
	}

	_, err := svc.RetrySyncLog(context.Background(), "sync-ok")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "only failed or partial sync logs can be retried")
}

func TestDataSourceProcessSyncPersistsResultCursorAndAudit(t *testing.T) {
	configJSON, err := (&types.DataSourceConfig{
		Type: types.ConnectorTypeFileSystem,
		Settings: map[string]interface{}{
			"root_path": "fixtures",
		},
	}).ToJSON()
	require.NoError(t, err)

	dsRepo := &datasourceRepoStub{ds: &types.DataSource{
		ID:              "ds-1",
		TenantID:        42,
		KnowledgeBaseID: "kb-1",
		Name:            "Legal Files",
		Type:            types.ConnectorTypeFileSystem,
		Config:          configJSON,
		SyncMode:        types.SyncModeIncremental,
		Status:          types.DataSourceStatusActive,
	}}
	syncLogRepo := &syncLogRepoStub{
		created: &types.SyncLog{
			ID:           "sync-1",
			DataSourceID: "ds-1",
			TenantID:     42,
			Status:       types.SyncLogStatusRunning,
			StartedAt:    time.Now().UTC(),
		},
	}
	knowledgeSvc := &processSyncKnowledgeServiceStub{repo: &processSyncKnowledgeRepoStub{}}
	audit := &datasourceAuditCapture{}
	registry := datasource.NewConnectorRegistry()
	nextCursor := &types.SyncCursor{
		LastSyncTime: time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC),
		ConnectorCursor: map[string]interface{}{
			"doc-1": "hash-1",
		},
	}
	require.NoError(t, registry.Register(&processSyncConnectorStub{
		nextCursor: nextCursor,
		items: []types.FetchedItem{
			{
				ExternalID:       "doc-1",
				Title:            "Contract Playbook",
				Content:          []byte("# Contract Playbook"),
				FileName:         "contract-playbook.md",
				ContentType:      "text/markdown",
				SourceResourceID: "folder-1",
				Metadata: map[string]string{
					"path": "legal/contract-playbook.md",
				},
			},
		},
	}))
	svc := &DataSourceService{
		dsRepo:            dsRepo,
		syncLogRepo:       syncLogRepo,
		knowledgeService:  knowledgeSvc,
		connectorRegistry: registry,
		tenantRepo:        &processSyncTenantRepoStub{tenant: &types.Tenant{ID: 42, Name: "Alpha Legal"}},
		tagService:        &processSyncTagServiceStub{},
		audit:             audit,
	}
	payload, err := json.Marshal(types.DataSourceSyncPayload{
		DataSourceID: "ds-1",
		TenantID:     42,
		SyncLogID:    "sync-1",
	})
	require.NoError(t, err)

	err = svc.ProcessSync(context.Background(), asynq.NewTask(types.TypeDataSourceSync, payload))

	require.NoError(t, err)
	require.NotNil(t, syncLogRepo.updatedResult)
	assert.Equal(t, types.SyncLogStatusSuccess, syncLogRepo.updatedResult.Status)
	assert.Equal(t, 1, syncLogRepo.updatedResult.ItemsTotal)
	assert.Equal(t, 1, syncLogRepo.updatedResult.ItemsCreated)
	assert.Equal(t, 0, syncLogRepo.updatedResult.ItemsFailed)
	assert.Empty(t, syncLogRepo.updatedResult.ErrorMessage)
	require.Len(t, knowledgeSvc.fileCalls, 1)
	call := knowledgeSvc.fileCalls[0]
	assert.Equal(t, "kb-1", call.kbID)
	assert.Equal(t, "contract-playbook.md", call.customFileName)
	assert.Equal(t, "tag-ds", call.tagID)
	assert.Equal(t, types.ConnectorTypeFileSystem, call.channel)
	assert.Equal(t, "doc-1", call.metadata["external_id"])
	assert.Equal(t, "folder-1", call.metadata["source_resource_id"])
	assert.Equal(t, "ds-1", call.metadata["datasource_id"])
	assert.Equal(t, "legal/contract-playbook.md", call.metadata["path"])

	require.NotNil(t, dsRepo.syncUpdated)
	assert.Equal(t, types.DataSourceStatusActive, dsRepo.syncUpdated.Status)
	assert.NotNil(t, dsRepo.syncUpdated.LastSyncAt)
	var persistedResult types.SyncResult
	require.NoError(t, json.Unmarshal(dsRepo.syncUpdated.LastSyncResult, &persistedResult))
	assert.Equal(t, 1, persistedResult.Total)
	assert.Equal(t, 1, persistedResult.Created)
	var persistedCursor types.SyncCursor
	require.NoError(t, json.Unmarshal(dsRepo.syncUpdated.LastSyncCursor, &persistedCursor))
	assert.Equal(t, nextCursor.LastSyncTime, persistedCursor.LastSyncTime)
	assert.Equal(t, "hash-1", persistedCursor.ConnectorCursor["doc-1"])

	require.Len(t, audit.entries, 1)
	gotAudit := audit.entries[0]
	assert.Equal(t, uint64(42), gotAudit.TenantID)
	assert.Equal(t, types.AuditActionLexConnectorSynced, gotAudit.Action)
	assert.Equal(t, types.AuditOutcomeSuccess, gotAudit.Outcome)
	assert.Equal(t, "data_source", gotAudit.TargetType)
	assert.Equal(t, "ds-1", gotAudit.TargetID)
	var details map[string]any
	require.NoError(t, json.Unmarshal(gotAudit.Details, &details))
	assert.Equal(t, types.SyncLogStatusSuccess, details["status"])
	assert.Equal(t, float64(1), details["items_total"])
	assert.Equal(t, float64(1), details["items_created"])
	assert.Equal(t, float64(1), details["result_total"])
	assert.Equal(t, float64(1), details["result_created"])
}

func TestDataSourceProcessSyncPersistsFailedItemResultAndAudit(t *testing.T) {
	configJSON, err := (&types.DataSourceConfig{
		Type: types.ConnectorTypeFileSystem,
		Settings: map[string]interface{}{
			"root_path": "fixtures",
		},
	}).ToJSON()
	require.NoError(t, err)

	dsRepo := &datasourceRepoStub{ds: &types.DataSource{
		ID:              "ds-1",
		TenantID:        42,
		KnowledgeBaseID: "kb-1",
		Name:            "Legal Files",
		Type:            types.ConnectorTypeFileSystem,
		Config:          configJSON,
		SyncMode:        types.SyncModeIncremental,
		Status:          types.DataSourceStatusActive,
	}}
	syncLogRepo := &syncLogRepoStub{
		created: &types.SyncLog{
			ID:           "sync-1",
			DataSourceID: "ds-1",
			TenantID:     42,
			Status:       types.SyncLogStatusRunning,
			StartedAt:    time.Now().UTC(),
		},
	}
	knowledgeSvc := &processSyncKnowledgeServiceStub{repo: &processSyncKnowledgeRepoStub{}}
	audit := &datasourceAuditCapture{}
	registry := datasource.NewConnectorRegistry()
	require.NoError(t, registry.Register(&processSyncConnectorStub{
		nextCursor: &types.SyncCursor{
			LastSyncTime: time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC),
			ConnectorCursor: map[string]interface{}{
				"doc-1": "failed-hash",
			},
		},
		items: []types.FetchedItem{
			{
				ExternalID: "doc-1",
				Title:      "Broken Contract",
				Metadata: map[string]string{
					"error":   "upstream 500",
					"channel": types.ConnectorTypeFileSystem,
				},
			},
		},
	}))
	svc := &DataSourceService{
		dsRepo:            dsRepo,
		syncLogRepo:       syncLogRepo,
		knowledgeService:  knowledgeSvc,
		connectorRegistry: registry,
		tenantRepo:        &processSyncTenantRepoStub{tenant: &types.Tenant{ID: 42, Name: "Alpha Legal"}},
		tagService:        &processSyncTagServiceStub{},
		audit:             audit,
	}
	payload, err := json.Marshal(types.DataSourceSyncPayload{
		DataSourceID: "ds-1",
		TenantID:     42,
		SyncLogID:    "sync-1",
	})
	require.NoError(t, err)

	err = svc.ProcessSync(context.Background(), asynq.NewTask(types.TypeDataSourceSync, payload))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "all fetched items failed during sync (1/1)")
	assert.Contains(t, err.Error(), "Broken Contract: upstream 500")
	require.NotNil(t, syncLogRepo.updatedResult)
	assert.Equal(t, types.SyncLogStatusFailed, syncLogRepo.updatedResult.Status)
	assert.Equal(t, 1, syncLogRepo.updatedResult.ItemsTotal)
	assert.Equal(t, 1, syncLogRepo.updatedResult.ItemsFailed)
	assert.Contains(t, syncLogRepo.updatedResult.ErrorMessage, "all fetched items failed during sync (1/1)")
	assert.Empty(t, knowledgeSvc.fileCalls)

	require.NotNil(t, dsRepo.syncUpdated)
	assert.Equal(t, types.DataSourceStatusError, dsRepo.syncUpdated.Status)
	assert.Contains(t, dsRepo.syncUpdated.ErrorMessage, "Broken Contract: upstream 500")
	assert.Nil(t, dsRepo.syncUpdated.LastSyncAt)
	assert.Empty(t, dsRepo.syncUpdated.LastSyncCursor)
	var persistedResult types.SyncResult
	require.NoError(t, json.Unmarshal(dsRepo.syncUpdated.LastSyncResult, &persistedResult))
	assert.Equal(t, 1, persistedResult.Total)
	assert.Equal(t, 1, persistedResult.Failed)
	require.Len(t, persistedResult.Errors, 1)
	assert.Equal(t, "Broken Contract: upstream 500", persistedResult.Errors[0])

	require.Len(t, audit.entries, 1)
	gotAudit := audit.entries[0]
	assert.Equal(t, uint64(42), gotAudit.TenantID)
	assert.Equal(t, types.AuditActionLexConnectorSynced, gotAudit.Action)
	assert.Equal(t, types.AuditOutcomeFailed, gotAudit.Outcome)
	assert.Equal(t, "data_source", gotAudit.TargetType)
	assert.Equal(t, "ds-1", gotAudit.TargetID)
	var details map[string]any
	require.NoError(t, json.Unmarshal(gotAudit.Details, &details))
	assert.Equal(t, types.SyncLogStatusFailed, details["status"])
	assert.Equal(t, float64(1), details["items_total"])
	assert.Equal(t, float64(1), details["items_failed"])
	assert.Equal(t, float64(1), details["result_failed"])
	assert.Contains(t, details["error_message"], "Broken Contract: upstream 500")
}

func TestConnectorAuditOutcomeMarksFailures(t *testing.T) {
	assert.Equal(t, types.AuditOutcomeSuccess, connectorAuditOutcome("enqueued"))
	assert.Equal(t, types.AuditOutcomeSuccess, connectorAuditOutcome(types.SyncLogStatusSuccess))
	assert.Equal(t, types.AuditOutcomeFailed, connectorAuditOutcome(types.SyncLogStatusFailed))
	assert.Equal(t, types.AuditOutcomeFailed, connectorAuditOutcome(types.SyncLogStatusCanceled))
}
