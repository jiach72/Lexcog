UPDATE lex_addon_orders
SET status = 'cancelled',
    cancelled_at = COALESCE(cancelled_at, CURRENT_TIMESTAMP),
    notes = TRIM(CASE
        WHEN notes = '' THEN '[billing migration] superseded by newer pending plan order'
        ELSE notes || char(10) || '[billing migration] superseded by newer pending plan order'
    END),
    updated_at = CURRENT_TIMESTAMP
WHERE status = 'pending'
  AND order_type IN ('plan_upgrade', 'enterprise_contact')
  AND id NOT IN (
      SELECT MAX(id)
      FROM lex_addon_orders
      WHERE status = 'pending'
        AND order_type IN ('plan_upgrade', 'enterprise_contact')
      GROUP BY tenant_id
  );

CREATE UNIQUE INDEX IF NOT EXISTS uq_lex_addon_orders_pending_plan_per_tenant
    ON lex_addon_orders (tenant_id)
    WHERE status = 'pending' AND order_type IN ('plan_upgrade', 'enterprise_contact');
