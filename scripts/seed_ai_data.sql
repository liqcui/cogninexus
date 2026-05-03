-- ============================================================================
-- CogniNexus AI Service - Seed Data Script
-- Purpose: Populate AI model stats, reports, and related tables with sample data
-- ============================================================================

-- ============================================================================
-- 1. Create Reports Tables (if not exists)
-- ============================================================================

-- Report Templates Table
CREATE TABLE IF NOT EXISTS report_templates (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(50) NOT NULL, -- workflow, gpu, billing, ai
    type VARCHAR(50) NOT NULL, -- performance, summary, detailed
    content JSONB NOT NULL, -- Template configuration
    is_active BOOLEAN DEFAULT true,
    created_by VARCHAR(255),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_report_templates_category ON report_templates(category);
CREATE INDEX IF NOT EXISTS idx_report_templates_type ON report_templates(type);
CREATE INDEX IF NOT EXISTS idx_report_templates_active ON report_templates(is_active);

COMMENT ON TABLE report_templates IS 'Report generation templates';

-- Reports Table
CREATE TABLE IF NOT EXISTS reports (
    id VARCHAR(255) PRIMARY KEY,
    tenant_id UUID,
    template_id VARCHAR(255) REFERENCES report_templates(id),
    name VARCHAR(255) NOT NULL,
    format VARCHAR(10) NOT NULL, -- PDF, HTML, CSV
    status VARCHAR(20) NOT NULL DEFAULT 'generating', -- generating, completed, failed
    file_url TEXT,
    file_size BIGINT DEFAULT 0,
    generated_by VARCHAR(255),
    created_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP,
    error_msg TEXT
);

CREATE INDEX IF NOT EXISTS idx_reports_tenant ON reports(tenant_id);
CREATE INDEX IF NOT EXISTS idx_reports_template ON reports(template_id);
CREATE INDEX IF NOT EXISTS idx_reports_status ON reports(status);
CREATE INDEX IF NOT EXISTS idx_reports_created ON reports(created_at DESC);

COMMENT ON TABLE reports IS 'Generated reports';

-- ============================================================================
-- 2. Clear existing sample data (for clean re-seeding)
-- ============================================================================

-- Keep the schema but refresh data
DELETE FROM ai_assistant_conversations WHERE session_id LIKE 'sample-%';
DELETE FROM reports WHERE id LIKE 'report-%';
DELETE FROM report_templates WHERE id LIKE 'template-%';

-- ============================================================================
-- 3. Enhanced AI Model Stats (more realistic data)
-- ============================================================================

-- Update existing models with more realistic stats
UPDATE ai_model_stats SET call_count = 4523, avg_latency = 1850, availability = 99.9 WHERE model_name = 'GPT-4';
UPDATE ai_model_stats SET call_count = 3856, avg_latency = 1650, availability = 99.8 WHERE model_name = 'Claude-3';
UPDATE ai_model_stats SET call_count = 2134, avg_latency = 890, availability = 99.5 WHERE model_name = 'Llama-3-70B';
UPDATE ai_model_stats SET call_count = 1876, avg_latency = 1120, availability = 99.7 WHERE model_name = 'DeepSeek-V2';
UPDATE ai_model_stats SET call_count = 1654, avg_latency = 945, availability = 99.6 WHERE model_name = 'Qwen-Max';

-- Add more models
INSERT INTO ai_model_stats (model_name, provider, call_count, avg_latency, availability, status)
VALUES
('Gemini-Pro', 'Google', 1191, 780, 99.4, 'active'),
('Mistral-7B', 'Mistral', 892, 650, 98.9, 'active'),
('GPT-3.5-Turbo', 'OpenAI', 5234, 420, 99.9, 'active')
ON CONFLICT (model_name, provider) DO UPDATE SET
    call_count = EXCLUDED.call_count,
    avg_latency = EXCLUDED.avg_latency,
    availability = EXCLUDED.availability,
    last_updated = NOW();

-- ============================================================================
-- 4. Report Templates
-- ============================================================================

INSERT INTO report_templates (id, name, description, category, type, content, created_by)
VALUES
('template-001', 'GPU Performance Report', 'Comprehensive GPU benchmark and performance analysis', 'gpu', 'performance',
 '{"sections": ["overview", "utilization", "memory", "temperature", "recommendations"], "charts": ["timeline", "heatmap"]}'::jsonb,
 'system'),

('template-002', 'AI Model Usage Summary', 'Monthly AI model usage and cost summary', 'ai', 'summary',
 '{"sections": ["usage_stats", "cost_breakdown", "top_models", "recommendations"], "charts": ["pie", "bar"]}'::jsonb,
 'system'),

('template-003', 'Workflow Execution Report', 'Detailed workflow execution metrics and logs', 'workflow', 'detailed',
 '{"sections": ["execution_summary", "step_breakdown", "resource_usage", "errors"], "charts": ["gantt", "timeline"]}'::jsonb,
 'system'),

('template-004', 'Cost Optimization Report', 'Resource usage and cost optimization recommendations', 'billing', 'summary',
 '{"sections": ["current_costs", "trends", "optimization_suggestions", "savings"], "charts": ["line", "bar"]}'::jsonb,
 'system'),

('template-005', 'Monthly Executive Summary', 'High-level monthly performance summary', 'workflow', 'summary',
 '{"sections": ["key_metrics", "achievements", "issues", "next_steps"], "charts": ["summary_cards"]}'::jsonb,
 'system')
ON CONFLICT (id) DO NOTHING;

-- ============================================================================
-- 5. Sample Generated Reports
-- ============================================================================

-- Get a valid tenant_id (use first tenant or create demo tenant)
DO $$
DECLARE
    demo_tenant_id UUID;
    demo_user_email VARCHAR(255) := 'demo@cogninexus.com';
BEGIN
    -- Try to get existing demo tenant
    SELECT id INTO demo_tenant_id FROM tenants LIMIT 1;

    -- If no tenant exists, we'll use a fixed UUID for demo purposes
    IF demo_tenant_id IS NULL THEN
        demo_tenant_id := '00000000-0000-0000-0000-000000000001'::UUID;
    END IF;

    -- Insert sample reports
    INSERT INTO reports (id, tenant_id, template_id, name, format, status, file_url, file_size, generated_by, created_at, completed_at)
    VALUES
    ('report-001', demo_tenant_id, 'template-001', 'GPU Benchmark - A100', 'PDF', 'completed',
     '/reports/gpu-benchmark-a100-20260507.pdf', 2458624, demo_user_email,
     NOW() - INTERVAL '2 hours', NOW() - INTERVAL '1 hour 55 minutes'),

    ('report-002', demo_tenant_id, 'template-002', 'AI Usage April 2026', 'HTML', 'completed',
     '/reports/ai-usage-202604.html', 4723456, demo_user_email,
     NOW() - INTERVAL '5 days', NOW() - INTERVAL '4 days 23 hours'),

    ('report-003', demo_tenant_id, 'template-003', 'Memory Bandwidth Test', 'CSV', 'completed',
     '/reports/memory-bandwidth-test.csv', 1876543, demo_user_email,
     NOW() - INTERVAL '1 day', NOW() - INTERVAL '23 hours'),

    ('report-004', demo_tenant_id, 'template-001', 'GPU Benchmark - V100', 'PDF', 'completed',
     '/reports/gpu-benchmark-v100-20260506.pdf', 3145728, demo_user_email,
     NOW() - INTERVAL '3 days', NOW() - INTERVAL '2 days 23 hours'),

    ('report-005', demo_tenant_id, 'template-002', 'LLM Inference Performance', 'PDF', 'completed',
     '/reports/llm-inference-perf-20260506.pdf', 5456789, demo_user_email,
     NOW() - INTERVAL '2 days', NOW() - INTERVAL '1 day 23 hours'),

    ('report-006', demo_tenant_id, 'template-004', 'Cost Analysis May 2026', 'HTML', 'completed',
     '/reports/cost-analysis-202605.html', 2987654, demo_user_email,
     NOW() - INTERVAL '6 hours', NOW() - INTERVAL '5 hours 50 minutes'),

    ('report-007', demo_tenant_id, 'template-003', 'Network IO Test', 'PDF', 'generating',
     NULL, 0, demo_user_email,
     NOW() - INTERVAL '10 minutes', NULL),

    ('report-008', demo_tenant_id, 'template-005', 'April Executive Summary', 'PDF', 'failed',
     NULL, 0, demo_user_email,
     NOW() - INTERVAL '1 day', NOW() - INTERVAL '23 hours 45 minutes')
    ON CONFLICT (id) DO NOTHING;

END $$;

-- ============================================================================
-- 6. Scheduled Reports
-- ============================================================================

DO $$
DECLARE
    demo_user_email VARCHAR(255) := 'demo@cogninexus.com';
BEGIN
    INSERT INTO scheduled_reports (id, name, template_id, workflow_id, frequency, next_run, recipients, status, created_at)
    VALUES
    ('scheduled-001', 'Weekly GPU Performance', 'template-001', 'workflow-gpu-test',
     'Weekly on Monday at 9:00 AM', NOW() + INTERVAL '3 days', ARRAY[demo_user_email, 'team@cogninexus.com'],
     'active', NOW() - INTERVAL '30 days'),

    ('scheduled-002', 'Monthly AI Usage Report', 'template-002', NULL,
     'Monthly on 1st at 8:00 AM', NOW() + INTERVAL '25 days', ARRAY[demo_user_email, 'cfo@cogninexus.com'],
     'active', NOW() - INTERVAL '60 days'),

    ('scheduled-003', 'Daily Cost Summary', 'template-004', NULL,
     'Daily at 6:00 AM', NOW() + INTERVAL '18 hours', ARRAY[demo_user_email],
     'active', NOW() - INTERVAL '15 days'),

    ('scheduled-004', 'Bi-weekly Executive Summary', 'template-005', NULL,
     'Every 2 weeks on Friday', NOW() + INTERVAL '10 days', ARRAY['ceo@cogninexus.com', 'cto@cogninexus.com'],
     'paused', NOW() - INTERVAL '45 days')
    ON CONFLICT (id) DO NOTHING;
END $$;

-- ============================================================================
-- 7. AI Assistant Sample Conversations
-- ============================================================================

DO $$
DECLARE
    demo_user_id UUID;
BEGIN
    -- Get first user or use demo user
    SELECT id INTO demo_user_id FROM users LIMIT 1;

    IF demo_user_id IS NULL THEN
        demo_user_id := '00000000-0000-0000-0000-000000000001'::UUID;
    END IF;

    -- Sample conversation 1: GPU optimization
    INSERT INTO ai_assistant_conversations (user_id, session_id, role, content, metadata, created_at)
    VALUES
    (demo_user_id, 'sample-session-001', 'user', 'How can I improve GPU utilization from 30% to 80%?',
     '{"intent": "optimization", "topic": "gpu"}'::jsonb, NOW() - INTERVAL '2 hours'),
    (demo_user_id, 'sample-session-001', 'assistant',
     'To improve GPU utilization from 30% to 80%, consider these approaches:\n\n1. **Increase Batch Size**: Larger batches utilize GPU better\n2. **Enable Mixed Precision (FP16)**: Use automatic mixed precision training\n3. **Optimize Data Loading**: Use multiple workers and pin_memory\n4. **Profile Your Code**: Use NVIDIA Nsight or PyTorch Profiler\n\nWould you like specific configuration recommendations?',
     '{"suggestions": ["batch_size", "mixed_precision", "data_loading"], "confidence": 0.95}'::jsonb, NOW() - INTERVAL '2 hours' + INTERVAL '5 seconds'),

    -- Sample conversation 2: Cost analysis
    (demo_user_id, 'sample-session-002', 'user', 'What is my current AI API spending?',
     '{"intent": "query", "topic": "cost"}'::jsonb, NOW() - INTERVAL '1 day'),
    (demo_user_id, 'sample-session-002', 'assistant',
     'Based on your current usage:\n\n💰 **Total Spend**: $2,845.60 this month\n📊 **Top Models**:\n- GPT-4: $1,284.50 (45%)\n- Claude-3: $856.30 (30%)\n- Llama-3: $425.20 (15%)\n\n📈 **Trend**: 8.5% increase vs last month\n💡 **Tip**: Consider using GPT-3.5 for simpler tasks to reduce costs.',
     '{"total_cost": 2845.60, "top_model": "GPT-4", "savings_potential": 340.00}'::jsonb, NOW() - INTERVAL '1 day' + INTERVAL '3 seconds')
    ON CONFLICT DO NOTHING;

END $$;

-- ============================================================================
-- 8. Enhanced Popular Prompts
-- ============================================================================

-- Add more diverse prompt examples
INSERT INTO popular_prompts (prompt_template, category, usage_count, avg_tokens, success_rate, last_used)
VALUES
('Debug this Python error and explain the fix...', '代码调试', 423, 680, 95.7, NOW() - INTERVAL '2 hours'),
('Translate the following technical document to Chinese...', '翻译', 567, 1200, 97.8, NOW() - INTERVAL '5 hours'),
('Generate unit tests for the following function...', '测试生成', 389, 850, 93.4, NOW() - INTERVAL '1 day'),
('Optimize this database query for better performance...', '数据库优化', 312, 920, 92.1, NOW() - INTERVAL '3 hours'),
('Explain this machine learning concept in simple terms...', '教育讲解', 445, 750, 98.2, NOW() - INTERVAL '6 hours')
ON CONFLICT DO NOTHING;

-- ============================================================================
-- 9. Verification Queries
-- ============================================================================

DO $$
DECLARE
    model_count INT;
    prompt_count INT;
    report_count INT;
    template_count INT;
BEGIN
    SELECT COUNT(*) INTO model_count FROM ai_model_stats;
    SELECT COUNT(*) INTO prompt_count FROM popular_prompts;
    SELECT COUNT(*) INTO report_count FROM reports;
    SELECT COUNT(*) INTO template_count FROM report_templates;

    RAISE NOTICE '';
    RAISE NOTICE '============================================';
    RAISE NOTICE 'AI Service Data Seeding Completed!';
    RAISE NOTICE '============================================';
    RAISE NOTICE '';
    RAISE NOTICE 'Data Summary:';
    RAISE NOTICE '  - AI Models: % records', model_count;
    RAISE NOTICE '  - Popular Prompts: % records', prompt_count;
    RAISE NOTICE '  - Report Templates: % records', template_count;
    RAISE NOTICE '  - Generated Reports: % records', report_count;
    RAISE NOTICE '  - Scheduled Reports: 4 records';
    RAISE NOTICE '  - AI Conversations: 4 messages (2 sessions)';
    RAISE NOTICE '';
    RAISE NOTICE 'Sample Data Ready for Testing:';
    RAISE NOTICE '  ✓ Cost Analysis endpoint has model pricing data';
    RAISE NOTICE '  ✓ Compare Reports endpoint has 8 reports to compare';
    RAISE NOTICE '  ✓ AI Insights has comprehensive statistics';
    RAISE NOTICE '  ✓ AI Assistant has conversation history';
    RAISE NOTICE '';
    RAISE NOTICE 'Test the endpoints:';
    RAISE NOTICE '  GET /api/v1/ai-insights/ai-insights/cost';
    RAISE NOTICE '  GET /api/v1/ai-insights/ai-insights/stats';
    RAISE NOTICE '  POST /api/v1/reports/reports/compare';
    RAISE NOTICE '  GET /api/v1/reports/reports/history';
    RAISE NOTICE '';
END $$;
