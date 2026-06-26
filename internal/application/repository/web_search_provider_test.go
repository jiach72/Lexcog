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

func setupWebSearchProviderTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&types.WebSearchProviderEntity{}))
	return db
}

func TestWebSearchProviderRepositoryFallsBackToBuiltinDefault(t *testing.T) {
	db := setupWebSearchProviderTestDB(t)
	repo := NewWebSearchProviderRepository(db)
	ctx := context.Background()

	require.NoError(t, repo.Create(ctx, &types.WebSearchProviderEntity{
		ID:        "platform-web",
		TenantID:  types.DefaultBuiltinModelTenantID,
		Name:      "Platform Search",
		Provider:  types.WebSearchProviderTypeDuckDuckGo,
		IsDefault: true,
	}))

	got, err := repo.GetDefault(ctx, 42)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "platform-web", got.ID)
	assert.Equal(t, types.DefaultBuiltinModelTenantID, got.TenantID)
}

func TestWebSearchProviderRepositoryTenantDefaultBeatsBuiltinDefault(t *testing.T) {
	db := setupWebSearchProviderTestDB(t)
	repo := NewWebSearchProviderRepository(db)
	ctx := context.Background()

	require.NoError(t, repo.Create(ctx, &types.WebSearchProviderEntity{
		ID:        "platform-web",
		TenantID:  types.DefaultBuiltinModelTenantID,
		Name:      "Platform Search",
		Provider:  types.WebSearchProviderTypeDuckDuckGo,
		IsDefault: true,
	}))
	require.NoError(t, repo.Create(ctx, &types.WebSearchProviderEntity{
		ID:        "tenant-web",
		TenantID:  42,
		Name:      "Tenant Search",
		Provider:  types.WebSearchProviderTypeSearxng,
		IsDefault: true,
	}))

	got, err := repo.GetDefault(ctx, 42)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "tenant-web", got.ID)
}

func TestWebSearchProviderRepositoryListsTenantAndBuiltinProviders(t *testing.T) {
	db := setupWebSearchProviderTestDB(t)
	repo := NewWebSearchProviderRepository(db)
	ctx := context.Background()

	require.NoError(t, repo.Create(ctx, &types.WebSearchProviderEntity{
		ID:       "tenant-web",
		TenantID: 42,
		Name:     "Tenant Search",
		Provider: types.WebSearchProviderTypeDuckDuckGo,
	}))
	require.NoError(t, repo.Create(ctx, &types.WebSearchProviderEntity{
		ID:       "platform-web",
		TenantID: types.DefaultBuiltinModelTenantID,
		Name:     "Platform Search",
		Provider: types.WebSearchProviderTypeDuckDuckGo,
	}))

	got, err := repo.List(ctx, 42)
	require.NoError(t, err)
	require.Len(t, got, 2)

	ids := []string{got[0].ID, got[1].ID}
	assert.Contains(t, ids, "tenant-web")
	assert.Contains(t, ids, "platform-web")
}
