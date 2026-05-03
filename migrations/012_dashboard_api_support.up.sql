-- Migration 012: Dashboard API Support
-- 支持Dashboard各个页面的API功能

-- ============================================================================
-- 1. 告警规则表
-- ============================================================================

CREATE TABLE IF NOT EXISTS alert_rules (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    metric VARCHAR(100) NOT NULL,  -- gpu_temperature, gpu_memory_utilization, disk_usage, cpu_usage, network_latency
    condition VARCHAR(10) NOT NULL, -- >, <, >=, <=
    threshold FLOAT NOT NULL,
    severity VARCHAR(20) NOT NULL,  -- critical, warning, info
    enabled BOOLEAN DEFAULT true,
    notify_channels TEXT[], -- email, webhook, slack, wechat
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_alert_rules_enabled ON alert_rules(enabled);
CREATE INDEX idx_alert_rules_metric ON alert_rules(metric);
CREATE INDEX idx_alert_rules_severity ON alert_rules(severity);

COMMENT ON TABLE alert_rules IS 'Alert rules configuration for monitoring';
COMMENT ON COLUMN alert_rules.metric IS 'Monitored metric name';
COMMENT ON COLUMN alert_rules.condition IS 'Comparison operator';
COMMENT ON COLUMN alert_rules.threshold IS 'Alert threshold value';

-- ============================================================================
-- 2. 告警历史表
-- ============================================================================

CREATE TABLE IF NOT EXISTS alert_history (
    id VARCHAR(255) PRIMARY KEY,
    rule_id VARCHAR(255) REFERENCES alert_rules(id) ON DELETE CASCADE,
    rule_name VARCHAR(255) NOT NULL,
    severity VARCHAR(20) NOT NULL,
    message TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'active', -- active, acknowledged, resolved
    acknowledged_by VARCHAR(255),
    timestamp TIMESTAMP DEFAULT NOW(),
    resolved_at TIMESTAMP,
    metadata JSONB
);

CREATE INDEX idx_alert_history_rule ON alert_history(rule_id);
CREATE INDEX idx_alert_history_status ON alert_history(status);
CREATE INDEX idx_alert_history_timestamp ON alert_history(timestamp DESC);
CREATE INDEX idx_alert_history_severity ON alert_history(severity);

COMMENT ON TABLE alert_history IS 'Historical alert records';
COMMENT ON COLUMN alert_history.status IS 'Alert status: active, acknowledged, resolved';

-- ============================================================================
-- 3. 计费资源详情表
-- ============================================================================

CREATE TABLE IF NOT EXISTS billing_resources (
    id SERIAL PRIMARY KEY,
    tenant_id UUID REFERENCES tenants(id),
    resource_type VARCHAR(50) NOT NULL, -- gpu, storage, network
    resource_name VARCHAR(255) NOT NULL,
    usage_amount VARCHAR(100), -- e.g., "328 hours", "2.5 TB"
    cost DECIMAL(10, 2) NOT NULL,
    billing_period VARCHAR(20) NOT NULL, -- e.g., "2026-05"
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_billing_resources_tenant ON billing_resources(tenant_id);
CREATE INDEX idx_billing_resources_type ON billing_resources(resource_type);
CREATE INDEX idx_billing_resources_period ON billing_resources(billing_period);

COMMENT ON TABLE billing_resources IS 'Detailed billing resource records';

-- ============================================================================
-- 4. 成本优化建议表
-- ============================================================================

CREATE TABLE IF NOT EXISTS optimization_suggestions (
    id SERIAL PRIMARY KEY,
    tenant_id UUID REFERENCES tenants(id),
    suggestion_type VARCHAR(20) NOT NULL, -- saving, warning, info
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    impact VARCHAR(20) NOT NULL, -- high, medium, low
    potential_saving DECIMAL(10, 2) NOT NULL,
    status VARCHAR(20) DEFAULT 'active', -- active, applied, dismissed
    created_at TIMESTAMP DEFAULT NOW(),
    applied_at TIMESTAMP
);

CREATE INDEX idx_optimization_suggestions_tenant ON optimization_suggestions(tenant_id);
CREATE INDEX idx_optimization_suggestions_status ON optimization_suggestions(status);
CREATE INDEX idx_optimization_suggestions_impact ON optimization_suggestions(impact);

COMMENT ON TABLE optimization_suggestions IS 'Cost optimization recommendations';

-- ============================================================================
-- 5. AI模型调用统计表
-- ============================================================================

CREATE TABLE IF NOT EXISTS ai_model_stats (
    id SERIAL PRIMARY KEY,
    model_name VARCHAR(100) NOT NULL,
    provider VARCHAR(100) NOT NULL,
    call_count INT DEFAULT 0,
    avg_latency INT DEFAULT 0, -- milliseconds
    availability FLOAT DEFAULT 100.0,
    status VARCHAR(20) DEFAULT 'active',
    last_updated TIMESTAMP DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_ai_model_stats_unique ON ai_model_stats(model_name, provider);

COMMENT ON TABLE ai_model_stats IS 'AI model usage statistics';

-- ============================================================================
-- 6. 热门提示词表
-- ============================================================================

CREATE TABLE IF NOT EXISTS popular_prompts (
    id SERIAL PRIMARY KEY,
    prompt_template TEXT NOT NULL,
    category VARCHAR(100) NOT NULL,
    usage_count INT DEFAULT 0,
    avg_tokens INT DEFAULT 0,
    success_rate FLOAT DEFAULT 100.0,
    last_used TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_popular_prompts_category ON popular_prompts(category);
CREATE INDEX idx_popular_prompts_usage ON popular_prompts(usage_count DESC);

COMMENT ON TABLE popular_prompts IS 'Popular AI prompt templates and statistics';

-- ============================================================================
-- 7. AI错误分析表
-- ============================================================================

CREATE TABLE IF NOT EXISTS ai_error_analysis (
    id SERIAL PRIMARY KEY,
    error_type VARCHAR(100) NOT NULL,
    error_count INT DEFAULT 0,
    solution TEXT,
    last_occurred TIMESTAMP DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_ai_error_analysis_type ON ai_error_analysis(error_type);

COMMENT ON TABLE ai_error_analysis IS 'AI API error analysis and solutions';

-- ============================================================================
-- 8. 定时报告任务表
-- ============================================================================

CREATE TABLE IF NOT EXISTS scheduled_reports (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    template_id VARCHAR(255),
    workflow_id VARCHAR(255),
    frequency VARCHAR(100) NOT NULL, -- cron expression or human-readable
    next_run TIMESTAMP NOT NULL,
    recipients TEXT[], -- email addresses
    status VARCHAR(20) DEFAULT 'active', -- active, paused
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    last_run TIMESTAMP
);

CREATE INDEX idx_scheduled_reports_status ON scheduled_reports(status);
CREATE INDEX idx_scheduled_reports_next_run ON scheduled_reports(next_run);

COMMENT ON TABLE scheduled_reports IS 'Scheduled report generation tasks';

-- ============================================================================
-- 9. AI助手对话历史表
-- ============================================================================

CREATE TABLE IF NOT EXISTS ai_assistant_conversations (
    id SERIAL PRIMARY KEY,
    user_id UUID REFERENCES users(id),
    session_id VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL, -- user, assistant
    content TEXT NOT NULL,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_ai_assistant_conversations_user ON ai_assistant_conversations(user_id);
CREATE INDEX idx_ai_assistant_conversations_session ON ai_assistant_conversations(session_id);
CREATE INDEX idx_ai_assistant_conversations_created ON ai_assistant_conversations(created_at DESC);

COMMENT ON TABLE ai_assistant_conversations IS 'AI assistant chat history';

-- ============================================================================
-- 10. 插入示例数据
-- ============================================================================

-- 插入示例告警规则
INSERT INTO alert_rules (id, name, metric, condition, threshold, severity, notify_channels)
VALUES
('rule-1', 'GPU温度过高', 'gpu_temperature', '>', 80, 'critical', ARRAY['email', 'webhook']),
('rule-2', 'GPU内存使用率高', 'gpu_memory_utilization', '>', 90, 'warning', ARRAY['email']),
('rule-3', '磁盘空间不足', 'disk_usage', '>', 85, 'warning', ARRAY['email', 'slack'])
ON CONFLICT DO NOTHING;

-- 插入示例AI模型统计
INSERT INTO ai_model_stats (model_name, provider, call_count, avg_latency, availability)
VALUES
('GPT-4', 'OpenAI', 4523, 1850, 99.9),
('Claude-3', 'Anthropic', 3856, 1650, 99.8),
('Llama-3-70B', 'Meta', 2134, 890, 99.5),
('DeepSeek-V2', 'DeepSeek', 1876, 1120, 99.7),
('Qwen-Max', 'Alibaba', 1654, 945, 99.6)
ON CONFLICT DO NOTHING;

-- 插入示例热门提示词
INSERT INTO popular_prompts (prompt_template, category, usage_count, avg_tokens, success_rate)
VALUES
('根据以下文档总结要点...', '文档处理', 1245, 850, 98.5),
('将下列代码转换为Python...', '代码生成', 892, 620, 96.2),
('分析用户反馈情感倾向...', '情感分析', 756, 430, 99.1),
('优化以下SQL查询性能...', 'SQL优化', 634, 520, 94.8),
('生成产品描述和营销文案...', '内容创作', 512, 380, 97.3)
ON CONFLICT DO NOTHING;

-- 插入示例AI错误分析
INSERT INTO ai_error_analysis (error_type, error_count, solution)
VALUES
('请求超时 (Timeout)', 89, '建议增加超时时间至30s，或优化提示词长度'),
('API速率限制 (Rate Limit)', 67, '实施请求队列和重试机制，考虑升级API套餐'),
('无效的参数格式', 52, '增强输入验证，使用Schema校验请求参数'),
('模型返回格式异常', 23, '添加输出格式约束，使用structured output')
ON CONFLICT DO NOTHING;

-- ============================================================================
-- 11. 授权
-- ============================================================================

GRANT SELECT, INSERT, UPDATE, DELETE ON alert_rules TO cogninexus;
GRANT SELECT, INSERT, UPDATE, DELETE ON alert_history TO cogninexus;
GRANT SELECT, INSERT, UPDATE, DELETE ON billing_resources TO cogninexus;
GRANT SELECT, INSERT, UPDATE, DELETE ON optimization_suggestions TO cogninexus;
GRANT SELECT, INSERT, UPDATE, DELETE ON ai_model_stats TO cogninexus;
GRANT SELECT, INSERT, UPDATE, DELETE ON popular_prompts TO cogninexus;
GRANT SELECT, INSERT, UPDATE, DELETE ON ai_error_analysis TO cogninexus;
GRANT SELECT, INSERT, UPDATE, DELETE ON scheduled_reports TO cogninexus;
GRANT SELECT, INSERT, UPDATE, DELETE ON ai_assistant_conversations TO cogninexus;

GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO cogninexus;

-- ============================================================================
-- 完成
-- ============================================================================

DO $$
BEGIN
    RAISE NOTICE '';
    RAISE NOTICE '============================================';
    RAISE NOTICE 'Migration 012 Completed Successfully!';
    RAISE NOTICE '============================================';
    RAISE NOTICE '';
    RAISE NOTICE 'New tables created:';
    RAISE NOTICE '  - alert_rules (告警规则)';
    RAISE NOTICE '  - alert_history (告警历史)';
    RAISE NOTICE '  - billing_resources (计费资源详情)';
    RAISE NOTICE '  - optimization_suggestions (优化建议)';
    RAISE NOTICE '  - ai_model_stats (AI模型统计)';
    RAISE NOTICE '  - popular_prompts (热门提示词)';
    RAISE NOTICE '  - ai_error_analysis (AI错误分析)';
    RAISE NOTICE '  - scheduled_reports (定时报告)';
    RAISE NOTICE '  - ai_assistant_conversations (AI助手对话)';
    RAISE NOTICE '';
    RAISE NOTICE 'Sample data inserted for testing';
    RAISE NOTICE '';
END $$;
