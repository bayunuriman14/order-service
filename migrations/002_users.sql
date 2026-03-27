CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_users_email_lower ON users (LOWER(email));

INSERT INTO users (id, email, password_hash, name)
VALUES (
        'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa'::uuid,
        'demo@taskflow.local',
        '$2a$10$fpBVo9Zl.DWgDDf33pj3Qu/gTwTCQuTEVL2sOTLbBw1lBNIPieryq',
        'Demo User'
    )
ON CONFLICT (email) DO NOTHING;
