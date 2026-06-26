CREATE TABLE IF NOT EXISTS lex_plans (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    monthly_price_cents INTEGER NOT NULL DEFAULT 0,
    annual_price_cents INTEGER NOT NULL DEFAULT 0,
    max_users INTEGER NOT NULL DEFAULT 0,
    max_knowledge_bases INTEGER NOT NULL DEFAULT 0,
    max_storage_bytes INTEGER NOT NULL DEFAULT 0,
    monthly_qa_quota INTEGER NOT NULL DEFAULT 0,
    monthly_model_calls INTEGER NOT NULL DEFAULT 0,
    features TEXT NOT NULL DEFAULT '{}',
    is_public INTEGER NOT NULL DEFAULT 1,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS lex_tenant_subscriptions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL UNIQUE,
    plan_code TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'active',
    started_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at DATETIME,
    quota_json TEXT NOT NULL DEFAULT '{}',
    notes TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS lex_usage_counters (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    period TEXT NOT NULL,
    metric TEXT NOT NULL,
    used INTEGER NOT NULL DEFAULT 0,
    "limit" INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (tenant_id, period, metric)
);

CREATE TABLE IF NOT EXISTS lex_leads (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    company TEXT NOT NULL,
    email TEXT NOT NULL,
    phone TEXT NOT NULL DEFAULT '',
    interested_plan TEXT NOT NULL DEFAULT '',
    deploy_mode TEXT NOT NULL DEFAULT '',
    scenario TEXT NOT NULL DEFAULT '',
    message TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'new',
    owner_user_id TEXT NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    source TEXT NOT NULL DEFAULT 'web',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_lex_plans_public_sort ON lex_plans (is_public, sort_order, id);
CREATE INDEX IF NOT EXISTS idx_lex_subscriptions_plan ON lex_tenant_subscriptions (plan_code);
CREATE INDEX IF NOT EXISTS idx_lex_usage_scope ON lex_usage_counters (tenant_id, period, metric);
CREATE INDEX IF NOT EXISTS idx_lex_leads_status_id ON lex_leads (status, id DESC);
CREATE INDEX IF NOT EXISTS idx_lex_leads_plan ON lex_leads (interested_plan);
CREATE INDEX IF NOT EXISTS idx_lex_leads_email ON lex_leads (email);

INSERT INTO lex_plans (
    code, name, description, monthly_price_cents, annual_price_cents,
    max_users, max_knowledge_bases, max_storage_bytes, monthly_qa_quota,
    monthly_model_calls, features, is_public, sort_order
) VALUES
    ('lite', 'Lite', '原价 ¥99/月，限时免费送三个月；适合个人体验和小团队试水。', 9900, 0, 1, 1, 104857600, 200, 600, '{"support":"community","deployment":["saas"],"highlights":["可信问答","引用溯源","基础文档解析"],"monthly_documents":50,"promo_label":"限时免费","original_monthly_price_cents":9900,"free_months":3,"billing_after_trial":"第四个月开始收费","api_access":false,"team_collaboration":false}', 1, 10),
    ('standard', 'Standard', '适合 5 人以内团队开展日常知识协作和可信问答。', 39900, 399000, 5, 5, 5368709120, 2000, 6000, '{"support":"standard","deployment":["saas"],"highlights":["基础 RBAC","API 接入","30 天审计留存","视觉理解","语音 ASR"],"monthly_documents":1000,"audit_retention_days":30,"api_access":true,"vision_understanding":true,"asr":true}', 1, 20),
    ('pro', 'Pro', '适合部门级共享、审计治理和高频知识问答场景。', 149900, 1499000, 20, 20, 53687091200, 20000, 60000, '{"support":"priority","deployment":["saas"],"highlights":["高级权限","180 天审计留存","图片理解能力","ASR+TTS","知识图谱","优先支持"],"monthly_documents":10000,"audit_retention_days":180,"multimodal_image_understanding":true,"asr":true,"tts":true,"knowledge_graph":true,"priority_support":true,"api_access":true}', 1, 30),
    ('enterprise', '企业版', '面向更高额度、统一身份、专属 SLA 和定制集成的企业版本。', 0, 0, 0, 0, 0, 0, 0, '{"support":"dedicated","deployment":["saas","dedicated","private"],"highlights":["更高额度","SSO","专属 SLA","定制集成"],"monthly_documents":0,"contact_sales":true,"price_label":"联系顾问","sso":true,"dedicated_support":true}', 1, 40)
ON CONFLICT(code) DO UPDATE SET
    name = excluded.name,
    description = excluded.description,
    monthly_price_cents = excluded.monthly_price_cents,
    annual_price_cents = excluded.annual_price_cents,
    max_users = excluded.max_users,
    max_knowledge_bases = excluded.max_knowledge_bases,
    max_storage_bytes = excluded.max_storage_bytes,
    monthly_qa_quota = excluded.monthly_qa_quota,
    monthly_model_calls = excluded.monthly_model_calls,
    features = excluded.features,
    is_public = excluded.is_public,
    sort_order = excluded.sort_order,
    updated_at = CURRENT_TIMESTAMP;

