#!/bin/bash

# Duplicate Code Cleanup Script
# This script documents the cleanup performed on 2026-05-05
# Can be used as reference for future cleanup operations

set -e

echo "🧹 CogniNexus Duplicate Code Cleanup"
echo "===================================="
echo ""

# Color codes
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if we're in the project root
if [ ! -f "go.mod" ]; then
    echo -e "${RED}❌ Error: Must run from project root${NC}"
    exit 1
fi

echo "📊 Analyzing duplicate code..."
echo ""

# 1. Check for old Pages Router files
echo "1️⃣  Checking for old Pages Router files..."
if [ -d "web/src/pages/templates" ] || [ -d "web/src/pages/ai" ]; then
    echo -e "${YELLOW}⚠️  Found old Pages Router files${NC}"
    echo "   These should be removed (App Router is used instead)"
    ls -la web/src/pages/templates 2>/dev/null || true
    ls -la web/src/pages/ai 2>/dev/null || true
else
    echo -e "${GREEN}✅ No old Pages Router files found${NC}"
fi
echo ""

# 2. Check for duplicate API services
echo "2️⃣  Checking for duplicate API services..."
if [ -f "web/src/services/templateService.ts" ]; then
    echo -e "${YELLOW}⚠️  Found duplicate templateService.ts${NC}"
    echo "   Should use unified service in services/index.ts"
else
    echo -e "${GREEN}✅ No duplicate template service${NC}"
fi
echo ""

# 3. Check for duplicate helper functions
echo "3️⃣  Checking for duplicate helper functions..."
DUPLICATE_COUNT=$(grep -r "func.*getTenantID.*gin.Context" internal/workflow --include="*.go" | wc -l | tr -d ' ')
if [ "$DUPLICATE_COUNT" -gt 1 ]; then
    echo -e "${YELLOW}⚠️  Found $DUPLICATE_COUNT copies of getTenantID${NC}"
    grep -r "func.*getTenantID" internal/workflow --include="*.go" -n
else
    echo -e "${GREEN}✅ No duplicate getTenantID functions${NC}"
fi
echo ""

# 4. Verify backend builds
echo "4️⃣  Verifying backend build..."
if go build -o /tmp/test-build ./cmd/workflow-service >/dev/null 2>&1; then
    echo -e "${GREEN}✅ Backend builds successfully${NC}"
    rm /tmp/test-build
else
    echo -e "${RED}❌ Backend build failed${NC}"
    echo "   Run: go build ./cmd/workflow-service"
fi
echo ""

# 5. Check for TODO/placeholder implementations
echo "5️⃣  Checking for placeholder implementations..."
TODO_COUNT=$(grep -r "TODO.*not.*implement" internal/workflow/api --include="*.go" | wc -l | tr -d ' ')
if [ "$TODO_COUNT" -gt 0 ]; then
    echo -e "${YELLOW}⚠️  Found $TODO_COUNT placeholder implementations${NC}"
    grep -r "TODO.*not.*implement" internal/workflow/api --include="*.go" -n | head -5
else
    echo -e "${GREEN}✅ No placeholder implementations${NC}"
fi
echo ""

# Summary
echo "📋 Cleanup Summary"
echo "=================="
echo ""
echo "Files cleaned up on 2026-05-05:"
echo "  ❌ Deleted 6 files (~1,900 lines)"
echo "     - web/src/pages/templates/index.tsx"
echo "     - web/src/pages/templates/[id]/wizard.tsx"
echo "     - web/src/pages/ai/*.tsx (3 files)"
echo "     - web/src/services/templateService.ts"
echo ""
echo "  ✨ Created 1 file"
echo "     - internal/workflow/api/helpers.go"
echo ""
echo "  ✏️  Modified 2 files"
echo "     - web/src/services/index.ts"
echo "     - internal/workflow/api/loop_handler.go"
echo ""
echo "For full details, see: DUPLICATE_CODE_CLEANUP_COMPLETE.md"
echo ""
echo "✅ Analysis complete!"
