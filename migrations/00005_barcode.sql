-- +goose Up
-- What a scanner types: digits only. One active product per code in each store.
ALTER TABLE products ADD COLUMN barcode text CHECK (barcode ~ '^[0-9]{8,14}$');
CREATE UNIQUE INDEX products_barcode ON products (install_id, barcode) WHERE active AND barcode IS NOT NULL;

-- +goose Down
DROP INDEX products_barcode;
ALTER TABLE products DROP COLUMN barcode;
