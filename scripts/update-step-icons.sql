-- 更新步骤定义图标为Ant Design图标名称
-- 运行方式: psql -h localhost -p 5432 -U postgres -d cogninexus -f scripts/update-step-icons.sql

UPDATE workflow_step_definitions
SET icon = 'fire'
WHERE name = 'PyTorch Training';

UPDATE workflow_step_definitions
SET icon = 'thunderbolt'
WHERE name = 'TensorFlow Training';

UPDATE workflow_step_definitions
SET icon = 'dashboard'
WHERE name = 'GPU Benchmark';

UPDATE workflow_step_definitions
SET icon = 'experiment'
WHERE name = 'Model Performance Test';

UPDATE workflow_step_definitions
SET icon = 'database'
WHERE name = 'Data Preprocessing';

UPDATE workflow_step_definitions
SET icon = 'bar-chart'
WHERE name = 'Model Evaluation';

UPDATE workflow_step_definitions
SET icon = 'check-circle'
WHERE name = 'Result Collection';

-- 验证更新
SELECT name, icon, category FROM workflow_step_definitions ORDER BY category, name;
