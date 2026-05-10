CREATE EXTENSION IF NOT EXISTS pgcrypto;

ALTER TABLE pets
ALTER COLUMN id SET DEFAULT gen_random_uuid()::text;