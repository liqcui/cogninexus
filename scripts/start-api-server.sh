#!/bin/bash

# CogniNexus API Server Startup Script

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

echo -e "${BLUE}🚀 Starting CogniNexus API Server...${NC}"
echo

# Check if .env file exists
if [ ! -f "${PROJECT_ROOT}/.env" ]; then
    echo -e "${YELLOW}⚠️  .env file not found. Creating from .env.example...${NC}"
    if [ -f "${PROJECT_ROOT}/.env.example" ]; then
        cp "${PROJECT_ROOT}/.env.example" "${PROJECT_ROOT}/.env"
        echo -e "${GREEN}✓ Created .env file. Please update it with your configuration.${NC}"
        echo -e "${RED}⚠️  Exiting. Please configure .env file and run again.${NC}"
        exit 1
    else
        echo -e "${RED}✗ .env.example not found!${NC}"
        exit 1
    fi
fi

# Load environment variables
export $(cat "${PROJECT_ROOT}/.env" | grep -v '^#' | xargs)

echo -e "${BLUE}📋 Configuration:${NC}"
echo -e "  Environment: ${GREEN}${ENV:-development}${NC}"
echo -e "  Port: ${GREEN}${PORT:-8000}${NC}"
echo -e "  Database: ${GREEN}${DB_HOST:-localhost}:${DB_PORT:-5432}/${DB_NAME:-cogninexus}${NC}"
echo -e "  AI Provider: ${GREEN}${AI_PROVIDER:-disabled}${NC}"
echo

# Check if database is accessible
echo -e "${BLUE}🔍 Checking database connection...${NC}"
if command -v psql &> /dev/null; then
    PGPASSWORD="${DB_PASSWORD}" psql -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" -d "${DB_NAME}" -c "SELECT 1" &> /dev/null
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✓ Database connection successful${NC}"
    else
        echo -e "${RED}✗ Cannot connect to database${NC}"
        echo -e "${YELLOW}  Please ensure PostgreSQL is running and credentials are correct${NC}"
        exit 1
    fi
else
    echo -e "${YELLOW}⚠️  psql not found, skipping database check${NC}"
fi
echo

# Run database migrations
echo -e "${BLUE}📊 Running database migrations...${NC}"
if [ -f "${PROJECT_ROOT}/scripts/migrate.sh" ]; then
    bash "${PROJECT_ROOT}/scripts/migrate.sh" up
    echo -e "${GREEN}✓ Migrations completed${NC}"
else
    echo -e "${YELLOW}⚠️  Migration script not found, skipping${NC}"
fi
echo

# Build the application
echo -e "${BLUE}🔨 Building application...${NC}"
cd "${PROJECT_ROOT}"
go build -o bin/api-server ./cmd/api-server/main.go
if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ Build successful${NC}"
else
    echo -e "${RED}✗ Build failed${NC}"
    exit 1
fi
echo

# Start the server
echo -e "${BLUE}🎯 Starting API server...${NC}"
echo -e "${GREEN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo

./bin/api-server

# Cleanup on exit
trap "echo -e '\n${YELLOW}🛑 Shutting down server...${NC}'" EXIT
