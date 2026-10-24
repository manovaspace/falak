-- +goose Up
-- The audit ledger pages by time/id, both globally and for a selected item.
CREATE INDEX stock_movements_created_id_idx ON stock_movements(created_at DESC, id DESC);
CREATE INDEX stock_movements_item_created_id_idx ON stock_movements(item_id, created_at DESC, id DESC);
-- Category selection in the item browser keeps the same stable SKU/id order.
CREATE INDEX items_category_sku_id_idx ON items(category_id, sku, id);

-- +goose Down
DROP INDEX items_category_sku_id_idx;
DROP INDEX stock_movements_item_created_id_idx;
DROP INDEX stock_movements_created_id_idx;
