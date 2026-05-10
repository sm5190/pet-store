CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS stores (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pets (
    id TEXT PRIMARY KEY DEFAULT gen_random_uuid()::text,
    store_id TEXT NOT NULL REFERENCES stores(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    species TEXT NOT NULL CHECK (species IN ('CAT', 'DOG', 'FROG')),
    age INT NOT NULL CHECK (age >= 0),
    picture_url TEXT NOT NULL,
    description TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    purchased_at TIMESTAMPTZ NULL,
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_pets_store_available
ON pets (store_id, created_at)
WHERE purchased_at IS NULL AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_pets_store_purchased_at
ON pets (store_id, purchased_at)
WHERE purchased_at IS NOT NULL;

INSERT INTO stores (id, name)
VALUES
    ('store_1', 'Pet Store One'),
    ('store_2', 'Pet Store Two')
ON CONFLICT (id) DO NOTHING;