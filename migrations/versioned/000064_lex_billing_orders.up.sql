ALTER TABLE lex_addon_orders
    ADD COLUMN IF NOT EXISTS order_type VARCHAR(32) NOT NULL DEFAULT 'addon',
    ADD COLUMN IF NOT EXISTS current_plan_code VARCHAR(32) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS target_plan_code VARCHAR(32) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS rejected_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS rejected_by_user_id VARCHAR(36) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS rejection_reason TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS refund_amount_cents BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS refund_reason TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS refunded_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS refunded_by_user_id VARCHAR(36) NOT NULL DEFAULT '';

UPDATE lex_addon_orders
SET order_type = 'addon'
WHERE order_type = '';

CREATE INDEX IF NOT EXISTS idx_lex_addon_orders_type_status ON lex_addon_orders (order_type, status, id DESC);
CREATE INDEX IF NOT EXISTS idx_lex_addon_orders_target_plan ON lex_addon_orders (target_plan_code);
CREATE INDEX IF NOT EXISTS idx_lex_addon_orders_refunded_by ON lex_addon_orders (refunded_by_user_id);
CREATE INDEX IF NOT EXISTS idx_lex_addon_orders_rejected_by ON lex_addon_orders (rejected_by_user_id);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_lex_addon_orders_order_type'
    ) THEN
        ALTER TABLE lex_addon_orders
            ADD CONSTRAINT chk_lex_addon_orders_order_type
            CHECK (order_type IN ('addon', 'plan_upgrade', 'enterprise_contact'));
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_lex_addon_orders_status'
    ) THEN
        ALTER TABLE lex_addon_orders
            ADD CONSTRAINT chk_lex_addon_orders_status
            CHECK (status IN ('pending', 'confirmed', 'rejected', 'cancelled', 'refunded'));
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_lex_addon_orders_quantity'
    ) THEN
        ALTER TABLE lex_addon_orders
            ADD CONSTRAINT chk_lex_addon_orders_quantity
            CHECK (quantity > 0 AND quantity <= 100);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_lex_addon_orders_amounts'
    ) THEN
        ALTER TABLE lex_addon_orders
            ADD CONSTRAINT chk_lex_addon_orders_amounts
            CHECK (amount_cents >= 0 AND refund_amount_cents >= 0 AND refund_amount_cents <= amount_cents);
    END IF;
END $$;
