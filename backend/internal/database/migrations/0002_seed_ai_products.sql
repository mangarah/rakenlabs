-- One chat product is enough for the MVP; `provider` is the model name sent to
-- the configured OpenAI-compatible upstream (see AI_BASE_URL).
INSERT INTO ai_products (name, provider, unit, price_per_unit, is_active)
VALUES
    ('GPT-4o mini', 'gpt-4o-mini', 'per_1k_token', 15, true),
    ('Llama 3.1 8B', 'llama-3.1-8b', 'per_1k_token', 5, false)
ON CONFLICT (name) DO NOTHING;
