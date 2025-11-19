# Act Testing Quick Reference

## One-Command Setup

```bash
cd ~/Projects/github-ytldigital-actions/pg-ddl-check
./setup-act-test.sh
```

This will set up everything in your `~/Projects/deposit` project.

---

## Manual Testing Steps

### 1. Install act (one time)
```bash
brew install act
```

### 2. Test in deposit project
```bash
cd ~/Projects/deposit
./test-ddl-local.sh
```

OR manually:
```bash
cd ~/Projects/deposit
act push -j ddl-check
```

---

## Common Commands

| Command | Description |
|---------|-------------|
| `act -l` | List all workflows and jobs |
| `act -j ddl-check` | Run specific job |
| `act --dryrun` | Show what would run without executing |
| `act --verbose` | Show detailed output |
| `act -W .github/workflows/act-ddl-test.yml` | Run specific workflow file |
| `act --list` | List available jobs |

---

## Project Structure After Setup

```
~/Projects/deposit/
├── .github/
│   └── workflows/
│       └── act-ddl-test.yml          # Test workflow
├── .actrc                             # Act configuration
├── test-ddl-local.sh                  # Helper script
├── test-migrations/                   # Test SQL files
│   ├── V999.1__test_safe_fk.sql      # Safe example
│   └── V999.2__test_unsafe_fk.sql    # Unsafe example (will fail)
└── src/main/resources/db/migration/  # Your real migrations
```

---

## Testing Scenarios

### Test All Migrations
```bash
cd ~/Projects/deposit
act push -j ddl-check
```

### Test Only Test Migrations
Edit `.github/workflows/act-ddl-test.yml`:
```yaml
sql-files: 'test-migrations/*.sql'
```

Then run:
```bash
act push -j ddl-check
```

### Test Specific File
```bash
# Create one-off workflow
cat > .github/workflows/test-one.yml << 'EOF'
name: Test One File
on: [push]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
        with:
          sql-files: 'test-migrations/V999.2__test_unsafe_fk.sql'
EOF

act push -j test
```

---

## Troubleshooting

### act not found
```bash
brew install act
```

### Docker not running
```bash
open -a Docker  # macOS
```

### Action not found
The action will be downloaded from GitHub. Make sure you have internet connection.

For offline testing, clone the action locally:
```bash
cd ~/Projects
git clone https://github.com/ytldigital/github-ytldigital-actions.git
```

Then use in workflow:
```yaml
uses: ../../github-ytldigital-actions/pg-ddl-check
```

### Slow execution
Use faster container:
```bash
act -P ubuntu-latest=catthehacker/ubuntu:act-latest -j ddl-check
```

Or add to `.actrc`:
```ini
-P ubuntu-latest=catthehacker/ubuntu:act-latest
```

---

## Expected Output

### ✅ Safe SQL (Passes)
```
🔍 Searching for Flyway migration files...
📊 Found 1 migration file(s) to check
  - test-migrations/V999.1__test_safe_fk.sql
✅ DDL safety check completed with 0 violations
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
📋 DDL Safety Check Summary
Status: passed
Violations: 0
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
```

### ❌ Unsafe SQL (Fails)
```
🔍 Searching for Flyway migration files...
📊 Found 1 migration file(s) to check
  - test-migrations/V999.2__test_unsafe_fk.sql
❌ Found 1 unsafe DDL operations

HIGH: Adding foreign key without NOT VALID can lock the table
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
📋 DDL Safety Check Summary
Status: failed
Violations: 1
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
```

---

## Real Workflow Integration

Once tested locally, add to production workflow:

```yaml
# .github/workflows/pr-check.yml
name: PR Checks

on:
  pull_request:
    branches: [main]

jobs:
  ddl-check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      
      - name: Get changed SQL files
        id: changed
        run: |
          FILES=$(git diff --name-only --diff-filter=ACMR \
            origin/${{ github.base_ref }}...HEAD | \
            grep 'src/main/resources/db/migration/.*\.sql$' || echo "")
          echo "files=$(echo $FILES | tr '\n' ' ')" >> $GITHUB_OUTPUT
      
      - uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
        if: steps.changed.outputs.files != ''
        with:
          sql-files: ${{ steps.changed.outputs.files }}
```

---

## Tips

1. **Start small**: Test with 1-2 SQL files first
2. **Use test files**: Don't test all migrations at once
3. **Check locally**: Always run `act` before pushing
4. **Fast iteration**: Use `--bind` flag for faster runs
5. **Clean cache**: `rm -rf ~/.cache/act` if issues persist

---

## Resources

- 📖 Full Guide: `ACT_TESTING_GUIDE.md`
- 🏃 Setup Script: `setup-act-test.sh`
- 📁 Examples: `examples/workflow-*.yml`
- 🔗 Act Docs: https://github.com/nektos/act
