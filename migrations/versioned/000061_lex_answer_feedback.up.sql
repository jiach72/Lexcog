CREATE TABLE IF NOT EXISTS lex_answer_feedback (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    session_id VARCHAR(36) NOT NULL,
    user_message_id VARCHAR(36) NOT NULL DEFAULT '',
    assistant_message_id VARCHAR(36) NOT NULL,
    user_id VARCHAR(36) NOT NULL DEFAULT '',
    rating VARCHAR(16) NOT NULL,
    reason VARCHAR(64) NOT NULL DEFAULT '',
    comment TEXT NOT NULL DEFAULT '',
    is_fallback BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (assistant_message_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_lex_answer_feedback_tenant_created ON lex_answer_feedback (tenant_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_lex_answer_feedback_session ON lex_answer_feedback (session_id);
CREATE INDEX IF NOT EXISTS idx_lex_answer_feedback_user ON lex_answer_feedback (user_id);
CREATE INDEX IF NOT EXISTS idx_lex_answer_feedback_rating ON lex_answer_feedback (rating);
CREATE INDEX IF NOT EXISTS idx_lex_answer_feedback_fallback ON lex_answer_feedback (is_fallback);
