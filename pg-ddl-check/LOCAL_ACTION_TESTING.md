# Using Local Action Directory with Act

This guide shows how to test the DDL check action from your local directory instead of from GitHub.

## Why Use Local Action?

✅ **Faster iteration** - No need to push action changes to GitHub  
✅ **Offline development** - Works without internet  
✅ **Action development** - Test changes to the action itself  
✅ **Debugging** - Easier to debug custom checks  

---

## Quick Start

### Method 1: Direct Relative Path (Simplest)

Since both projects are in `~/Projects/`, you can use a relative path directly:

```yaml
# ~/Projects/deposit/.github/workflows/act-test-local-action.yml

name: Test with Local Action

on: [push]

jobs:
  ddl-check:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout deposit repo
        uses: actions/checkout@v4
      
      - name: Checkout action repo
        uses: actions/checkout@v4
        with:
          repository: ytldigital/github-ytldigital-actions
          path: .action-repo
      
      - name: Check SQL with local action
        uses: ./.action-repo/pg-ddl-check
        with:
          sql-files: 'src/main/resources/db/migration/V*.sql'
```

**Run with:**
```bash
cd ~/Projects/deposit
act push -j ddl-check
```

---

## Method 2: Use Volume Mount (Best for Development)

Map your local action directory directly into the container:

### Step 1: Create workflow

```yaml
# ~/Projects/deposit/.github/workflows/act-local-dev.yml

name: Test Local Action (Dev)

on: [push]

jobs:
  test-local-action:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout deposit
        uses: actions/checkout@v4
      
      - name: Find SQL files
        id: find-sql
        run: |
          if [ -d "src/main/resources/db/migration" ]; then
            SQL_FILES=$(find src/main/resources/db/migration -name "V*.sql" | head -10 | tr '\n' ' ')
          else
            SQL_FILES=""
          fi
          echo "files=$SQL_FILES" >> $GITHUB_OUTPUT
          echo "Found: $SQL_FILES"
      
      - name: Check with local action
        uses: ../github-ytldigital-actions/pg-ddl-check@main
        with:
          sql-files: ${{ steps.find-sql.outputs.files }}
```

### Step 2: Run with volume mount

```bash
cd ~/Projects/deposit

# Map the action directory into the container
act push -j test-local-action \
  --bind \
  --volume ~/Projects/github-ytldigital-actions:/workspace/github-ytldigital-actions
```

---

## Method 3: Symlink Approach

Create a symlink to make the path cleaner:

```bash
cd ~/Projects/deposit
ln -s ../github-ytldigital-actions .local-actions
```

Then in workflow:
```yaml
- name: Use local action
  uses: ./.local-actions/pg-ddl-check
  with:
    sql-files: 'src/main/resources/db/migration/*.sql'
```

**Note:** Add `.local-actions` to `.gitignore`:
```bash
echo ".local-actions" >> .gitignore
```

---

## Complete Example for Deposit Project

### Create this workflow:

```bash
cd ~/Projects/deposit

cat > .github/workflows/local-action-test.yml << 'EOF'
name: DDL Check - Local Action

on: [push, pull_request]

jobs:
  ddl-check-local:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout deposit repository
        uses: actions/checkout@v4
        with:
          path: deposit
      
      - name: Checkout action repository
        uses: actions/checkout@v4
        with:
          repository: ytldigital/github-ytldigital-actions
          path: actions
          # For local testing, act will use local files automatically
      
      - name: Find migration files
        id: migrations
        working-directory: deposit
        run: |
          echo "🔍 Finding Flyway migrations..."
          
          MIGRATION_DIR="src/main/resources/db/migration"
          if [ -d "$MIGRATION_DIR" ]; then
            # Get first 10 for testing
            FILES=$(find "$MIGRATION_DIR" -name "V*.sql" -type f | sort | head -10 | tr '\n' ' ')
            COUNT=$(echo "$FILES" | wc -w | tr -d ' ')
          else
            FILES=""
            COUNT=0
          fi
          
          echo "files=$FILES" >> $GITHUB_OUTPUT
          echo "count=$COUNT" >> $GITHUB_OUTPUT
          echo "📊 Found $COUNT migration files"
      
      - name: Run DDL safety check (local action)
        if: steps.migrations.outputs.files != ''
        uses: ./actions/pg-ddl-check
        with:
          sql-files: ${{ steps.migrations.outputs.files }}
          fail-on-error: 'false'
      
      - name: Summary
        if: always()
        run: |
          echo "✅ Test completed using LOCAL action directory"
          echo "Files checked: ${{ steps.migrations.outputs.count }}"
EOF
```

### Run the test:

```bash
cd ~/Projects/deposit
act push -j ddl-check-local
```

---

## Testing Action Changes

When you modify the action code, test immediately:

### 1. Edit custom check:

```bash
cd ~/Projects/github-ytldigital-actions/pg-ddl-check
vim custom_checks/foreign_key_check.py
```

### 2. Test instantly:

```bash
cd ~/Projects/deposit
act push -j ddl-check-local
```

**No need to commit or push the action changes!**

---

## Directory Structure

```
~/Projects/
├── deposit/                              # Your project
│   ├── .github/workflows/
│   │   └── local-action-test.yml        # Workflow using local action
│   └── src/main/resources/db/migration/ # Your SQL files
│
└── github-ytldigital-actions/           # Action repository (local)
    └── pg-ddl-check/
        ├── action.yml                    # Action definition
        ├── custom_checks/                # Your custom rules
        │   ├── foreign_key_check.py     # Edit and test immediately
        │   └── unique_constraint_check.py
        └── examples/
```

---

## Act Configuration for Local Actions

Create `~/Projects/deposit/.actrc`:

```ini
# Use faster container
-P ubuntu-latest=catthehacker/ubuntu:act-latest

# Bind mount for better performance
--bind

# Enable verbose logging
--verbose

# Use local files when available
--use-gitignore=false
```

---

## Workflow Comparison

### Using GitHub Action (Default):
```yaml
uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
```
- ✅ Simple
- ❌ Requires internet
- ❌ Can't test action changes

### Using Local Action:
```yaml
uses: ./actions/pg-ddl-check
# or
uses: ./.action-repo/pg-ddl-check
```
- ✅ Works offline
- ✅ Test action changes instantly
- ✅ Faster iteration
- ⚠️ Need to checkout action repo

---

## Common Scenarios

### Scenario 1: Test Existing Action Locally

```bash
# Setup
cd ~/Projects/deposit
act push -j ddl-check-local

# Uses local copy of action from ../github-ytldigital-actions
```

### Scenario 2: Develop New Custom Check

```bash
# 1. Add new check
cd ~/Projects/github-ytldigital-actions/pg-ddl-check/custom_checks
vim my_new_check.py

# 2. Update __init__.py
vim __init__.py

# 3. Test immediately
cd ~/Projects/deposit
act push -j ddl-check-local

# 4. Iterate until working
# Edit -> Test -> Edit -> Test
```

### Scenario 3: Debug Why Check Fails

```bash
# Add debug prints to custom check
cd ~/Projects/github-ytldigital-actions/pg-ddl-check/custom_checks
vim foreign_key_check.py

# Add debugging:
print(f"DEBUG: Checking constraint type: {constraint.contype}")
print(f"DEBUG: Skip validation: {constraint.skip_validation}")

# Test and see debug output
cd ~/Projects/deposit
act push -j ddl-check-local --verbose
```

---

## Troubleshooting

### Issue: "Action not found"

**Symptom:**
```
Error: Unable to resolve action `./actions/pg-ddl-check`
```

**Solution:** Ensure the checkout step uses correct path:
```yaml
- uses: actions/checkout@v4
  with:
    repository: ytldigital/github-ytldigital-actions
    path: actions  # This must match the uses: path
```

### Issue: "Permission denied"

**Symptom:**
```
Error: EACCES: permission denied
```

**Solution:** Check file permissions:
```bash
chmod +x ~/Projects/github-ytldigital-actions/pg-ddl-check/action.yml
```

### Issue: Changes not reflected

**Symptom:** Modified action but still using old version

**Solution:** 
1. Clear act cache:
```bash
rm -rf ~/.cache/act
```

2. Use `--bind` flag:
```bash
act push -j ddl-check-local --bind
```

### Issue: "Python module not found"

**Symptom:** Custom checks not loading

**Solution:** Check the PYTHONPATH in action.yml is correct:
```yaml
export PYTHONPATH="${{ runner.temp }}:$PYTHONPATH"
```

---

## Performance Comparison

| Method | First Run | Subsequent Runs | Internet Required |
|--------|-----------|-----------------|-------------------|
| GitHub action | ~2 min | ~2 min | Yes ✅ |
| Local action | ~1 min | ~30 sec | No ❌ |
| Local + bind | ~1 min | ~20 sec | No ❌ |

---

## Best Practices

1. **Use local action for:**
   - Developing new custom checks
   - Debugging action issues
   - Testing action changes before pushing
   - Offline development

2. **Use GitHub action for:**
   - Production CI/CD
   - Final validation before merge
   - Team consistency

3. **Workflow pattern:**
   ```
   Develop locally → Test with local action → 
   Push to GitHub → Test with GitHub action → Merge
   ```

---

## Quick Reference Commands

```bash
# Setup once
cd ~/Projects/deposit
cat > .github/workflows/local-action.yml << 'EOF'
name: Local Action Test
on: [push]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          path: deposit
      - uses: actions/checkout@v4
        with:
          repository: ytldigital/github-ytldigital-actions
          path: actions
      - uses: ./actions/pg-ddl-check
        with:
          sql-files: 'deposit/src/main/resources/db/migration/*.sql'
EOF

# Test with local action
act push -j test

# Test with verbose output
act push -j test --verbose

# Clear cache and retest
rm -rf ~/.cache/act && act push -j test
```

---

## Example: Full Development Cycle

```bash
# Day 1: Start new feature
cd ~/Projects/github-ytldigital-actions/pg-ddl-check/custom_checks
vim column_type_check.py  # Create new check

# Test it immediately
cd ~/Projects/deposit
act push -j ddl-check-local

# Fix bugs
cd ~/Projects/github-ytldigital-actions/pg-ddl-check/custom_checks
vim column_type_check.py  # Fix issue

# Re-test
cd ~/Projects/deposit
act push -j ddl-check-local

# When satisfied, commit action changes
cd ~/Projects/github-ytldigital-actions
git add .
git commit -m "Add column type check"
git push

# Now test in deposit with real migrations
cd ~/Projects/deposit
# Create SQL migration
vim src/main/resources/db/migration/V1.999__test.sql

# Test locally
act push -j ddl-check-local

# Create PR
git add .
git commit -m "Add migration"
git push origin feature-branch
```

---

## Resources

- Main guide: [ACT_TESTING_GUIDE.md](./ACT_TESTING_GUIDE.md)
- Quick ref: [ACT_QUICK_REF.md](./ACT_QUICK_REF.md)
- Action development: See `custom_checks/` directory
