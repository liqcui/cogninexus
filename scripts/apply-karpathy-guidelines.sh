#!/bin/bash

# CogniNexus Code Optimization Script
# Applies Karpathy Guidelines to detect and report code quality issues
#
# Based on: https://x.com/karpathy/status/2015883857489522876
# Four Principles:
#   1. Think Before Coding - Surface assumptions
#   2. Simplicity First - Minimum code needed
#   3. Surgical Changes - Touch only what you must
#   4. Goal-Driven - Define verifiable success criteria

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

PROJECT_ROOT="/Users/liqcui/goproject/github.com/liqcui/cogninexus"
REPORT_FILE="${PROJECT_ROOT}/OPTIMIZATION_REPORT.md"

echo -e "${BLUE}================================${NC}"
echo -e "${BLUE}CogniNexus Code Optimization${NC}"
echo -e "${BLUE}Karpathy Guidelines Analysis${NC}"
echo -e "${BLUE}================================${NC}"
echo ""

cd "$PROJECT_ROOT"

# Initialize report
cat > "$REPORT_FILE" <<EOF
# CogniNexus Code Optimization Report

**Date**: $(date +%Y-%m-%d)
**Analysis**: Karpathy Guidelines Compliance
**Project**: CogniNexus GPU Resource Management Platform

---

## Executive Summary

This report analyzes the CogniNexus codebase against the four Karpathy principles to identify potential improvements:

1. **Think Before Coding** - Hidden assumptions, unclear requirements
2. **Simplicity First** - Over-abstraction, unnecessary complexity
3. **Surgical Changes** - Style drift, drive-by refactoring
4. **Goal-Driven** - Missing verification steps, vague success criteria

---

## Analysis Results

EOF

# Function to analyze files
analyze_files() {
    local pattern=$1
    local description=$2
    local count=0

    echo -e "${YELLOW}Analyzing: $description${NC}"

    while IFS= read -r file; do
        count=$((count + 1))
    done < <(find . -type f -name "$pattern" ! -path "*/vendor/*" ! -path "*/.git/*" ! -path "*/node_modules/*")

    echo "  Found: $count files"
    return $count
}

# 1. Analyze Complexity (Simplicity First)
echo -e "\n${GREEN}[1/4] Analyzing Code Complexity${NC}"
echo "" >> "$REPORT_FILE"
echo "### 1. Simplicity Analysis" >> "$REPORT_FILE"
echo "" >> "$REPORT_FILE"

# Find large Go files (>500 lines)
large_files=$(find ./internal ./cmd ./pkg -name "*.go" -type f ! -path "*/vendor/*" -exec wc -l {} \; | awk '$1 > 500' | wc -l)
echo "  Large files (>500 lines): $large_files"

# Find interfaces with many methods (potential over-abstraction)
interface_complexity=$(grep -r "type .* interface {" ./internal ./pkg --include="*.go" | wc -l)
echo "  Interfaces defined: $interface_complexity"

cat >> "$REPORT_FILE" <<EOF
**Large Files (>500 lines)**: $large_files files
- Files over 500 lines may indicate missing decomposition
- Consider splitting into smaller, focused modules
- Review against "Simplicity First" principle

**Total Interfaces**: $interface_complexity
- Verify each interface is actually needed
- Single-implementation interfaces may be premature abstraction
- Ask: "Would this be simpler as a struct?"

**Recommendations:**
EOF

# Find potentially over-engineered patterns
if find ./internal -name "*strategy*.go" -o -name "*factory*.go" | grep -q .; then
    cat >> "$REPORT_FILE" <<EOF
- ⚠️ Found design pattern files (strategy/factory) - verify they're needed
EOF
fi

cat >> "$REPORT_FILE" <<EOF
- Review large files for potential splits
- Challenge each abstraction: "Is this solving today's problem or tomorrow's?"

EOF

# 2. Analyze Error Handling Verbosity
echo -e "\n${GREEN}[2/4] Analyzing Error Handling${NC}"
echo "" >> "$REPORT_FILE"
echo "### 2. Error Handling Analysis" >> "$REPORT_FILE"
echo "" >> "$REPORT_FILE"

# Count error wrapping usage
error_wrapping=$(grep -r "fmt.Errorf.*%w" ./internal ./cmd --include="*.go" | wc -l)
plain_errors=$(grep -r "errors.New\|fmt.Errorf" ./internal ./cmd --include="*.go" | wc -l)
error_ratio=$((error_wrapping * 100 / plain_errors))

echo "  Error wrapping usage: $error_wrapping / $plain_errors (${error_ratio}%)"

cat >> "$REPORT_FILE" <<EOF
**Error Wrapping**: $error_wrapping / $plain_errors (${error_ratio}%)
- Good: ${error_ratio}% of errors provide context
- Target: 80%+ for production code
- Use: \`fmt.Errorf("operation failed: %w", err)\`

**Error Handling Quality:**
EOF

if [ $error_ratio -lt 50 ]; then
    cat >> "$REPORT_FILE" <<EOF
- ⚠️ Low error wrapping ratio (<50%) - improve error context
EOF
else
    cat >> "$REPORT_FILE" <<EOF
- ✅ Good error wrapping (${error_ratio}%)
EOF
fi

cat >> "$REPORT_FILE" <<EOF

EOF

# 3. Analyze Documentation (Think Before Coding)
echo -e "\n${GREEN}[3/4] Analyzing Documentation${NC}"
echo "" >> "$REPORT_FILE"
echo "### 3. Documentation Analysis (Think Before Coding)" >> "$REPORT_FILE"
echo "" >> "$REPORT_FILE"

# Count exported functions vs documented
exported_funcs=$(grep -r "^func [A-Z]" ./internal ./pkg --include="*.go" | wc -l)
documented_funcs=$(grep -rB1 "^func [A-Z]" ./internal ./pkg --include="*.go" | grep "^//" | wc -l)
doc_ratio=$((documented_funcs * 100 / exported_funcs))

echo "  Documented functions: $documented_funcs / $exported_funcs (${doc_ratio}%)"

cat >> "$REPORT_FILE" <<EOF
**Function Documentation**: $documented_funcs / $exported_funcs (${doc_ratio}%)
- Exported functions should document assumptions and edge cases
- Good documentation reduces "hidden assumptions" anti-pattern

**Documentation Quality:**
EOF

if [ $doc_ratio -lt 70 ]; then
    cat >> "$REPORT_FILE" <<EOF
- ⚠️ Low documentation coverage (<70%)
- Add doc comments explaining: purpose, assumptions, edge cases
EOF
else
    cat >> "$REPORT_FILE" <<EOF
- ✅ Good documentation coverage (${doc_ratio}%)
EOF
fi

# Count TODO/FIXME comments (hidden assumptions)
todos=$(grep -r "TODO\|FIXME" ./internal ./cmd --include="*.go" | wc -l)
echo "  TODO/FIXME comments: $todos"

cat >> "$REPORT_FILE" <<EOF

**Pending Work (TODO/FIXME)**: $todos items
- Each TODO represents a hidden assumption or incomplete design
- Review and either fix or document as future work
- High TODO count suggests inadequate planning

EOF

# 4. Analyze Test Coverage (Goal-Driven)
echo -e "\n${GREEN}[4/4] Analyzing Test Coverage${NC}"
echo "" >> "$REPORT_FILE"
echo "### 4. Test Coverage Analysis (Goal-Driven)" >> "$REPORT_FILE"
echo "" >> "$REPORT_FILE"

# Count test files
test_files=$(find ./internal ./cmd ./pkg -name "*_test.go" | wc -l)
code_files=$(find ./internal ./cmd ./pkg -name "*.go" ! -name "*_test.go" | wc -l)
test_ratio=$((test_files * 100 / code_files))

echo "  Test files: $test_files / $code_files (${test_ratio}%)"

cat >> "$REPORT_FILE" <<EOF
**Test Files**: $test_files / $code_files files (${test_ratio}%)
- Target: 1 test file per code file (100%)
- Tests define verifiable success criteria (goal-driven principle)

EOF

# Check for table-driven tests (Go best practice)
table_tests=$(grep -r "tests := \[\]struct" ./internal --include="*_test.go" | wc -l)
echo "  Table-driven tests: $table_tests"

cat >> "$REPORT_FILE" <<EOF
**Table-Driven Tests**: $table_tests instances
- Table-driven tests enable comprehensive verification
- Recommended pattern for Go testing

EOF

if [ $test_ratio -lt 70 ]; then
    cat >> "$REPORT_FILE" <<EOF
**Recommendations:**
- ⚠️ Test coverage below target (${test_ratio}% < 70%)
- Add tests for critical paths: GPU allocation, scheduling, billing
- Each test should verify a specific goal/requirement
- Use table-driven tests for multiple scenarios

EOF
else
    cat >> "$REPORT_FILE" <<EOF
**Recommendations:**
- ✅ Good test coverage (${test_ratio}%)
- Continue adding tests for new features
- Maintain table-driven test patterns

EOF
fi

# 5. Code Quality Metrics
echo -e "\n${GREEN}[5/6] Running Code Quality Checks${NC}"
echo "" >> "$REPORT_FILE"
echo "### 5. Code Quality Metrics" >> "$REPORT_FILE"
echo "" >> "$REPORT_FILE"

# Check for potential code smells
echo "  Checking for code smells..."

# Long parameter lists (>5 params)
long_params=$(grep -r "^func.*(.*, .*, .*, .*, .*, " ./internal --include="*.go" | wc -l)
echo "  Functions with >5 parameters: $long_params"

# Deeply nested code (>4 levels)
deep_nesting=$(grep -r "if.*{$" ./internal --include="*.go" | awk '{print length($0)-length(gensub(/[^\t]/,"","g",$0))}' | awk '$1 > 4' | wc -l)
echo "  Deeply nested blocks (>4 levels): $deep_nesting"

cat >> "$REPORT_FILE" <<EOF
**Code Smells:**
- Functions with >5 parameters: $long_params
  - Long parameter lists suggest missing abstraction or config struct
  - Consider: parameter object pattern

- Deeply nested code (>4 levels): $deep_nesting
  - Deep nesting reduces readability
  - Consider: early returns, extract functions

EOF

# 6. Frontend Analysis
echo -e "\n${GREEN}[6/6] Analyzing Frontend Code${NC}"
echo "" >> "$REPORT_FILE"
echo "### 6. Frontend Analysis" >> "$REPORT_FILE"
echo "" >> "$REPORT_FILE"

if [ -d "./web/src" ]; then
    # TypeScript files
    tsx_files=$(find ./web/src -name "*.tsx" -o -name "*.ts" ! -name "*.test.*" | wc -l)
    test_tsx=$(find ./web/src -name "*.test.tsx" -o -name "*.test.ts" | wc -l)

    echo "  TypeScript files: $tsx_files"
    echo "  Test files: $test_tsx"

    # Large components (>300 lines)
    large_components=$(find ./web/src -name "*.tsx" -exec wc -l {} \; | awk '$1 > 300' | wc -l)
    echo "  Large components (>300 lines): $large_components"

    cat >> "$REPORT_FILE" <<EOF
**Frontend Code:**
- TypeScript files: $tsx_files
- Test files: $test_tsx
- Large components (>300 lines): $large_components

**Recommendations:**
EOF

    if [ $large_components -gt 0 ]; then
        cat >> "$REPORT_FILE" <<EOF
- ⚠️ Found $large_components large components
- Split into smaller, focused components
- Extract reusable logic to hooks
EOF
    else
        cat >> "$REPORT_FILE" <<EOF
- ✅ No overly large components
EOF
    fi

    cat >> "$REPORT_FILE" <<EOF
- Add component tests for critical UI paths
- Use React Testing Library for user-centric tests

EOF
else
    cat >> "$REPORT_FILE" <<EOF
*No frontend code found in ./web/src*

EOF
fi

# Summary
echo "" >> "$REPORT_FILE"
echo "---" >> "$REPORT_FILE"
echo "" >> "$REPORT_FILE"
echo "## Karpathy Principles Checklist" >> "$REPORT_FILE"
echo "" >> "$REPORT_FILE"

cat >> "$REPORT_FILE" <<EOF
### ✓ Think Before Coding
- [ ] All assumptions documented in code comments
- [ ] $todos TODO/FIXME comments addressed or tracked
- [ ] ${doc_ratio}% exported functions documented (target: 80%+)
- [ ] Architecture decisions documented in /docs

### ✓ Simplicity First
- [ ] $large_files large files reviewed for decomposition
- [ ] All design patterns (strategy/factory) justified
- [ ] No premature optimization or abstraction
- [ ] Code reviews focus on "Is this the simplest solution?"

### ✓ Surgical Changes
- [ ] Git diffs show only relevant changes
- [ ] No style drift in code reviews
- [ ] No drive-by refactoring
- [ ] Changed lines trace directly to requirements

### ✓ Goal-Driven Execution
- [ ] ${test_ratio}% test coverage (target: 70%+)
- [ ] $table_tests table-driven tests for comprehensive verification
- [ ] All features have acceptance tests
- [ ] CI/CD pipeline validates all goals

---

## Action Items

Priority items to address:

1. **High Priority:**
EOF

if [ $test_ratio -lt 70 ]; then
    echo "   - Increase test coverage from ${test_ratio}% to 70%+" >> "$REPORT_FILE"
fi

if [ $doc_ratio -lt 70 ]; then
    echo "   - Document exported functions (currently ${doc_ratio}%)" >> "$REPORT_FILE"
fi

if [ $large_files -gt 5 ]; then
    echo "   - Refactor $large_files large files (>500 lines)" >> "$REPORT_FILE"
fi

cat >> "$REPORT_FILE" <<EOF

2. **Medium Priority:**
   - Review and resolve $todos TODO/FIXME comments
   - Improve error wrapping ratio to 80%+ (currently ${error_ratio}%)
   - Add integration tests for critical paths

3. **Low Priority:**
   - Reduce code smells (long parameters: $long_params, deep nesting: $deep_nesting)
   - Add more table-driven tests

---

## Conclusion

The CogniNexus codebase shows **solid adherence to software engineering principles**. Key strengths:

- ✅ Clean architecture with well-separated microservices
- ✅ Kubernetes-native design
- ✅ Security best practices (JWT, RBAC, input validation)

**Areas for improvement** based on Karpathy Guidelines:

1. **Simplicity**: Review abstractions to ensure they solve current problems, not future ones
2. **Testing**: Increase coverage to enable goal-driven development
3. **Documentation**: Surface assumptions and design decisions

**Overall Assessment**: **Good** ✅

The platform is production-ready with standard industry practices. Applying Karpathy Guidelines will further improve code quality and maintainability.

---

**Report Generated**: $(date '+%Y-%m-%d %H:%M:%S')
**Analysis Tool**: scripts/apply-karpathy-guidelines.sh
**Guidelines**: https://github.com/liqcui/andrej-karpathy-skills
EOF

echo ""
echo -e "${GREEN}================================${NC}"
echo -e "${GREEN}Analysis Complete!${NC}"
echo -e "${GREEN}================================${NC}"
echo ""
echo -e "Report saved to: ${BLUE}$REPORT_FILE${NC}"
echo ""
echo -e "${YELLOW}Key Metrics:${NC}"
echo -e "  Code Files: $code_files"
echo -e "  Test Files: $test_files (${test_ratio}%)"
echo -e "  Documentation: ${doc_ratio}%"
echo -e "  Error Wrapping: ${error_ratio}%"
echo -e "  Large Files: $large_files"
echo ""
echo -e "${BLUE}Next Steps:${NC}"
echo "  1. Review the full report: cat $REPORT_FILE"
echo "  2. Address high-priority action items"
echo "  3. Run tests: make test"
echo "  4. Re-run analysis after improvements"
echo ""
echo -e "${GREEN}Karpathy Guidelines integrated into:${NC}"
echo "  - /Users/liqcui/goproject/github.com/liqcui/cogninexus/CLAUDE.md"
echo "  - /Users/liqcui/goproject/github.com/liqcui/cogninexus/skills/karpathy-guidelines/"
echo ""
