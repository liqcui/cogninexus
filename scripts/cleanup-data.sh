#!/bin/bash

# Script to cleanup sample data from CogniNexus database

echo "========================================="
echo "CogniNexus - Cleanup Sample Data"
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

# Confirm deletion
read -p "⚠️  This will delete all sample data. Continue? (y/N) " -n 1 -r
echo ""
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo "Cleanup cancelled"
    exit 0
fi

# Get script directory
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"

# Execute the cleanup SQL script
echo "Removing sample data..."
PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -f "$SCRIPT_DIR/cleanup-sample-data.sql"

if [ $? -eq 0 ]; then
    echo ""
    echo "✅ Sample data cleaned up successfully!"
    echo ""
    echo "You can re-seed data with: ./scripts/seed-data.sh"
    echo ""
else
    echo ""
    echo "❌ Failed to cleanup sample data"
    exit 1
fi
