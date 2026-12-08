-- Personal Binance Pay uses an order reference and permanent receipt replay guards.

-- Deliberately no cascading FK: deleting an order must never make its payment
-- reference or receipt available for a new order, including late transfers.
CREATE TABLE IF NOT EXISTS binance_uid_payment_allocations (
    receiver_id TEXT NOT NULL,
    reference TEXT NOT NULL,
    amount_cents BIGINT NOT NULL CHECK (amount_cents > 0),
    starts_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    order_id BIGINT NOT NULL UNIQUE,
    user_id BIGINT NOT NULL,
    client_ip TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_checked_at TIMESTAMPTZ,
    PRIMARY KEY (receiver_id, reference)
);
CREATE TABLE IF NOT EXISTS binance_payment_receipts (
    receiver_id TEXT NOT NULL,
    transaction_id TEXT NOT NULL,
    order_id BIGINT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (receiver_id, transaction_id)
);

CREATE INDEX IF NOT EXISTS idx_binance_uid_allocations_match ON binance_uid_payment_allocations(receiver_id,amount_cents,starts_at,expires_at);

CREATE INDEX IF NOT EXISTS idx_binance_uid_allocations_user_created ON binance_uid_payment_allocations(user_id,created_at);
CREATE INDEX IF NOT EXISTS idx_binance_uid_allocations_ip_created ON binance_uid_payment_allocations(client_ip,created_at);

-- A preview may already contain the fork's differently shaped allocation table.
-- Copy its reference reservations without altering or dropping either history.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'binance_payment_allocations' AND column_name = 'reference') THEN
        INSERT INTO binance_uid_payment_allocations(receiver_id, reference, amount_cents, starts_at, expires_at, order_id, user_id, client_ip, created_at, last_checked_at)
        SELECT receiver_id, reference, amount_cents, starts_at, expires_at, order_id, user_id, client_ip, created_at, last_checked_at FROM binance_payment_allocations
        ON CONFLICT DO NOTHING;
    END IF;
END $$;
