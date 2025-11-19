# Testing DDL Check Action Locally with Act

This guide shows how to test the DDL check action locally using [act](https://github.com/nektos/act) before pushing to GitHub.

## Prerequisites

### 1. Install act

**macOS (Homebrew):**
```bash
brew install act
```

**Linux:**
```bash
curl -s https://raw.githubusercontent.com/nektos/act/master/install.sh | sudo bash
```

**Windows (Chocolatey):**
```bash
choco install act-cli
```

### 2. Install Docker

Act requires Docker to run GitHub Actions locally:
```bash
# macOS
brew install --cask docker

# Or download from https://www.docker.com/products/docker-desktop
```

---

## Quick Start for ~/Projects/deposit

### Step 1: Create Test Workflow

Create a test workflow in your deposit project:

```bash
cd ~/Projects/deposit
mkdir -p .github/workflows
```

Create `.github/workflows/test-ddl-check.yml`:

```yaml
name: Test DDL Check Locally

on:
  push:
    branches: [main]
  pull_request:

jobs:
  test-ddl:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout code
        uses: actions/checkout@v4
        with:
          fetch-depth: 0
      
      - name: Get changed SQL files
        id: changed
        run: |
          # For local testing with act, check all migration files
          if [ -d "src/main/resources/db/migration" ]; then
            FILES=$(find src/main/resources/db/migration -name "*.sql" | tr '\n' ' ')
          else
            FILES=""
          fi
          echo "files=$FILES" >> $GITHUB_OUTPUT
          echo "Found SQL files: $FILES"
      
      - name: Check SQL migrations
        if: steps.changed.outputs.files != ''
        uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
        with:
          sql-files: ${{ steps.changed.outputs.files }}
```

### Step 2: Run with act

```bash
cd ~/Projects/deposit

# Run the workflow
act -j test-ddl

# Or run specific event
act push -j test-ddl
act pull_request -j test-ddl
```

---

## Testing Strategies

### Strategy 1: Test All Migration Files

Create `.github/workflows/act-test-all.yml`:

```yaml
name: Act Test - All Migrations

on: [push]

jobs:
  check-all:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Check all migrations
        uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
        with:
          sql-files: 'src/main/resources/db/migration/*.sql'
```

Run:
```bash
act -j check-all
```

### Strategy 2: Test Specific Files

Create test SQL files in your project:

```bash
mkdir -p ~/Projects/deposit/test-migrations
```

Create `test-migrations/test-unsafe-fk.sql`:
```sql
ALTER TABLE accounts 
ADD CONSTRAINT fk_customer 
FOREIGN KEY (customer_id) REFERENCES customers(id);
```

Create `.github/workflows/act-test-specific.yml`:
```yaml
name: Act Test - Specific Files

on: [push]

jobs:
  check-specific:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Test specific SQL file
        uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
        with:
          sql-files: 'test-migrations/*.sql'
          fail-on-error: 'false'
```

Run:
```bash
act -j check-specific
```

### Strategy 3: Test with Git Diff (Most Realistic)

Create `.github/workflows/act-test-git-diff.yml`:
```yaml
name: Act Test - Git Diff

on: 
  pull_request:

jobs:
  check-changed:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      
      - name: Get changed SQL files
        id: changed
        run: |
          # Simulate PR by comparing last 2 commits
          CHANGED=$(git diff --name-only HEAD~1 HEAD | grep '\.sql$' || echo "")
          
          if [ -z "$CHANGED" ]; then
            # Fallback: check recent migrations
            CHANGED=$(find src/main/resources/db/migration -name "*.sql" -mtime -7 | tr '\n' ' ')
          fi
          
          echo "files=$CHANGED" >> $GITHUB_OUTPUT
          echo "Changed files: $CHANGED"
      
      - name: Check changed files
        if: steps.changed.outputs.files != ''
        uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
        with:
          sql-files: ${{ steps.changed.outputs.files }}
```

Run:
```bash
act pull_request -j check-changed
```

---

## Using Local Action Path (Recommended for Development)

If you're developing the action locally, you can test it directly:

### Step 1: Clone this repo next to your project

```bash
cd ~/Projects
git clone https://github.com/ytldigital/github-ytldigital-actions.git
```

### Step 2: Use relative path in workflow

Create `.github/workflows/act-test-local.yml` in deposit:
```yaml
name: Act Test - Local Action

on: [push]

jobs:
  test-local:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Checkout action repo
        uses: actions/checkout@v4
        with:
          repository: ytldigital/github-ytldigital-actions
          path: .github-actions
      
      - name: Check migrations with local action
        uses: ./.github-actions/pg-ddl-check
        with:
          sql-files: 'src/main/resources/db/migration/V1.*.sql'
```

Run:
```bash
cd ~/Projects/deposit
act -j test-local
```

---

## Act Configuration

### Create `.actrc` for Default Options

Create `~/.actrc` or `~/Projects/deposit/.actrc`:

```ini
# Use medium size container (faster than default)
-P ubuntu-latest=catthehacker/ubuntu:act-latest

# Bind mount for faster execution
--bind

# Enable verbose logging
--verbose

# Set default event
--defaultbranch main
```

### Common Act Options

```bash
# List available workflows
act -l

# List specific job
act -j test-ddl --list

# Dry run (show what would run)
act -j test-ddl --dryrun

# Use specific Docker image
act -j test-ddl -P ubuntu-latest=catthehacker/ubuntu:act-latest

# Pass secrets
act -j test-ddl --secret-file .env.local

# Verbose output
act -j test-ddl --verbose

# Use specific workflow file
act -j test-ddl -W .github/workflows/test-ddl-check.yml

# Set environment variables
act -j test-ddl --env KEY=value
```

---

## Complete Example for Deposit Project

### 1. Create the Test Workflow

```bash
cd ~/Projects/deposit
cat > .github/workflows/local-ddl-test.yml << 'EOF'
name: Local DDL Test

on: [push, pull_request]

jobs:
  ddl-check:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout deposit repo
        uses: actions/checkout@v4
        with:
          fetch-depth: 0
      
      - name: Find migration files
        id: find-sql
        run: |
          echo "Looking for SQL migrations..."
          
          # Find all Flyway migrations
          if [ -d "src/main/resources/db/migration" ]; then
            SQL_FILES=$(find src/main/resources/db/migration -name "V*.sql" | head -20 | tr '\n' ' ')
          else
            SQL_FILES=""
          fi
          
          echo "files=$SQL_FILES" >> $GITHUB_OUTPUT
          
          if [ -n "$SQL_FILES" ]; then
            echo "Found SQL files:"
            echo "$SQL_FILES" | tr ' ' '\n'
          else
            echo "No SQL files found"
          fi
      
      - name: Run DDL safety check
        if: steps.find-sql.outputs.files != ''
        uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
        with:
          sql-files: ${{ steps.find-sql.outputs.files }}
          fail-on-error: 'false'
      
      - name: Show results
        if: always()
        run: |
          echo "✅ DDL check completed!"
          echo "Check the logs above for any violations."
EOF
```

### 2. Run the Test

```bash
cd ~/Projects/deposit

# Run with act
act push -j ddl-check

# Or with verbose output
act push -j ddl-check --verbose

# Or dry run to see what will execute
act push -j ddl-check --dryrun
```

---

## Troubleshooting

### Issue: "Error: unable to get git repo"

**Solution:** Make sure you're in a git repository
```bash
cd ~/Projects/deposit
git status
```

### Issue: "Error: Cannot connect to the Docker daemon"

**Solution:** Start Docker Desktop
```bash
open -a Docker  # macOS
```

### Issue: Act is too slow

**Solution:** Use faster Docker images
```bash
act -j test-ddl -P ubuntu-latest=catthehacker/ubuntu:act-latest
```

### Issue: Action not found (ytldigital/github-ytldigital-actions)

**Solution:** Clone the action locally and use local path
```bash
cd ~/Projects
git clone https://github.com/ytldigital/github-ytldigital-actions.git

# Then in workflow, use relative path
uses: ../../github-ytldigital-actions/pg-ddl-check
```

### Issue: SQL files not found

**Solution:** Check the path is correct
```bash
# List your migration files
find ~/Projects/deposit -name "*.sql" -type f | grep migration

# Use the correct path in workflow
sql-files: 'src/main/resources/db/migration/*.sql'
```

### Issue: Python/ddlcheck not installing

**Solution:** Use a larger container
```bash
act -j test-ddl -P ubuntu-latest=catthehacker/ubuntu:full-latest
```

---

## Quick Reference

### Test a single SQL file
```bash
# Create test file
echo "ALTER TABLE users ADD CONSTRAINT fk_test FOREIGN KEY (id) REFERENCES test(id);" > /tmp/test.sql

# Test it
act -j test-ddl --env SQL_FILE=/tmp/test.sql
```

### Test with custom config
```bash
# Copy example config
cp ~/Projects/github-ytldigital-actions/pg-ddl-check/.ddlcheck.toml ~/Projects/deposit/

# Run with config
act -j test-ddl
```

### Clean up act cache
```bash
# Remove act cache
rm -rf ~/.cache/act

# Remove Docker containers
docker ps -a | grep act | awk '{print $1}' | xargs docker rm
```

---

## Advanced: CI/CD Pipeline Simulation

Test the full pipeline locally before pushing:

```bash
#!/bin/bash
# ~/Projects/deposit/test-pipeline.sh

echo "🧪 Testing DDL Check Pipeline Locally"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Run the DDL check
echo "1️⃣ Running DDL safety check..."
act push -j ddl-check

if [ $? -eq 0 ]; then
    echo "✅ DDL check passed!"
else
    echo "❌ DDL check failed!"
    exit 1
fi

echo ""
echo "✨ All checks passed! Ready to push."
```

Make it executable and run:
```bash
chmod +x ~/Projects/deposit/test-pipeline.sh
~/Projects/deposit/test-pipeline.sh
```

---

## Next Steps

1. ✅ Install act: `brew install act`
2. ✅ Create test workflow in `~/Projects/deposit/.github/workflows/`
3. ✅ Run: `act -j ddl-check`
4. ✅ Fix any violations found
5. ✅ Push to GitHub with confidence!

For more act documentation: https://github.com/nektos/act
