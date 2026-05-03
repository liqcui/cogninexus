#!/bin/bash

# CogniNexus Database Migration Script
# This script applies all pending SQL migrations to the database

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
DB_PASSWORD=${DB_PASSWORD:-postgres}

# Migration directory
MIGRATIONS_DIR="migrations"

echo -e "${GREEN}=== CogniNexus Database Migration ===${NC}"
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
    echo "Please check:"
    echo "  1. Database is running"
    echo "  2. Database credentials are correct"
    echo "  3. Network connectivity"
    exit 1
fi
echo -e "${GREEN}✅ Database connection successful${NC}"
echo ""

# Create migration tracking table if not exists
echo "Creating migration tracking table..."
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME > /dev/null 2>&1 << 'EOF'
CREATE TABLE IF NOT EXISTS schema_migrations (
    version VARCHAR(255) PRIMARY KEY,
    applied_at TIMESTAMP DEFAULT NOW(),
    description TEXT
);
EOF
echo -e "${GREEN}✅ Migration tracking table ready${NC}"
echo ""

# Function to check if migration is already applied
is_migration_applied() {
    local version=$1
    local result=$(PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c \
        "SELECT COUNT(*) FROM schema_migrations WHERE version = '$version'")
    if [ "$result" -eq 1 ]; then
        return 0  # Applied
    else
        return 1  # Not applied
    fi
}

# Function to record migration
record_migration() {
    local version=$1
    local description=$2
    PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c \
        "INSERT INTO schema_migrations (version, description) VALUES ('$version', '$description') ON CONFLICT DO NOTHING" > /dev/null
}

# Apply migrations
echo "Checking for pending migrations..."
applied_count=0
skipped_count=0
failed_count=0

for migration_file in $(ls $MIGRATIONS_DIR/*_*.up.sql 2>/dev/null | sort); do
    # Extract version from filename (e.g., 001_init_schema.up.sql -> 001_init_schema)
    filename=$(basename "$migration_file")
    version=$(echo "$filename" | sed 's/.up.sql$//')

    # Extract description from filename
    description=$(echo "$version" | sed 's/^[0-9]*_//' | tr '_' ' ')

    if is_migration_applied "$version"; then
        echo -e "${YELLOW}⊗ $version (already applied)${NC}"
        skipped_count=$((skipped_count + 1))
        continue
    fi

    echo ""
    echo -e "${GREEN}→ Applying: $version${NC}"
    echo "  Description: $description"
    echo "  File: $migration_file"

    if PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f "$migration_file" > /dev/null 2>&1; then
        record_migration "$version" "$description"
        echo -e "${GREEN}✅ $version applied successfully${NC}"
        applied_count=$((applied_count + 1))
    else
        echo -e "${RED}❌ Failed to apply $version${NC}"
        echo ""
        echo "Error output:"
        PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f "$migration_file"
        failed_count=$((failed_count + 1))

        echo ""
        echo -e "${RED}Migration failed! Stopping here.${NC}"
        echo "You may need to:"
        echo "  1. Review the error message above"
        echo "  2. Fix the migration file"
        echo "  3. Manually rollback if needed"
        echo "  4. Re-run this script"
        exit 1
    fi
done

echo ""
echo -e "${GREEN}=== Migration Summary ===${NC}"
echo "  Applied:  $applied_count"
echo "  Skipped:  $skipped_count"
echo "  Failed:   $failed_count"
echo ""

if [ $applied_count -eq 0 ] && [ $skipped_count -gt 0 ]; then
    echo -e "${GREEN}✅ All migrations are up to date${NC}"
elif [ $applied_count -gt 0 ]; then
    echo -e "${GREEN}✅ Successfully applied $applied_count migration(s)${NC}"
fi

# Show current schema version
echo ""
echo "Current migrations:"
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c \
    "SELECT version, applied_at, description FROM schema_migrations ORDER BY version"

echo ""
echo -e "${GREEN}✅ Database migration complete!${NC}"
