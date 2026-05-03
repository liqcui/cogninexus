-- Create LLM providers configuration table
CREATE TABLE IF NOT EXISTS llm_providers (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    provider VARCHAR(50) NOT NULL CHECK (provider IN ('openai', 'anthropic', 'deepseek', 'local')),
    model VARCHAR(255) NOT NULL,
    api_key TEXT,
    base_url VARCHAR(512),
    temperature DECIMAL(3, 2) DEFAULT 0.7 CHECK (temperature >= 0 AND temperature <= 2),
    max_tokens INTEGER DEFAULT 4096 CHECK (max_tokens > 0),
    timeout INTEGER DEFAULT 60 CHECK (timeout > 0),
    enabled BOOLEAN DEFAULT true,
    is_default BOOLEAN DEFAULT false,
    description TEXT,
    estimated_response_time VARCHAR(100),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create index for faster lookups
CREATE INDEX idx_llm_providers_enabled ON llm_providers(enabled);
CREATE INDEX idx_llm_providers_default ON llm_providers(is_default);

-- Ensure only one default provider
CREATE UNIQUE INDEX idx_llm_providers_single_default ON llm_providers(is_default) WHERE is_default = true;

-- Insert default Ollama providers
INSERT INTO llm_providers (id, name, provider, model, base_url, temperature, max_tokens, timeout, enabled, is_default, description, estimated_response_time)
VALUES
    ('ollama-granite', 'Ollama - Granite 3.3', 'local', 'granite3.3:2b', 'http://localhost:11434', 0.7, 4096, 60, true, true, '快速本地模型', '10-30秒'),
    ('ollama-deepseek', 'Ollama - DeepSeek R1', 'local', 'deepseek-r1:latest', 'http://localhost:11434', 0.7, 8192, 180, true, false, '高质量本地模型', '60-120秒')
ON CONFLICT (id) DO NOTHING;
