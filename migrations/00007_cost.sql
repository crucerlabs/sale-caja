-- +goose Up
-- What the owner pays for it, per piece or per kilo like the price. NULL: not given, so it counts in no profit.
ALTER TABLE products ADD COLUMN cost_cents bigint CHECK (cost_cents > 0);

-- +goose Down
ALTER TABLE products DROP COLUMN cost_cents;
