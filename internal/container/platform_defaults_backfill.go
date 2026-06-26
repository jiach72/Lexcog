package container

import (
	"context"
	"fmt"

	"github.com/Tencent/WeKnora/internal/application/service/modelselect"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"gorm.io/gorm"
)

// backfillPlatformRuntimeDefaults normalizes legacy SaaS rows that were
// created before platform-managed model defaults were enforced. It only fills
// empty fields and never overwrites explicit historical bindings.
func backfillPlatformRuntimeDefaults(db *gorm.DB) error {
	if db == nil {
		return nil
	}

	var models []*types.Model
	if err := db.
		Where("status = ?", types.ModelStatusActive).
		Where("tenant_id = ? OR is_builtin = ?", types.DefaultBuiltinModelTenantID, true).
		Find(&models).Error; err != nil {
		return fmt.Errorf("list active models: %w", err)
	}

	embeddingModelID := modelselect.PreferredPlatformModelID(models, types.ModelTypeEmbedding)
	summaryModelID := modelselect.PreferredPlatformModelID(models, types.ModelTypeKnowledgeQA)
	if embeddingModelID == "" && summaryModelID == "" {
		logger.Warnf(context.Background(), "Platform runtime defaults backfill skipped: no active embedding or summary model")
		if repaired, err := completeLegacyWikiOnlyFinalizingRows(db); err != nil {
			return err
		} else if repaired > 0 {
			logger.Infof(context.Background(),
				"Completed legacy wiki-only finalizing knowledges: rows=%d", repaired)
		}
		return nil
	}

	var kbEmbeddingRows int64
	if embeddingModelID != "" {
		result := db.Model(&types.KnowledgeBase{}).
			Where("embedding_model_id IS NULL OR TRIM(embedding_model_id) = ''").
			Update("embedding_model_id", embeddingModelID)
		if result.Error != nil {
			return fmt.Errorf("backfill knowledge base embedding model: %w", result.Error)
		}
		kbEmbeddingRows = result.RowsAffected
	}

	var kbSummaryRows int64
	if summaryModelID != "" {
		result := db.Model(&types.KnowledgeBase{}).
			Where("summary_model_id IS NULL OR TRIM(summary_model_id) = ''").
			Update("summary_model_id", summaryModelID)
		if result.Error != nil {
			return fmt.Errorf("backfill knowledge base summary model: %w", result.Error)
		}
		kbSummaryRows = result.RowsAffected
	}

	var knowledgeEmbeddingRows int64
	if embeddingModelID != "" {
		existsKnowledgeBaseEmbedding := `
EXISTS (
	SELECT 1
	FROM knowledge_bases kb
	WHERE kb.id = knowledges.knowledge_base_id
	  AND kb.tenant_id = knowledges.tenant_id
	  AND kb.deleted_at IS NULL
	  AND COALESCE(TRIM(kb.embedding_model_id), '') <> ''
)`
		knowledgeBaseEmbeddingSubquery := `
SELECT kb.embedding_model_id
FROM knowledge_bases kb
WHERE kb.id = knowledges.knowledge_base_id
  AND kb.tenant_id = knowledges.tenant_id
  AND kb.deleted_at IS NULL
  AND COALESCE(TRIM(kb.embedding_model_id), '') <> ''
LIMIT 1`
		result := db.Model(&types.Knowledge{}).
			Where("embedding_model_id IS NULL OR TRIM(embedding_model_id) = ''").
			Where(existsKnowledgeBaseEmbedding).
			Update("embedding_model_id", gorm.Expr("("+knowledgeBaseEmbeddingSubquery+")"))
		if result.Error != nil {
			return fmt.Errorf("backfill knowledge embedding model: %w", result.Error)
		}
		knowledgeEmbeddingRows = result.RowsAffected
	}

	if kbEmbeddingRows > 0 || kbSummaryRows > 0 || knowledgeEmbeddingRows > 0 {
		logger.Infof(context.Background(),
			"Backfilled platform runtime defaults: kb_embedding=%d kb_summary=%d knowledge_embedding=%d embedding_model=%s summary_model=%s",
			kbEmbeddingRows, kbSummaryRows, knowledgeEmbeddingRows, embeddingModelID, summaryModelID)
	}
	if repaired, err := completeLegacyWikiOnlyFinalizingRows(db); err != nil {
		return err
	} else if repaired > 0 {
		logger.Infof(context.Background(),
			"Completed legacy wiki-only finalizing knowledges: rows=%d", repaired)
	}
	return nil
}

// completeLegacyWikiOnlyFinalizingRows repairs rows created while Wiki ingest
// was counted as a blocking post-process subtask. Wiki is now best-effort
// background work, so a document whose only remaining counter slot is a Wiki
// pending/dead-letter op should be available as completed.
func completeLegacyWikiOnlyFinalizingRows(db *gorm.DB) (int64, error) {
	if db == nil {
		return 0, nil
	}
	hasPendingOps := db.Migrator().HasTable(&types.TaskPendingOp{})
	hasDeadLetters := db.Migrator().HasTable(&types.TaskDeadLetter{})
	if !hasPendingOps && !hasDeadLetters {
		return 0, nil
	}

	var (
		hasWikiEvidence string
		args            []interface{}
	)
	if hasPendingOps {
		hasWikiEvidence = `
EXISTS (
	SELECT 1
	FROM task_pending_ops tpo
	WHERE tpo.task_type = ?
	  AND tpo.scope = ?
	  AND tpo.op = ?
	  AND tpo.dedup_key = knowledges.id
)`
		args = append(args, types.TypeWikiIngest, types.TaskScopeKnowledgeBase, "ingest")
	}
	if hasDeadLetters {
		deadLetterEvidence := `
EXISTS (
	SELECT 1
	FROM task_dead_letters tdl
	WHERE tdl.task_type = ?
	  AND tdl.scope = ?
	  AND tdl.related_id = knowledges.id
)`
		if hasWikiEvidence != "" {
			hasWikiEvidence = "(" + hasWikiEvidence + " OR " + deadLetterEvidence + ")"
		} else {
			hasWikiEvidence = deadLetterEvidence
		}
		args = append(args, types.TypeWikiIngest, types.TaskScopeKnowledgeBase)
	}
	result := db.Model(&types.Knowledge{}).
		Where("parse_status = ?", types.ParseStatusFinalizing).
		Where("pending_subtasks_count = ?", 1).
		Where("summary_status IN ?", []string{types.SummaryStatusCompleted, types.SummaryStatusNone}).
		Where(hasWikiEvidence, args...).
		Updates(map[string]interface{}{
			"parse_status":           types.ParseStatusCompleted,
			"pending_subtasks_count": 0,
			"error_message":          "",
			"processed_at":           gorm.Expr("COALESCE(processed_at, updated_at, CURRENT_TIMESTAMP)"),
		})
	if result.Error != nil {
		return 0, fmt.Errorf("complete legacy wiki-only finalizing rows: %w", result.Error)
	}
	return result.RowsAffected, nil
}
