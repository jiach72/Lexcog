package repository

import (
	"context"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupModelRepositoryTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&types.Model{}))
	return db
}

func TestModelRepositoryListsPlatformTenantModelsForSaaSTenants(t *testing.T) {
	db := setupModelRepositoryTestDB(t)
	repo := NewModelRepository(db)
	ctx := context.Background()

	require.NoError(t, repo.Create(ctx, &types.Model{
		ID:       "platform-chat",
		TenantID: types.DefaultBuiltinModelTenantID,
		Name:     "glm-4.7",
		Type:     types.ModelTypeKnowledgeQA,
		Source:   types.ModelSourceRemote,
		Status:   types.ModelStatusActive,
	}))
	require.NoError(t, repo.Create(ctx, &types.Model{
		ID:       "tenant-chat",
		TenantID: 42,
		Name:     "tenant-chat",
		Type:     types.ModelTypeKnowledgeQA,
		Source:   types.ModelSourceRemote,
		Status:   types.ModelStatusActive,
	}))

	models, err := repo.List(ctx, 42, types.ModelTypeKnowledgeQA, "")
	require.NoError(t, err)

	ids := make([]string, 0, len(models))
	for _, model := range models {
		ids = append(ids, model.ID)
	}
	assert.Contains(t, ids, "platform-chat")
	assert.Contains(t, ids, "tenant-chat")

	got, err := repo.GetByID(ctx, 42, "platform-chat")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, types.DefaultBuiltinModelTenantID, got.TenantID)
}
