# Testing with Act - Quick Visual Guide

## 🚀 Three Steps to Test Locally

```
1. Install → 2. Setup → 3. Test
   ┌────┐     ┌────┐     ┌────┐
   │brew│ →→→ │./  │ →→→ │act │
   │    │     │    │     │    │
   └────┘     └────┘     └────┘
```

## 📋 Complete Workflow

```
Local Development ──────→ Test with Act ──────→ Push to GitHub
                          (30 seconds)           (Auto-validated)

You write SQL             Act runs checks        CI runs checks
  ↓                         ↓                      ↓
Save file                 Get results            PR approved
  ↓                         ↓                      ↓
Run act                   Fix issues             Merge!
  ↓                         ↓
Pass locally ─────────────┘
```

## 💡 Why Test Locally?

| Without Act | With Act |
|-------------|----------|
| Write SQL → Push → Wait 3min → Fail → Fix → Push → Wait... | Write SQL → Test 30s → Fix → Test 30s → Pass → Push ✅ |

**Result: 10x faster feedback loop!**

## 🎯 Quick Commands

```bash
# Setup (once)
brew install act
cd ~/Projects/github-ytldigital-actions/pg-ddl-check
./setup-act-test.sh

# Test (daily)
cd ~/Projects/deposit
./test-ddl-local.sh

# Or manual
act push -j ddl-check
```

## 📚 Full Guides

- [ACT_TESTING_GUIDE.md](./ACT_TESTING_GUIDE.md) - Complete 10K guide
- [ACT_QUICK_REF.md](./ACT_QUICK_REF.md) - Command reference
- [GIT_DIFF_GUIDE.md](./GIT_DIFF_GUIDE.md) - Git integration
