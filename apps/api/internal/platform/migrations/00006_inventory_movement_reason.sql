-- +goose Up
ALTER TABLE stock_movements ADD COLUMN reason_code VARCHAR(100);

-- +goose Down
ALTER TABLE stock_movements DROP COLUMN reason_code;
