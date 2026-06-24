CREATE EXTENSION IF NOT EXISTS pgcrypto; -- harmless; the app supplies all ids

-- exchange_db (SEPARATE physical database). Exchange owns ONLY the FX rate
-- store and the private fee policy. It never holds wallets or postings; the
-- atomic ledger write is delegated to accounting.PostConversion over gRPC.
CREATE TABLE fx_rates (
    id            UUID PRIMARY KEY,               -- internal v7; app-generated
    base          TEXT NOT NULL,                  -- source currency code
    quote         TEXT NOT NULL,                  -- destination currency code
    rate          DOUBLE PRECISION NOT NULL,      -- 1 base = `rate` quote
    effective_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- latest rate per pair is "highest effective_at for (base, quote)".
CREATE INDEX idx_fx_rates_pair_effective ON fx_rates(base, quote, effective_at DESC);
