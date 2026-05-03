#!/bin/bash

# Script to seed sample data into CogniNexus database

echo "========================================="
echo "CogniNexus - Seed Sample Data"
echo "========================================="
echo ""

# Database connection details (from environment or defaults)
DB_HOST="${COGNINEXUS_DB_HOST:-localhost}"
DB_PORT="${COGNINEXUS_DB_PORT:-5432}"
DB_USER="${COGNINEXUS_DB_USER:-postgres}"
DB_PASSWORD="${COGNINEXUS_DB_PASSWORD:-postgres123}"
DB_NAME="${COGNINEXUS_DB_NAME:-cogninexus}"

echo "Database: $DB_HOST:$DB_PORT/$DB_NAME"
echo "User: $DB_USER"
echo ""

# Check if PostgreSQL is accessible
if ! PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -c "SELECT 1" > /dev/null 2>&1; then
    echo "❌ Cannot connect to PostgreSQL database"
    echo ""
    echo "Please ensure:"
    echo "  1. PostgreSQL is running"
    echo "  2. Database credentials are correct"
    echo "  3. If using Kubernetes, port-forward is active:"
    echo "     kubectl port-forward -n postgresql svc/postgresql 5432:5432"
    echo ""
    exit 1
fi

echo "✅ Database connection successful"
echo ""

# Get script directory
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"

# Execute the seed SQL script
echo "Inserting sample data..."
PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -f "$SCRIPT_DIR/seed-sample-data.sql"

if [ $? -eq 0 ]; then
    echo ""
    echo "✅ Sample data seeded successfully!"
    echo ""
    echo "You can now:"
    echo "  - Login with demo credentials (password: demo123)"
    echo "  - Test workflows and jobs"
    echo "  - Clean up with: ./scripts/cleanup-data.sh"
    echo ""
else
    echo ""
    echo "❌ Failed to seed sample data"
    exit 1
fi
