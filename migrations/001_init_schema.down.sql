-- Rollback initial schema

DROP TRIGGER IF EXISTS update_workflow_templates_updated_at ON workflow_templates;
DROP TRIGGER IF EXISTS update_workflows_updated_at ON workflows;
DROP TRIGGER IF EXISTS update_jobs_updated_at ON jobs;
DROP TRIGGER IF EXISTS update_gpu_pools_updated_at ON gpu_pools;
DROP TRIGGER IF EXISTS update_gpus_updated_at ON gpus;
DROP TRIGGER IF EXISTS update_gpu_nodes_updated_at ON gpu_nodes;
DROP TRIGGER IF EXISTS update_users_updated_at ON users;
DROP TRIGGER IF EXISTS update_tenants_updated_at ON tenants;

DROP FUNCTION IF EXISTS update_updated_at_column();

DROP TABLE IF EXISTS api_keys;
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS bills;
DROP TABLE IF EXISTS billing_records;
DROP TABLE IF EXISTS workflow_templates;
DROP TABLE IF EXISTS workflows;
DROP TABLE IF EXISTS jobs;
DROP TABLE IF EXISTS gpu_pools;
DROP TABLE IF EXISTS gpus;
DROP TABLE IF EXISTS gpu_nodes;
DROP TABLE IF EXISTS user_roles;
DROP TABLE IF EXISTS role_permissions;
DROP TABLE IF EXISTS permissions;
DROP TABLE IF EXISTS roles;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS tenants;

DROP EXTENSION IF EXISTS "uuid-ossp";
