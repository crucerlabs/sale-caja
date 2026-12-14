-- +goose Up
-- unit: price_cents per piece. weight: price_cents per kilo.
ALTER TABLE products ADD COLUMN kind text NOT NULL DEFAULT 'unit' CHECK (kind IN ('unit', 'weight'));

-- +goose Down
ALTER TABLE products DROP COLUMN kind;
