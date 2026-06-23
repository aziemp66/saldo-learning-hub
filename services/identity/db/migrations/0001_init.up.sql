CREATE EXTENSION IF NOT EXISTS pgcrypto; -- harmless; the app supplies all ids

-- identity_db. API-exposed (dual id): internal v7 PK + external v4 public_id.
CREATE TABLE users (
    id         UUID PRIMARY KEY,              -- internal v7 (pkg/id.NewInternal); app-generated
    public_id  UUID NOT NULL UNIQUE,          -- external v4 (pkg/id.NewPublic); the ONLY id in APIs
    email      TEXT NOT NULL UNIQUE,
    full_name  TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_users_public_id ON users(public_id);
