DROP INDEX IF EXISTS idx_lex_tenant_quota_addons_order;
DROP INDEX IF EXISTS idx_lex_tenant_quota_addons_active;
DROP INDEX IF EXISTS idx_lex_addon_orders_product;
DROP INDEX IF EXISTS idx_lex_addon_orders_tenant_status;
DROP INDEX IF EXISTS idx_lex_addon_products_active_sort;

DROP TABLE IF EXISTS lex_tenant_quota_addons;
DROP TABLE IF EXISTS lex_addon_orders;
DROP TABLE IF EXISTS lex_addon_products;
