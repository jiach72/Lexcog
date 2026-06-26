package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/gin-gonic/gin"
)

type v2AuditKnowledgeService struct {
	interfaces.KnowledgeService
}

func (s *v2AuditKnowledgeService) GetKnowledgeByIDOnly(context.Context, string) (*types.Knowledge, error) {
	return &types.Knowledge{
		ID:              "kn-1",
		TenantID:        7,
		KnowledgeBaseID: "kb-1",
		FileName:        "policy.pdf",
		FileType:        "pdf",
		FileSize:        123,
	}, nil
}

func (s *v2AuditKnowledgeService) GetKnowledgeFile(context.Context, string) (io.ReadCloser, string, error) {
	return io.NopCloser(bytes.NewBufferString("file bytes")), "policy.pdf", nil
}

func (s *v2AuditKnowledgeService) ExportFAQEntries(context.Context, string) ([]byte, error) {
	return []byte("question,answer\nq,a\n"), nil
}

type closeNotifyRecorder struct {
	*httptest.ResponseRecorder
	closeNotify chan bool
}

func (r *closeNotifyRecorder) CloseNotify() <-chan bool {
	return r.closeNotify
}

func newV2AuditCtx(t *testing.T, method string, path string, tenantID uint64, userID string) (*gin.Context, *closeNotifyRecorder) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := &closeNotifyRecorder{
		ResponseRecorder: httptest.NewRecorder(),
		closeNotify:      make(chan bool, 1),
	}
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(method, path, nil)
	ctx := context.WithValue(req.Context(), types.TenantIDContextKey, tenantID)
	ctx = context.WithValue(ctx, types.UserIDContextKey, userID)
	c.Request = req.WithContext(ctx)
	c.Set(types.TenantIDContextKey.String(), tenantID)
	c.Set(types.UserIDContextKey.String(), userID)
	return c, w
}

func TestDownloadKnowledgeFileWritesDocumentDownloadedAudit(t *testing.T) {
	audit := &captureHandlerAuditService{}
	h := &KnowledgeHandler{
		kgService: &v2AuditKnowledgeService{},
		audit:     audit,
	}
	c, w := newV2AuditCtx(t, http.MethodGet, "/api/v1/knowledge/kn-1/download", 7, "u-reader")
	c.Params = gin.Params{{Key: "id", Value: "kn-1"}}

	h.DownloadKnowledgeFile(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if len(audit.entries) != 1 {
		t.Fatalf("expected one audit entry, got %d", len(audit.entries))
	}
	got := audit.entries[0]
	if got.Action != types.AuditActionLexDocumentDownloaded ||
		got.TenantID != 7 ||
		got.ActorUserID != "u-reader" ||
		got.TargetType != "knowledge" ||
		got.TargetID != "kn-1" ||
		got.Outcome != types.AuditOutcomeSuccess {
		t.Fatalf("unexpected audit entry: %+v", got)
	}
	var details map[string]any
	if err := json.Unmarshal(got.Details, &details); err != nil {
		t.Fatalf("details should be JSON: %v", err)
	}
	if details["filename"] != "policy.pdf" ||
		details["knowledge_base_id"] != "kb-1" ||
		details["file_type"] != "pdf" ||
		details["file_size"].(float64) != 123 {
		t.Fatalf("unexpected audit details: %+v", details)
	}
}

func TestExportFAQEntriesWritesExportCreatedAudit(t *testing.T) {
	audit := &captureHandlerAuditService{}
	h := &FAQHandler{
		knowledgeService: &v2AuditKnowledgeService{},
		audit:            audit,
	}
	c, w := newV2AuditCtx(t, http.MethodGet, "/api/v1/knowledge-bases/kb-1/faq/entries/export", 7, "u-admin")
	c.Params = gin.Params{{Key: "id", Value: "kb-1"}}

	h.ExportEntries(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if len(audit.entries) != 1 {
		t.Fatalf("expected one audit entry, got %d", len(audit.entries))
	}
	got := audit.entries[0]
	if got.Action != types.AuditActionLexExportCreated ||
		got.TenantID != 7 ||
		got.ActorUserID != "u-admin" ||
		got.TargetType != "faq_entries" ||
		got.TargetID != "kb-1" ||
		got.Outcome != types.AuditOutcomeSuccess {
		t.Fatalf("unexpected audit entry: %+v", got)
	}
	var details map[string]any
	if err := json.Unmarshal(got.Details, &details); err != nil {
		t.Fatalf("details should be JSON: %v", err)
	}
	if details["export_type"] != "faq_entries" ||
		details["format"] != "csv" ||
		details["knowledge_base_id"] != "kb-1" {
		t.Fatalf("unexpected audit details: %+v", details)
	}
}
