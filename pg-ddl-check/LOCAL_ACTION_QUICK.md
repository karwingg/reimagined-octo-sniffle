# Quick Guide: Testing with Local Action

## The Difference

### GitHub Action (Default)
```yaml
uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
```
→ Downloads from GitHub → Slower, needs internet

### Local Action (Development)
```yaml
uses: ./actions/pg-ddl-check
```
→ Uses local files → Faster, offline, test changes instantly

---

## Quick Start (3 Steps)

### 1. Setup (automatic)
```bash
cd ~/Projects/github-ytldigital-actions/pg-ddl-check
./setup-act-test.sh
```

### 2. Test with LOCAL action
```bash
cd ~/Projects/deposit
act push -j ddl-check-local
```

### 3. Edit action → Test instantly
```bash
# Edit custom check
vim ~/Projects/github-ytldigital-actions/pg-ddl-check/custom_checks/foreign_key_check.py

# Test immediately (no commit needed!)
cd ~/Projects/deposit
act push -j ddl-check-local
```

---

## Two Workflows Created

After running `setup-act-test.sh`, you get:

### 1. `act-ddl-test.yml` - Uses GitHub Action
```bash
cd ~/Projects/deposit
act push -j ddl-check
```
✅ Tests with published action  
⏱️ ~2 minutes  
🌐 Needs internet  

### 2. `act-local-action.yml` - Uses Local Action
```bash
cd ~/Projects/deposit
act push -j ddl-check-local
```
✅ Tests with local files  
⏱️ ~30 seconds (faster!)  
🔧 Perfect for action development  
📡 Works offline  

---

## Directory Structure

```
~/Projects/
├── deposit/                              
│   ├── .github/workflows/
│   │   ├── act-ddl-test.yml             ← GitHub action
│   │   └── act-local-action.yml         ← Local action ⭐
│   └── src/main/resources/db/migration/
│
└── github-ytldigital-actions/           
    └── pg-ddl-check/
        ├── action.yml
        └── custom_checks/
            ├── foreign_key_check.py     ← Edit this
            └── unique_constraint_check.py
```

---

## Use Cases

### Use GitHub Action When:
- ✅ Testing final workflow
- ✅ Running in real CI/CD
- ✅ Just checking SQL files

### Use Local Action When:
- 🔧 Developing custom checks
- 🐛 Debugging action issues
- ⚡ Want faster iteration
- 📡 Working offline

---

## Common Commands

```bash
# Test with GitHub action
cd ~/Projects/deposit
act push -j ddl-check

# Test with local action (faster)
cd ~/Projects/deposit
act push -j ddl-check-local

# Test with verbose output
act push -j ddl-check-local --verbose

# List all jobs
act -l
```

---

## Development Workflow

```
1. Edit action code
   vim ~/Projects/github-ytldigital-actions/pg-ddl-check/custom_checks/my_check.py

2. Test immediately
   cd ~/Projects/deposit
   act push -j ddl-check-local

3. Repeat until working
   Edit → Test → Edit → Test

4. No need to commit!
   Changes are tested from local files
```

---

## Complete Example

```bash
# Edit the foreign key check
cd ~/Projects/github-ytldigital-actions/pg-ddl-check/custom_checks
vim foreign_key_check.py

# Add debug line:
# print(f"DEBUG: Processing {sql}")

# Test with local action
cd ~/Projects/deposit
act push -j ddl-check-local --verbose

# See your debug output immediately!

# When done, commit the action changes
cd ~/Projects/github-ytldigital-actions
git add .
git commit -m "Improve foreign key check"
```

---

## Troubleshooting

### Actions not found?
Check both projects are in `~/Projects/`:
```bash
ls ~/Projects/deposit
ls ~/Projects/github-ytldigital-actions
```

### Changes not appearing?
Clear cache:
```bash
rm -rf ~/.cache/act
act push -j ddl-check-local
```

### Want to see what's happening?
Use verbose mode:
```bash
act push -j ddl-check-local --verbose
```

---

## Full Documentation

- 📖 Complete Guide: [LOCAL_ACTION_TESTING.md](./LOCAL_ACTION_TESTING.md)
- 🚀 Act Guide: [ACT_TESTING_GUIDE.md](./ACT_TESTING_GUIDE.md)
- 📋 Quick Ref: [ACT_QUICK_REF.md](./ACT_QUICK_REF.md)
