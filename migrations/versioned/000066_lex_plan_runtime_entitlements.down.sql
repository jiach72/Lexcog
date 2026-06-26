UPDATE lex_plans
SET features = features
    - 'model_concurrent_requests'
    - 'model_queue_depth'
    - 'model_queue_priority'
    - 'batch_embedding_workers'
    - 'batch_embedding_chunks_per_minute',
    updated_at = NOW()
WHERE code IN ('lite', 'standard', 'pro', 'enterprise');
