package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/gin-gonic/gin"
)

type datasourceHandlerServiceStub struct {
	interfaces.DataSourceService

	dataSources map[string]*types.DataSource
	syncLogs    map[string]*types.SyncLog
	logLists    map[string][]*types.SyncLog

	lastListDSID   string
	lastListLimit  int
	lastListOffset int
	retriedLogID   string
}

func (s *datasourceHandlerServiceStub) GetDataSource(_ context.Context, id string) (*types.DataSource, error) {
	if ds := s.dataSources[id]; ds != nil {
		return ds, nil
	}
	return nil, errors.New("data source not found")
}

func (s *datasourceHandlerServiceStub) GetSyncLogs(
	_ context.Context,
	dsID string,
	limit int,
	offset int,
) ([]*types.SyncLog, error) {
	s.lastListDSID = dsID
	s.lastListLimit = limit
	s.lastListOffset = offset
	return s.logLists[dsID], nil
}

func (s *datasourceHandlerServiceStub) GetSyncLog(_ context.Context, logID string) (*types.SyncLog, error) {
	if log := s.syncLogs[logID]; log != nil {
		return log, nil
	}
	return nil, errors.New("sync log not found")
}

func (s *datasourceHandlerServiceStub) RetrySyncLog(_ context.Context, logID string) (*types.SyncLog, error) {
	s.retriedLogID = logID
	return &types.SyncLog{
		ID:           "retry-log-1",
		DataSourceID: "ds-1",
		TenantID:     7,
		Status:       types.SyncLogStatusRunning,
		StartedAt:    time.Date(2026, 6, 19, 4, 10, 0, 0, time.UTC),
	}, nil
}

type datasourceHandlerKBServiceStub struct {
	interfaces.KnowledgeBaseService

	kbs map[string]*types.KnowledgeBase
}

func (s *datasourceHandlerKBServiceStub) GetKnowledgeBaseByID(
	_ context.Context,
	id string,
) (*types.KnowledgeBase, error) {
	if kb := s.kbs[id]; kb != nil {
		return kb, nil
	}
	return nil, errors.New("knowledge base not found")
}

func newDatasourceHandlerTestContext(
	t *testing.T,
	method string,
	target string,
	tenantID uint64,
) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(method, target, nil)
	ctx := context.WithValue(req.Context(), types.TenantIDContextKey, tenantID)
	c.Request = req.WithContext(ctx)
	c.Set(types.TenantIDContextKey.String(), tenantID)
	return c, w
}

func TestDataSourceGetSyncLogsUsesPaginationAndTenantOwnedDataSource(t *testing.T) {
	startedAt := time.Date(2026, 6, 19, 4, 0, 0, 0, time.UTC)
	svc := &datasourceHandlerServiceStub{
		dataSources: map[string]*types.DataSource{
			"ds-1": {ID: "ds-1", TenantID: 7, KnowledgeBaseID: "kb-1"},
		},
		logLists: map[string][]*types.SyncLog{
			"ds-1": {
				{
					ID:           "log-1",
					DataSourceID: "ds-1",
					TenantID:     7,
					Status:       types.SyncLogStatusSuccess,
					StartedAt:    startedAt,
					ItemsTotal:   3,
					ItemsCreated: 2,
					ItemsSkipped: 1,
				},
			},
		},
	}
	h := NewDataSourceHandler(svc, &datasourceHandlerKBServiceStub{
		kbs: map[string]*types.KnowledgeBase{
			"kb-1": {ID: "kb-1", TenantID: 7},
		},
	})
	c, w := newDatasourceHandlerTestContext(t, http.MethodGet, "/data-sources/ds-1/logs?limit=25&offset=5", 7)
	c.Params = gin.Params{{Key: "id", Value: "ds-1"}}

	h.GetSyncLogs(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	if svc.lastListDSID != "ds-1" || svc.lastListLimit != 25 || svc.lastListOffset != 5 {
		t.Fatalf("unexpected list call: ds=%s limit=%d offset=%d",
			svc.lastListDSID, svc.lastListLimit, svc.lastListOffset)
	}
	var logs []types.SyncLog
	if err := json.Unmarshal(w.Body.Bytes(), &logs); err != nil {
		t.Fatalf("response should be sync log JSON: %v", err)
	}
	if len(logs) != 1 || logs[0].ID != "log-1" || logs[0].ItemsCreated != 2 {
		t.Fatalf("unexpected logs response: %+v", logs)
	}
}

func TestDataSourceGetSyncLogsRejectsCrossTenantDataSource(t *testing.T) {
	svc := &datasourceHandlerServiceStub{
		dataSources: map[string]*types.DataSource{
			"ds-foreign": {ID: "ds-foreign", TenantID: 99, KnowledgeBaseID: "kb-foreign"},
		},
	}
	h := NewDataSourceHandler(svc, &datasourceHandlerKBServiceStub{
		kbs: map[string]*types.KnowledgeBase{
			"kb-foreign": {ID: "kb-foreign", TenantID: 99},
		},
	})
	c, w := newDatasourceHandlerTestContext(t, http.MethodGet, "/data-sources/ds-foreign/logs", 7)
	c.Params = gin.Params{{Key: "id", Value: "ds-foreign"}}

	h.GetSyncLogs(c)

	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusForbidden, w.Body.String())
	}
	if svc.lastListDSID != "" {
		t.Fatalf("sync log list must not be called for cross-tenant data source")
	}
}

func TestDataSourceGetSyncLogChecksOwningDataSource(t *testing.T) {
	finishedAt := time.Date(2026, 6, 19, 4, 5, 0, 0, time.UTC)
	h := NewDataSourceHandler(&datasourceHandlerServiceStub{
		dataSources: map[string]*types.DataSource{
			"ds-1": {ID: "ds-1", TenantID: 7, KnowledgeBaseID: "kb-1"},
		},
		syncLogs: map[string]*types.SyncLog{
			"log-1": {
				ID:           "log-1",
				DataSourceID: "ds-1",
				TenantID:     7,
				Status:       types.SyncLogStatusFailed,
				StartedAt:    finishedAt.Add(-time.Minute),
				FinishedAt:   &finishedAt,
				ItemsTotal:   1,
				ItemsFailed:  1,
				ErrorMessage: "fetch failed",
			},
		},
	}, &datasourceHandlerKBServiceStub{
		kbs: map[string]*types.KnowledgeBase{
			"kb-1": {ID: "kb-1", TenantID: 7},
		},
	})
	c, w := newDatasourceHandlerTestContext(t, http.MethodGet, "/data-sources/logs/log-1", 7)
	c.Params = gin.Params{{Key: "log_id", Value: "log-1"}}

	h.GetSyncLog(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	var log types.SyncLog
	if err := json.Unmarshal(w.Body.Bytes(), &log); err != nil {
		t.Fatalf("response should be sync log JSON: %v", err)
	}
	if log.ID != "log-1" || log.DataSourceID != "ds-1" || log.ErrorMessage != "fetch failed" {
		t.Fatalf("unexpected sync log response: %+v", log)
	}
}

func TestDataSourceGetSyncLogRejectsCrossTenantDataSource(t *testing.T) {
	h := NewDataSourceHandler(&datasourceHandlerServiceStub{
		dataSources: map[string]*types.DataSource{
			"ds-foreign": {ID: "ds-foreign", TenantID: 99, KnowledgeBaseID: "kb-foreign"},
		},
		syncLogs: map[string]*types.SyncLog{
			"log-foreign": {
				ID:           "log-foreign",
				DataSourceID: "ds-foreign",
				TenantID:     99,
				Status:       types.SyncLogStatusSuccess,
				StartedAt:    time.Date(2026, 6, 19, 4, 0, 0, 0, time.UTC),
			},
		},
	}, &datasourceHandlerKBServiceStub{
		kbs: map[string]*types.KnowledgeBase{
			"kb-foreign": {ID: "kb-foreign", TenantID: 99},
		},
	})
	c, w := newDatasourceHandlerTestContext(t, http.MethodGet, "/data-sources/logs/log-foreign", 7)
	c.Params = gin.Params{{Key: "log_id", Value: "log-foreign"}}

	h.GetSyncLog(c)

	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusForbidden, w.Body.String())
	}
}

func TestDataSourceRetrySyncLogChecksOwningDataSource(t *testing.T) {
	svc := &datasourceHandlerServiceStub{
		dataSources: map[string]*types.DataSource{
			"ds-1": {ID: "ds-1", TenantID: 7, KnowledgeBaseID: "kb-1"},
		},
		syncLogs: map[string]*types.SyncLog{
			"log-1": {
				ID:           "log-1",
				DataSourceID: "ds-1",
				TenantID:     7,
				Status:       types.SyncLogStatusFailed,
				StartedAt:    time.Date(2026, 6, 19, 4, 0, 0, 0, time.UTC),
			},
		},
	}
	h := NewDataSourceHandler(svc, &datasourceHandlerKBServiceStub{
		kbs: map[string]*types.KnowledgeBase{
			"kb-1": {ID: "kb-1", TenantID: 7},
		},
	})
	c, w := newDatasourceHandlerTestContext(t, http.MethodPost, "/data-sources/logs/log-1/retry", 7)
	c.Params = gin.Params{{Key: "log_id", Value: "log-1"}}

	h.RetrySyncLog(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	if svc.retriedLogID != "log-1" {
		t.Fatalf("retry should call service with source log id, got %q", svc.retriedLogID)
	}
	var log types.SyncLog
	if err := json.Unmarshal(w.Body.Bytes(), &log); err != nil {
		t.Fatalf("response should be sync log JSON: %v", err)
	}
	if log.ID != "retry-log-1" || log.Status != types.SyncLogStatusRunning {
		t.Fatalf("unexpected retry log response: %+v", log)
	}
}

func TestDataSourceRetrySyncLogRejectsCrossTenantDataSource(t *testing.T) {
	svc := &datasourceHandlerServiceStub{
		dataSources: map[string]*types.DataSource{
			"ds-foreign": {ID: "ds-foreign", TenantID: 99, KnowledgeBaseID: "kb-foreign"},
		},
		syncLogs: map[string]*types.SyncLog{
			"log-foreign": {
				ID:           "log-foreign",
				DataSourceID: "ds-foreign",
				TenantID:     99,
				Status:       types.SyncLogStatusFailed,
				StartedAt:    time.Date(2026, 6, 19, 4, 0, 0, 0, time.UTC),
			},
		},
	}
	h := NewDataSourceHandler(svc, &datasourceHandlerKBServiceStub{
		kbs: map[string]*types.KnowledgeBase{
			"kb-foreign": {ID: "kb-foreign", TenantID: 99},
		},
	})
	c, w := newDatasourceHandlerTestContext(t, http.MethodPost, "/data-sources/logs/log-foreign/retry", 7)
	c.Params = gin.Params{{Key: "log_id", Value: "log-foreign"}}

	h.RetrySyncLog(c)

	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusForbidden, w.Body.String())
	}
	if svc.retriedLogID != "" {
		t.Fatalf("retry must not be called for cross-tenant sync log")
	}
}
