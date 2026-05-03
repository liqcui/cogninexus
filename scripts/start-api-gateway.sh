#!/usr/bin/env bash

# Start API Gateway Service
# Description: Launches the CogniNexus API Gateway with optional Consul integration

set -euo pipefail

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

echo -e "${BLUE}================================${NC}"
echo -e "${BLUE}  CogniNexus API Gateway Startup${NC}"
echo -e "${BLUE}================================${NC}"
echo

# Check if config file exists
CONFIG_FILE="$PROJECT_ROOT/configs/config.yaml"
if [ ! -f "$CONFIG_FILE" ]; then
    echo -e "${RED}✗ Config file not found: $CONFIG_FILE${NC}"
    exit 1
fi

# Check if routes file exists
ROUTES_FILE="$PROJECT_ROOT/configs/gateway-routes.yaml"
if [ ! -f "$ROUTES_FILE" ]; then
    echo -e "${RED}✗ Routes file not found: $ROUTES_FILE${NC}"
    exit 1
fi

echo -e "${GREEN}✓ Configuration files found${NC}"

# Check if Consul is enabled
CONSUL_ENABLED=$(grep "enabled:" "$CONFIG_FILE" | grep -A 10 "consul:" | grep "enabled:" | head -1 | awk '{print $2}')

if [ "$CONSUL_ENABLED" = "true" ]; then
    echo -e "${YELLOW}⚠ Consul is enabled${NC}"

    # Check if Consul is running
    CONSUL_ADDR=$(grep "address:" "$CONFIG_FILE" | grep -A 10 "consul:" | grep "address:" | head -1 | awk '{print $2}' | tr -d '"')

    if curl -s "http://$CONSUL_ADDR/v1/status/leader" > /dev/null 2>&1; then
        echo -e "${GREEN}✓ Consul is running at $CONSUL_ADDR${NC}"
    else
        echo -e "${RED}✗ Consul is not accessible at $CONSUL_ADDR${NC}"
        echo -e "${YELLOW}  Gateway will use static configuration as fallback${NC}"
    fi
else
    echo -e "${YELLOW}⚠ Consul is disabled - using static configuration only${NC}"
fi

# Get gateway port
GATEWAY_PORT="${GATEWAY_PORT:-8000}"

# Environment variables
export CONFIG_FILE="$CONFIG_FILE"
export GATEWAY_ROUTES_FILE="$ROUTES_FILE"
export GATEWAY_PORT="$GATEWAY_PORT"

echo
echo -e "${BLUE}Starting API Gateway...${NC}"
echo -e "  Port: ${GREEN}$GATEWAY_PORT${NC}"
echo -e "  Config: ${GREEN}$CONFIG_FILE${NC}"
echo -e "  Routes: ${GREEN}$ROUTES_FILE${NC}"
echo

# Build and run
cd "$PROJECT_ROOT/cmd/api-gateway"

if [ "${BUILD:-true}" = "true" ]; then
    echo -e "${BLUE}Building API Gateway...${NC}"
    go build -o "$PROJECT_ROOT/bin/api-gateway" .

    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✓ Build successful${NC}"
        echo

        # Run the gateway
        exec "$PROJECT_ROOT/bin/api-gateway"
    else
        echo -e "${RED}✗ Build failed${NC}"
        exit 1
    fi
else
    # Run without building (development mode)
    echo -e "${YELLOW}Running in development mode (go run)${NC}"
    echo
    exec go run main.go
fi
