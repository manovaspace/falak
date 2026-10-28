-- +goose Up
-- History filters by operator, location and operation type while paging by
-- time, so each dimension gets a (dimension, created_at DESC, id DESC) index.
CREATE INDEX stock_movements_operator_created_idx ON stock_movements(operator_id, created_at DESC, id DESC);
CREATE INDEX stock_movements_location_created_idx ON stock_movements(location_id, created_at DESC, id DESC);
CREATE INDEX stock_movements_type_created_idx ON stock_movements(movement_type, created_at DESC, id DESC);

-- +goose Down
DROP INDEX stock_movements_type_created_idx;
DROP INDEX stock_movements_location_created_idx;
DROP INDEX stock_movements_operator_created_idx;
