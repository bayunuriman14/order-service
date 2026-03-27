CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    stock BIGINT NOT NULL CHECK (stock >= 0)
);

CREATE TABLE IF NOT EXISTS orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id UUID NOT NULL REFERENCES products (id),
    quantity BIGINT NOT NULL CHECK (quantity > 0),
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_orders_product_id ON orders (product_id);

CREATE TABLE IF NOT EXISTS transactions (
    id BIGSERIAL PRIMARY KEY,
    merchant_id UUID NOT NULL,
    amount_cents BIGINT NOT NULL,
    txn_date DATE NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_transactions_merchant_date ON transactions (merchant_id, txn_date);
CREATE INDEX IF NOT EXISTS idx_transactions_id ON transactions (id);

CREATE TABLE IF NOT EXISTS jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type TEXT NOT NULL,
    status TEXT NOT NULL,
    progress_percent INT NOT NULL DEFAULT 0 CHECK (progress_percent >= 0 AND progress_percent <= 100),
    total_rows BIGINT NOT NULL DEFAULT 0,
    processed_rows BIGINT NOT NULL DEFAULT 0,
    csv_path TEXT,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS settlements (
    merchant_id UUID NOT NULL,
    settlement_date DATE NOT NULL,
    total_cents BIGINT NOT NULL DEFAULT 0,
    job_id UUID REFERENCES jobs (id) ON DELETE SET NULL,
    PRIMARY KEY (merchant_id, settlement_date)
);

CREATE INDEX IF NOT EXISTS idx_settlements_job_id ON settlements (job_id);

INSERT INTO products (id, name, stock)
VALUES (
        '11111111-1111-1111-1111-111111111111'::uuid,
        'Demo limited stock',
        100
    )
ON CONFLICT (id) DO NOTHING;

INSERT INTO transactions (merchant_id, amount_cents, txn_date)
SELECT
    CASE WHEN gs % 3 = 0 THEN 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa'::uuid
        WHEN gs % 3 = 1 THEN 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb'::uuid
        ELSE 'cccccccc-cccc-cccc-cccc-cccccccccccc'::uuid
    END,
    (gs * 13) % 100000,
    (CURRENT_DATE - ((gs % 120) || ' days')::interval)::date
FROM generate_series(1, 5000) AS gs;
