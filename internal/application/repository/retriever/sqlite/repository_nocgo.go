//go:build !cgo

package sqlite

import (
	"context"
	"errors"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"gorm.io/gorm"
)

var errSQLiteRetrieverRequiresCGO = errors.New("sqlite retriever requires sqlite-vec cgo bindings; enable CGO_ENABLED=1")

type unavailableSQLiteRepository struct{}

func NewSQLiteRetrieveEngineRepository(_ *gorm.DB) interfaces.RetrieveEngineRepository {
	return unavailableSQLiteRepository{}
}

func (unavailableSQLiteRepository) EngineType() types.RetrieverEngineType {
	return types.SQLiteRetrieverEngineType
}

func (unavailableSQLiteRepository) Support() []types.RetrieverType {
	return []types.RetrieverType{types.KeywordsRetrieverType, types.VectorRetrieverType}
}

func (unavailableSQLiteRepository) Save(context.Context, *types.IndexInfo, map[string]any) error {
	return errSQLiteRetrieverRequiresCGO
}

func (unavailableSQLiteRepository) BatchSave(context.Context, []*types.IndexInfo, map[string]any) error {
	return errSQLiteRetrieverRequiresCGO
}

func (unavailableSQLiteRepository) EstimateStorageSize(context.Context, []*types.IndexInfo, map[string]any) int64 {
	return 0
}

func (unavailableSQLiteRepository) DeleteByChunkIDList(context.Context, []string, int, string) error {
	return errSQLiteRetrieverRequiresCGO
}

func (unavailableSQLiteRepository) DeleteBySourceIDList(context.Context, []string, int, string) error {
	return errSQLiteRetrieverRequiresCGO
}

func (unavailableSQLiteRepository) DeleteByKnowledgeIDList(context.Context, []string, int, string) error {
	return errSQLiteRetrieverRequiresCGO
}

func (unavailableSQLiteRepository) CopyIndices(context.Context, string, map[string]string, map[string]string, string, int, string) error {
	return errSQLiteRetrieverRequiresCGO
}

func (unavailableSQLiteRepository) BatchUpdateChunkEnabledStatus(context.Context, map[string]bool) error {
	return errSQLiteRetrieverRequiresCGO
}

func (unavailableSQLiteRepository) BatchUpdateChunkTagID(context.Context, map[string]string) error {
	return errSQLiteRetrieverRequiresCGO
}

func (unavailableSQLiteRepository) Retrieve(context.Context, types.RetrieveParams) ([]*types.RetrieveResult, error) {
	return nil, errSQLiteRetrieverRequiresCGO
}
