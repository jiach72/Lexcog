CREATE TABLE IF NOT EXISTS lex_answer_feedback (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    session_id TEXT NOT NULL,
    user_message_id TEXT NOT NULL DEFAULT '',
    assistant_message_id TEXT NOT NULL,
    user_id TEXT NOT NULL DEFAULT '',
    rating TEXT NOT NULL,
    reason TEXT NOT NULL DEFAULT '',
    comment TEXT NOT NULL DEFAULT '',
    is_fallback INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (assistant_message_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_lex_answer_feedback_tenant_created ON lex_answer_feedback (tenant_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_lex_answer_feedback_session ON lex_answer_feedback (session_id);
CREATE INDEX IF NOT EXISTS idx_lex_answer_feedback_user ON lex_answer_feedback (user_id);
CREATE INDEX IF NOT EXISTS idx_lex_answer_feedback_rating ON lex_answer_feedback (rating);
CREATE INDEX IF NOT EXISTS idx_lex_answer_feedback_fallback ON lex_answer_feedback (is_fallback);
