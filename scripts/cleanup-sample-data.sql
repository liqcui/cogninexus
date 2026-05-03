-- Cleanup script for sample data
-- This script removes all sample data inserted by seed-sample-data.sql

-- Remove sample job logs
DELETE FROM job_logs WHERE job_id IN (
    '50000000-0000-0000-0000-000000000001',
    '50000000-0000-0000-0000-000000000002',
    '50000000-0000-0000-0000-000000000003'
);

-- Remove sample jobs
DELETE FROM jobs WHERE id IN (
    '50000000-0000-0000-0000-000000000001',
    '50000000-0000-0000-0000-000000000002',
    '50000000-0000-0000-0000-000000000003'
);

-- Remove sample workflow executions
DELETE FROM workflow_executions WHERE id IN (
    '40000000-0000-0000-0000-000000000001',
    '40000000-0000-0000-0000-000000000002',
    '40000000-0000-0000-0000-000000000003'
);

-- Remove sample workflow templates
DELETE FROM workflow_templates WHERE id IN (
    '30000000-0000-0000-0000-000000000001',
    '30000000-0000-0000-0000-000000000002',
    '30000000-0000-0000-0000-000000000003'
);

-- Remove sample GPU pools
DELETE FROM gpu_pools WHERE id IN (
    '20000000-0000-0000-0000-000000000001',
    '20000000-0000-0000-0000-000000000002',
    '20000000-0000-0000-0000-000000000003'
);

-- Remove sample user-role assignments
DELETE FROM user_roles WHERE user_id IN (
    '10000000-0000-0000-0000-000000000001',
    '10000000-0000-0000-0000-000000000002',
    '10000000-0000-0000-0000-000000000003',
    '10000000-0000-0000-0000-000000000004'
);

-- Remove sample users
DELETE FROM users WHERE id IN (
    '10000000-0000-0000-0000-000000000001',
    '10000000-0000-0000-0000-000000000002',
    '10000000-0000-0000-0000-000000000003',
    '10000000-0000-0000-0000-000000000004'
);

-- Remove sample tenants
DELETE FROM tenants WHERE id IN (
    '00000000-0000-0000-0000-000000000001',
    '00000000-0000-0000-0000-000000000002',
    '00000000-0000-0000-0000-000000000003'
);

-- Print summary
DO $$
BEGIN
    RAISE NOTICE '';
    RAISE NOTICE '============================================';
    RAISE NOTICE 'Sample Data Cleaned Up Successfully!';
    RAISE NOTICE '============================================';
    RAISE NOTICE '';
    RAISE NOTICE 'Remaining records:';
    RAISE NOTICE '  Tenants: %', (SELECT COUNT(*) FROM tenants);
    RAISE NOTICE '  Users: %', (SELECT COUNT(*) FROM users);
    RAISE NOTICE '  GPU Pools: %', (SELECT COUNT(*) FROM gpu_pools);
    RAISE NOTICE '  Workflow Templates: %', (SELECT COUNT(*) FROM workflow_templates);
    RAISE NOTICE '  Workflow Executions: %', (SELECT COUNT(*) FROM workflow_executions);
    RAISE NOTICE '  Jobs: %', (SELECT COUNT(*) FROM jobs);
    RAISE NOTICE '';
END $$;
