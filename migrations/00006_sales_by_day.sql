-- +goose Up
-- The owner's day report reads one store's payments between two times.
CREATE INDEX sales_paid ON sales (install_id, paid_at) WHERE paid_at IS NOT NULL;

-- +goose Down
DROP INDEX sales_paid;
