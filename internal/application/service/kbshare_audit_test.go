package service

import (
	"context"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

type fakeKBShareRepoForAudit struct {
	interfaces.KBShareRepository
	share *types.KnowledgeBaseShare
}

func (r *fakeKBShareRepoForAudit) GetByID(context.Context, string) (*types.KnowledgeBaseShare, error) {
	cp := *r.share
	return &cp, nil
}

func (r *fakeKBShareRepoForAudit) Update(_ context.Context, share *types.KnowledgeBaseShare) error {
	cp := *share
	r.share = &cp
	return nil
}

type fakeOrgRepoForKBShareAudit struct {
	interfaces.OrganizationRepository
	member *types.OrganizationTenantMember
}

func (r *fakeOrgRepoForKBShareAudit) GetTenantMember(context.Context, string, uint64) (*types.OrganizationTenantMember, error) {
	return r.member, nil
}

type captureKBShareAudit struct {
	interfaces.AuditLogService
	entries []*types.AuditLog
}

func (a *captureKBShareAudit) Log(_ context.Context, entry *types.AuditLog) error {
	a.entries = append(a.entries, entry)
	return nil
}

func TestKBShareService_UpdateSharePermission_WritesCommercialPermissionAudit(t *testing.T) {
	audit := &captureKBShareAudit{}
	svc := &kbShareService{
		shareRepo: &fakeKBShareRepoForAudit{share: &types.KnowledgeBaseShare{
			ID:              "share-1",
			KnowledgeBaseID: "kb-1",
			OrganizationID:  "org-1",
			SharedByUserID:  "u-owner",
			SourceTenantID:  7,
			Permission:      types.OrgRoleViewer,
		}},
		orgRepo: &fakeOrgRepoForKBShareAudit{member: &types.OrganizationTenantMember{
			OrganizationID: "org-1",
			TenantID:       7,
			Role:           types.OrgRoleAdmin,
		}},
		audit: audit,
	}
	ctx := context.WithValue(context.Background(), types.UserIDContextKey, "u-owner")
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleOwner)

	if err := svc.UpdateSharePermission(ctx, "share-1", types.OrgRoleEditor, "u-owner", 7); err != nil {
		t.Fatalf("UpdateSharePermission: %v", err)
	}

	if len(audit.entries) != 1 {
		t.Fatalf("expected one lex permission audit, got %d", len(audit.entries))
	}
	got := audit.entries[0]
	if got.Action != types.AuditActionLexPermissionChanged ||
		got.TenantID != 7 ||
		got.ActorUserID != "u-owner" ||
		got.TargetType != "kb_share" ||
		got.TargetID != "share-1" ||
		got.Outcome != types.AuditOutcomeSuccess {
		t.Fatalf("unexpected audit entry: %+v", got)
	}
}
