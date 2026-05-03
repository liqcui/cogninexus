#!/bin/bash

# Start Platform Service (Consolidated: Auth + Tenant + Settings)
# This service combines auth-service, tenant-service, and settings-service

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}Starting Platform Service...${NC}"

# Change to project root
cd "$(dirname "$0")/.."

# Check if required services are running
echo -e "${YELLOW}Checking prerequisites...${NC}"

# Check PostgreSQL
if ! nc -z localhost 5432 2>/dev/null; then
    echo -e "${RED}Error: PostgreSQL is not running on localhost:5432${NC}"
    echo "Please start PostgreSQL first"
    exit 1
fi
echo -e "${GREEN}✓ PostgreSQL is running${NC}"

# Check Redis (optional)
if ! nc -z localhost 6379 2>/dev/null; then
    echo -e "${YELLOW}Warning: Redis is not running on localhost:6379${NC}"
    echo "Platform service will continue without Redis"
else
    echo -e "${GREEN}✓ Redis is running${NC}"
fi

# Build the service
echo -e "${YELLOW}Building platform-service...${NC}"
go build -o bin/platform-service ./cmd/platform-service

if [ $? -ne 0 ]; then
    echo -e "${RED}Build failed${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Build successful${NC}"

# Run database migrations (if needed)
if [ -f "scripts/migrate-db.sh" ]; then
    echo -e "${YELLOW}Running database migrations...${NC}"
    ./scripts/migrate-db.sh
fi

# Set environment variables
export SERVER_PORT=${SERVER_PORT:-8081}
export SERVER_MODE=${SERVER_MODE:-debug}
export DB_HOST=${DB_HOST:-localhost}
export DB_PORT=${DB_PORT:-5432}
export DB_NAME=${DB_NAME:-cogninexus}
export DB_USER=${DB_USER:-cogninexus}
export DB_PASSWORD=${DB_PASSWORD:-cogninexus}
export REDIS_ADDRESS=${REDIS_ADDRESS:-localhost:6379}
export JWT_SECRET=${JWT_SECRET:-"your-secret-key-change-in-production"}
export JWT_EXPIRATION=${JWT_EXPIRATION:-15}
export REFRESH_EXPIRATION=${REFRESH_EXPIRATION:-7}
export PASSWORD_BCRYPT_COST=${PASSWORD_BCRYPT_COST:-12}
export CONSUL_ENABLED=${CONSUL_ENABLED:-false}

echo -e "${GREEN}Configuration:${NC}"
echo "  Server Port: $SERVER_PORT"
echo "  Database: $DB_HOST:$DB_PORT/$DB_NAME"
echo "  Redis: $REDIS_ADDRESS"
echo "  Consul: $CONSUL_ENABLED"
echo ""

# Start the service
echo -e "${GREEN}Starting platform-service on port $SERVER_PORT...${NC}"
echo -e "${YELLOW}Modules: Auth + Tenant + Settings${NC}"
echo ""
echo "Health check: http://localhost:$SERVER_PORT/health"
echo "API Base URL: http://localhost:$SERVER_PORT/api/v1"
echo ""
echo "Available endpoints:"
echo "  - POST /api/v1/auth/login"
echo "  - POST /api/v1/auth/register"
echo "  - GET  /api/v1/auth/me"
echo "  - GET  /api/v1/tenants"
echo "  - GET  /api/v1/users"
echo "  - GET  /api/v1/settings/llm-providers"
echo ""
echo -e "${YELLOW}Press Ctrl+C to stop${NC}"
echo ""

./bin/platform-service
