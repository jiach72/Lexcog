UPDATE lex_plans
SET features = COALESCE(features, '{}'::jsonb) || '{"model_concurrent_requests":1,"model_queue_depth":3,"model_queue_priority":"low","batch_embedding_workers":1,"batch_embedding_chunks_per_minute":30}'::jsonb,
    updated_at = NOW()
WHERE code = 'lite';

UPDATE lex_plans
SET features = COALESCE(features, '{}'::jsonb) || '{"model_concurrent_requests":3,"model_queue_depth":20,"model_queue_priority":"normal","batch_embedding_workers":2,"batch_embedding_chunks_per_minute":120}'::jsonb,
    updated_at = NOW()
WHERE code = 'standard';

UPDATE lex_plans
SET features = COALESCE(features, '{}'::jsonb) || '{"model_concurrent_requests":8,"model_queue_depth":80,"model_queue_priority":"high","batch_embedding_workers":5,"batch_embedding_chunks_per_minute":500}'::jsonb,
    updated_at = NOW()
WHERE code = 'pro';

UPDATE lex_plans
SET features = COALESCE(features, '{}'::jsonb) || '{"model_concurrent_requests":16,"model_queue_depth":200,"model_queue_priority":"dedicated","batch_embedding_workers":8,"batch_embedding_chunks_per_minute":1000}'::jsonb,
    updated_at = NOW()
WHERE code = 'enterprise';
