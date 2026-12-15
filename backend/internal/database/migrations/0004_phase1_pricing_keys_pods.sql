-- Phase 1 backend additions: per-model pricing, API key budgets, usage detail,
-- and pod runtime options.

ALTER TABLE ai_products
    ADD COLUMN input_price_per_million  BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN output_price_per_million BIGINT NOT NULL DEFAULT 0;
UPDATE ai_products
SET input_price_per_million  = price_per_unit * 1000,
    output_price_per_million = price_per_unit * 1000
WHERE input_price_per_million = 0;

ALTER TABLE api_keys ADD COLUMN budget BIGINT NOT NULL DEFAULT 0;

ALTER TABLE ai_usage
    ADD COLUMN api_key_id    UUID REFERENCES api_keys(id) ON DELETE SET NULL,
    ADD COLUMN input_tokens  BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN output_tokens BIGINT NOT NULL DEFAULT 0;
CREATE INDEX ai_usage_key_idx ON ai_usage (api_key_id, created_at DESC);

ALTER TABLE containers
    ADD COLUMN env  JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN port INTEGER NOT NULL DEFAULT 80;
