//go:build !cgo

package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
)

func TestNoCGOSQLiteRetrieverReturnsExplicitErrors(t *testing.T) {
	ctx := context.Background()
	repo := NewSQLiteRetrieveEngineRepository(nil)

	if got := repo.EngineType(); got != types.SQLiteRetrieverEngineType {
		t.Fatalf("EngineType() = %s, want %s", got, types.SQLiteRetrieverEngineType)
	}
	if got := repo.Support(); len(got) != 2 {
		t.Fatalf("Support() length = %d, want 2", len(got))
	}

	checkErr := func(name string, err error) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), "requires sqlite-vec cgo bindings") {
			t.Fatalf("%s error = %v, want sqlite-vec cgo guidance", name, err)
		}
	}

	checkErr("Save", repo.Save(ctx, &types.IndexInfo{}, nil))
	checkErr("BatchSave", repo.BatchSave(ctx, []*types.IndexInfo{{}}, nil))
	checkErr("DeleteByChunkIDList", repo.DeleteByChunkIDList(ctx, []string{"chunk"}, 0, ""))
	checkErr("DeleteBySourceIDList", repo.DeleteBySourceIDList(ctx, []string{"source"}, 0, ""))
	checkErr("DeleteByKnowledgeIDList", repo.DeleteByKnowledgeIDList(ctx, []string{"knowledge"}, 0, ""))
	checkErr("CopyIndices", repo.CopyIndices(ctx, "source-kb", nil, nil, "target-kb", 0, ""))
	checkErr("BatchUpdateChunkEnabledStatus", repo.BatchUpdateChunkEnabledStatus(ctx, map[string]bool{"chunk": true}))
	checkErr("BatchUpdateChunkTagID", repo.BatchUpdateChunkTagID(ctx, map[string]string{"chunk": "tag"}))

	_, err := repo.Retrieve(ctx, types.RetrieveParams{})
	checkErr("Retrieve", err)
}
