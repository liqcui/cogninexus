#!/bin/bash

# CogniNexus Build Verification Script
# This script verifies all services build successfully after the rename

set -e

echo "========================================="
echo "CogniNexus Build Verification"
echo "========================================="
echo ""

# Navigate to project root
cd "$(dirname "$0")/.."

echo "📁 Working directory: $(pwd)"
echo ""

# Step 1: Verify go.mod
echo "✓ Step 1: Verifying go.mod..."
MODULE=$(grep "^module" go.mod)
if [[ "$MODULE" == "module github.com/liqcui/cogninexus" ]]; then
    echo "  ✅ Module path correct: $MODULE"
else
    echo "  ❌ Module path incorrect: $MODULE"
    exit 1
fi
echo ""

# Step 2: Run go mod tidy
echo "✓ Step 2: Running go mod tidy..."
go mod tidy
echo "  ✅ Dependencies updated"
echo ""

# Step 3: Verify no old imports remain
echo "✓ Step 3: Checking for old import paths..."
OLD_IMPORTS=$(grep -r "github.com/liqcui/CogniNexus" --include="*.go" . 2>/dev/null | wc -l | tr -d ' ')
if [[ "$OLD_IMPORTS" == "0" ]]; then
    echo "  ✅ No old import paths found"
else
    echo "  ❌ Found $OLD_IMPORTS old import paths"
    grep -r "github.com/liqcui/CogniNexus" --include="*.go" .
    exit 1
fi
echo ""

# Step 4: Build all services
echo "✓ Step 4: Building all services..."
echo ""

SERVICES=(
    "auth-service"
    "gpu-resource-service"
    "scheduler-service"
    "workflow-service"
    "monitor-service"
    "billing-service"
    "job-manager-service"
    "ai-gateway-service"
    "tenant-service"
    "image-service"
    "audit-service"
)

BUILD_SUCCESS=0
BUILD_FAILED=0

for service in "${SERVICES[@]}"; do
    echo "  Building $service..."
    if go build -o bin/$service ./cmd/$service 2>&1 | grep -v "^#"; then
        echo "    ✅ $service built successfully"
        BUILD_SUCCESS=$((BUILD_SUCCESS + 1))
    else
        echo "    ❌ $service build failed"
        BUILD_FAILED=$((BUILD_FAILED + 1))
    fi
done

echo ""
echo "========================================="
echo "Build Summary"
echo "========================================="
echo "✅ Successful: $BUILD_SUCCESS"
echo "❌ Failed: $BUILD_FAILED"
echo ""

if [[ $BUILD_FAILED -eq 0 ]]; then
    echo "🎉 All services built successfully!"
    echo ""
    echo "Binary sizes:"
    ls -lh bin/ 2>/dev/null || echo "  (bin directory not yet created)"
    exit 0
else
    echo "⚠️  Some services failed to build"
    exit 1
fi
