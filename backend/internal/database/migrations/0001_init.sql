-- Schema from PRD section 6. Money is stored as whole rupiah (BIGINT) to keep
-- arithmetic exact; wallet.balance is a cache recomputed from wallet_ledger.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    name          TEXT NOT NULL,
    role          TEXT NOT NULL DEFAULT 'user' CHECK (role IN ('user', 'admin')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE wallets (
    id       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id  UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    balance  BIGINT NOT NULL DEFAULT 0 CHECK (balance >= 0),
    currency TEXT NOT NULL DEFAULT 'IDR'
);

-- Append-only source of truth. (wallet_id, type, reference_id) is unique so a
-- retried webhook / worker tick can never move the same money twice.
CREATE TABLE wallet_ledger (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wallet_id    UUID NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    amount       BIGINT NOT NULL CHECK (amount <> 0),
    type         TEXT NOT NULL CHECK (type IN ('topup', 'container_billing', 'ai_usage', 'refund')),
    reference_id TEXT NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (wallet_id, type, reference_id)
);
CREATE INDEX wallet_ledger_wallet_created_idx ON wallet_ledger (wallet_id, created_at DESC);

CREATE TABLE payments (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider     TEXT NOT NULL CHECK (provider IN ('midtrans', 'xendit')),
    provider_ref TEXT,
    amount       BIGINT NOT NULL CHECK (amount > 0),
    status       TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'paid', 'failed', 'expired')),
    raw_payload  JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (provider, provider_ref)
);
CREATE INDEX payments_user_created_idx ON payments (user_id, created_at DESC);

CREATE TABLE containers (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name         TEXT NOT NULL,
    image        TEXT NOT NULL,
    status       TEXT NOT NULL DEFAULT 'stopped' CHECK (status IN ('running', 'stopped', 'error')),
    cpu_limit    NUMERIC(4, 2) NOT NULL CHECK (cpu_limit > 0),
    mem_limit_mb INTEGER NOT NULL CHECK (mem_limit_mb > 0),
    subdomain    TEXT NOT NULL UNIQUE,
    hourly_cost  BIGINT NOT NULL CHECK (hourly_cost > 0),
    started_at   TIMESTAMPTZ,
    stopped_at   TIMESTAMPTZ,
    UNIQUE (user_id, name)
);
CREATE INDEX containers_status_idx ON containers (status);

CREATE TABLE ai_products (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            TEXT NOT NULL UNIQUE,
    provider        TEXT NOT NULL,
    unit            TEXT NOT NULL CHECK (unit IN ('per_1k_token', 'per_image')),
    price_per_unit  BIGINT NOT NULL CHECK (price_per_unit > 0),
    is_active       BOOLEAN NOT NULL DEFAULT true
);

CREATE TABLE ai_usage (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    ai_product_id UUID NOT NULL REFERENCES ai_products(id),
    units_used    BIGINT NOT NULL CHECK (units_used >= 0),
    cost          BIGINT NOT NULL CHECK (cost >= 0),
    request_id    TEXT NOT NULL UNIQUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX ai_usage_user_created_idx ON ai_usage (user_id, created_at DESC);
