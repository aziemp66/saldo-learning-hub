CREATE EXTENSION IF NOT EXISTS pgcrypto; -- harmless; the app supplies all ids

-- accounting_db (SEPARATE physical database from identity_db).
-- No FK to users: user_id is a plain INTERNAL v7 reference, verified over gRPC.
CREATE TABLE accounts (
    id         UUID PRIMARY KEY,              -- internal v7; app-generated
    public_id  UUID NOT NULL UNIQUE,          -- external v4; the ONLY id in APIs
    user_id    UUID NOT NULL,                 -- identity user INTERNAL v7; gRPC-verified, NOT a FK
    currency   TEXT NOT NULL,
    status     TEXT NOT NULL DEFAULT 'active', -- active | frozen | closed
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_accounts_public_id ON accounts(public_id);
CREATE INDEX idx_accounts_user_id   ON accounts(user_id);

-- API-exposed (dual id). A single entry cannot mix currencies.
CREATE TABLE journal_entries (
    id              UUID PRIMARY KEY,         -- internal v7; app-generated
    public_id       UUID NOT NULL UNIQUE,     -- external v4; the ONLY id in APIs
    reference       TEXT NOT NULL,
    currency        TEXT NOT NULL,
    idempotency_key TEXT UNIQUE,              -- dedupe money-movement retries
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_journal_entries_public_id ON journal_entries(public_id);

-- Internal-only (v7 PK only, never exposed): no public_id.
CREATE TABLE postings (
    id          UUID PRIMARY KEY,             -- internal v7 only
    entry_id    UUID NOT NULL REFERENCES journal_entries(id) ON DELETE CASCADE,
    account_id  UUID NOT NULL REFERENCES accounts(id),
    amount      BIGINT NOT NULL,              -- minor units; debit negative, credit positive
    currency    TEXT   NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- balance = SUM(amount) per account; index supports that aggregate read
CREATE INDEX idx_postings_account_id ON postings(account_id);
CREATE INDEX idx_postings_entry_id   ON postings(entry_id);
