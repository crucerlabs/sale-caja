-- +goose Up
CREATE TABLE products (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    install_id uuid NOT NULL,
    name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 40),
    price_cents bigint NOT NULL CHECK (price_cents > 0),
    favorite boolean NOT NULL DEFAULT false,
    active boolean NOT NULL DEFAULT true
);
CREATE INDEX products_install ON products (install_id) WHERE active;

CREATE TABLE sales (
    id uuid PRIMARY KEY,
    install_id uuid NOT NULL,
    -- A copy of what was sold: editing the catalog never changes past sales.
    lines jsonb NOT NULL,
    total_cents bigint NOT NULL CHECK (total_cents > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    payment_id uuid UNIQUE,
    paid_at timestamptz,
    CHECK ((payment_id IS NULL) = (paid_at IS NULL))
);

-- +goose Down
DROP TABLE sales;
DROP TABLE products;
