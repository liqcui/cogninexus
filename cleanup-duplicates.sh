#!/bin/bash

echo "========================================"
echo "  Code Duplication Cleanup Script"
echo "  代码重复清理脚本"
echo "========================================"
echo

# Color codes
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Backup directory
BACKUP_DIR="backup/old-implementation-$(date +%Y%m%d-%H%M%S)"

echo "📋 This script will:"
echo "  1. Backup old implementation to: $BACKUP_DIR"
echo "  2. Remove duplicate wizard implementation"
echo "  3. Remove duplicate AI pages"
echo "  4. Clean up unused imports"
echo

read -p "Do you want to continue? (y/N) " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]
then
    echo "❌ Cancelled"
    exit 1
fi

echo
echo "📦 Creating backup..."
mkdir -p "$BACKUP_DIR/web/src/pages"
mkdir -p "$BACKUP_DIR/web/src/services"

# Backup old wizard page
if [ -f "web/src/pages/templates/[id]/wizard.tsx" ]; then
    echo "  Backing up: web/src/pages/templates/[id]/wizard.tsx"
    cp -r web/src/pages/templates "$BACKUP_DIR/web/src/pages/"
fi

# Backup AI pages
if [ -d "web/src/pages/ai" ]; then
    echo "  Backing up: web/src/pages/ai/"
    cp -r web/src/pages/ai "$BACKUP_DIR/web/src/pages/"
fi

# Backup old templates page
if [ -f "web/src/pages/templates/index.tsx" ]; then
    echo "  Backing up: web/src/pages/templates/index.tsx"
    cp web/src/pages/templates/index.tsx "$BACKUP_DIR/web/src/pages/templates/" 2>/dev/null || true
fi

# Backup test-loop pages
if [ -d "web/src/pages/test-loop" ]; then
    echo "  Backing up: web/src/pages/test-loop/"
    cp -r web/src/pages/test-loop "$BACKUP_DIR/web/src/pages/" 2>/dev/null || true
fi

echo -e "${GREEN}✅ Backup completed: $BACKUP_DIR${NC}"
echo

echo "🗑️  Removing duplicate implementations..."

# Remove old wizard page
if [ -f "web/src/pages/templates/[id]/wizard.tsx" ]; then
    echo "  Removing: web/src/pages/templates/[id]/wizard.tsx"
    rm -f web/src/pages/templates/[id]/wizard.tsx
    # Remove directory if empty
    rmdir web/src/pages/templates/[id] 2>/dev/null || true
    rmdir web/src/pages/templates 2>/dev/null || true
    echo -e "  ${GREEN}✅ Removed old wizard page${NC}"
fi

# Remove AI pages (they're integrated into workflows page now)
if [ -d "web/src/pages/ai" ]; then
    echo "  Removing: web/src/pages/ai/"
    rm -rf web/src/pages/ai
    echo -e "  ${GREEN}✅ Removed duplicate AI pages${NC}"
fi

# Remove templates page if it exists
if [ -f "web/src/pages/templates/index.tsx" ]; then
    echo "  Removing: web/src/pages/templates/index.tsx"
    rm -f web/src/pages/templates/index.tsx
    rmdir web/src/pages/templates 2>/dev/null || true
    echo -e "  ${GREEN}✅ Removed old templates page${NC}"
fi

# Remove test-loop pages (integrated into workflows)
if [ -d "web/src/pages/test-loop" ]; then
    echo "  Removing: web/src/pages/test-loop/"
    rm -rf web/src/pages/test-loop
    echo -e "  ${GREEN}✅ Removed old test-loop pages${NC}"
fi

# Clean up empty pages directory
if [ -d "web/src/pages" ]; then
    if [ -z "$(ls -A web/src/pages 2>/dev/null)" ]; then
        echo "  Removing empty pages directory"
        rmdir web/src/pages
        echo -e "  ${GREEN}✅ Removed empty pages directory${NC}"
    else
        echo -e "  ${YELLOW}⚠️  Pages directory not empty, keeping it${NC}"
        echo "     Remaining files:"
        ls -la web/src/pages
    fi
fi

echo
echo "🔧 Optimizing service dependencies..."

# Note: Service optimization should be done manually to avoid breaking changes
echo -e "  ${YELLOW}⚠️  Manual action required:${NC}"
echo "     - Update wizardService.ts to use templateService"
echo "     - Update testLoopService.ts to use templateService"
echo "     - Remove duplicate API call functions"
echo

echo "🧹 Cleaning up Next.js build cache..."
if [ -d "web/.next" ]; then
    rm -rf web/.next
    echo -e "  ${GREEN}✅ Removed .next build cache${NC}"
fi

echo
echo "========================================"
echo "  Cleanup Summary"
echo "========================================"
echo
echo -e "${GREEN}✅ Completed successfully!${NC}"
echo
echo "📊 Stats:"
echo "  - Backup location: $BACKUP_DIR"
echo "  - Files removed: Old wizard, AI pages, templates pages"
echo "  - Build cache cleared: .next"
echo
echo "📝 Next steps:"
echo "  1. Review changes: git status"
echo "  2. Test the application: npm run dev (in web/)"
echo "  3. Run tests: npm test"
echo "  4. Commit changes: git commit -m 'Remove duplicate implementations'"
echo
echo "💡 To restore from backup:"
echo "   cp -r $BACKUP_DIR/web/src/* web/src/"
echo
echo -e "${YELLOW}⚠️  Remember to manually update service dependencies!${NC}"
echo

# Create a summary file
cat > "$BACKUP_DIR/CLEANUP_SUMMARY.md" << EOF
# Cleanup Summary

## Date
$(date)

## Files Removed
- web/src/pages/templates/[id]/wizard.tsx (Old wizard implementation)
- web/src/pages/ai/* (Duplicate AI pages)
- web/src/pages/templates/index.tsx (Old templates page)
- web/src/pages/test-loop/* (Old test-loop pages)

## Files Backed Up
All removed files are backed up in this directory.

## Reason for Removal
These files were duplicates of the new App Router implementation:
- New wizard: web/src/components/WorkflowWizard.tsx
- New workflows page: web/src/app/dashboard/workflows/page.tsx
- Integrated all features into unified dashboard

## Migration Path
All functionality has been migrated to:
- Workflow creation wizard: Dashboard > Workflows > 创建向导
- AI features: Dashboard > Workflows > AI快速创建
- Template library: Dashboard > Workflows > 模板库

## To Restore
\`\`\`bash
cp -r $BACKUP_DIR/web/src/* web/src/
\`\`\`

## References
See CODE_DUPLICATION_ANALYSIS.md for detailed analysis.
EOF

echo "📄 Cleanup summary saved to: $BACKUP_DIR/CLEANUP_SUMMARY.md"
echo
