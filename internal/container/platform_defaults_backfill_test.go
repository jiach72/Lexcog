package container

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const platformDefaultsBackfillDDL = `
CREATE TABLE IF NOT EXISTS models (
	id VARCHAR(64) PRIMARY KEY,
	tenant_id INTEGER NOT NULL DEFAULT 0,
	name VARCHAR(255) NOT NULL DEFAULT '',
	display_name VARCHAR(255) NOT NULL DEFAULT '',
	type VARCHAR(32) NOT NULL DEFAULT '',
	source VARCHAR(32) NOT NULL DEFAULT '',
	description TEXT NOT NULL DEFAULT '',
	parameters JSON NOT NULL DEFAULT '{}',
	is_default BOOLEAN NOT NULL DEFAULT false,
	is_builtin BOOLEAN NOT NULL DEFAULT false,
	managed_by VARCHAR(32) NOT NULL DEFAULT '',
	status VARCHAR(32) NOT NULL DEFAULT 'active',
	created_at DATETIME,
	updated_at DATETIME,
	deleted_at DATETIME
);

CREATE TABLE IF NOT EXISTS knowledge_bases (
	id VARCHAR(36) PRIMARY KEY,
	tenant_id INTEGER NOT NULL DEFAULT 0,
	name VARCHAR(255) NOT NULL DEFAULT '',
	type VARCHAR(32) NOT NULL DEFAULT 'document',
	embedding_model_id VARCHAR(64) NOT NULL DEFAULT '',
	summary_model_id VARCHAR(64) NOT NULL DEFAULT '',
	created_at DATETIME,
	updated_at DATETIME,
	deleted_at DATETIME
);

CREATE TABLE IF NOT EXISTS knowledges (
	id VARCHAR(36) PRIMARY KEY,
	tenant_id INTEGER NOT NULL DEFAULT 0,
	knowledge_base_id VARCHAR(36) NOT NULL DEFAULT '',
	embedding_model_id VARCHAR(64),
	parse_status VARCHAR(32) NOT NULL DEFAULT 'completed',
	summary_status VARCHAR(32) NOT NULL DEFAULT 'none',
	pending_subtasks_count INTEGER NOT NULL DEFAULT 0,
	error_message TEXT,
	processed_at DATETIME,
	created_at DATETIME,
	updated_at DATETIME,
	deleted_at DATETIME
);

CREATE TABLE IF NOT EXISTS task_pending_ops (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	tenant_id   INTEGER NOT NULL,
	task_type   VARCHAR(64) NOT NULL,
	scope       VARCHAR(32) NOT NULL,
	scope_id    VARCHAR(64) NOT NULL,
	op          VARCHAR(32) NOT NULL,
	dedup_key   VARCHAR(128) NOT NULL DEFAULT '',
	payload     TEXT NOT NULL DEFAULT '{}',
	fail_count  INTEGER NOT NULL DEFAULT 0,
	enqueued_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	claimed_at  DATETIME
);

CREATE TABLE IF NOT EXISTS task_dead_letters (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	tenant_id   INTEGER NOT NULL,
	task_type   VARCHAR(64) NOT NULL,
	scope       VARCHAR(32) NOT NULL,
	scope_id    VARCHAR(64) NOT NULL,
	related_id  VARCHAR(64) NOT NULL DEFAULT '',
	payload     TEXT NOT NULL,
	last_error  TEXT NOT NULL DEFAULT '',
	fail_count  INTEGER NOT NULL,
	failed_at   DATETIME DEFAULT CURRENT_TIMESTAMP
);
`

func setupPlatformDefaultsBackfillDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec(platformDefaultsBackfillDDL).Error)
	return db
}

func seedPlatformModels(t *testing.T, db *gorm.DB) {
	t.Helper()
	require.NoError(t, db.Exec(`
INSERT INTO models (id, tenant_id, name, type, source, parameters, status)
VALUES
	('local-embedding', 10000, 'qwen3-embedding:0.6b', 'Embedding', 'local', '{"provider":"generic"}', 'active'),
	('zhipu-embedding', 10000, 'embedding-3', 'Embedding', 'remote', '{"provider":"zhipu"}', 'active'),
	('mimo-chat', 10000, 'mimo-v2.5', 'KnowledgeQA', 'remote', '{"provider":"generic"}', 'active'),
	('zhipu-chat', 10000, 'glm-4.7-flash', 'KnowledgeQA', 'remote', '{"provider":"zhipu"}', 'active'),
	('tenant-default-chat', 10001, 'tenant-default', 'KnowledgeQA', 'remote', '{"provider":"generic"}', 'active')
`).Error)
	require.NoError(t, db.Exec(`UPDATE models SET is_default = true WHERE id = 'tenant-default-chat'`).Error)
}

func TestBackfillPlatformRuntimeDefaultsFillsLegacyKBAndKnowledge(t *testing.T) {
	db := setupPlatformDefaultsBackfillDB(t)
	seedPlatformModels(t, db)
	require.NoError(t, db.Exec(`
INSERT INTO knowledge_bases (id, tenant_id, name, embedding_model_id, summary_model_id)
VALUES ('kb-legacy', 10000, 'legacy', '', '');
INSERT INTO knowledges (id, tenant_id, knowledge_base_id, embedding_model_id)
VALUES ('knowledge-legacy', 10000, 'kb-legacy', '');
`).Error)

	require.NoError(t, backfillPlatformRuntimeDefaults(db))

	var kbEmbedding, kbSummary, knowledgeEmbedding string
	require.NoError(t, db.Raw(`
SELECT embedding_model_id, summary_model_id FROM knowledge_bases WHERE id = 'kb-legacy'
`).Row().Scan(&kbEmbedding, &kbSummary))
	require.NoError(t, db.Raw(`
SELECT embedding_model_id FROM knowledges WHERE id = 'knowledge-legacy'
`).Row().Scan(&knowledgeEmbedding))

	assert.Equal(t, "zhipu-embedding", kbEmbedding)
	assert.Equal(t, "zhipu-chat", kbSummary)
	assert.Equal(t, "zhipu-embedding", knowledgeEmbedding)
}

func TestBackfillPlatformRuntimeDefaultsDoesNotOverwriteExistingBindings(t *testing.T) {
	db := setupPlatformDefaultsBackfillDB(t)
	seedPlatformModels(t, db)
	require.NoError(t, db.Exec(`
INSERT INTO knowledge_bases (id, tenant_id, name, embedding_model_id, summary_model_id)
VALUES ('kb-custom', 10000, 'custom', 'custom-embedding', 'custom-summary');
INSERT INTO knowledges (id, tenant_id, knowledge_base_id, embedding_model_id)
VALUES ('knowledge-custom', 10000, 'kb-custom', 'custom-embedding');
`).Error)

	require.NoError(t, backfillPlatformRuntimeDefaults(db))

	var kbEmbedding, kbSummary, knowledgeEmbedding string
	require.NoError(t, db.Raw(`
SELECT embedding_model_id, summary_model_id FROM knowledge_bases WHERE id = 'kb-custom'
`).Row().Scan(&kbEmbedding, &kbSummary))
	require.NoError(t, db.Raw(`
SELECT embedding_model_id FROM knowledges WHERE id = 'knowledge-custom'
`).Row().Scan(&knowledgeEmbedding))

	assert.Equal(t, "custom-embedding", kbEmbedding)
	assert.Equal(t, "custom-summary", kbSummary)
	assert.Equal(t, "custom-embedding", knowledgeEmbedding)
}

func TestBackfillPlatformRuntimeDefaultsCompletesLegacyWikiOnlyFinalizingRows(t *testing.T) {
	db := setupPlatformDefaultsBackfillDB(t)
	seedPlatformModels(t, db)
	require.NoError(t, db.Exec(`
INSERT INTO knowledge_bases (id, tenant_id, name, embedding_model_id, summary_model_id)
VALUES ('kb-wiki', 10000, 'wiki', '', '');
INSERT INTO knowledges (id, tenant_id, knowledge_base_id, embedding_model_id, parse_status, summary_status, pending_subtasks_count, error_message)
VALUES
	('knowledge-wiki', 10000, 'kb-wiki', '', 'finalizing', 'completed', 1, 'old wiki error'),
	('knowledge-summary', 10000, 'kb-wiki', '', 'finalizing', 'completed', 1, 'still running');
INSERT INTO task_pending_ops (tenant_id, task_type, scope, scope_id, op, dedup_key, payload)
VALUES (10000, 'wiki:ingest', 'knowledge_base', 'kb-wiki', 'ingest', 'knowledge-wiki', '{}');
`).Error)

	require.NoError(t, backfillPlatformRuntimeDefaults(db))

	var wikiStatus, wikiError string
	var wikiPending int
	var wikiProcessedAt any
	require.NoError(t, db.Raw(`
SELECT parse_status, pending_subtasks_count, COALESCE(error_message, ''), processed_at
FROM knowledges WHERE id = 'knowledge-wiki'
`).Row().Scan(&wikiStatus, &wikiPending, &wikiError, &wikiProcessedAt))
	assert.Equal(t, "completed", wikiStatus)
	assert.Equal(t, 0, wikiPending)
	assert.Equal(t, "", wikiError)
	assert.NotNil(t, wikiProcessedAt)

	var summaryStatus string
	var summaryPending int
	require.NoError(t, db.Raw(`
SELECT parse_status, pending_subtasks_count FROM knowledges WHERE id = 'knowledge-summary'
`).Row().Scan(&summaryStatus, &summaryPending))
	assert.Equal(t, "finalizing", summaryStatus)
	assert.Equal(t, 1, summaryPending)
}

func TestBackfillPlatformRuntimeDefaultsCompletesLegacyWikiOnlyRowsWithoutModels(t *testing.T) {
	db := setupPlatformDefaultsBackfillDB(t)
	require.NoError(t, db.Exec(`
INSERT INTO knowledges (id, tenant_id, knowledge_base_id, parse_status, summary_status, pending_subtasks_count, error_message)
VALUES ('knowledge-wiki-no-models', 10000, 'kb-wiki', 'finalizing', 'completed', 1, 'old wiki error');
INSERT INTO task_dead_letters (tenant_id, task_type, scope, scope_id, related_id, payload, last_error, fail_count)
VALUES (10000, 'wiki:ingest', 'knowledge_base', 'kb-wiki', 'knowledge-wiki-no-models', '{}', '429', 5);
`).Error)

	require.NoError(t, backfillPlatformRuntimeDefaults(db))

	var status, errMsg string
	var pending int
	require.NoError(t, db.Raw(`
SELECT parse_status, pending_subtasks_count, COALESCE(error_message, '')
FROM knowledges WHERE id = 'knowledge-wiki-no-models'
`).Row().Scan(&status, &pending, &errMsg))
	assert.Equal(t, "completed", status)
	assert.Equal(t, 0, pending)
	assert.Equal(t, "", errMsg)
}
