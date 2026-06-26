package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/application/repository"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type fakeKBShareService struct {
	allowedKBs map[string]bool
}

func (f *fakeKBShareService) ShareKnowledgeBase(context.Context, string, string, string, uint64, types.OrgMemberRole) (*types.KnowledgeBaseShare, error) {
	return nil, errors.New("not implemented")
}
func (f *fakeKBShareService) UpdateSharePermission(context.Context, string, types.OrgMemberRole, string, uint64) error {
	return errors.New("not implemented")
}
func (f *fakeKBShareService) RemoveShare(context.Context, string, string, uint64) error {
	return errors.New("not implemented")
}
func (f *fakeKBShareService) ListSharesByKnowledgeBase(context.Context, string, uint64) ([]*types.KnowledgeBaseShare, error) {
	return nil, errors.New("not implemented")
}
func (f *fakeKBShareService) ListSharesByOrganization(context.Context, string) ([]*types.KnowledgeBaseShare, error) {
	return nil, errors.New("not implemented")
}
func (f *fakeKBShareService) ListSharedKnowledgeBases(context.Context, uint64, types.TenantRole) ([]*types.SharedKnowledgeBaseInfo, error) {
	return nil, errors.New("not implemented")
}
func (f *fakeKBShareService) ListSharedKnowledgeBasesInOrganization(context.Context, string, uint64, types.TenantRole) ([]*types.OrganizationSharedKnowledgeBaseItem, error) {
	return nil, errors.New("not implemented")
}
func (f *fakeKBShareService) ListSharedKnowledgeBaseIDsByOrganizations(context.Context, []string, uint64) (map[string][]string, error) {
	return nil, errors.New("not implemented")
}
func (f *fakeKBShareService) GetShare(context.Context, string) (*types.KnowledgeBaseShare, error) {
	return nil, errors.New("not implemented")
}
func (f *fakeKBShareService) GetShareByKBAndOrg(context.Context, string, string) (*types.KnowledgeBaseShare, error) {
	return nil, errors.New("not implemented")
}
func (f *fakeKBShareService) CheckTenantKBPermission(context.Context, string, uint64, types.TenantRole) (types.OrgMemberRole, bool, error) {
	return "", false, errors.New("not implemented")
}
func (f *fakeKBShareService) HasTenantKBPermission(ctx context.Context, kbID string, callerTenantID uint64, callerTenantRole types.TenantRole, requiredRole types.OrgMemberRole) (bool, error) {
	return f.allowedKBs[kbID], nil
}
func (f *fakeKBShareService) GetKBSourceTenant(context.Context, string) (uint64, error) {
	return 0, errors.New("not implemented")
}
func (f *fakeKBShareService) CountSharesByKnowledgeBaseIDs(context.Context, []string) (map[string]int64, error) {
	return nil, errors.New("not implemented")
}
func (f *fakeKBShareService) CountByOrganizations(context.Context, []string) (map[string]int64, error) {
	return nil, errors.New("not implemented")
}

func setupKnowledgeSharedAccessDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&types.Knowledge{}))
	return db
}

type fakeKnowledgePolicyCommercial struct {
	fakeLexCommercialService
	denied map[string]bool
	inputs []interfaces.LexPermissionPolicyEvaluationInput
}

func (f *fakeKnowledgePolicyCommercial) EvaluatePermissionPolicy(
	_ context.Context,
	input *interfaces.LexPermissionPolicyEvaluationInput,
) (interfaces.LexPermissionDecision, error) {
	if input != nil {
		f.inputs = append(f.inputs, *input)
		key := input.ResourceType + ":" + input.ResourceID + ":" + input.Permission
		if f.denied[key] {
			return interfaces.LexPermissionDecisionDeny, nil
		}
	}
	return interfaces.LexPermissionDecisionNone, nil
}

func newKnowledgeSharedAccessService(t *testing.T, kbShare interfaces.KBShareService) (*knowledgeService, *gorm.DB) {
	t.Helper()

	db := setupKnowledgeSharedAccessDB(t)
	repo := repository.NewKnowledgeRepository(db)
	return &knowledgeService{
		repo:           repo,
		kbShareService: kbShare,
	}, db
}

func newSharedAccessContext() context.Context {
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(1))
	ctx = context.WithValue(ctx, types.UserIDContextKey, "user-1")
	return ctx
}

func seedKnowledge(t *testing.T, db *gorm.DB, knowledge *types.Knowledge) {
	t.Helper()
	require.NoError(t, db.Create(knowledge).Error)
}

type fakePagedKnowledgeRepo struct {
	interfaces.KnowledgeRepository
	rows []*types.Knowledge
}

func (f *fakePagedKnowledgeRepo) ListPagedKnowledgeByKnowledgeBaseID(
	_ context.Context,
	tenantID uint64,
	kbID string,
	page *types.Pagination,
	_ types.KnowledgeListFilter,
) ([]*types.Knowledge, int64, error) {
	candidates := make([]*types.Knowledge, 0, len(f.rows))
	for _, row := range f.rows {
		if row.TenantID == tenantID && row.KnowledgeBaseID == kbID {
			candidates = append(candidates, row)
		}
	}
	start := page.Offset()
	if start >= len(candidates) {
		return []*types.Knowledge{}, int64(len(candidates)), nil
	}
	end := start + page.Limit()
	if end > len(candidates) {
		end = len(candidates)
	}
	return candidates[start:end], int64(len(candidates)), nil
}

func TestGetKnowledgeBatchWithSharedAccess_IncludesSharedKnowledgeWithPermission(t *testing.T) {
	service, db := newKnowledgeSharedAccessService(t, &fakeKBShareService{
		allowedKBs: map[string]bool{"kb-shared": true},
	})

	now := time.Now()
	sharedKnowledge := &types.Knowledge{
		ID:              "k-shared",
		TenantID:        2,
		KnowledgeBaseID: "kb-shared",
		Type:            "file",
		Title:           "shared doc",
		FileName:        "shared.txt",
		FileType:        "txt",
		ParseStatus:     types.ParseStatusCompleted,
		EnableStatus:    "enabled",
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	seedKnowledge(t, db, sharedKnowledge)

	got, err := service.GetKnowledgeBatchWithSharedAccess(newSharedAccessContext(), 1, []string{"k-shared"})

	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, "k-shared", got[0].ID)
	require.Equal(t, uint64(2), got[0].TenantID)
	require.Equal(t, "kb-shared", got[0].KnowledgeBaseID)
}

func TestGetKnowledgeBatchWithSharedAccess_ExcludesSharedKnowledgeWithoutPermission(t *testing.T) {
	service, db := newKnowledgeSharedAccessService(t, &fakeKBShareService{
		allowedKBs: map[string]bool{},
	})

	now := time.Now()
	sharedKnowledge := &types.Knowledge{
		ID:              "k-shared",
		TenantID:        2,
		KnowledgeBaseID: "kb-shared",
		Type:            "file",
		Title:           "shared doc",
		FileName:        "shared.txt",
		FileType:        "txt",
		ParseStatus:     types.ParseStatusCompleted,
		EnableStatus:    "enabled",
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	seedKnowledge(t, db, sharedKnowledge)

	got, err := service.GetKnowledgeBatchWithSharedAccess(newSharedAccessContext(), 1, []string{"k-shared"})

	require.NoError(t, err)
	require.Empty(t, got)
}

func TestFilterKnowledgeDeniedByEnterprisePolicy_FiltersDeniedKnowledgeAndKB(t *testing.T) {
	commercial := &fakeKnowledgePolicyCommercial{
		denied: map[string]bool{
			"knowledge:k-denied:read":             true,
			"knowledge_base:kb-denied-scope:read": true,
		},
	}
	service := &knowledgeService{lexCommercial: commercial}

	got, err := service.filterKnowledgeDeniedByEnterprisePolicy(newSharedAccessContext(), []*types.Knowledge{
		{ID: "k-allowed", TenantID: 1, KnowledgeBaseID: "kb-allowed"},
		{ID: "k-denied", TenantID: 1, KnowledgeBaseID: "kb-allowed"},
		{ID: "k-kb-denied", TenantID: 1, KnowledgeBaseID: "kb-denied-scope"},
	}, "read")

	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, "k-allowed", got[0].ID)
}

func TestListPagedKnowledgeByKnowledgeBaseID_TotalReflectsEnterprisePolicy(t *testing.T) {
	commercial := &fakeKnowledgePolicyCommercial{
		denied: map[string]bool{
			"knowledge:k-denied:read": true,
		},
	}
	now := time.Now()
	service := &knowledgeService{
		lexCommercial: commercial,
		repo: &fakePagedKnowledgeRepo{rows: []*types.Knowledge{
			{
				ID:              "k-visible-new",
				TenantID:        1,
				KnowledgeBaseID: "kb-1",
				Type:            "file",
				Title:           "visible new",
				FileName:        "visible-new.txt",
				FileType:        "txt",
				ParseStatus:     types.ParseStatusCompleted,
				EnableStatus:    "enabled",
				CreatedAt:       now.Add(2 * time.Minute),
				UpdatedAt:       now.Add(2 * time.Minute),
			},
			{
				ID:              "k-denied",
				TenantID:        1,
				KnowledgeBaseID: "kb-1",
				Type:            "file",
				Title:           "denied",
				FileName:        "denied.txt",
				FileType:        "txt",
				ParseStatus:     types.ParseStatusCompleted,
				EnableStatus:    "enabled",
				CreatedAt:       now.Add(time.Minute),
				UpdatedAt:       now.Add(time.Minute),
			},
			{
				ID:              "k-visible-old",
				TenantID:        1,
				KnowledgeBaseID: "kb-1",
				Type:            "file",
				Title:           "visible old",
				FileName:        "visible-old.txt",
				FileType:        "txt",
				ParseStatus:     types.ParseStatusCompleted,
				EnableStatus:    "enabled",
				CreatedAt:       now,
				UpdatedAt:       now,
			},
		}},
	}

	result, err := service.ListPagedKnowledgeByKnowledgeBaseID(
		newSharedAccessContext(),
		"kb-1",
		&types.Pagination{Page: 1, PageSize: 2},
		types.KnowledgeListFilter{},
	)

	require.NoError(t, err)
	require.EqualValues(t, 2, result.Total)
	got, ok := result.Data.([]*types.Knowledge)
	require.True(t, ok)
	require.Len(t, got, 2)
	require.Equal(t, "k-visible-new", got[0].ID)
	require.Equal(t, "k-visible-old", got[1].ID)
}

var _ interfaces.KBShareService = (*fakeKBShareService)(nil)
var _ interfaces.LexPermissionPolicyEvaluator = (*fakeKnowledgePolicyCommercial)(nil)
