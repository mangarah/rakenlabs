-- Permintaan layanan katalog (VPS, Database, Domain, ...) per pengguna.
-- Hanya mencatat; belum ada provisioning atau penagihan dari saldo.
CREATE TABLE service_resources (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind       TEXT NOT NULL,
    status     TEXT NOT NULL DEFAULT 'aktif',
    fields     JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX service_resources_user_kind_idx ON service_resources (user_id, kind, created_at DESC);
