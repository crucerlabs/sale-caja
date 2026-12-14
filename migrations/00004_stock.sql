-- +goose Up
-- In pieces or grams, like the product's kind. NULL: the owner does not count it. Negative: sold more than counted.
ALTER TABLE products
    ADD COLUMN stock bigint,
    ADD COLUMN low_stock_at bigint CHECK (low_stock_at >= 0);

-- +goose Down
ALTER TABLE products DROP COLUMN low_stock_at, DROP COLUMN stock;
