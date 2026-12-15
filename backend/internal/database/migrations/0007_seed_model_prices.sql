-- Daftar model AI + harga (draf, mengikuti harga acuan yang dibaca 15 Des 2026).
-- Harga acuan dalam USD per 1 juta token; di sini dikonversi ke rupiah utuh dengan
-- kurs di bawah. UBAH kurs sebelum produksi. Harga cache tidak disimpan (tidak ada kolomnya).
-- Semua model dibuat NONAKTIF: aktifkan hanya yang benar-benar dilayani upstream
-- (AI_BASE_URL), mis. UPDATE ai_products SET is_active = true WHERE provider = 'gpt-4.1-mini';
-- Dilewati: model embedding, varian jam malam, dan varian yang duplikat.
WITH rate(idr_per_usd) AS (VALUES (16000)),
src(name, provider, unit, in_usd, out_usd) AS (
  VALUES
    ('claude-haiku-4-5', 'claude-haiku-4-5', 'per_1k_token', 1.0, 5.0),
    ('claude-haiku-5-5', 'claude-haiku-5-5', 'per_1k_token', 0.1, 0.5),
    ('claude-sonnet-5', 'claude-sonnet-5', 'per_1k_token', 2, 10),
    ('claude-sonnet-5-5', 'claude-sonnet-5-5', 'per_1k_token', 2, 10),
    ('deepseek-flash', 'deepseek-flash', 'per_1k_token', 0.15, 0.6),
    ('deepseek-v4-flash', 'deepseek-v4-flash', 'per_1k_token', 0.15, 0.6),
    ('deepseek-v4-pro', 'deepseek-v4-pro', 'per_1k_token', 1.32, 3.96),
    ('deepseek-v4.1-flash-1017', 'deepseek-v4.1-flash-1017', 'per_1k_token', 0.15, 0.6),
    ('deepseek-v4.1-flash:fast', 'deepseek-v4.1-flash:fast', 'per_1k_token', 0.3, 1.2),
    ('gemini/gemini-3-flash-preview', 'gemini/gemini-3-flash-preview', 'per_1k_token', 0.5, 3),
    ('gemini/gemini-3.1-flash-lite', 'gemini/gemini-3.1-flash-lite', 'per_1k_token', 0.25, 1.5),
    ('gemini/gemini-3.1-pro-preview', 'gemini/gemini-3.1-pro-preview', 'per_1k_token', 2, 12),
    ('gemini/gemini-3.5-flash', 'gemini/gemini-3.5-flash', 'per_1k_token', 1.5, 9),
    ('gemini/gemini-3.5-flash-lite', 'gemini/gemini-3.5-flash-lite', 'per_1k_token', 0.3, 2.5),
    ('gemini/gemini-3.7-flash', 'gemini/gemini-3.7-flash', 'per_1k_token', 0.75, 3.75),
    ('gemini/gemini-3.8-flash', 'gemini/gemini-3.8-flash', 'per_1k_token', 0.75, 3.75),
    ('glm-5.2', 'glm-5.2', 'per_1k_token', 1.05, 3.3),
    ('glm-5.3', 'glm-5.3', 'per_1k_token', 1.4, 4.4),
    ('glm-5.3-flash', 'glm-5.3-flash', 'per_1k_token', 0.015, 0.25),
    ('glm-5.3-flash:fast', 'glm-5.3-flash:fast', 'per_1k_token', 0.37, 1.25),
    ('gpt-4.1', 'gpt-4.1', 'per_1k_token', 2, 8),
    ('gpt-4.1-mini', 'gpt-4.1-mini', 'per_1k_token', 0.4, 1.6),
    ('gpt-4o', 'gpt-4o', 'per_1k_token', 2.5, 10),
    ('gpt-5', 'gpt-5', 'per_1k_token', 1.25, 10),
    ('gpt-5.4', 'gpt-5.4', 'per_1k_token', 2.5, 15),
    ('gpt-5.4-mini', 'gpt-5.4-mini', 'per_1k_token', 0.75, 4.5),
    ('gpt-5.4-nano', 'gpt-5.4-nano', 'per_1k_token', 0.2, 1.25),
    ('gpt-5.6-luna', 'gpt-5.6-luna', 'per_1k_token', 0.2, 1.2),
    ('gpt-5.6-sol', 'gpt-5.6-sol', 'per_1k_token', 5, 30),
    ('gpt-5.6-terra', 'gpt-5.6-terra', 'per_1k_token', 2, 12),
    ('gpt-6-luna', 'gpt-6-luna', 'per_1k_token', 0.1, 0.5),
    ('grok-4.7', 'grok-4.7', 'per_1k_token', 2, 6),
    ('hy4', 'hy4', 'per_1k_token', 0.834, 2.5),
    ('hy4-flash', 'hy4-flash', 'per_1k_token', 0.07, 0.28),
    ('kimi-k3', 'kimi-k3', 'per_1k_token', 3, 15),
    ('mimo-v2.6-flash', 'mimo-v2.6-flash', 'per_1k_token', 0.143, 0.29),
    ('mimo-v2.6-pro', 'mimo-v2.6-pro', 'per_1k_token', 0.429, 0.86),
    ('MiniMax-M3.1-Flash', 'MiniMax-M3.1-Flash', 'per_1k_token', 0.15, 0.6),
    ('qwen3.8-flash', 'qwen3.8-flash', 'per_1k_token', 0.15, 0.47),
    ('qwen3.8-max', 'qwen3.8-max', 'per_1k_token', 1, 3),
    ('qwen4-max', 'qwen4-max', 'per_1k_token', 0.75, 2.25),
    ('seed-2-0-code', 'seed-2-0-code', 'per_1k_token', 0.5, 3),
    ('seed-2-0-lite', 'seed-2-0-lite', 'per_1k_token', 0.25, 2),
    ('seed-2-0-mini', 'seed-2-0-mini', 'per_1k_token', 0.1, 0.4),
    ('seed-2-0-pro', 'seed-2-0-pro', 'per_1k_token', 0.5, 3)
)
INSERT INTO ai_products (name, provider, unit, price_per_unit, input_price_per_million, output_price_per_million, is_active)
SELECT s.name, s.provider, s.unit,
       GREATEST(1, ROUND(s.out_usd * r.idr_per_usd / 1000))::bigint,
       ROUND(s.in_usd  * r.idr_per_usd)::bigint,
       ROUND(s.out_usd * r.idr_per_usd)::bigint,
       false
FROM src s CROSS JOIN rate r
ON CONFLICT (name) DO NOTHING;
