-- Workflow DAG Enhancements Migration (Production Ready)
-- Version: 2.0
-- Date: 2026-05-05
-- Description: Add tables for workflow DAG, step definitions, and analysis features

-- Step definitions table for reusable workflow steps
CREATE TABLE IF NOT EXISTS workflow_step_definitions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    type VARCHAR(50) NOT NULL,
    icon VARCHAR(255),  -- Ant Design icon name (e.g., 'fire', 'thunderbolt')
    category VARCHAR(100),
    image VARCHAR(255),
    command JSONB,
    args JSONB,
    parameters JSONB,
    outputs JSONB,
    env JSONB,
    resources JSONB,
    is_custom BOOLEAN DEFAULT true,
    tenant_id UUID,
    created_by UUID,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Analysis results table for AI workflow analysis
CREATE TABLE IF NOT EXISTS workflow_analysis_results (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id UUID NOT NULL,
    performance_score INT,
    performance_level VARCHAR(50),
    issues JSONB,
    recommendations JSONB,
    predictions JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    FOREIGN KEY (workflow_id) REFERENCES workflows(id) ON DELETE CASCADE
);

-- Standards comparisons table for industry benchmark comparisons
CREATE TABLE IF NOT EXISTS workflow_standards_comparisons (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id UUID NOT NULL,
    standard_name VARCHAR(255),
    comparisons JSONB,
    overall_grade VARCHAR(10),
    created_at TIMESTAMP DEFAULT NOW(),
    FOREIGN KEY (workflow_id) REFERENCES workflows(id) ON DELETE CASCADE
);

-- AI optimization suggestions table
CREATE TABLE IF NOT EXISTS workflow_optimization_suggestions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id UUID NOT NULL,
    suggestions JSONB,
    implementation_plan JSONB,
    estimated_improvement JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    FOREIGN KEY (workflow_id) REFERENCES workflows(id) ON DELETE CASCADE
);

-- Indexes for better query performance
CREATE INDEX IF NOT EXISTS idx_step_definitions_tenant_id ON workflow_step_definitions(tenant_id);
CREATE INDEX IF NOT EXISTS idx_step_definitions_category ON workflow_step_definitions(category);
CREATE INDEX IF NOT EXISTS idx_step_definitions_is_custom ON workflow_step_definitions(is_custom);
CREATE INDEX IF NOT EXISTS idx_analysis_results_workflow_id ON workflow_analysis_results(workflow_id);
CREATE INDEX IF NOT EXISTS idx_standards_comparisons_workflow_id ON workflow_standards_comparisons(workflow_id);
CREATE INDEX IF NOT EXISTS idx_optimization_suggestions_workflow_id ON workflow_optimization_suggestions(workflow_id);

-- Insert preset system step definitions (using Ant Design icons)
-- Only insert if not exists (for idempotent migrations)
INSERT INTO workflow_step_definitions (name, type, icon, category, image, command, args, parameters, outputs, env, resources, is_custom, tenant_id, created_by)
SELECT * FROM (VALUES
    -- Training steps
    ('PyTorch Training', 'container', 'fire', 'training', 'pytorch/pytorch:2.0-cuda11.8-cudnn8',
     '["python", "train.py"]'::jsonb, '[]'::jsonb,
     '[{"name":"epochs","type":"int","description":"Number of training epochs","default":10,"required":true},{"name":"batch_size","type":"int","description":"Batch size","default":32,"required":true},{"name":"learning_rate","type":"float","description":"Learning rate","default":0.001,"required":true}]'::jsonb,
     '[{"name":"model","type":"artifact","description":"Trained model file","path":"/output/model.pth"}]'::jsonb,
     '{}'::jsonb, '{"gpu":1,"memory":"8Gi","cpu":"4"}'::jsonb, false, NULL, NULL),

    ('TensorFlow Training', 'container', 'thunderbolt', 'training', 'tensorflow/tensorflow:2.13-gpu',
     '["python", "train.py"]'::jsonb, '[]'::jsonb,
     '[{"name":"epochs","type":"int","description":"Number of training epochs","default":10,"required":true},{"name":"batch_size","type":"int","description":"Batch size","default":32,"required":true}]'::jsonb,
     '[{"name":"model","type":"artifact","description":"Trained model file","path":"/output/model"}]'::jsonb,
     '{}'::jsonb, '{"gpu":1,"memory":"8Gi","cpu":"4"}'::jsonb, false, NULL, NULL),

    -- Testing steps
    ('GPU Benchmark', 'container', 'dashboard', 'testing', 'nvcr.io/nvidia/cuda:12.0-base',
     '["./benchmark.sh"]'::jsonb, '[]'::jsonb,
     '[{"name":"duration","type":"int","description":"Test duration in seconds","default":60,"required":false}]'::jsonb,
     '[{"name":"results","type":"artifact","description":"Benchmark results JSON","path":"/output/results.json"}]'::jsonb,
     '{}'::jsonb, '{"gpu":1,"memory":"4Gi","cpu":"2"}'::jsonb, false, NULL, NULL),

    ('Model Performance Test', 'container', 'experiment', 'testing', 'python:3.10',
     '["python", "test_performance.py"]'::jsonb, '[]'::jsonb,
     '[{"name":"model_path","type":"string","description":"Path to model file","required":true},{"name":"test_data","type":"string","description":"Path to test data","required":true}]'::jsonb,
     '[{"name":"metrics","type":"artifact","description":"Performance metrics JSON","path":"/output/metrics.json"}]'::jsonb,
     '{}'::jsonb, '{"gpu":1,"memory":"4Gi","cpu":"2"}'::jsonb, false, NULL, NULL),

    -- Data preprocessing steps
    ('Data Preprocessing', 'container', 'database', 'preprocessing', 'python:3.10',
     '["python", "preprocess.py"]'::jsonb, '[]'::jsonb,
     '[{"name":"input_path","type":"string","description":"Input data path","required":true},{"name":"output_path","type":"string","description":"Output data path","required":true}]'::jsonb,
     '[{"name":"processed_data","type":"artifact","description":"Preprocessed data","path":"/output/data"}]'::jsonb,
     '{}'::jsonb, '{"memory":"4Gi","cpu":"2"}'::jsonb, false, NULL, NULL),

    -- Analysis steps
    ('Model Evaluation', 'container', 'bar-chart', 'analysis', 'python:3.10',
     '["python", "evaluate.py"]'::jsonb, '[]'::jsonb,
     '[{"name":"model_path","type":"string","description":"Path to model","required":true},{"name":"data_path","type":"string","description":"Path to evaluation data","required":true}]'::jsonb,
     '[{"name":"evaluation","type":"artifact","description":"Evaluation results JSON","path":"/output/evaluation.json"}]'::jsonb,
     '{}'::jsonb, '{"gpu":1,"memory":"4Gi","cpu":"2"}'::jsonb, false, NULL, NULL),

    ('Result Collection', 'container', 'check-circle', 'analysis', 'cogninexus/result-collector:latest',
     '["collect"]'::jsonb, '[]'::jsonb,
     '[{"name":"workflow_id","type":"string","description":"Workflow ID","required":true}]'::jsonb,
     '[{"name":"results","type":"artifact","description":"Collected results","path":"/output/results.json"}]'::jsonb,
     '{}'::jsonb, '{"memory":"2Gi","cpu":"1"}'::jsonb, false, NULL, NULL)
) AS v(name, type, icon, category, image, command, args, parameters, outputs, env, resources, is_custom, tenant_id, created_by)
WHERE NOT EXISTS (
    SELECT 1 FROM workflow_step_definitions WHERE name = v.name
);

-- Display created tables and row counts
SELECT
    'workflow_step_definitions' as table_name,
    COUNT(*) as row_count
FROM workflow_step_definitions
UNION ALL
SELECT
    'workflow_analysis_results',
    COUNT(*)
FROM workflow_analysis_results
UNION ALL
SELECT
    'workflow_standards_comparisons',
    COUNT(*)
FROM workflow_standards_comparisons
UNION ALL
SELECT
    'workflow_optimization_suggestions',
    COUNT(*)
FROM workflow_optimization_suggestions;
