CREATE TABLE IF NOT EXISTS merchant_stores (
    merchant_username TEXT NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    store_id TEXT NOT NULL REFERENCES stores(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (merchant_username, store_id)
);

CREATE INDEX IF NOT EXISTS idx_merchant_stores_store_id
ON merchant_stores (store_id);