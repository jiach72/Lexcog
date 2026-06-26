CREATE TABLE IF NOT EXISTS lex_agent_template_enablements (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    template_code TEXT NOT NULL,
    knowledge_base_id TEXT NOT NULL DEFAULT '',
    agent_id TEXT NOT NULL DEFAULT '',
    enabled_by_user_id TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'enabled',
    config TEXT NOT NULL DEFAULT '{}',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (tenant_id, template_code, knowledge_base_id)
);

CREATE TABLE IF NOT EXISTS lex_permission_departments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    parent_id INTEGER NOT NULL DEFAULT 0,
    name TEXT NOT NULL,
    external_id TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS lex_permission_projects (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS lex_permission_subject_memberships (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    user_id TEXT NOT NULL,
    subject_type TEXT NOT NULL,
    subject_id TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (tenant_id, user_id, subject_type, subject_id)
);

CREATE TABLE IF NOT EXISTS lex_permission_policies (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    subject_type TEXT NOT NULL,
    subject_id TEXT NOT NULL,
    resource_type TEXT NOT NULL,
    resource_id TEXT NOT NULL,
    permission TEXT NOT NULL,
    effect TEXT NOT NULL DEFAULT 'allow',
    inherit_from_type TEXT NOT NULL DEFAULT '',
    inherit_from_id TEXT NOT NULL DEFAULT '',
    created_by_user_id TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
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
