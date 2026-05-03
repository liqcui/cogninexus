-- Add cpu_cores and memory_gb columns to jobs table
-- These columns are required by the job-manager-service code

ALTER TABLE jobs ADD COLUMN IF NOT EXISTS cpu_cores INTEGER DEFAULT 1;
ALTER TABLE jobs ADD COLUMN IF NOT EXISTS memory_gb INTEGER DEFAULT 4;

-- Add indexes for resource-based queries
CREATE INDEX IF NOT EXISTS idx_jobs_cpu_cores ON jobs(cpu_cores);
CREATE INDEX IF NOT EXISTS idx_jobs_memory_gb ON jobs(memory_gb);

-- Add comment for documentation
COMMENT ON COLUMN jobs.cpu_cores IS 'Number of CPU cores requested for the job';
COMMENT ON COLUMN jobs.memory_gb IS 'Memory in GB requested for the job';
