#!/bin/bash

# Quick port check and service registry validation
# Usage: ./scripts/port-check.sh [service_name|port]

SERVICE_REGISTRY="./scripts/service-registry"

# Build if not exists
if [ ! -f "$SERVICE_REGISTRY" ]; then
    echo "Building service-registry tool..."
    go build -o "$SERVICE_REGISTRY" cmd/service-registry/main.go
    chmod +x "$SERVICE_REGISTRY"
fi

# If argument provided, find specific service
if [ $# -eq 1 ]; then
    $SERVICE_REGISTRY find "$1"
    exit 0
fi

# Otherwise, show overview
echo "=== CogniNexus Services Overview ==="
echo ""

# Validate registry
echo "1. Registry Validation:"
if $SERVICE_REGISTRY validate 2>/dev/null; then
    echo "   ✅ No conflicts"
else
    echo "   ❌ Conflicts detected - run './scripts/service-registry validate' for details"
fi
echo ""

# Show active services
echo "2. Active Services:"
$SERVICE_REGISTRY active
echo ""

# Check for conflicts with running processes
echo "3. Port Conflicts:"
$SERVICE_REGISTRY conflicts
echo ""

echo "Commands:"
echo "  ./scripts/service-registry list      - List all services"
echo "  ./scripts/service-registry check     - Check port usage"
echo "  ./scripts/service-registry find NAME - Find service"
echo ""
echo "Documentation: SERVICE_REGISTRY.md"
