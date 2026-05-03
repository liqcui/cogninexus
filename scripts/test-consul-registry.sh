#!/bin/bash

# Consul Registry Test Script

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

cd "$PROJECT_ROOT"

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "  Consul Registry Test Suite"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# Check if Consul is running
if ! curl -s http://localhost:8500/v1/status/leader > /dev/null 2>&1; then
    echo "⚠️  Warning: Consul is not running on localhost:8500"
    echo ""
    echo "Integration tests will be skipped."
    echo "To run all tests, start Consul:"
    echo ""
    echo "  podman run -d --name=consul -p 8500:8500 \\"
    echo "    docker.io/hashicorp/consul:1.22.2 agent -dev -ui -client=0.0.0.0"
    echo ""
    echo "Running unit tests only..."
    echo ""
    SKIP_INTEGRATION=1
else
    echo "✅ Consul is running on localhost:8500"
    echo ""
    SKIP_INTEGRATION=0
fi

# Run unit tests
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "📝 Running Unit Tests"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

if [ $SKIP_INTEGRATION -eq 1 ]; then
    go test -v -short ./pkg/registry/
else
    go test -v ./pkg/registry/
fi

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "📊 Test Coverage"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

if [ $SKIP_INTEGRATION -eq 1 ]; then
    go test -short -coverprofile=coverage.out ./pkg/registry/
else
    go test -coverprofile=coverage.out ./pkg/registry/
fi

go tool cover -func=coverage.out

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "✅ Test Complete"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "HTML coverage report: coverage.out"
echo "View with: go tool cover -html=coverage.out"
echo ""
