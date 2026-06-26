DROP INDEX IF EXISTS idx_lex_addon_orders_rejected_by;
DROP INDEX IF EXISTS idx_lex_addon_orders_refunded_by;
DROP INDEX IF EXISTS idx_lex_addon_orders_target_plan;
DROP INDEX IF EXISTS idx_lex_addon_orders_type_status;

ALTER TABLE lex_addon_orders DROP CONSTRAINT IF EXISTS chk_lex_addon_orders_amounts;
ALTER TABLE lex_addon_orders DROP CONSTRAINT IF EXISTS chk_lex_addon_orders_quantity;
ALTER TABLE lex_addon_orders DROP CONSTRAINT IF EXISTS chk_lex_addon_orders_status;
ALTER TABLE lex_addon_orders DROP CONSTRAINT IF EXISTS chk_lex_addon_orders_order_type;

ALTER TABLE lex_addon_orders
    DROP COLUMN IF EXISTS refunded_by_user_id,
    DROP COLUMN IF EXISTS refunded_at,
    DROP COLUMN IF EXISTS refund_reason,
    DROP COLUMN IF EXISTS refund_amount_cents,
    DROP COLUMN IF EXISTS rejection_reason,
    DROP COLUMN IF EXISTS rejected_by_user_id,
    DROP COLUMN IF EXISTS rejected_at,
    DROP COLUMN IF EXISTS target_plan_code,
    DROP COLUMN IF EXISTS current_plan_code,
    DROP COLUMN IF EXISTS order_type;
