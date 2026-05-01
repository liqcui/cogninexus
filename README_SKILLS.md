# Karpathy Coding Guidelines - Quick Start

This project uses the **Andrej Karpathy coding guidelines** to reduce common LLM coding mistakes and improve code quality.

## Four Core Principles

### 1. 🤔 Think Before Coding
**Don't assume. Surface tradeoffs.**
- State assumptions explicitly
- Present multiple interpretations
- Push back when needed
- Ask when confused

### 2. ✂️ Simplicity First
**Minimum code. Nothing speculative.**
- No features beyond what's asked
- No premature abstractions
- 50 lines beats 200 lines
- Ask: "Would a senior say this is overcomplicated?"

### 3. 🎯 Surgical Changes
**Touch only what you must.**
- Don't improve adjacent code
- Match existing style
- Clean up only your own mess
- Every line traces to the request

### 4. ✅ Goal-Driven
**Define success. Verify results.**
- Transform tasks into verifiable goals
- State plan with verification steps
- Test-driven approach
- Strong criteria enable autonomy

## Quick Start

### Read the Guidelines
```bash
# Full guidelines with CogniNexus examples
cat CLAUDE.md

# Real-world examples
cat docs/EXAMPLES.md

# Integration details
cat KARPATHY_SKILLS_INTEGRATION.md
```

### Run Code Analysis
```bash
# Analyze codebase against Karpathy principles
./scripts/apply-karpathy-guidelines.sh

# View report
cat OPTIMIZATION_REPORT.md
```

## Current Status

Based on latest analysis:

| Metric | Current | Target | Status |
|--------|---------|--------|--------|
| Test Coverage | 2% | 70%+ | ⚠️ Need improvement |
| Documentation | 0% | 80%+ | ⚠️ Need improvement |
| Error Wrapping | 66% | 80%+ | ✅ Good |
| Large Files | 7 | <3 | ⚠️ Review needed |
| Deep Nesting | 0 | 0 | ✅ Excellent |

## Integration Points

### Files
- `/CLAUDE.md` - Main guidelines with CogniNexus context
- `/skills/karpathy-guidelines/SKILL.md` - Reusable skill definition
- `/docs/EXAMPLES.md` - 15+ real-world examples
- `/.claude-plugin/` - Claude Code plugin config
- `/scripts/apply-karpathy-guidelines.sh` - Analysis tool

### Workflow
1. **Before coding**: Read CLAUDE.md, state assumptions
2. **During coding**: Follow simplicity, make surgical changes
3. **After coding**: Run analysis script, verify tests
4. **In reviews**: Check against four principles

## Examples

### Simplicity First
```go
// ❌ Over-engineered (200 lines)
type GPUAllocationStrategy interface { /* ... */ }

// ✅ Simple (until needed)
func AllocateGPU(ctx context.Context, poolID string) (*GPU, error) {
    return FindFirstAvailableGPU(ctx, poolID)
}
```

### Surgical Changes
```diff
  // ❌ Drive-by refactoring
- if req.GPUCount <= 0 {
+ gpuCount := req.GetGPUCount()
+ if gpuCount <= 0 || gpuCount > 100 {

  // ✅ Surgical fix
- if req.GPUCount <= 0 {
+ if req.GPUCount == nil || *req.GPUCount <= 0 {
```

### Goal-Driven
```
❌ Vague: "I'll optimize the scheduler"

✅ Goal-Driven:
Goal: Reduce P95 latency from 5s to <1s

1. Add benchmark → Verify: 5.2s baseline
2. Profile code → Verify: 82% in ListGPUs()
3. Add cache → Verify: 0.8s P95, tests pass
4. Deploy staging → Verify: P95 <1s for 24h
```

## Resources

- **Full Documentation**: `/KARPATHY_SKILLS_INTEGRATION.md`
- **Project Guidelines**: `/CLAUDE.md`
- **Examples**: `/docs/EXAMPLES.md`
- **Analysis Report**: `/OPTIMIZATION_REPORT.md`
- **Original Source**: https://github.com/liqcui/andrej-karpathy-skills
- **Andrej's Tweet**: https://x.com/karpathy/status/2015883857489522876

## License

MIT (from original andrej-karpathy-skills repository)

---

**Quick Reference**: Read `/CLAUDE.md` → Code simply → Make surgical changes → Verify with tests → Run analysis script
