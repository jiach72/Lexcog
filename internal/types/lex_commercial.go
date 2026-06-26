package types

import "time"

type LexPlan struct {
	ID                uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	Code              string    `json:"code" gorm:"type:varchar(32);not null;uniqueIndex"`
	Name              string    `json:"name" gorm:"type:varchar(64);not null"`
	Description       string    `json:"description" gorm:"type:text;default:''"`
	MonthlyPriceCents int64     `json:"monthly_price_cents" gorm:"not null;default:0"`
	AnnualPriceCents  int64     `json:"annual_price_cents" gorm:"not null;default:0"`
	MaxUsers          int       `json:"max_users" gorm:"not null;default:0"`
	MaxKnowledgeBases int       `json:"max_knowledge_bases" gorm:"not null;default:0"`
	MaxStorageBytes   int64     `json:"max_storage_bytes" gorm:"not null;default:0"`
	MonthlyQAQuota    int       `json:"monthly_qa_quota" gorm:"not null;default:0"`
	MonthlyModelCalls int       `json:"monthly_model_calls" gorm:"not null;default:0"`
	Features          JSON      `json:"features" gorm:"type:jsonb;default:'{}'"`
	IsPublic          bool      `json:"is_public" gorm:"not null;default:true;index"`
	SortOrder         int       `json:"sort_order" gorm:"not null;default:0"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func (LexPlan) TableName() string { return "lex_plans" }

type LexTenantSubscription struct {
	ID        uint64     `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID  uint64     `json:"tenant_id" gorm:"not null;uniqueIndex"`
	PlanCode  string     `json:"plan_code" gorm:"type:varchar(32);not null;index"`
	Status    string     `json:"status" gorm:"type:varchar(24);not null;default:'active';index"`
	StartedAt time.Time  `json:"started_at"`
	ExpiresAt *time.Time `json:"expires_at"`
	QuotaJSON JSON       `json:"quota_json" gorm:"type:jsonb;default:'{}'"`
	Notes     string     `json:"notes" gorm:"type:text;default:''"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func (LexTenantSubscription) TableName() string { return "lex_tenant_subscriptions" }

type LexUsageCounter struct {
	ID        uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID  uint64    `json:"tenant_id" gorm:"not null;uniqueIndex:idx_lex_usage_scope,priority:1"`
	Period    string    `json:"period" gorm:"type:varchar(16);not null;uniqueIndex:idx_lex_usage_scope,priority:2"`
	Metric    string    `json:"metric" gorm:"type:varchar(32);not null;uniqueIndex:idx_lex_usage_scope,priority:3"`
	Used      int64     `json:"used" gorm:"not null;default:0"`
	Limit     int64     `json:"limit" gorm:"not null;default:0"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (LexUsageCounter) TableName() string { return "lex_usage_counters" }

type LexAddonProduct struct {
	ID                uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	Code              string    `json:"code" gorm:"type:varchar(64);not null;uniqueIndex"`
	Name              string    `json:"name" gorm:"type:varchar(64);not null"`
	Metric            string    `json:"metric" gorm:"type:varchar(32);not null;index"`
	UnitAmount        int64     `json:"unit_amount" gorm:"not null;default:0"`
	UnitLabel         string    `json:"unit_label" gorm:"type:varchar(32);not null;default:''"`
	MonthlyPriceCents int64     `json:"monthly_price_cents" gorm:"not null;default:0"`
	Description       string    `json:"description" gorm:"type:text;default:''"`
	Features          JSON      `json:"features" gorm:"type:jsonb;default:'{}'"`
	IsActive          bool      `json:"is_active" gorm:"not null;default:true;index"`
	SortOrder         int       `json:"sort_order" gorm:"not null;default:0"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func (LexAddonProduct) TableName() string { return "lex_addon_products" }

type LexTenantCapabilities struct {
	PlanCode                      string             `json:"plan_code"`
	SubscriptionStatus            string             `json:"subscription_status"`
	ExpiresAt                     *time.Time         `json:"expires_at"`
	MaxUsers                      int64              `json:"max_users"`
	MaxKnowledgeBases             int64              `json:"max_knowledge_bases"`
	MaxStorageBytes               int64              `json:"max_storage_bytes"`
	MonthlyQAQuota                int64              `json:"monthly_qa_quota"`
	MonthlyDocumentQuota          int64              `json:"monthly_document_quota"`
	MonthlyModelCalls             int64              `json:"monthly_model_calls"`
	MaxAgents                     int64              `json:"max_agents"`
	ModelConcurrentRequests       int64              `json:"model_concurrent_requests"`
	ModelQueueDepth               int64              `json:"model_queue_depth"`
	ModelQueuePriority            string             `json:"model_queue_priority"`
	BatchEmbeddingWorkers         int64              `json:"batch_embedding_workers"`
	BatchEmbeddingChunksPerMinute int64              `json:"batch_embedding_chunks_per_minute"`
	EnterpriseSharingEnabled      bool               `json:"enterprise_sharing_enabled"`
	PlatformManagedModels         bool               `json:"platform_managed_models"`
	PlatformManagedVectorStore    bool               `json:"platform_managed_vector_store"`
	PlatformManagedExternalAPIs   bool               `json:"platform_managed_external_apis"`
	AddonProducts                 []*LexAddonProduct `json:"addon_products"`
	PlanFeatures                  JSON               `json:"plan_features"`
}

type LexAddonOrder struct {
	ID                uint64     `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID          uint64     `json:"tenant_id" gorm:"not null;index"`
	OrderType         string     `json:"order_type" gorm:"type:varchar(32);not null;default:'addon';index"`
	ProductCode       string     `json:"product_code" gorm:"type:varchar(64);not null;index"`
	Quantity          int        `json:"quantity" gorm:"not null;default:1"`
	Status            string     `json:"status" gorm:"type:varchar(24);not null;default:'pending';index"`
	AmountCents       int64      `json:"amount_cents" gorm:"not null;default:0"`
	CurrentPlanCode   string     `json:"current_plan_code" gorm:"type:varchar(32);default:'';index"`
	TargetPlanCode    string     `json:"target_plan_code" gorm:"type:varchar(32);default:'';index"`
	StartsAt          *time.Time `json:"starts_at"`
	ExpiresAt         *time.Time `json:"expires_at"`
	ConfirmedByUserID string     `json:"confirmed_by_user_id" gorm:"type:varchar(36);default:'';index"`
	ConfirmedAt       *time.Time `json:"confirmed_at"`
	CancelledAt       *time.Time `json:"cancelled_at"`
	RejectedAt        *time.Time `json:"rejected_at"`
	RejectedByUserID  string     `json:"rejected_by_user_id" gorm:"type:varchar(36);default:'';index"`
	RejectionReason   string     `json:"rejection_reason" gorm:"type:text;default:''"`
	RefundAmountCents int64      `json:"refund_amount_cents" gorm:"not null;default:0"`
	RefundReason      string     `json:"refund_reason" gorm:"type:text;default:''"`
	RefundedAt        *time.Time `json:"refunded_at"`
	RefundedByUserID  string     `json:"refunded_by_user_id" gorm:"type:varchar(36);default:'';index"`
	Notes             string     `json:"notes" gorm:"type:text;default:''"`
	CreatedByUserID   string     `json:"created_by_user_id" gorm:"type:varchar(36);default:'';index"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

func (LexAddonOrder) TableName() string { return "lex_addon_orders" }

type LexTenantQuotaAddon struct {
	ID            uint64     `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID      uint64     `json:"tenant_id" gorm:"not null;index"`
	SourceOrderID uint64     `json:"source_order_id" gorm:"not null;default:0;index"`
	Metric        string     `json:"metric" gorm:"type:varchar(32);not null;index"`
	Amount        int64      `json:"amount" gorm:"not null;default:0"`
	StartsAt      time.Time  `json:"starts_at" gorm:"not null;index"`
	ExpiresAt     *time.Time `json:"expires_at" gorm:"index"`
	Status        string     `json:"status" gorm:"type:varchar(24);not null;default:'active';index"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (LexTenantQuotaAddon) TableName() string { return "lex_tenant_quota_addons" }

type LexLead struct {
	ID             uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	Name           string    `json:"name" gorm:"type:varchar(64);not null"`
	Company        string    `json:"company" gorm:"type:varchar(128);not null"`
	Email          string    `json:"email" gorm:"type:varchar(128);not null;index"`
	Phone          string    `json:"phone" gorm:"type:varchar(64);default:''"`
	InterestedPlan string    `json:"interested_plan" gorm:"type:varchar(32);default:'';index"`
	DeployMode     string    `json:"deploy_mode" gorm:"type:varchar(32);default:''"`
	Scenario       string    `json:"scenario" gorm:"type:varchar(256);default:''"`
	Message        string    `json:"message" gorm:"type:text;default:''"`
	Status         string    `json:"status" gorm:"type:varchar(24);not null;default:'new';index"`
	OwnerUserID    string    `json:"owner_user_id" gorm:"type:varchar(36);default:'';index"`
	Notes          string    `json:"notes" gorm:"type:text;default:''"`
	Source         string    `json:"source" gorm:"type:varchar(64);default:'web'"`
	CreatedAt      time.Time `json:"created_at" gorm:"index"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (LexLead) TableName() string { return "lex_leads" }

type LexAnswerFeedback struct {
	ID                 uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID           uint64    `json:"tenant_id" gorm:"not null;index:idx_lex_answer_feedback_tenant_created,priority:1"`
	SessionID          string    `json:"session_id" gorm:"type:varchar(36);not null;index"`
	UserMessageID      string    `json:"user_message_id" gorm:"type:varchar(36);default:''"`
	AssistantMessageID string    `json:"assistant_message_id" gorm:"type:varchar(36);not null;uniqueIndex:idx_lex_answer_feedback_message_user,priority:1"`
	UserID             string    `json:"user_id" gorm:"type:varchar(36);default:'';uniqueIndex:idx_lex_answer_feedback_message_user,priority:2;index"`
	Rating             string    `json:"rating" gorm:"type:varchar(16);not null;index"`
	Reason             string    `json:"reason" gorm:"type:varchar(64);default:''"`
	Comment            string    `json:"comment" gorm:"type:text;default:''"`
	IsFallback         bool      `json:"is_fallback" gorm:"not null;default:false;index"`
	CreatedAt          time.Time `json:"created_at" gorm:"index:idx_lex_answer_feedback_tenant_created,priority:2,sort:desc"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (LexAnswerFeedback) TableName() string { return "lex_answer_feedback" }

type LexTenantOverview struct {
	TenantID           uint64     `json:"tenant_id"`
	TenantName         string     `json:"tenant_name"`
	TenantStatus       string     `json:"tenant_status"`
	PlanCode           string     `json:"plan_code"`
	SubscriptionStatus string     `json:"subscription_status"`
	ExpiresAt          *time.Time `json:"expires_at"`
	StorageQuota       int64      `json:"storage_quota"`
	StorageUsed        int64      `json:"storage_used"`
	UsersUsed          int64      `json:"users_used"`
	KnowledgeSpaces    int64      `json:"knowledge_spaces"`
	StorageBytes       int64      `json:"storage_bytes"`
	QACount            int64      `json:"qa_count"`
	ModelCalls         int64      `json:"model_calls"`
	DocumentsCount     int64      `json:"documents_count"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type LexOpsDashboardSummary struct {
	TenantCount               int64   `json:"tenant_count"`
	ActiveSubscriptionCount   int64   `json:"active_subscription_count"`
	QuestionCount             int64   `json:"question_count"`
	NoAnswerCount             int64   `json:"no_answer_count"`
	NoAnswerRate              float64 `json:"no_answer_rate"`
	AnswerFeedbackCount       int64   `json:"answer_feedback_count"`
	UnhelpfulFeedbackCount    int64   `json:"unhelpful_feedback_count"`
	CitationCompletenessRate  float64 `json:"citation_completeness_rate"`
	KnowledgeCount            int64   `json:"knowledge_count"`
	ParseFailedCount          int64   `json:"parse_failed_count"`
	ParseFailureRate          float64 `json:"parse_failure_rate"`
	ConnectorCount            int64   `json:"connector_count"`
	ConnectorFailedCount      int64   `json:"connector_failed_count"`
	ConnectorRunningCount     int64   `json:"connector_running_count"`
	EnabledAgentTemplateCount int64   `json:"enabled_agent_template_count"`
}

type LexOpsQuestionMetric struct {
	Period        string `json:"period"`
	QuestionCount int64  `json:"question_count"`
	NoAnswerCount int64  `json:"no_answer_count"`
}

type LexOpsDocumentMetric struct {
	KnowledgeID     string `json:"knowledge_id"`
	KnowledgeBaseID string `json:"knowledge_base_id"`
	Title           string `json:"title"`
	ViewCount       int64  `json:"view_count"`
}

type LexOpsFeedbackMetric struct {
	Reason string `json:"reason"`
	Rating string `json:"rating"`
	Count  int64  `json:"count"`
}

type LexOpsConnectorMetric struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

type LexOpsDashboard struct {
	Period           string                  `json:"period"`
	StartedAt        time.Time               `json:"started_at"`
	EndedAt          time.Time               `json:"ended_at"`
	Summary          LexOpsDashboardSummary  `json:"summary"`
	QuestionTrends   []LexOpsQuestionMetric  `json:"question_trends"`
	HotDocuments     []LexOpsDocumentMetric  `json:"hot_documents"`
	FeedbackIssues   []LexOpsFeedbackMetric  `json:"feedback_issues"`
	ConnectorMetrics []LexOpsConnectorMetric `json:"connector_metrics"`
	GeneratedAt      time.Time               `json:"generated_at"`
}

type LexAgentTemplate struct {
	Code                string   `json:"code"`
	Name                string   `json:"name"`
	Description         string   `json:"description"`
	Category            string   `json:"category"`
	Icon                string   `json:"icon"`
	DefaultPrompt       string   `json:"default_prompt"`
	RecommendedKBTypes  []string `json:"recommended_kb_types"`
	AcceptanceQuestions []string `json:"acceptance_questions"`
}

type LexAgentTemplateEnablement struct {
	ID              uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID        uint64    `json:"tenant_id" gorm:"not null;uniqueIndex:idx_lex_agent_template_tenant_code,priority:1;index"`
	TemplateCode    string    `json:"template_code" gorm:"type:varchar(64);not null;uniqueIndex:idx_lex_agent_template_tenant_code,priority:2;index"`
	KnowledgeBaseID string    `json:"knowledge_base_id" gorm:"type:varchar(36);default:'';uniqueIndex:idx_lex_agent_template_tenant_code,priority:3;index"`
	AgentID         string    `json:"agent_id" gorm:"type:varchar(36);default:'';index"`
	EnabledByUserID string    `json:"enabled_by_user_id" gorm:"type:varchar(36);default:'';index"`
	Status          string    `json:"status" gorm:"type:varchar(24);not null;default:'enabled';index"`
	Config          JSON      `json:"config" gorm:"type:jsonb;default:'{}'"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (LexAgentTemplateEnablement) TableName() string { return "lex_agent_template_enablements" }

type LexPermissionDepartment struct {
	ID         uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID   uint64    `json:"tenant_id" gorm:"not null;index"`
	ParentID   uint64    `json:"parent_id" gorm:"not null;default:0;index"`
	Name       string    `json:"name" gorm:"type:varchar(128);not null"`
	ExternalID string    `json:"external_id" gorm:"type:varchar(128);default:'';index"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (LexPermissionDepartment) TableName() string { return "lex_permission_departments" }

type LexPermissionProject struct {
	ID          uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID    uint64    `json:"tenant_id" gorm:"not null;index"`
	Name        string    `json:"name" gorm:"type:varchar(128);not null"`
	Description string    `json:"description" gorm:"type:text;default:''"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (LexPermissionProject) TableName() string { return "lex_permission_projects" }

type LexPermissionSubjectMembership struct {
	ID          uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID    uint64    `json:"tenant_id" gorm:"not null;uniqueIndex:idx_lex_perm_subject_member,priority:1;index"`
	UserID      string    `json:"user_id" gorm:"type:varchar(36);not null;uniqueIndex:idx_lex_perm_subject_member,priority:2;index"`
	SubjectType string    `json:"subject_type" gorm:"type:varchar(32);not null;uniqueIndex:idx_lex_perm_subject_member,priority:3;index"`
	SubjectID   string    `json:"subject_id" gorm:"type:varchar(64);not null;uniqueIndex:idx_lex_perm_subject_member,priority:4;index"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (LexPermissionSubjectMembership) TableName() string {
	return "lex_permission_subject_memberships"
}

type LexPermissionPolicy struct {
	ID              uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID        uint64    `json:"tenant_id" gorm:"not null;index"`
	SubjectType     string    `json:"subject_type" gorm:"type:varchar(32);not null;index"`
	SubjectID       string    `json:"subject_id" gorm:"type:varchar(64);not null;index"`
	ResourceType    string    `json:"resource_type" gorm:"type:varchar(32);not null;index"`
	ResourceID      string    `json:"resource_id" gorm:"type:varchar(64);not null;index"`
	Permission      string    `json:"permission" gorm:"type:varchar(32);not null;index"`
	Effect          string    `json:"effect" gorm:"type:varchar(16);not null;default:'allow';index"`
	InheritFromType string    `json:"inherit_from_type" gorm:"type:varchar(32);default:''"`
	InheritFromID   string    `json:"inherit_from_id" gorm:"type:varchar(64);default:''"`
	CreatedByUserID string    `json:"created_by_user_id" gorm:"type:varchar(36);default:'';index"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (LexPermissionPolicy) TableName() string { return "lex_permission_policies" }
