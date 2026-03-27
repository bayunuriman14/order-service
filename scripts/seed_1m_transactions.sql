INSERT INTO transactions (merchant_id, amount_cents, txn_date, paid_at)
SELECT
    CASE WHEN gs % 5 = 0 THEN 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa'::uuid
        WHEN gs % 5 = 1 THEN 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb'::uuid
        WHEN gs % 5 = 2 THEN 'cccccccc-cccc-cccc-cccc-cccccccccccc'::uuid
        WHEN gs % 5 = 3 THEN 'dddddddd-dddd-dddd-dddd-dddddddddddd'::uuid
    ELSE 'eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee'::uuid
    END,
    (gs * 17) % 500000,
    (CURRENT_DATE - ((gs % 400) || ' days')::interval)::date,
    ((CURRENT_DATE - ((gs % 400) || ' days')::interval)::date::timestamp AT TIME ZONE 'UTC')
FROM generate_series(1, 1000000) AS gs;
