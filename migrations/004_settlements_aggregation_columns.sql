ALTER TABLE settlements
ADD COLUMN IF NOT EXISTS gross_cents BIGINT NOT NULL DEFAULT 0;

ALTER TABLE settlements
ADD COLUMN IF NOT EXISTS fee_cents BIGINT NOT NULL DEFAULT 0;

ALTER TABLE settlements
ADD COLUMN IF NOT EXISTS net_cents BIGINT NOT NULL DEFAULT 0;

ALTER TABLE settlements
ADD COLUMN IF NOT EXISTS txn_count BIGINT NOT NULL DEFAULT 0;

DO $$
BEGIN
    IF EXISTS (
        SELECT
            1
        FROM
            information_schema.columns
        WHERE
            table_schema = 'public'
            AND table_name = 'settlements'
            AND column_name = 'total_cents'
    ) THEN
        UPDATE settlements
        SET
            gross_cents = total_cents
        WHERE
            gross_cents = 0
            AND total_cents IS NOT NULL;
    END IF;
END
$$;

ALTER TABLE settlements DROP COLUMN IF EXISTS total_cents;
