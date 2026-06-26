WITH ranked_plan_orders AS (
    SELECT id,
           ROW_NUMBER() OVER (
               PARTITION BY tenant_id
               ORDER BY id DESC
           ) AS rn
    FROM lex_addon_orders
    WHERE status = 'pending'
      AND order_type IN ('plan_upgrade', 'enterprise_contact')
)
UPDATE lex_addon_orders AS orders
SET status = 'cancelled',
    cancelled_at = COALESCE(cancelled_at, NOW()),
    notes = TRIM(BOTH E'\n' FROM CONCAT_WS(E'\n', NULLIF(notes, ''), '[billing migration] superseded by newer pending plan order')),
    updated_at = NOW()
FROM ranked_plan_orders
WHERE orders.id = ranked_plan_orders.id
  AND ranked_plan_orders.rn > 1;

CREATE UNIQUE INDEX IF NOT EXISTS uq_lex_addon_orders_pending_plan_per_tenant
    ON lex_addon_orders (tenant_id)
    WHERE status = 'pending' AND order_type IN ('plan_upgrade', 'enterprise_contact');
