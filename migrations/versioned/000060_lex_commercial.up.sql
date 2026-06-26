CREATE TABLE IF NOT EXISTS lex_plans (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(32) NOT NULL UNIQUE,
    name VARCHAR(64) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    monthly_price_cents BIGINT NOT NULL DEFAULT 0,
    annual_price_cents BIGINT NOT NULL DEFAULT 0,
    max_users INTEGER NOT NULL DEFAULT 0,
    max_knowledge_bases INTEGER NOT NULL DEFAULT 0,
    max_storage_bytes BIGINT NOT NULL DEFAULT 0,
    monthly_qa_quota INTEGER NOT NULL DEFAULT 0,
    monthly_model_calls INTEGER NOT NULL DEFAULT 0,
    features JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_public BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS lex_tenant_subscriptions (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL UNIQUE,
    plan_code VARCHAR(32) NOT NULL,
    status VARCHAR(24) NOT NULL DEFAULT 'active',
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ,
    quota_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS lex_usage_counters (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    period VARCHAR(16) NOT NULL,
    metric VARCHAR(32) NOT NULL,
    used BIGINT NOT NULL DEFAULT 0,
    "limit" BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, period, metric)
);

CREATE TABLE IF NOT EXISTS lex_leads (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    company VARCHAR(128) NOT NULL,
    email VARCHAR(128) NOT NULL,
    phone VARCHAR(64) NOT NULL DEFAULT '',
    interested_plan VARCHAR(32) NOT NULL DEFAULT '',
    deploy_mode VARCHAR(32) NOT NULL DEFAULT '',
    scenario VARCHAR(256) NOT NULL DEFAULT '',
    message TEXT NOT NULL DEFAULT '',
    status VARCHAR(24) NOT NULL DEFAULT 'new',
    owner_user_id VARCHAR(36) NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    source VARCHAR(64) NOT NULL DEFAULT 'web',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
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
    ('lite', 'Lite', '原价 ¥99/月，限时免费送三个月；适合个人体验和小团队试水。', 9900, 0, 1, 1, 104857600, 200, 600, '{"support":"community","deployment":["saas"],"highlights":["可信问答","引用溯源","基础文档解析"],"monthly_documents":50,"promo_label":"限时免费","original_monthly_price_cents":9900,"free_months":3,"billing_after_trial":"第四个月开始收费","api_access":false,"team_collaboration":false}'::jsonb, TRUE, 10),
    ('standard', 'Standard', '适合 5 人以内团队开展日常知识协作和可信问答。', 39900, 399000, 5, 5, 5368709120, 2000, 6000, '{"support":"standard","deployment":["saas"],"highlights":["基础 RBAC","API 接入","30 天审计留存","视觉理解","语音 ASR"],"monthly_documents":1000,"audit_retention_days":30,"api_access":true,"vision_understanding":true,"asr":true}'::jsonb, TRUE, 20),
    ('pro', 'Pro', '适合部门级共享、审计治理和高频知识问答场景。', 149900, 1499000, 20, 20, 53687091200, 20000, 60000, '{"support":"priority","deployment":["saas"],"highlights":["高级权限","180 天审计留存","图片理解能力","ASR+TTS","知识图谱","优先支持"],"monthly_documents":10000,"audit_retention_days":180,"multimodal_image_understanding":true,"asr":true,"tts":true,"knowledge_graph":true,"priority_support":true,"api_access":true}'::jsonb, TRUE, 30),
    ('enterprise', '企业版', '面向更高额度、统一身份、专属 SLA 和定制集成的企业版本。', 0, 0, 0, 0, 0, 0, 0, '{"support":"dedicated","deployment":["saas","dedicated","private"],"highlights":["更高额度","SSO","专属 SLA","定制集成"],"monthly_documents":0,"contact_sales":true,"price_label":"联系顾问","sso":true,"dedicated_support":true}'::jsonb, TRUE, 40)
ON CONFLICT (code) DO UPDATE SET
    name = EXCLUDED.name,
    description = EXCLUDED.description,
    monthly_price_cents = EXCLUDED.monthly_price_cents,
    annual_price_cents = EXCLUDED.annual_price_cents,
    max_users = EXCLUDED.max_users,
    max_knowledge_bases = EXCLUDED.max_knowledge_bases,
    max_storage_bytes = EXCLUDED.max_storage_bytes,
    monthly_qa_quota = EXCLUDED.monthly_qa_quota,
    monthly_model_calls = EXCLUDED.monthly_model_calls,
    features = EXCLUDED.features,
    is_public = EXCLUDED.is_public,
    sort_order = EXCLUDED.sort_order,
    updated_at = NOW();

