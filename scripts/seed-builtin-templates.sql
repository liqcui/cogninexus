-- Seed built-in workflow templates
-- This script initializes the database with built-in templates

-- Create a system user for built-in templates (if not exists)
INSERT INTO users (id, username, email, password_hash, tenant_id, status)
VALUES (
    '00000000-0000-0000-0000-000000000001',
    'system',
    'system@cogninexus.local',
    'SYSTEM_USER_NO_LOGIN',
    (SELECT id FROM tenants WHERE name = 'default' LIMIT 1),
    'active'
) ON CONFLICT (username) DO NOTHING;

-- PyTorch Training Template
INSERT INTO workflow_templates (
    id, name, tenant_id, description, spec, is_public, created_by,
    category, type, version, author, tags, icon, color,
    gpu_required, privileged_required, estimated_duration_minutes,
    is_builtin, display_order,
    wizard_config, ui_config, parameters
) VALUES (
    'pytorch-training',
    'pytorch-training',
    NULL,  -- NULL tenant_id means accessible to all tenants
    'PyTorch分布式训练 - 支持多GPU训练，包含数据并行和模型并行',
    '{}',  -- Empty spec, will be generated dynamically
    true,
    '00000000-0000-0000-0000-000000000001',
    'ml-training',
    'training',
    'v1.0',
    'CogniNexus Platform',
    ARRAY['pytorch', 'deep-learning', 'distributed', 'training'],
    '🧠',
    '#9C27B0',
    true,
    false,
    60,
    true,
    1,
    '{"steps": [{"id": "config", "title": "训练配置", "description": "配置训练参数"}]}'::jsonb,
    '{"form_fields": []}'::jsonb,
    '[
        {
            "name": "model",
            "display_name": "模型类型",
            "type": "select",
            "required": true,
            "default_value": "resnet50",
            "options": [
                {"label": "ResNet-50", "value": "resnet50"},
                {"label": "ResNet-101", "value": "resnet101"},
                {"label": "VGG-16", "value": "vgg16"},
                {"label": "BERT-Base", "value": "bert-base"},
                {"label": "GPT-2", "value": "gpt2"}
            ],
            "description": "选择要训练的深度学习模型",
            "order": 0
        },
        {
            "name": "batch_size",
            "display_name": "批次大小",
            "type": "number",
            "required": true,
            "default_value": 64,
            "validation": {
                "min": 1,
                "max": 1024,
                "error_message": "批次大小必须在1-1024之间"
            },
            "description": "每个训练批次的样本数量",
            "order": 1
        },
        {
            "name": "epochs",
            "display_name": "训练轮数",
            "type": "number",
            "required": true,
            "default_value": 10,
            "validation": {
                "min": 1,
                "max": 1000,
                "error_message": "训练轮数必须在1-1000之间"
            },
            "description": "完整遍历数据集的次数",
            "order": 2
        },
        {
            "name": "learning_rate",
            "display_name": "学习率",
            "type": "number",
            "required": true,
            "default_value": 0.001,
            "validation": {
                "min": 0.00001,
                "max": 1.0,
                "error_message": "学习率必须在0.00001-1.0之间"
            },
            "description": "优化器学习率",
            "order": 3
        },
        {
            "name": "gpu_count",
            "display_name": "GPU数量",
            "type": "number",
            "required": true,
            "default_value": 1,
            "validation": {
                "min": 1,
                "max": 8,
                "error_message": "GPU数量必须在1-8之间"
            },
            "description": "用于分布式训练的GPU数量",
            "order": 4
        }
    ]'::jsonb
) ON CONFLICT (id) DO UPDATE SET
    description = EXCLUDED.description,
    parameters = EXCLUDED.parameters,
    updated_at = NOW();

-- GPU Benchmark Template
INSERT INTO workflow_templates (
    id, name, tenant_id, description, spec, is_public, created_by,
    category, type, version, author, tags, icon, color,
    gpu_required, privileged_required, estimated_duration_minutes,
    is_builtin, display_order,
    wizard_config, ui_config, parameters
) VALUES (
    'gpu-benchmark',
    'gpu-benchmark',
    NULL,
    'GPU性能基准测试 - 测试GPU计算性能、内存带宽、通信性能等',
    '{}',
    true,
    '00000000-0000-0000-0000-000000000001',
    'benchmark',
    'performance',
    'v1.0',
    'CogniNexus Platform',
    ARRAY['gpu', 'benchmark', 'performance', 'cuda'],
    '📊',
    '#2196F3',
    true,
    false,
    30,
    true,
    2,
    '{"steps": [{"id": "config", "title": "测试配置", "description": "配置性能测试参数"}]}'::jsonb,
    '{"form_fields": []}'::jsonb,
    '[
        {
            "name": "benchmark_type",
            "display_name": "测试类型",
            "type": "select",
            "required": true,
            "default_value": "compute",
            "options": [
                {"label": "计算性能", "value": "compute"},
                {"label": "内存带宽", "value": "memory"},
                {"label": "通信性能", "value": "communication"},
                {"label": "综合测试", "value": "all"}
            ],
            "description": "选择要执行的基准测试类型",
            "order": 0
        },
        {
            "name": "duration_minutes",
            "display_name": "测试时长（分钟）",
            "type": "number",
            "required": true,
            "default_value": 10,
            "validation": {
                "min": 1,
                "max": 120,
                "error_message": "测试时长必须在1-120分钟之间"
            },
            "description": "基准测试运行时长",
            "order": 1
        },
        {
            "name": "gpu_count",
            "display_name": "GPU数量",
            "type": "number",
            "required": true,
            "default_value": 1,
            "validation": {
                "min": 1,
                "max": 8,
                "error_message": "GPU数量必须在1-8之间"
            },
            "description": "用于测试的GPU数量",
            "order": 2
        }
    ]'::jsonb
) ON CONFLICT (id) DO UPDATE SET
    description = EXCLUDED.description,
    parameters = EXCLUDED.parameters,
    updated_at = NOW();

-- Custom Benchmark Template
INSERT INTO workflow_templates (
    id, name, tenant_id, description, spec, is_public, created_by,
    category, type, version, author, tags, icon, color,
    gpu_required, privileged_required, estimated_duration_minutes,
    is_builtin, display_order,
    wizard_config, ui_config, parameters
) VALUES (
    'custom-benchmark',
    'custom-benchmark',
    NULL,
    '自定义性能测试模板 - 用户可以自定义测试脚本和参数',
    '{}',
    true,
    '00000000-0000-0000-0000-000000000001',
    'custom',
    'performance',
    'v1.0',
    'CogniNexus Platform',
    ARRAY['custom', 'benchmark', 'performance', 'user-defined'],
    '📊',
    '#4CAF50',
    false,
    false,
    10,
    true,
    3,
    '{"steps": [{"id": "config", "title": "自定义配置", "description": "配置自定义测试"}]}'::jsonb,
    '{"form_fields": []}'::jsonb,
    '[
        {
            "name": "test_name",
            "display_name": "测试名称",
            "type": "text",
            "required": true,
            "default_value": "my-custom-test",
            "validation": {
                "min_length": 3,
                "max_length": 50,
                "error_message": "测试名称长度必须在3-50字符之间"
            },
            "description": "为你的自定义测试指定一个名称",
            "placeholder": "输入测试名称",
            "order": 0
        },
        {
            "name": "test_type",
            "display_name": "测试类型",
            "type": "select",
            "required": true,
            "default_value": "cpu",
            "options": [
                {"label": "CPU测试", "value": "cpu"},
                {"label": "内存测试", "value": "memory"},
                {"label": "磁盘测试", "value": "disk"},
                {"label": "网络测试", "value": "network"},
                {"label": "混合测试", "value": "mixed"}
            ],
            "description": "选择要执行的测试类型",
            "order": 1
        },
        {
            "name": "duration_seconds",
            "display_name": "测试时长（秒）",
            "type": "number",
            "required": true,
            "default_value": 60,
            "validation": {
                "min": 10,
                "max": 3600,
                "error_message": "测试时长必须在10-3600秒之间"
            },
            "description": "测试持续时间",
            "order": 2
        }
    ]'::jsonb
) ON CONFLICT (id) DO UPDATE SET
    description = EXCLUDED.description,
    parameters = EXCLUDED.parameters,
    updated_at = NOW();

-- Show inserted templates
SELECT id, name, category, is_builtin, display_order
FROM workflow_templates
WHERE is_builtin = true
ORDER BY display_order;
