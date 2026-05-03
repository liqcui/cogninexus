-- Drop LLM providers table
DROP INDEX IF EXISTS idx_llm_providers_single_default;
DROP INDEX IF EXISTS idx_llm_providers_default;
DROP INDEX IF EXISTS idx_llm_providers_enabled;
DROP TABLE IF EXISTS llm_providers;
