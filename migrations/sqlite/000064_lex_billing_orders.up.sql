ALTER TABLE lex_addon_orders ADD COLUMN order_type TEXT NOT NULL DEFAULT 'addon';
ALTER TABLE lex_addon_orders ADD COLUMN current_plan_code TEXT NOT NULL DEFAULT '';
ALTER TABLE lex_addon_orders ADD COLUMN target_plan_code TEXT NOT NULL DEFAULT '';
ALTER TABLE lex_addon_orders ADD COLUMN rejected_at DATETIME;
ALTER TABLE lex_addon_orders ADD COLUMN rejected_by_user_id TEXT NOT NULL DEFAULT '';
ALTER TABLE lex_addon_orders ADD COLUMN rejection_reason TEXT NOT NULL DEFAULT '';
ALTER TABLE lex_addon_orders ADD COLUMN refund_amount_cents INTEGER NOT NULL DEFAULT 0;
ALTER TABLE lex_addon_orders ADD COLUMN refund_reason TEXT NOT NULL DEFAULT '';
ALTER TABLE lex_addon_orders ADD COLUMN refunded_at DATETIME;
ALTER TABLE lex_addon_orders ADD COLUMN refunded_by_user_id TEXT NOT NULL DEFAULT '';

UPDATE lex_addon_orders
SET order_type = 'addon'
WHERE order_type = '';

CREATE INDEX IF NOT EXISTS idx_lex_addon_orders_type_status ON lex_addon_orders (order_type, status, id DESC);
CREATE INDEX IF NOT EXISTS idx_lex_addon_orders_target_plan ON lex_addon_orders (target_plan_code);
CREATE INDEX IF NOT EXISTS idx_lex_addon_orders_refunded_by ON lex_addon_orders (refunded_by_user_id);
CREATE INDEX IF NOT EXISTS idx_lex_addon_orders_rejected_by ON lex_addon_orders (rejected_by_user_id);
