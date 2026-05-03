-- CogniNexus Sample Data Seed Script
-- Run after migrations: PGPASSWORD=cogninexus psql -h localhost -U cogninexus -d cogninexus -f scripts/seed-sample-data.sql

\echo '=== Starting Data Seed ==='
\echo ''

BEGIN;

-- Enable UUID extension if not already enabled
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ============================================================================
-- TENANTS
-- ============================================================================
\echo 'Seeding tenants...'
INSERT INTO tenants (id, name, status, gpu_quota, storage_quota_gb) VALUES
    ('11111111-1111-1111-1111-111111111111'::uuid, 'Acme Corporation', 'active', 100, 1000),
    ('22222222-2222-2222-2222-222222222222'::uuid, 'Tech Innovations Ltd', 'active', 50, 500),
    ('33333333-3333-3333-3333-333333333333'::uuid, 'AI Research Lab', 'active', 200, 2000)
ON CONFLICT (id) DO NOTHING;

-- ============================================================================
-- ROLES  
-- ============================================================================
\echo 'Seeding roles...'
INSERT INTO roles (id, name, description) VALUES
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa'::uuid, 'Administrator', 'Full system access'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb'::uuid, 'User', 'Standard user access'),
    ('cccccccc-cccc-cccc-cccc-cccccccccccc'::uuid, 'Viewer', 'Read-only access')
ON CONFLICT (id) DO NOTHING;

-- ============================================================================
-- PERMISSIONS (add missing ones)
-- ============================================================================
\echo 'Seeding permissions...'
INSERT INTO permissions (resource, action, description) VALUES
    ('billing', 'manage', 'Manage billing settings'),
    ('reports', 'view', 'View reports'),
    ('reports', 'manage', 'Manage reports'),
    ('ai', 'use', 'Use AI features')
ON CONFLICT (resource, action) DO NOTHING;

-- ============================================================================
-- ROLE PERMISSIONS
-- ============================================================================
\echo 'Seeding role permissions...'
-- Get actual permission IDs and assign to roles
-- Admin role gets all permissions
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'Administrator'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- User role gets view permissions
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'User'
  AND p.action IN ('view', 'use', 'list')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Viewer role gets only view permissions
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'Viewer'
  AND p.action = 'view'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- ============================================================================
-- USERS (password: 'password123', bcrypt cost 10)
-- ============================================================================
\echo 'Seeding users...'
INSERT INTO users (id, tenant_id, username, email, password_hash, status) VALUES
    ('aaaaaaaa-1111-1111-1111-111111111111'::uuid, '11111111-1111-1111-1111-111111111111', 'admin', 'admin@acme.com', '$2a$10$Vy2ykgW2LjSFX86cXD4UAeogPutro64.idp2OkwAU4IAOhWaq6gPG', 'active'),
    ('bbbbbbbb-1111-1111-1111-111111111111'::uuid, '11111111-1111-1111-1111-111111111111', 'john.doe', 'john@acme.com', '$2a$10$Vy2ykgW2LjSFX86cXD4UAeogPutro64.idp2OkwAU4IAOhWaq6gPG', 'active'),
    ('cccccccc-2222-2222-2222-222222222222'::uuid, '22222222-2222-2222-2222-222222222222', 'jane.smith', 'jane@tech.com', '$2a$10$Vy2ykgW2LjSFX86cXD4UAeogPutro64.idp2OkwAU4IAOhWaq6gPG', 'active')
ON CONFLICT (id) DO NOTHING;

-- ============================================================================
-- USER ROLES
-- ============================================================================
\echo 'Seeding user roles...'
INSERT INTO user_roles (user_id, role_id) VALUES
    ('aaaaaaaa-1111-1111-1111-111111111111', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa'),
    ('bbbbbbbb-1111-1111-1111-111111111111', 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb'),
    ('cccccccc-2222-2222-2222-222222222222', 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb')
ON CONFLICT (user_id, role_id) DO NOTHING;

-- ============================================================================
-- LLM PROVIDERS (these already have correct defaults from migration)
-- ============================================================================
\echo 'LLM Providers already seeded from migration'

-- ============================================================================
-- GPU POOLS
-- ============================================================================
\echo 'Seeding GPU pools...'
INSERT INTO gpu_pools (id, tenant_id, name, total_gpus, allocated_gpus, priority) VALUES
    ('aaaaaaaa-aaaa-1111-1111-111111111111'::uuid, '11111111-1111-1111-1111-111111111111', 'Production Pool', 16, 4, 100),
    ('bbbbbbbb-bbbb-2222-2222-222222222222'::uuid, '22222222-2222-2222-2222-222222222222', 'Research Pool', 32, 8, 50)
ON CONFLICT (name, tenant_id) DO NOTHING;

-- ============================================================================
-- GPU NODES
-- ============================================================================
\echo 'Seeding GPU nodes...'
INSERT INTO gpu_nodes (id, name, gpu_count, gpu_model, driver_version, cuda_version, total_memory_gb, status) VALUES
    ('aaaaaaaa-1111-aaaa-aaaa-111111111111'::uuid, 'gpu-node-01', 4, 'NVIDIA A100', '535.54.03', '12.2', 320, 'ready'),
    ('bbbbbbbb-1111-aaaa-aaaa-111111111111'::uuid, 'gpu-node-02', 4, 'NVIDIA A100', '535.54.03', '12.2', 320, 'ready'),
    ('cccccccc-1111-aaaa-aaaa-111111111111'::uuid, 'gpu-node-03', 8, 'NVIDIA H100', '535.54.03', '12.2', 640, 'ready')
ON CONFLICT (name) DO NOTHING;

-- ============================================================================
-- WORKFLOW TEMPLATES
-- ============================================================================
\echo 'Seeding workflow templates...'
INSERT INTO workflow_templates (id, tenant_id, name, description, spec, is_public, created_by) VALUES
    ('11111111-aaaa-1111-aaaa-111111111111'::uuid, '11111111-1111-1111-1111-111111111111', 'GPU Benchmark', 'Standard GPU benchmarking workflow', '{"steps": [{"name": "benchmark", "type": "gpu-test"}]}', false, 'aaaaaaaa-1111-1111-1111-111111111111')
ON CONFLICT (id) DO NOTHING;

COMMIT;

-- ============================================================================
-- VERIFICATION
-- ============================================================================
\echo ''
\echo '=== Data Seed Complete ==='
\echo ''
\echo 'Record counts:'

SELECT 
    'tenants' as table_name, 
    COUNT(*)::integer as count 
FROM tenants
UNION ALL
SELECT 'users', COUNT(*)::integer FROM users
UNION ALL  
SELECT 'roles', COUNT(*)::integer FROM roles
UNION ALL
SELECT 'permissions', COUNT(*)::integer FROM permissions
UNION ALL
SELECT 'llm_providers', COUNT(*)::integer FROM llm_providers
UNION ALL
SELECT 'ai_model_stats', COUNT(*)::integer FROM ai_model_stats
UNION ALL
SELECT 'gpu_pools', COUNT(*)::integer FROM gpu_pools
UNION ALL
SELECT 'gpu_nodes', COUNT(*)::integer FROM gpu_nodes
ORDER BY table_name;

\echo ''
\echo '=== Sample Users (password: password123) ==='
SELECT username, email FROM users ORDER BY username;

\echo ''
\echo '=== Ready for Testing ==='
