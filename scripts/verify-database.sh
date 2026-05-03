#!/bin/bash
# CogniNexus Database Verification Script
# Ensures all migrations and fixes have been applied correctly

set -e

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Database configuration
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_USER=${DB_USER:-postgres}
DB_NAME=${DB_NAME:-cogninexus}
DB_PASSWORD=${DB_PASSWORD:-}

echo -e "${GREEN}=== CogniNexus Database Verification ===${NC}"
echo ""
echo "Target Database:"
echo "  Host:     $DB_HOST:$DB_PORT"
echo "  Database: $DB_NAME"
echo "  User:     $DB_USER"
echo ""

# Test database connection
echo "Testing database connection..."
if ! PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "SELECT 1" > /dev/null 2>&1; then
    echo -e "${RED}❌ Failed to connect to database${NC}"
    exit 1
fi
echo -e "${GREEN}✅ Database connection successful${NC}"
echo ""

# Check migrations
echo "Checking migration history..."
MIGRATION_COUNT=$(PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c \
    "SELECT COUNT(*) FROM schema_migrations" 2>/dev/null || echo "0")

if [ "$MIGRATION_COUNT" -eq 0 ]; then
    echo -e "${RED}❌ No migrations found! Run ./scripts/apply-migrations.sh${NC}"
    exit 1
fi

echo -e "${GREEN}✅ Found $MIGRATION_COUNT migrations${NC}"
echo ""
echo "Migration history:"
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c \
    "SELECT version, applied_at, description FROM schema_migrations ORDER BY version;"
echo ""

# Check if migration 007 (critical fix) is applied
MIGRATION_007=$(PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c \
    "SELECT COUNT(*) FROM schema_migrations WHERE version = '007_add_job_resource_columns';")

if [ "$MIGRATION_007" -eq 0 ]; then
    echo -e "${RED}❌ Critical migration 007_add_job_resource_columns is missing!${NC}"
    echo "This migration adds cpu_cores and memory_gb columns to jobs table."
    echo "Run: DB_PASSWORD=\"\" ./scripts/apply-migrations.sh"
    exit 1
fi
echo -e "${GREEN}✅ Critical migration 007 is applied${NC}"
echo ""

# Verify jobs table schema
echo "Verifying jobs table schema..."
CPU_CORES_COLUMN=$(PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c \
    "SELECT column_name FROM information_schema.columns
     WHERE table_name = 'jobs' AND column_name = 'cpu_cores';")

MEMORY_GB_COLUMN=$(PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c \
    "SELECT column_name FROM information_schema.columns
     WHERE table_name = 'jobs' AND column_name = 'memory_gb';")

if [ -z "$CPU_CORES_COLUMN" ] || [ -z "$MEMORY_GB_COLUMN" ]; then
    echo -e "${RED}❌ Jobs table missing required columns (cpu_cores or memory_gb)${NC}"
    echo "Run: psql -h $DB_HOST -U $DB_USER -d $DB_NAME -f migrations/007_add_job_resource_columns.up.sql"
    exit 1
fi
echo -e "${GREEN}✅ Jobs table has required columns (cpu_cores, memory_gb)${NC}"

# Verify indexes
echo ""
echo "Verifying indexes..."
CPU_CORES_INDEX=$(PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c \
    "SELECT indexname FROM pg_indexes WHERE tablename = 'jobs' AND indexname = 'idx_jobs_cpu_cores';")

MEMORY_GB_INDEX=$(PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c \
    "SELECT indexname FROM pg_indexes WHERE tablename = 'jobs' AND indexname = 'idx_jobs_memory_gb';")

if [ -z "$CPU_CORES_INDEX" ] || [ -z "$MEMORY_GB_INDEX" ]; then
    echo -e "${YELLOW}⚠️  Missing indexes on cpu_cores or memory_gb${NC}"
else
    echo -e "${GREEN}✅ Indexes on cpu_cores and memory_gb exist${NC}"
fi

# Check sample data
echo ""
echo "Checking sample data..."
JOB_COUNT=$(PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c \
    "SELECT COUNT(*) FROM jobs WHERE id::text LIKE '50000000%';")

if [ "$JOB_COUNT" -eq 0 ]; then
    echo -e "${YELLOW}⚠️  No sample jobs found. You may want to run: ./scripts/seed-data.sh${NC}"
else
    echo -e "${GREEN}✅ Found $JOB_COUNT sample jobs${NC}"
    echo ""
    echo "Sample jobs (with resource columns):"
    PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c \
        "SELECT id, name, cpu_cores, memory_gb, gpu_count, status FROM jobs WHERE id::text LIKE '50000000%' LIMIT 3;"
fi

echo ""
echo -e "${GREEN}=== Verification Complete ===${NC}"
echo ""
echo "Summary:"
echo "  ✅ Database connection: OK"
echo "  ✅ Migrations applied: $MIGRATION_COUNT"
echo "  ✅ Critical migration 007: Applied"
echo "  ✅ Jobs table schema: Correct"
echo "  ✅ Sample data: $JOB_COUNT jobs"
echo ""
echo "Database is ready for use!"
