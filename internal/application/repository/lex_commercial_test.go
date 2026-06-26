package repository

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupLexCommercialRepoTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(
		&types.LexPlan{},
		&types.LexTenantSubscription{},
		&types.LexUsageCounter{},
		&types.LexAddonProduct{},
		&types.LexAddonOrder{},
		&types.LexTenantQuotaAddon{},
		&types.LexLead{},
		&types.LexAnswerFeedback{},
		&types.LexAgentTemplateEnablement{},
		&types.LexPermissionDepartment{},
		&types.LexPermissionProject{},
		&types.LexPermissionSubjectMembership{},
		&types.LexPermissionPolicy{},
		&types.AuditLog{},
		&types.Tenant{},
		&types.TenantMember{},
		&types.KnowledgeBase{},
		&types.Knowledge{},
		&types.DataSource{},
		&types.SyncLog{},
	); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := db.Exec(`
		CREATE TABLE sessions (
			id TEXT PRIMARY KEY,
			tenant_id INTEGER NOT NULL,
			user_id TEXT,
			title TEXT,
			deleted_at DATETIME
		);
		CREATE TABLE messages (
			id TEXT PRIMARY KEY,
			session_id TEXT NOT NULL,
			request_id TEXT,
			role TEXT,
			content TEXT,
			is_fallback INTEGER,
			created_at DATETIME,
			deleted_at DATETIME
		);
	`).Error; err != nil {
		t.Fatalf("create session/message test tables: %v", err)
	}
	return db
}

func TestLexCommercialRepositoryListPublicPlansSortsAndFilters(t *testing.T) {
	db := setupLexCommercialRepoTestDB(t)
	repo := NewLexCommercialRepository(db)
	if err := db.Create(&[]types.LexPlan{
		{Code: "private", Name: "Private", SortOrder: 1},
		{Code: "pro", Name: "Pro", IsPublic: true, SortOrder: 30},
		{Code: "lite", Name: "Lite", IsPublic: true, SortOrder: 10},
	}).Error; err != nil {
		t.Fatalf("seed plans: %v", err)
	}
	if err := db.Model(&types.LexPlan{}).
		Where("code = ?", "private").
		Update("is_public", false).Error; err != nil {
		t.Fatalf("mark private plan: %v", err)
	}

	plans, err := repo.ListPublicPlans(context.Background())
	if err != nil {
		t.Fatalf("ListPublicPlans: %v", err)
	}
	if len(plans) != 2 {
		t.Fatalf("expected 2 public plans, got %d", len(plans))
	}
	if plans[0].Code != "lite" || plans[1].Code != "pro" {
		t.Fatalf("plans not sorted by sort_order: %+v", plans)
	}
}

func TestLexCommercialRepositoryOpsDashboardAggregatesProductMetrics(t *testing.T) {
	db := setupLexCommercialRepoTestDB(t)
	repo := NewLexCommercialRepository(db)
	ctx := context.Background()
	start := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	now := start.Add(10 * 24 * time.Hour)

	if err := db.Create(&types.Tenant{ID: 42, Name: "Alpha", Status: "active", CreatedAt: now, UpdatedAt: now}).Error; err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	if err := db.Create(&types.LexTenantSubscription{TenantID: 42, PlanCode: "pro", Status: "active", StartedAt: now}).Error; err != nil {
		t.Fatalf("seed subscription: %v", err)
	}
	if err := db.Exec(`INSERT INTO sessions (id, tenant_id, user_id, title) VALUES ('s-1', 42, 'u-1', 'Ops')`).Error; err != nil {
		t.Fatalf("seed sessions: %v", err)
	}
	if err := db.Exec(`
		INSERT INTO messages (id, session_id, request_id, role, content, is_fallback, created_at) VALUES
			('q-1', 's-1', 'r-1', 'user', 'question 1', 0, ?),
			('q-2', 's-1', 'r-2', 'user', 'question 2', 0, ?),
			('a-1', 's-1', 'r-1', 'assistant', 'answer 1', 0, ?),
			('a-2', 's-1', 'r-2', 'assistant', 'fallback', 1, ?)
	`, now, now.Add(time.Hour), now, now.Add(time.Hour)).Error; err != nil {
		t.Fatalf("seed messages: %v", err)
	}
	if err := db.Create(&[]types.Knowledge{
		{ID: "k-1", TenantID: 42, KnowledgeBaseID: "kb-1", Type: "file", Title: "Hot Doc", Source: "a.pdf", ParseStatus: types.ParseStatusCompleted, CreatedAt: now},
		{ID: "k-2", TenantID: 42, KnowledgeBaseID: "kb-1", Type: "file", Title: "Failed Doc", Source: "b.pdf", ParseStatus: types.ParseStatusFailed, CreatedAt: now},
	}).Error; err != nil {
		t.Fatalf("seed knowledge: %v", err)
	}
	if err := db.Create(&types.LexAnswerFeedback{
		TenantID: 42, SessionID: "s-1", AssistantMessageID: "a-2", UserID: "u-1",
		Rating: "unhelpful", Reason: "missing_detail", CreatedAt: now,
	}).Error; err != nil {
		t.Fatalf("seed feedback: %v", err)
	}
	if err := db.Create(&[]types.DataSource{
		{ID: "ds-1", TenantID: 42, KnowledgeBaseID: "kb-1", Name: "Web", Type: types.ConnectorTypeWebCrawler, Status: types.DataSourceStatusActive},
		{ID: "ds-2", TenantID: 42, KnowledgeBaseID: "kb-1", Name: "Files", Type: types.ConnectorTypeFileSystem, Status: types.DataSourceStatusError},
	}).Error; err != nil {
		t.Fatalf("seed datasource: %v", err)
	}
	if err := db.Create(&types.SyncLog{DataSourceID: "ds-1", TenantID: 42, Status: types.SyncLogStatusRunning, StartedAt: now}).Error; err != nil {
		t.Fatalf("seed sync log: %v", err)
	}
	if err := db.Create(&types.LexAgentTemplateEnablement{TenantID: 42, TemplateCode: "rd_assistant", Status: "enabled"}).Error; err != nil {
		t.Fatalf("seed template enablement: %v", err)
	}
	if err := db.Create(&types.AuditLog{
		TenantID: 42, Action: types.AuditActionLexCitationViewed, TargetType: "chunk", TargetID: "c-1", CreatedAt: now,
		Details: types.JSON(`{"knowledge_id":"k-1","knowledge_base_id":"kb-1"}`),
	}).Error; err != nil {
		t.Fatalf("seed citation audit: %v", err)
	}

	dashboard, err := repo.GetOpsDashboard(ctx, &interfaces.LexOpsDashboardQuery{
		TenantID: uint64Ptr(42),
		Period:   "2026-06",
		Limit:    10,
	}, start, end)
	if err != nil {
		t.Fatalf("GetOpsDashboard: %v", err)
	}
	if dashboard.Summary.QuestionCount != 2 || dashboard.Summary.NoAnswerCount != 1 {
		t.Fatalf("question summary not aggregated: %+v", dashboard.Summary)
	}
	if dashboard.Summary.AnswerFeedbackCount != 1 || dashboard.Summary.UnhelpfulFeedbackCount != 1 {
		t.Fatalf("feedback summary not aggregated: %+v", dashboard.Summary)
	}
	if dashboard.Summary.KnowledgeCount != 2 || dashboard.Summary.ParseFailedCount != 1 {
		t.Fatalf("knowledge summary not aggregated: %+v", dashboard.Summary)
	}
	if dashboard.Summary.ConnectorCount != 2 || dashboard.Summary.ConnectorFailedCount != 1 || dashboard.Summary.ConnectorRunningCount != 1 {
		t.Fatalf("connector summary not aggregated: %+v", dashboard.Summary)
	}
	if dashboard.Summary.EnabledAgentTemplateCount != 1 {
		t.Fatalf("template enablement count not aggregated: %+v", dashboard.Summary)
	}
	if len(dashboard.HotDocuments) != 1 || dashboard.HotDocuments[0].KnowledgeID != "k-1" || dashboard.HotDocuments[0].ViewCount != 1 {
		t.Fatalf("hot documents not aggregated: %+v", dashboard.HotDocuments)
	}
	if len(dashboard.FeedbackIssues) != 1 || dashboard.FeedbackIssues[0].Reason != "missing_detail" {
		t.Fatalf("feedback issues not aggregated: %+v", dashboard.FeedbackIssues)
	}
}

func TestLexCommercialRepositoryOpsDashboardKeepsTenantScopeAcrossSections(t *testing.T) {
	db := setupLexCommercialRepoTestDB(t)
	repo := NewLexCommercialRepository(db)
	ctx := context.Background()
	start := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	now := start.Add(12 * time.Hour)

	if err := db.Create(&[]types.Tenant{
		{ID: 42, Name: "Alpha", Status: "active", CreatedAt: now, UpdatedAt: now},
		{ID: 7, Name: "Beta", Status: "active", CreatedAt: now, UpdatedAt: now},
	}).Error; err != nil {
		t.Fatalf("seed tenants: %v", err)
	}
	if err := db.Create(&[]types.LexTenantSubscription{
		{TenantID: 42, PlanCode: "pro", Status: "active", StartedAt: now},
		{TenantID: 7, PlanCode: "pro", Status: "active", StartedAt: now},
	}).Error; err != nil {
		t.Fatalf("seed subscriptions: %v", err)
	}
	if err := db.Exec(`
		INSERT INTO sessions (id, tenant_id, user_id, title) VALUES
			('s-owned', 42, 'u-1', 'Owned'),
			('s-foreign', 7, 'u-2', 'Foreign')
	`).Error; err != nil {
		t.Fatalf("seed sessions: %v", err)
	}
	if err := db.Exec(`
		INSERT INTO messages (id, session_id, request_id, role, content, is_fallback, created_at) VALUES
			('q-owned', 's-owned', 'r-owned', 'user', 'owned question', 0, ?),
			('a-owned', 's-owned', 'r-owned', 'assistant', 'owned fallback', 1, ?),
			('q-foreign', 's-foreign', 'r-foreign', 'user', 'foreign question', 0, ?),
			('a-foreign', 's-foreign', 'r-foreign', 'assistant', 'foreign answer', 1, ?)
	`, now, now, now, now).Error; err != nil {
		t.Fatalf("seed messages: %v", err)
	}
	if err := db.Create(&[]types.Knowledge{
		{ID: "k-owned", TenantID: 42, KnowledgeBaseID: "kb-owned", Type: "file", Title: "Owned Doc", ParseStatus: types.ParseStatusCompleted, CreatedAt: now},
		{ID: "k-foreign", TenantID: 7, KnowledgeBaseID: "kb-foreign", Type: "file", Title: "Foreign Doc", ParseStatus: types.ParseStatusFailed, CreatedAt: now},
	}).Error; err != nil {
		t.Fatalf("seed knowledge: %v", err)
	}
	if err := db.Create(&[]types.LexAnswerFeedback{
		{TenantID: 42, SessionID: "s-owned", AssistantMessageID: "a-owned", UserID: "u-1", Rating: "unhelpful", Reason: "owned_issue", CreatedAt: now},
		{TenantID: 7, SessionID: "s-foreign", AssistantMessageID: "a-foreign", UserID: "u-2", Rating: "unhelpful", Reason: "foreign_issue", CreatedAt: now},
	}).Error; err != nil {
		t.Fatalf("seed feedback: %v", err)
	}
	if err := db.Create(&[]types.DataSource{
		{ID: "ds-owned", TenantID: 42, KnowledgeBaseID: "kb-owned", Name: "Owned Web", Type: types.ConnectorTypeWebCrawler, Status: types.DataSourceStatusActive},
		{ID: "ds-foreign", TenantID: 7, KnowledgeBaseID: "kb-foreign", Name: "Foreign Files", Type: types.ConnectorTypeFileSystem, Status: types.DataSourceStatusError},
	}).Error; err != nil {
		t.Fatalf("seed data sources: %v", err)
	}
	if err := db.Create(&[]types.SyncLog{
		{DataSourceID: "ds-owned", TenantID: 42, Status: types.SyncLogStatusRunning, StartedAt: now},
		{DataSourceID: "ds-foreign", TenantID: 7, Status: types.SyncLogStatusRunning, StartedAt: now},
	}).Error; err != nil {
		t.Fatalf("seed sync logs: %v", err)
	}
	if err := db.Create(&[]types.LexAgentTemplateEnablement{
		{TenantID: 42, TemplateCode: "rd_assistant", Status: "enabled"},
		{TenantID: 7, TemplateCode: "bid_assistant", Status: "enabled"},
	}).Error; err != nil {
		t.Fatalf("seed template enablements: %v", err)
	}
	if err := db.Create(&[]types.AuditLog{
		{
			TenantID: 42, Action: types.AuditActionLexCitationViewed, TargetType: "chunk", TargetID: "owned-citation", CreatedAt: now,
			Details: types.JSON(`{"knowledge_id":"k-owned","knowledge_base_id":"kb-owned"}`),
		},
		{
			TenantID: 42, Action: types.AuditActionLexCitationViewed, TargetType: "chunk", TargetID: "bad-cross-reference", CreatedAt: now.Add(time.Minute),
			Details: types.JSON(`{"knowledge_id":"k-foreign","knowledge_base_id":"kb-foreign"}`),
		},
		{
			TenantID: 7, Action: types.AuditActionLexCitationViewed, TargetType: "chunk", TargetID: "foreign-citation", CreatedAt: now.Add(2 * time.Minute),
			Details: types.JSON(`{"knowledge_id":"k-foreign","knowledge_base_id":"kb-foreign"}`),
		},
	}).Error; err != nil {
		t.Fatalf("seed citation audits: %v", err)
	}

	dashboard, err := repo.GetOpsDashboard(ctx, &interfaces.LexOpsDashboardQuery{
		TenantID: uint64Ptr(42),
		Period:   "2026-06",
		Limit:    10,
	}, start, end)
	if err != nil {
		t.Fatalf("GetOpsDashboard: %v", err)
	}
	if dashboard.Summary.TenantCount != 1 || dashboard.Summary.ActiveSubscriptionCount != 1 {
		t.Fatalf("tenant summary leaked cross-tenant state: %+v", dashboard.Summary)
	}
	if dashboard.Summary.QuestionCount != 1 || dashboard.Summary.NoAnswerCount != 1 {
		t.Fatalf("question summary leaked cross-tenant state: %+v", dashboard.Summary)
	}
	if dashboard.Summary.KnowledgeCount != 1 || dashboard.Summary.ParseFailedCount != 0 {
		t.Fatalf("knowledge summary leaked cross-tenant state: %+v", dashboard.Summary)
	}
	if dashboard.Summary.ConnectorCount != 1 || dashboard.Summary.ConnectorFailedCount != 0 || dashboard.Summary.ConnectorRunningCount != 1 {
		t.Fatalf("connector summary leaked cross-tenant state: %+v", dashboard.Summary)
	}
	if dashboard.Summary.EnabledAgentTemplateCount != 1 {
		t.Fatalf("template summary leaked cross-tenant state: %+v", dashboard.Summary)
	}
	if len(dashboard.QuestionTrends) != 1 || dashboard.QuestionTrends[0].QuestionCount != 1 || dashboard.QuestionTrends[0].NoAnswerCount != 1 {
		t.Fatalf("question trends leaked cross-tenant state: %+v", dashboard.QuestionTrends)
	}
	if len(dashboard.FeedbackIssues) != 1 || dashboard.FeedbackIssues[0].Reason != "owned_issue" || dashboard.FeedbackIssues[0].Count != 1 {
		t.Fatalf("feedback issues leaked cross-tenant state: %+v", dashboard.FeedbackIssues)
	}
	if len(dashboard.ConnectorMetrics) != 1 ||
		dashboard.ConnectorMetrics[0].Status != string(types.DataSourceStatusActive) ||
		dashboard.ConnectorMetrics[0].Count != 1 {
		t.Fatalf("connector metrics leaked cross-tenant state: %+v", dashboard.ConnectorMetrics)
	}
	if len(dashboard.HotDocuments) != 1 ||
		dashboard.HotDocuments[0].KnowledgeID != "k-owned" ||
		dashboard.HotDocuments[0].Title != "Owned Doc" {
		t.Fatalf("hot documents leaked cross-tenant state: %+v", dashboard.HotDocuments)
	}
}

func TestLexCommercialRepositoryAgentTemplateEnablementUpsertsByTemplateAndKnowledgeBase(t *testing.T) {
	db := setupLexCommercialRepoTestDB(t)
	repo := NewLexCommercialRepository(db)
	ctx := context.Background()

	first := &types.LexAgentTemplateEnablement{
		TenantID: 42, TemplateCode: "rd_assistant", KnowledgeBaseID: "kb-old",
		EnabledByUserID: "u-1", Status: "enabled", Config: types.JSON(`{"a":1}`),
	}
	if err := repo.UpsertAgentTemplateEnablement(ctx, first); err != nil {
		t.Fatalf("first upsert: %v", err)
	}
	second := &types.LexAgentTemplateEnablement{
		TenantID: 42, TemplateCode: "rd_assistant", KnowledgeBaseID: "kb-new",
		AgentID: "agent-1", EnabledByUserID: "u-2", Status: "enabled", Config: types.JSON(`{"a":2}`),
	}
	if err := repo.UpsertAgentTemplateEnablement(ctx, second); err != nil {
		t.Fatalf("second upsert: %v", err)
	}
	third := &types.LexAgentTemplateEnablement{
		TenantID: 42, TemplateCode: "rd_assistant", KnowledgeBaseID: "kb-old",
		AgentID: "agent-old", EnabledByUserID: "u-3", Status: "enabled", Config: types.JSON(`{"a":3}`),
	}
	if err := repo.UpsertAgentTemplateEnablement(ctx, third); err != nil {
		t.Fatalf("third upsert: %v", err)
	}
	rows, err := repo.ListAgentTemplateEnablements(ctx, 42)
	if err != nil {
		t.Fatalf("ListAgentTemplateEnablements: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected two enablements, got %+v", rows)
	}
	byKB := map[string]*types.LexAgentTemplateEnablement{}
	for _, row := range rows {
		byKB[row.KnowledgeBaseID] = row
	}
	if byKB["kb-new"].AgentID != "agent-1" || byKB["kb-new"].EnabledByUserID != "u-2" {
		t.Fatalf("second enablement should be preserved by KB: %+v", byKB["kb-new"])
	}
	if byKB["kb-old"].AgentID != "agent-old" || byKB["kb-old"].EnabledByUserID != "u-3" {
		t.Fatalf("existing KB enablement should be updated in place: %+v", byKB["kb-old"])
	}
}

func TestLexCommercialRepositoryEnterprisePermissionLifecycleScopesByTenant(t *testing.T) {
	db := setupLexCommercialRepoTestDB(t)
	repo := NewLexCommercialRepository(db)
	ctx := context.Background()

	department := &types.LexPermissionDepartment{TenantID: 42, ParentID: 0, Name: "R&D", ExternalID: "dept-1"}
	if err := repo.UpsertPermissionDepartment(ctx, department); err != nil {
		t.Fatalf("create department: %v", err)
	}
	department.Name = "Research"
	if err := repo.UpsertPermissionDepartment(ctx, department); err != nil {
		t.Fatalf("update department: %v", err)
	}
	if err := repo.UpsertPermissionDepartment(ctx, &types.LexPermissionDepartment{
		ID:       department.ID,
		TenantID: 43,
		Name:     "Wrong Tenant",
	}); err != ErrLexPermissionRecordNotFound {
		t.Fatalf("expected scoped update miss, got %v", err)
	}
	departments, err := repo.ListPermissionDepartments(ctx, 42)
	if err != nil {
		t.Fatalf("ListPermissionDepartments: %v", err)
	}
	if len(departments) != 1 || departments[0].Name != "Research" {
		t.Fatalf("unexpected departments: %+v", departments)
	}

	project := &types.LexPermissionProject{TenantID: 42, Name: "Apollo", Description: "核心项目"}
	if err := repo.UpsertPermissionProject(ctx, project); err != nil {
		t.Fatalf("create project: %v", err)
	}
	project.Description = "更新说明"
	if err := repo.UpsertPermissionProject(ctx, project); err != nil {
		t.Fatalf("update project: %v", err)
	}
	projects, err := repo.ListPermissionProjects(ctx, 42)
	if err != nil {
		t.Fatalf("ListPermissionProjects: %v", err)
	}
	if len(projects) != 1 || projects[0].Description != "更新说明" {
		t.Fatalf("unexpected projects: %+v", projects)
	}

	policy := &types.LexPermissionPolicy{
		TenantID:     42,
		SubjectType:  "department",
		SubjectID:    "101",
		ResourceType: "knowledge_base",
		ResourceID:   "kb-1",
		Permission:   "read",
		Effect:       "allow",
	}
	if err := repo.UpsertPermissionPolicy(ctx, policy); err != nil {
		t.Fatalf("create policy: %v", err)
	}
	policy.Effect = "deny"
	if err := repo.UpsertPermissionPolicy(ctx, policy); err != nil {
		t.Fatalf("update policy: %v", err)
	}
	policies, err := repo.ListPermissionPolicies(ctx, 42)
	if err != nil {
		t.Fatalf("ListPermissionPolicies: %v", err)
	}
	if len(policies) != 1 || policies[0].Effect != "deny" {
		t.Fatalf("unexpected policies: %+v", policies)
	}
	if err := repo.UpsertPermissionPolicy(ctx, &types.LexPermissionPolicy{
		TenantID:     42,
		SubjectType:  "role",
		SubjectID:    "viewer",
		ResourceType: "knowledge_base",
		ResourceID:   "*",
		Permission:   "read",
		Effect:       "allow",
	}); err != nil {
		t.Fatalf("create wildcard policy: %v", err)
	}
	scoped, err := repo.ListPermissionPoliciesForResource(ctx, 42, "knowledge_base", "kb-1")
	if err != nil {
		t.Fatalf("ListPermissionPoliciesForResource: %v", err)
	}
	if len(scoped) != 2 {
		t.Fatalf("expected direct + wildcard policy, got %+v", scoped)
	}
}

func TestLexCommercialRepositoryPermissionSubjectMembershipScopesByTenant(t *testing.T) {
	db := setupLexCommercialRepoTestDB(t)
	repo := NewLexCommercialRepository(db)
	ctx := context.Background()
	now := time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)

	if err := repo.UpsertPermissionSubjectMembership(ctx, &types.LexPermissionSubjectMembership{
		TenantID:    42,
		UserID:      "u-1",
		SubjectType: "department",
		SubjectID:   "dept-legal",
		CreatedAt:   now,
		UpdatedAt:   now,
	}); err != nil {
		t.Fatalf("create department membership: %v", err)
	}
	if err := repo.UpsertPermissionSubjectMembership(ctx, &types.LexPermissionSubjectMembership{
		TenantID:    42,
		UserID:      "u-1",
		SubjectType: "project",
		SubjectID:   "project-alpha",
		CreatedAt:   now,
		UpdatedAt:   now,
	}); err != nil {
		t.Fatalf("create project membership: %v", err)
	}
	if err := repo.UpsertPermissionSubjectMembership(ctx, &types.LexPermissionSubjectMembership{
		TenantID:    7,
		UserID:      "u-1",
		SubjectType: "department",
		SubjectID:   "dept-foreign",
		CreatedAt:   now,
		UpdatedAt:   now,
	}); err != nil {
		t.Fatalf("create foreign membership: %v", err)
	}

	rows, err := repo.ListPermissionSubjectMemberships(ctx, 42, "u-1")
	if err != nil {
		t.Fatalf("ListPermissionSubjectMemberships: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected two tenant-scoped memberships, got %+v", rows)
	}
	seen := map[string]bool{}
	for _, row := range rows {
		if row.TenantID != 42 || row.UserID != "u-1" {
			t.Fatalf("membership leaked tenant/user scope: %+v", row)
		}
		seen[row.SubjectType+":"+row.SubjectID] = true
	}
	if !seen["department:dept-legal"] || !seen["project:project-alpha"] || seen["department:dept-foreign"] {
		t.Fatalf("unexpected memberships: %+v", rows)
	}

	if err := repo.UpsertPermissionSubjectMembership(ctx, &types.LexPermissionSubjectMembership{
		TenantID:    42,
		UserID:      "u-1",
		SubjectType: "department",
		SubjectID:   "dept-legal",
		CreatedAt:   now.Add(time.Hour),
		UpdatedAt:   now.Add(time.Hour),
	}); err != nil {
		t.Fatalf("idempotent department membership upsert: %v", err)
	}
	rows, err = repo.ListPermissionSubjectMemberships(ctx, 42, "u-1")
	if err != nil {
		t.Fatalf("ListPermissionSubjectMemberships after upsert: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected idempotent upsert to keep two rows, got %+v", rows)
	}
}

func TestLexCommercialRepositoryLeadLifecycle(t *testing.T) {
	db := setupLexCommercialRepoTestDB(t)
	repo := NewLexCommercialRepository(db)
	ctx := context.Background()

	lead := &types.LexLead{Name: "Alice", Company: "Example", Email: "a@example.com", InterestedPlan: "pro", Status: "new"}
	if err := repo.CreateLead(ctx, lead); err != nil {
		t.Fatalf("CreateLead: %v", err)
	}
	if lead.ID == 0 {
		t.Fatalf("expected lead id to be assigned")
	}

	leads, err := repo.ListLeads(ctx, &interfaces.LexLeadQuery{Status: "new", Plan: "pro", Limit: 10})
	if err != nil {
		t.Fatalf("ListLeads: %v", err)
	}
	if len(leads) != 1 || leads[0].Email != "a@example.com" {
		t.Fatalf("unexpected leads: %+v", leads)
	}

	updated, err := repo.UpdateLead(ctx, lead.ID, &interfaces.LexLeadUpdate{
		Status:      "contacted",
		OwnerUserID: "u-sales",
		Notes:       "called",
	})
	if err != nil {
		t.Fatalf("UpdateLead: %v", err)
	}
	if updated.Status != "contacted" || updated.OwnerUserID != "u-sales" || updated.Notes != "called" {
		t.Fatalf("lead was not updated: %+v", updated)
	}

	exported, err := repo.ExportLeads(ctx, &interfaces.LexLeadQuery{Status: "contacted", Limit: 2000})
	if err != nil {
		t.Fatalf("ExportLeads: %v", err)
	}
	if len(exported) != 1 || exported[0].ID != lead.ID {
		t.Fatalf("unexpected exported leads: %+v", exported)
	}
}

func TestLexCommercialRepositoryListCommercialAuditFiltersLexEvents(t *testing.T) {
	db := setupLexCommercialRepoTestDB(t)
	repo := NewLexCommercialRepository(db)
	ctx := context.Background()
	start := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	if err := db.Create(&[]types.AuditLog{
		{TenantID: 42, ActorUserID: "u-admin", Action: types.AuditActionLexPlanChanged, Outcome: types.AuditOutcomeSuccess, CreatedAt: start.Add(time.Hour)},
		{TenantID: 0, Action: types.AuditActionLexLeadSubmitted, Outcome: types.AuditOutcomeSuccess, CreatedAt: start.Add(2 * time.Hour)},
		{TenantID: 42, Action: types.AuditActionMemberAdded, Outcome: types.AuditOutcomeSuccess, CreatedAt: start.Add(3 * time.Hour)},
		{TenantID: 42, Action: types.AuditActionLexPlanChanged, Outcome: types.AuditOutcomeSuccess, CreatedAt: start.AddDate(0, -1, 0)},
	}).Error; err != nil {
		t.Fatalf("seed audit logs: %v", err)
	}

	entries, err := repo.ListCommercialAudit(ctx, &interfaces.LexAuditQuery{
		TenantID:    uint64Ptr(42),
		Action:      types.AuditActionLexPlanChanged,
		Outcome:     types.AuditOutcomeSuccess,
		ActorUserID: "u-admin",
		StartedAt:   &start,
		EndedAt:     &end,
		Limit:       10,
	})
	if err != nil {
		t.Fatalf("ListCommercialAudit: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected one lex audit entry, got %d: %+v", len(entries), entries)
	}
	if entries[0].Action != types.AuditActionLexPlanChanged || entries[0].TenantID != 42 {
		t.Fatalf("unexpected audit entry: %+v", entries[0])
	}
}

func TestLexCommercialRepositoryListCommercialAuditFiltersKnowledgeBaseExactly(t *testing.T) {
	db := setupLexCommercialRepoTestDB(t)
	repo := NewLexCommercialRepository(db)
	ctx := context.Background()
	now := time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)

	if err := db.Create(&[]types.AuditLog{
		{
			TenantID: 42, Action: types.AuditActionLexCitationViewed, TargetType: "chunk", TargetID: "chunk-11",
			Details: types.JSON(`{"knowledge_base_id":"kb-11","knowledge_id":"k-11"}`),
			Outcome: types.AuditOutcomeSuccess, CreatedAt: now,
		},
		{
			TenantID: 42, Action: types.AuditActionLexCitationViewed, TargetType: "chunk", TargetID: "chunk-1",
			Details: types.JSON(`{"knowledge_base_id":"kb-1","knowledge_id":"k-1"}`),
			Outcome: types.AuditOutcomeSuccess, CreatedAt: now.Add(time.Minute),
		},
		{
			TenantID: 42, Action: types.AuditActionLexCitationViewed, TargetType: "chunk", TargetID: "chunk-source",
			Details: types.JSON(`{"source_kb_id":"kb-1","target_kb_id":"kb-2"}`),
			Outcome: types.AuditOutcomeSuccess, CreatedAt: now.Add(2 * time.Minute),
		},
	}).Error; err != nil {
		t.Fatalf("seed audit logs: %v", err)
	}

	entries, err := repo.ListCommercialAudit(ctx, &interfaces.LexAuditQuery{
		TenantID:        uint64Ptr(42),
		KnowledgeBaseID: "kb-1",
		Limit:           10,
	})
	if err != nil {
		t.Fatalf("ListCommercialAudit: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected two exact kb matches, got %d: %+v", len(entries), entries)
	}
	for _, entry := range entries {
		if entry.TargetID == "chunk-11" {
			t.Fatalf("kb-11 must not match kb-1 filter: %+v", entries)
		}
	}
}

func TestLexCommercialRepositoryListCommercialAuditKnowledgeBaseFilterKeepsTenantScope(t *testing.T) {
	db := setupLexCommercialRepoTestDB(t)
	repo := NewLexCommercialRepository(db)
	ctx := context.Background()
	now := time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)

	if err := db.Create(&[]types.AuditLog{
		{
			TenantID: 42, Action: types.AuditActionLexCitationViewed, TargetType: "chunk", TargetID: "chunk-owned",
			Details: types.JSON(`{"knowledge_base_id":"kb-1","knowledge_id":"k-owned"}`),
			Outcome: types.AuditOutcomeSuccess, CreatedAt: now,
		},
		{
			TenantID: 99, Action: types.AuditActionLexCitationViewed, TargetType: "chunk", TargetID: "chunk-foreign",
			Details: types.JSON(`{"knowledge_base_id":"kb-1","knowledge_id":"k-foreign"}`),
			Outcome: types.AuditOutcomeSuccess, CreatedAt: now.Add(time.Minute),
		},
		{
			TenantID: 42, Action: types.AuditActionLexDocumentDownloaded, TargetType: "knowledge", TargetID: "k-owned-2",
			Details: types.JSON(`{"target_kb_id":"kb-1"}`),
			Outcome: types.AuditOutcomeSuccess, CreatedAt: now.Add(2 * time.Minute),
		},
	}).Error; err != nil {
		t.Fatalf("seed audit logs: %v", err)
	}

	entries, err := repo.ListCommercialAudit(ctx, &interfaces.LexAuditQuery{
		TenantID:        uint64Ptr(42),
		KnowledgeBaseID: "kb-1",
		Limit:           10,
	})
	if err != nil {
		t.Fatalf("ListCommercialAudit: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected two tenant-scoped kb matches, got %d: %+v", len(entries), entries)
	}
	for _, entry := range entries {
		if entry.TenantID != 42 {
			t.Fatalf("commercial audit query leaked cross-tenant row: %+v", entry)
		}
		if entry.TargetID == "chunk-foreign" {
			t.Fatalf("foreign tenant audit row must not be returned: %+v", entries)
		}
	}
}

func TestLexCommercialRepositoryListCommercialAuditCombinesOpsFilters(t *testing.T) {
	db := setupLexCommercialRepoTestDB(t)
	repo := NewLexCommercialRepository(db)
	ctx := context.Background()
	start := time.Date(2026, 6, 12, 9, 0, 0, 0, time.UTC)
	end := start.Add(2 * time.Hour)

	if err := db.Create(&[]types.AuditLog{
		{
			TenantID: 42, ActorUserID: "ops-1", Action: types.AuditActionLexConnectorSynced,
			TargetType: "data_source", TargetID: "ds-1", Outcome: types.AuditOutcomeFailed,
			Details:   types.JSON(`{"knowledge_base_id":"kb-1","data_source_id":"ds-1","items_failed":1}`),
			CreatedAt: start.Add(time.Hour),
		},
		{
			TenantID: 42, ActorUserID: "ops-1", Action: types.AuditActionLexConnectorSynced,
			TargetType: "data_source", TargetID: "ds-2", Outcome: types.AuditOutcomeFailed,
			Details:   types.JSON(`{"knowledge_base_id":"kb-2","data_source_id":"ds-2","items_failed":1}`),
			CreatedAt: start.Add(time.Hour),
		},
		{
			TenantID: 42, ActorUserID: "ops-1", Action: types.AuditActionLexConnectorSynced,
			TargetType: "data_source", TargetID: "ds-1", Outcome: types.AuditOutcomeSuccess,
			Details:   types.JSON(`{"knowledge_base_id":"kb-1","data_source_id":"ds-1","items_created":1}`),
			CreatedAt: start.Add(time.Hour),
		},
		{
			TenantID: 42, ActorUserID: "ops-2", Action: types.AuditActionLexConnectorSynced,
			TargetType: "data_source", TargetID: "ds-1", Outcome: types.AuditOutcomeFailed,
			Details:   types.JSON(`{"knowledge_base_id":"kb-1","data_source_id":"ds-1","items_failed":1}`),
			CreatedAt: start.Add(time.Hour),
		},
		{
			TenantID: 42, ActorUserID: "ops-1", Action: types.AuditActionLexPermissionChanged,
			TargetType: "knowledge_base", TargetID: "kb-1", Outcome: types.AuditOutcomeFailed,
			Details:   types.JSON(`{"knowledge_base_id":"kb-1"}`),
			CreatedAt: start.Add(time.Hour),
		},
		{
			TenantID: 99, ActorUserID: "ops-1", Action: types.AuditActionLexConnectorSynced,
			TargetType: "data_source", TargetID: "ds-1", Outcome: types.AuditOutcomeFailed,
			Details:   types.JSON(`{"knowledge_base_id":"kb-1","data_source_id":"ds-1","items_failed":1}`),
			CreatedAt: start.Add(time.Hour),
		},
		{
			TenantID: 42, ActorUserID: "ops-1", Action: types.AuditActionLexConnectorSynced,
			TargetType: "data_source", TargetID: "ds-1", Outcome: types.AuditOutcomeFailed,
			Details:   types.JSON(`{"knowledge_base_id":"kb-1","data_source_id":"ds-1","items_failed":1}`),
			CreatedAt: start.Add(-time.Minute),
		},
		{
			TenantID: 42, ActorUserID: "ops-1", Action: types.AuditActionLexConnectorSynced,
			TargetType: "data_source", TargetID: "ds-1", Outcome: types.AuditOutcomeFailed,
			Details:   types.JSON(`{"knowledge_base_id":"kb-1","data_source_id":"ds-1","items_failed":1}`),
			CreatedAt: end,
		},
	}).Error; err != nil {
		t.Fatalf("seed audit logs: %v", err)
	}

	entries, err := repo.ListCommercialAudit(ctx, &interfaces.LexAuditQuery{
		TenantID:        uint64Ptr(42),
		Action:          types.AuditActionLexConnectorSynced,
		Outcome:         types.AuditOutcomeFailed,
		ActorUserID:     "ops-1",
		TargetType:      "data_source",
		TargetID:        "ds-1",
		KnowledgeBaseID: "kb-1",
		StartedAt:       &start,
		EndedAt:         &end,
		Limit:           10,
	})
	if err != nil {
		t.Fatalf("ListCommercialAudit: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected one combined-filter audit entry, got %d: %+v", len(entries), entries)
	}
	got := entries[0]
	if got.TenantID != 42 ||
		got.ActorUserID != "ops-1" ||
		got.Action != types.AuditActionLexConnectorSynced ||
		got.Outcome != types.AuditOutcomeFailed ||
		got.TargetType != "data_source" ||
		got.TargetID != "ds-1" {
		t.Fatalf("unexpected combined-filter audit entry: %+v", got)
	}
	if !got.CreatedAt.Equal(start.Add(time.Hour)) {
		t.Fatalf("audit entry did not respect [started_at, ended_at) window: %+v", got)
	}
}

func TestLexCommercialRepositoryListTenantOverviewsAggregatesCommercialState(t *testing.T) {
	db := setupLexCommercialRepoTestDB(t)
	repo := NewLexCommercialRepository(db)
	ctx := context.Background()
	now := time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
	expiresAt := now.AddDate(0, 1, 0)

	if err := db.Create(&[]types.Tenant{
		{ID: 42, Name: "Alpha Legal", Status: "active", StorageQuota: 10_000, StorageUsed: 1_000, CreatedAt: now, UpdatedAt: now},
		{ID: 7, Name: "Beta Sales", Status: "active", StorageQuota: 20_000, StorageUsed: 2_000, CreatedAt: now, UpdatedAt: now},
	}).Error; err != nil {
		t.Fatalf("seed tenants: %v", err)
	}
	if err := db.Create(&[]types.LexTenantSubscription{
		{TenantID: 42, PlanCode: "pro", Status: "trialing", ExpiresAt: &expiresAt, StartedAt: now},
		{TenantID: 7, PlanCode: "lite", Status: "active", StartedAt: now},
	}).Error; err != nil {
		t.Fatalf("seed subscriptions: %v", err)
	}
	if err := db.Create(&[]types.LexUsageCounter{
		{TenantID: 42, Period: "2026-06", Metric: "users", Used: 3, Limit: 10},
		{TenantID: 42, Period: "2026-06", Metric: "knowledge_spaces", Used: 2, Limit: 20},
		{TenantID: 42, Period: "2026-06", Metric: "storage_bytes", Used: 1500, Limit: 10_000},
		{TenantID: 42, Period: "2026-06", Metric: "qa_count", Used: 9, Limit: 100},
		{TenantID: 42, Period: "2026-06", Metric: "model_calls", Used: 8, Limit: 100},
		{TenantID: 42, Period: "2026-05", Metric: "users", Used: 99, Limit: 10},
		{TenantID: 7, Period: "2026-06", Metric: "users", Used: 1, Limit: 3},
	}).Error; err != nil {
		t.Fatalf("seed usage counters: %v", err)
	}

	rows, err := repo.ListTenantOverviews(ctx, &interfaces.LexTenantOverviewQuery{
		Keyword: "Alpha",
		Plan:    "pro",
		Period:  "2026-06",
		Limit:   10,
	})
	if err != nil {
		t.Fatalf("ListTenantOverviews: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("expected one overview, got %d: %+v", len(rows), rows)
	}
	got := rows[0]
	if got.TenantID != 42 || got.TenantName != "Alpha Legal" || got.PlanCode != "pro" || got.SubscriptionStatus != "trialing" {
		t.Fatalf("unexpected tenant overview identity: %+v", got)
	}
	if got.UsersUsed != 3 || got.KnowledgeSpaces != 2 || got.StorageBytes != 1500 || got.QACount != 9 || got.ModelCalls != 8 {
		t.Fatalf("usage metrics not aggregated from requested period: %+v", got)
	}
	if got.ExpiresAt == nil || !got.ExpiresAt.Equal(expiresAt) {
		t.Fatalf("expires_at not surfaced: %+v", got.ExpiresAt)
	}
}

func TestLexCommercialRepositorySubscriptionAndUsageLifecycle(t *testing.T) {
	db := setupLexCommercialRepoTestDB(t)
	repo := NewLexCommercialRepository(db)
	ctx := context.Background()
	now := time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
	periodStart := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	periodEnd := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)

	if err := db.Create(&types.LexPlan{
		Code:              "pro",
		Name:              "Pro",
		MaxUsers:          10,
		MaxKnowledgeBases: 20,
		MaxStorageBytes:   30,
		MonthlyQAQuota:    40,
		MonthlyModelCalls: 50,
	}).Error; err != nil {
		t.Fatalf("seed plan: %v", err)
	}
	if _, err := repo.GetPlanByCode(ctx, "pro"); err != nil {
		t.Fatalf("GetPlanByCode: %v", err)
	}

	if err := repo.UpsertTenantSubscription(ctx, &types.LexTenantSubscription{
		TenantID:  42,
		PlanCode:  "pro",
		Status:    "trial",
		StartedAt: now,
		QuotaJSON: types.JSON(`{"monthly_qa_quota":99}`),
		Notes:     "first subscription",
	}); err != nil {
		t.Fatalf("UpsertTenantSubscription: %v", err)
	}
	sub, err := repo.GetTenantSubscription(ctx, 42)
	if err != nil {
		t.Fatalf("GetTenantSubscription: %v", err)
	}
	if sub.PlanCode != "pro" || sub.Status != "trial" || sub.Notes != "first subscription" {
		t.Fatalf("unexpected subscription: %+v", sub)
	}

	if err := db.Create(&[]types.TenantMember{
		{UserID: "u1", TenantID: 42, Role: types.TenantRoleOwner, Status: types.TenantMemberStatusActive, JoinedAt: now},
		{UserID: "u2", TenantID: 42, Role: types.TenantRoleViewer, Status: types.TenantMemberStatusActive, JoinedAt: now},
		{UserID: "u3", TenantID: 42, Role: types.TenantRoleViewer, Status: types.TenantMemberStatusSuspended, JoinedAt: now},
		{UserID: "u4", TenantID: 7, Role: types.TenantRoleOwner, Status: types.TenantMemberStatusActive, JoinedAt: now},
	}).Error; err != nil {
		t.Fatalf("seed members: %v", err)
	}
	if err := db.Create(&[]types.KnowledgeBase{
		{ID: "kb-1", Name: "KB 1", TenantID: 42, EmbeddingModelID: "embed", SummaryModelID: "summary"},
		{ID: "kb-2", Name: "KB 2", TenantID: 42, EmbeddingModelID: "embed", SummaryModelID: "summary"},
		{ID: "kb-3", Name: "Other", TenantID: 7, EmbeddingModelID: "embed", SummaryModelID: "summary"},
	}).Error; err != nil {
		t.Fatalf("seed knowledge bases: %v", err)
	}
	if err := db.Create(&[]types.Knowledge{
		{ID: "k-1", TenantID: 42, KnowledgeBaseID: "kb-1", Type: "file", Title: "A", Source: "a.pdf", StorageSize: 1000},
		{ID: "k-2", TenantID: 42, KnowledgeBaseID: "kb-2", Type: "file", Title: "B", Source: "b.pdf", StorageSize: 500},
		{ID: "k-3", TenantID: 7, KnowledgeBaseID: "kb-3", Type: "file", Title: "C", Source: "c.pdf", StorageSize: 900},
	}).Error; err != nil {
		t.Fatalf("seed knowledge: %v", err)
	}
	if err := db.Exec(`
		INSERT INTO sessions (id, tenant_id, title) VALUES
			('s-1', 42, 'June'),
			('s-2', 7, 'Other')
	`).Error; err != nil {
		t.Fatalf("seed sessions: %v", err)
	}
	if err := db.Exec(`
		INSERT INTO messages (id, session_id, request_id, role, content, created_at) VALUES
			('m-1', 's-1', 'r-1', 'user', 'question', ?),
			('m-2', 's-1', 'r-2', 'assistant', 'answer', ?),
			('m-3', 's-2', 'r-3', 'user', 'other', ?),
			('m-4', 's-1', 'r-4', 'user', 'old', ?)
	`, now, now, now, now.AddDate(0, -1, 0)).Error; err != nil {
		t.Fatalf("seed messages: %v", err)
	}

	counters, err := repo.RecalculateUsageCounters(ctx, 42, "2026-06", periodStart, periodEnd, map[string]int64{
		"users":            10,
		"knowledge_spaces": 20,
		"storage_bytes":    30,
		"documents_count":  35,
		"qa_count":         40,
		"model_calls":      50,
	})
	if err != nil {
		t.Fatalf("RecalculateUsageCounters: %v", err)
	}
	got := map[string]types.LexUsageCounter{}
	for _, counter := range counters {
		got[counter.Metric] = *counter
	}
	if got["users"].Used != 2 || got["users"].Limit != 10 {
		t.Fatalf("unexpected users counter: %+v", got["users"])
	}
	if got["knowledge_spaces"].Used != 2 || got["storage_bytes"].Used != 1500 {
		t.Fatalf("unexpected knowledge/storage counters: %+v %+v", got["knowledge_spaces"], got["storage_bytes"])
	}
	if got["documents_count"].Used != 2 || got["documents_count"].Limit != 35 {
		t.Fatalf("unexpected documents counter: %+v", got["documents_count"])
	}
	if got["qa_count"].Used != 1 || got["model_calls"].Used != 1 {
		t.Fatalf("unexpected qa/model counters: %+v %+v", got["qa_count"], got["model_calls"])
	}

	persisted, err := repo.ListUsageCounters(ctx, 42, "2026-06")
	if err != nil {
		t.Fatalf("ListUsageCounters: %v", err)
	}
	if len(persisted) != 6 {
		t.Fatalf("expected 6 persisted counters, got %d", len(persisted))
	}
}

func TestLexCommercialRepositoryAddonOrderLifecycle(t *testing.T) {
	db := setupLexCommercialRepoTestDB(t)
	repo := NewLexCommercialRepository(db)
	ctx := context.Background()
	now := time.Date(2026, 6, 23, 9, 0, 0, 0, time.UTC)
	expiresAt := now.AddDate(0, 1, 0)

	if err := db.Create(&types.LexAddonProduct{
		Code:              "seat_1",
		Name:              "成员扩容包",
		Metric:            "users",
		UnitAmount:        1,
		UnitLabel:         "人/月",
		MonthlyPriceCents: 7900,
		IsActive:          true,
		SortOrder:         10,
	}).Error; err != nil {
		t.Fatalf("seed addon product: %v", err)
	}

	products, err := repo.ListAddonProducts(ctx, true)
	if err != nil {
		t.Fatalf("ListAddonProducts: %v", err)
	}
	if len(products) != 1 || products[0].Code != "seat_1" {
		t.Fatalf("unexpected products: %+v", products)
	}

	order := &types.LexAddonOrder{
		TenantID:        42,
		ProductCode:     "seat_1",
		Quantity:        2,
		Status:          "pending",
		AmountCents:     15800,
		CreatedByUserID: "u-1",
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := repo.CreateAddonOrder(ctx, order, nil); err != nil {
		t.Fatalf("CreateAddonOrder: %v", err)
	}
	if order.ID == 0 {
		t.Fatalf("expected order id")
	}

	order.Status = "confirmed"
	order.StartsAt = &now
	order.ExpiresAt = &expiresAt
	order.ConfirmedAt = &now
	order.UpdatedAt = now
	if err := repo.ActivateAddonOrder(ctx, order, []*types.LexTenantQuotaAddon{{
		TenantID:      42,
		SourceOrderID: order.ID,
		Metric:        "users",
		Amount:        2,
		StartsAt:      now,
		ExpiresAt:     &expiresAt,
		Status:        "active",
		CreatedAt:     now,
		UpdatedAt:     now,
	}}, &types.AuditLog{
		TenantID:    42,
		ActorUserID: "ops-1",
		Action:      types.AuditActionLexAddonOrderConfirmed,
		TargetType:  "lex_addon_order",
		TargetID:    strconv.FormatUint(order.ID, 10),
		Outcome:     types.AuditOutcomeSuccess,
		Details:     types.JSON(`{"order_type":"addon"}`),
		CreatedAt:   now,
	}); err != nil {
		t.Fatalf("ActivateAddonOrder: %v", err)
	}

	orders, err := repo.ListAddonOrders(ctx, &interfaces.LexAddonOrderQuery{TenantID: 42, Status: "confirmed"})
	if err != nil {
		t.Fatalf("ListAddonOrders: %v", err)
	}
	if len(orders) != 1 || orders[0].Status != "confirmed" {
		t.Fatalf("unexpected orders: %+v", orders)
	}
	addons, err := repo.ListActiveTenantQuotaAddons(ctx, 42, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("ListActiveTenantQuotaAddons: %v", err)
	}
	if len(addons) != 1 || addons[0].Metric != "users" || addons[0].Amount != 2 {
		t.Fatalf("unexpected active quota addons: %+v", addons)
	}
	var auditCount int64
	if err := db.Model(&types.AuditLog{}).Where("action = ?", types.AuditActionLexAddonOrderConfirmed).Count(&auditCount).Error; err != nil {
		t.Fatalf("count audit logs: %v", err)
	}
	if auditCount != 1 {
		t.Fatalf("expected confirm audit in activation transaction, got %d", auditCount)
	}
}

func TestLexCommercialRepositoryCreateAddonOrderAuditUsesPersistedOrderID(t *testing.T) {
	db := setupLexCommercialRepoTestDB(t)
	repo := NewLexCommercialRepository(db)
	ctx := context.Background()
	now := time.Date(2026, 6, 24, 9, 0, 0, 0, time.UTC)

	order := &types.LexAddonOrder{
		TenantID:        42,
		OrderType:       "addon",
		ProductCode:     "seat_1",
		Quantity:        1,
		Status:          "pending",
		AmountCents:     7900,
		CreatedByUserID: "u-1",
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	audit := &types.AuditLog{
		TenantID:    42,
		ActorUserID: "u-1",
		Action:      types.AuditActionLexAddonOrderCreated,
		TargetType:  "lex_addon_order",
		TargetID:    "0",
		Outcome:     types.AuditOutcomeSuccess,
		Details:     types.JSON(`{"order_type":"addon"}`),
		CreatedAt:   now,
	}
	if err := repo.CreateAddonOrder(ctx, order, audit); err != nil {
		t.Fatalf("CreateAddonOrder: %v", err)
	}
	if order.ID == 0 {
		t.Fatalf("expected persisted order id")
	}

	var persisted types.AuditLog
	if err := db.Where("action = ?", types.AuditActionLexAddonOrderCreated).First(&persisted).Error; err != nil {
		t.Fatalf("load created audit: %v", err)
	}
	if persisted.TargetID != strconv.FormatUint(order.ID, 10) {
		t.Fatalf("created audit target_id = %q, want order id %d", persisted.TargetID, order.ID)
	}
}

func TestLexCommercialRepositoryRefundAddonOrderRevokesQuotaAddons(t *testing.T) {
	db := setupLexCommercialRepoTestDB(t)
	repo := NewLexCommercialRepository(db)
	ctx := context.Background()
	now := time.Date(2026, 6, 24, 9, 0, 0, 0, time.UTC)
	expiresAt := now.AddDate(0, 1, 0)

	order := &types.LexAddonOrder{
		TenantID:          42,
		OrderType:         "addon",
		ProductCode:       "seat_1",
		Quantity:          2,
		Status:            "confirmed",
		AmountCents:       15800,
		ConfirmedByUserID: "ops-1",
		ConfirmedAt:       &now,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if err := repo.CreateAddonOrder(ctx, order, nil); err != nil {
		t.Fatalf("CreateAddonOrder: %v", err)
	}
	if err := db.Create(&types.LexTenantQuotaAddon{
		TenantID:      42,
		SourceOrderID: order.ID,
		Metric:        "users",
		Amount:        2,
		StartsAt:      now,
		ExpiresAt:     &expiresAt,
		Status:        "active",
		CreatedAt:     now,
		UpdatedAt:     now,
	}).Error; err != nil {
		t.Fatalf("seed quota addon: %v", err)
	}

	refundedAt := now.Add(time.Hour)
	order.Status = "refunded"
	order.RefundAmountCents = 15800
	order.RefundReason = "offline refund done"
	order.RefundedAt = &refundedAt
	order.RefundedByUserID = "ops-2"
	order.UpdatedAt = refundedAt
	if err := repo.RefundAddonOrder(ctx, order, "refunded", &types.AuditLog{
		TenantID:    42,
		ActorUserID: "ops-2",
		Action:      types.AuditActionLexOrderRefunded,
		TargetType:  "lex_addon_order",
		TargetID:    "1",
		Outcome:     types.AuditOutcomeSuccess,
		Details:     types.JSON(`{"order_type":"addon"}`),
		CreatedAt:   refundedAt,
	}); err != nil {
		t.Fatalf("RefundAddonOrder: %v", err)
	}

	updated, err := repo.GetAddonOrder(ctx, order.ID)
	if err != nil {
		t.Fatalf("GetAddonOrder: %v", err)
	}
	if updated.Status != "refunded" || updated.RefundedByUserID != "ops-2" || updated.RefundAmountCents != 15800 {
		t.Fatalf("order was not refunded: %+v", updated)
	}
	addons, err := repo.ListActiveTenantQuotaAddons(ctx, 42, now.Add(2*time.Hour))
	if err != nil {
		t.Fatalf("ListActiveTenantQuotaAddons: %v", err)
	}
	if len(addons) != 0 {
		t.Fatalf("refunded quota addons must not remain active: %+v", addons)
	}
	var auditCount int64
	if err := db.Model(&types.AuditLog{}).Where("action = ?", types.AuditActionLexOrderRefunded).Count(&auditCount).Error; err != nil {
		t.Fatalf("count audit: %v", err)
	}
	if auditCount != 1 {
		t.Fatalf("expected refund audit in transaction, got %d", auditCount)
	}
}

func TestLexCommercialRepositoryActivateAddonOrderRequiresPendingStatus(t *testing.T) {
	db := setupLexCommercialRepoTestDB(t)
	repo := NewLexCommercialRepository(db)
	ctx := context.Background()
	now := time.Date(2026, 6, 24, 9, 0, 0, 0, time.UTC)
	expiresAt := now.AddDate(0, 1, 0)

	order := &types.LexAddonOrder{
		TenantID:    42,
		OrderType:   "addon",
		ProductCode: "seat_1",
		Quantity:    1,
		Status:      "pending",
		AmountCents: 7900,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := repo.CreateAddonOrder(ctx, order, nil); err != nil {
		t.Fatalf("CreateAddonOrder: %v", err)
	}

	order.Status = "confirmed"
	order.ConfirmedByUserID = "ops-1"
	order.ConfirmedAt = &now
	order.StartsAt = &now
	order.ExpiresAt = &expiresAt
	order.UpdatedAt = now
	if err := repo.ActivateAddonOrder(ctx, order, []*types.LexTenantQuotaAddon{{
		TenantID:      42,
		SourceOrderID: order.ID,
		Metric:        "users",
		Amount:        1,
		StartsAt:      now,
		ExpiresAt:     &expiresAt,
		Status:        "active",
		CreatedAt:     now,
		UpdatedAt:     now,
	}}, nil); err != nil {
		t.Fatalf("first ActivateAddonOrder: %v", err)
	}

	order.ConfirmedByUserID = "ops-2"
	if err := repo.ActivateAddonOrder(ctx, order, []*types.LexTenantQuotaAddon{{
		TenantID:      42,
		SourceOrderID: order.ID,
		Metric:        "users",
		Amount:        1,
		StartsAt:      now,
		ExpiresAt:     &expiresAt,
		Status:        "active",
		CreatedAt:     now,
		UpdatedAt:     now,
	}}, nil); err == nil {
		t.Fatalf("second ActivateAddonOrder must reject non-pending order")
	}

	var quotaCount int64
	if err := db.Model(&types.LexTenantQuotaAddon{}).Where("source_order_id = ?", order.ID).Count(&quotaCount).Error; err != nil {
		t.Fatalf("count quota addons: %v", err)
	}
	if quotaCount != 1 {
		t.Fatalf("expected exactly one quota addon after duplicate confirmation attempt, got %d", quotaCount)
	}
}

func TestLexCommercialRepositoryAnswerFeedbackLifecycleAndMessageScope(t *testing.T) {
	db := setupLexCommercialRepoTestDB(t)
	repo := NewLexCommercialRepository(db)
	ctx := context.Background()
	now := time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)

	if err := db.Exec(`
		INSERT INTO sessions (id, tenant_id, user_id, title) VALUES
			('s-1', 42, 'u-1', 'Owned'),
			('s-2', 42, 'u-2', 'Other User'),
			('s-3', 7, 'u-1', 'Other Tenant')
	`).Error; err != nil {
		t.Fatalf("seed sessions: %v", err)
	}
	if err := db.Exec(`
		INSERT INTO messages (id, session_id, request_id, role, content, is_fallback, created_at) VALUES
			('a-1', 's-1', 'r-1', 'assistant', 'answer', 1, ?),
			('u-1-msg', 's-1', 'r-1', 'user', 'question', 0, ?),
			('a-2', 's-2', 'r-2', 'assistant', 'other user', 0, ?),
			('a-3', 's-3', 'r-3', 'assistant', 'other tenant', 0, ?)
	`, now, now, now, now).Error; err != nil {
		t.Fatalf("seed messages: %v", err)
	}

	msg, err := repo.GetAssistantMessageForFeedback(ctx, 42, "u-1", "s-1", "a-1")
	if err != nil {
		t.Fatalf("GetAssistantMessageForFeedback owned: %v", err)
	}
	if msg == nil || !msg.IsFallback {
		t.Fatalf("expected owned fallback assistant message, got %+v", msg)
	}
	if _, err := repo.GetAssistantMessageForFeedback(ctx, 42, "u-1", "s-2", "a-2"); err != ErrLexAnswerFeedbackMessageNotFound {
		t.Fatalf("expected other user's message to be hidden, got %v", err)
	}
	if _, err := repo.GetAssistantMessageForFeedback(ctx, 42, "u-1", "s-3", "a-3"); err != ErrLexAnswerFeedbackMessageNotFound {
		t.Fatalf("expected other tenant message to be hidden, got %v", err)
	}

	firstFeedback := &types.LexAnswerFeedback{
		TenantID:           42,
		SessionID:          "s-1",
		UserMessageID:      "u-1-msg",
		AssistantMessageID: "a-1",
		UserID:             "u-1",
		Rating:             "helpful",
		Reason:             "citation",
		Comment:            "good answer",
		IsFallback:         true,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	if err := repo.CreateAnswerFeedback(ctx, firstFeedback); err != nil {
		t.Fatalf("CreateAnswerFeedback: %v", err)
	}
	if firstFeedback.ID == 0 {
		t.Fatalf("expected created feedback ID to be populated")
	}
	secondFeedback := &types.LexAnswerFeedback{
		TenantID:           42,
		SessionID:          "s-1",
		UserMessageID:      "u-1-msg",
		AssistantMessageID: "a-1",
		UserID:             "u-1",
		Rating:             "unhelpful",
		Reason:             "missing_detail",
		Comment:            "needs more detail",
		IsFallback:         true,
		CreatedAt:          now.Add(time.Minute),
		UpdatedAt:          now.Add(time.Minute),
	}
	if err := repo.CreateAnswerFeedback(ctx, secondFeedback); err != nil {
		t.Fatalf("upsert answer feedback: %v", err)
	}
	if secondFeedback.ID != firstFeedback.ID {
		t.Fatalf("expected upserted feedback ID %d, got %d", firstFeedback.ID, secondFeedback.ID)
	}

	rows, err := repo.ListAnswerFeedback(ctx, &interfaces.LexAnswerFeedbackQuery{
		TenantID:   42,
		Rating:     "unhelpful",
		IsFallback: boolPtr(true),
		Limit:      10,
	})
	if err != nil {
		t.Fatalf("ListAnswerFeedback: %v", err)
	}
	if len(rows) != 1 || rows[0].Rating != "unhelpful" || rows[0].Reason != "missing_detail" {
		t.Fatalf("unexpected feedback rows: %+v", rows)
	}
}

func uint64Ptr(v uint64) *uint64 {
	return &v
}

func boolPtr(v bool) *bool {
	return &v
}
