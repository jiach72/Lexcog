CREATE TABLE IF NOT EXISTS lex_agent_template_enablements (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    template_code VARCHAR(64) NOT NULL,
    knowledge_base_id VARCHAR(36) NOT NULL DEFAULT '',
    agent_id VARCHAR(36) NOT NULL DEFAULT '',
    enabled_by_user_id VARCHAR(36) NOT NULL DEFAULT '',
    status VARCHAR(24) NOT NULL DEFAULT 'enabled',
    config JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, template_code, knowledge_base_id)
);

CREATE TABLE IF NOT EXISTS lex_permission_departments (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    parent_id BIGINT NOT NULL DEFAULT 0,
    name VARCHAR(128) NOT NULL,
    external_id VARCHAR(128) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS lex_permission_projects (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    name VARCHAR(128) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS lex_permission_subject_memberships (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    subject_type VARCHAR(32) NOT NULL,
    subject_id VARCHAR(64) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, user_id, subject_type, subject_id)
);

CREATE TABLE IF NOT EXISTS lex_permission_policies (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    subject_type VARCHAR(32) NOT NULL,
    subject_id VARCHAR(64) NOT NULL,
    resource_type VARCHAR(32) NOT NULL,
    resource_id VARCHAR(64) NOT NULL,
    permission VARCHAR(32) NOT NULL,
    effect VARCHAR(16) NOT NULL DEFAULT 'allow',
    inherit_from_type VARCHAR(32) NOT NULL DEFAULT '',
    inherit_from_id VARCHAR(64) NOT NULL DEFAULT '',
    created_by_user_id VARCHAR(36) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_lex_agent_template_tenant_status ON lex_agent_template_enablements (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_lex_agent_template_kb ON lex_agent_template_enablements (knowledge_base_id);
CREATE INDEX IF NOT EXISTS idx_lex_permission_departments_tenant_parent ON lex_permission_departments (tenant_id, parent_id);
CREATE INDEX IF NOT EXISTS idx_lex_permission_projects_tenant ON lex_permission_projects (tenant_id);
CREATE INDEX IF NOT EXISTS idx_lex_permission_subject_memberships_user ON lex_permission_subject_memberships (tenant_id, user_id);
CREATE INDEX IF NOT EXISTS idx_lex_permission_subject_memberships_subject ON lex_permission_subject_memberships (tenant_id, subject_type, subject_id);
CREATE INDEX IF NOT EXISTS idx_lex_permission_policies_subject ON lex_permission_policies (tenant_id, subject_type, subject_id);
CREATE INDEX IF NOT EXISTS idx_lex_permission_policies_resource ON lex_permission_policies (tenant_id, resource_type, resource_id);
CREATE INDEX IF NOT EXISTS idx_lex_permission_policies_effect ON lex_permission_policies (tenant_id, effect);
