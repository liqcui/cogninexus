-- Rollback: Remove cpu_cores and memory_gb columns from jobs table

DROP INDEX IF EXISTS idx_jobs_memory_gb;
DROP INDEX IF EXISTS idx_jobs_cpu_cores;

ALTER TABLE jobs DROP COLUMN IF EXISTS memory_gb;
ALTER TABLE jobs DROP COLUMN IF EXISTS cpu_cores;
