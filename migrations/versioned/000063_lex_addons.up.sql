CREATE TABLE IF NOT EXISTS lex_addon_products (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(64) NOT NULL UNIQUE,
    name VARCHAR(64) NOT NULL,
    metric VARCHAR(32) NOT NULL,
    unit_amount BIGINT NOT NULL DEFAULT 0,
    unit_label VARCHAR(32) NOT NULL DEFAULT '',
    monthly_price_cents BIGINT NOT NULL DEFAULT 0,
    description TEXT NOT NULL DEFAULT '',
    features JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS lex_addon_orders (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    product_code VARCHAR(64) NOT NULL,
    quantity INTEGER NOT NULL DEFAULT 1,
    status VARCHAR(24) NOT NULL DEFAULT 'pending',
    amount_cents BIGINT NOT NULL DEFAULT 0,
    starts_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    confirmed_by_user_id VARCHAR(36) NOT NULL DEFAULT '',
    confirmed_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    notes TEXT NOT NULL DEFAULT '',
    created_by_user_id VARCHAR(36) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS lex_tenant_quota_addons (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    source_order_id BIGINT NOT NULL DEFAULT 0,
    metric VARCHAR(32) NOT NULL,
    amount BIGINT NOT NULL DEFAULT 0,
    starts_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ,
    status VARCHAR(24) NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_lex_addon_products_active_sort ON lex_addon_products (is_active, sort_order, id);
CREATE INDEX IF NOT EXISTS idx_lex_addon_orders_tenant_status ON lex_addon_orders (tenant_id, status, id DESC);
CREATE INDEX IF NOT EXISTS idx_lex_addon_orders_product ON lex_addon_orders (product_code);
CREATE INDEX IF NOT EXISTS idx_lex_tenant_quota_addons_active ON lex_tenant_quota_addons (tenant_id, status, metric, starts_at, expires_at);
CREATE INDEX IF NOT EXISTS idx_lex_tenant_quota_addons_order ON lex_tenant_quota_addons (source_order_id);

INSERT INTO lex_addon_products (
    code, name, metric, unit_amount, unit_label, monthly_price_cents,
    description, features, is_active, sort_order
) VALUES
    ('seat_1', '成员扩容包', 'users', 1, '人/月', 7900,
     '适用于 Lite 至 Pro 的统一成员扩容。仅增加成员额度，不解锁套餐功能。',
     '{"display_amount":"+1 人","scope":["lite","standard","pro"],"cost_basis_model":"GLM-4.7"}'::jsonb, TRUE, 10),
    ('knowledge_space_1', '知识空间扩容包', 'knowledge_spaces', 1, '个/月', 3900,
     '适用于 Lite 至 Pro 的统一知识空间扩容。仅增加知识空间数量。',
     '{"display_amount":"+1 个","scope":["lite","standard","pro"],"cost_basis_model":"GLM-4.7"}'::jsonb, TRUE, 20),
    ('storage_10gb', '存储扩容包', 'storage_bytes', 10737418240, '10GB/月', 4900,
     '适用于 Lite 至 Pro 的统一存储扩容。每份增加 10GB 文档存储。',
     '{"display_amount":"+10GB","scope":["lite","standard","pro"],"cost_basis_model":"GLM-4.7"}'::jsonb, TRUE, 30),
    ('qa_1000', '问答扩容包', 'qa_count', 1000, '1000次/月', 9900,
     '适用于 Lite 至 Pro 的统一问答扩容。每份增加 1000 次问答，并同步增加模型调用余量。',
     '{"display_amount":"+1000 次","scope":["lite","standard","pro"],"model_calls_amount":3000,"cost_basis_model":"GLM-4.7"}'::jsonb, TRUE, 40)
ON CONFLICT (code) DO UPDATE SET
    name = EXCLUDED.name,
    metric = EXCLUDED.metric,
    unit_amount = EXCLUDED.unit_amount,
    unit_label = EXCLUDED.unit_label,
    monthly_price_cents = EXCLUDED.monthly_price_cents,
    description = EXCLUDED.description,
    features = EXCLUDED.features,
    is_active = EXCLUDED.is_active,
    sort_order = EXCLUDED.sort_order,
    updated_at = NOW();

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
