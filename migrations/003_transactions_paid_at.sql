ALTER TABLE transactions
ADD COLUMN IF NOT EXISTS paid_at TIMESTAMPTZ;

UPDATE transactions
SET
    paid_at = (txn_date::timestamp AT TIME ZONE 'UTC')
WHERE
    paid_at IS NULL;

ALTER TABLE transactions
ALTER COLUMN paid_at
SET NOT NULL;

CREATE INDEX IF NOT EXISTS idx_transactions_merchant_paid_at ON transactions (merchant_id, paid_at);
