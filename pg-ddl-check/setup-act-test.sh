#!/bin/bash
# Quick setup script for testing DDL check in deposit project with act
# Usage: ./setup-act-test.sh

set -e

DEPOSIT_DIR="$HOME/Projects/deposit"
ACTION_DIR="$HOME/Projects/github-ytldigital-actions"

echo "🔧 Setting up DDL check testing with act for deposit project"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Check if deposit project exists
if [ ! -d "$DEPOSIT_DIR" ]; then
    echo "❌ Deposit project not found at $DEPOSIT_DIR"
    exit 1
fi

echo "✅ Found deposit project at $DEPOSIT_DIR"

# Check if act is installed
if ! command -v act &> /dev/null; then
    echo "❌ act is not installed"
    echo "📦 Install with: brew install act"
    exit 1
fi

echo "✅ act is installed"

# Check if Docker is running
if ! docker info &> /dev/null; then
    echo "❌ Docker is not running"
    echo "🐳 Please start Docker Desktop"
    exit 1
fi

echo "✅ Docker is running"

# Create workflows directory
mkdir -p "$DEPOSIT_DIR/.github/workflows"
echo "✅ Created .github/workflows directory"

# Create test workflow
cat > "$DEPOSIT_DIR/.github/workflows/act-ddl-test.yml" << 'EOF'
name: DDL Safety Check (Act Test)

on: [push, pull_request]

jobs:
  ddl-check:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout code
        uses: actions/checkout@v4
        with:
          fetch-depth: 0
      
      - name: Find Flyway migrations
        id: find-migrations
        run: |
          echo "🔍 Searching for Flyway migration files..."
          
          MIGRATION_DIR="src/main/resources/db/migration"
          
          if [ -d "$MIGRATION_DIR" ]; then
            # Find all versioned migrations (limit to 10 for testing)
            SQL_FILES=$(find "$MIGRATION_DIR" -name "V*.sql" -type f | sort | head -10 | tr '\n' ' ')
            FILE_COUNT=$(echo "$SQL_FILES" | wc -w | tr -d ' ')
          else
            SQL_FILES=""
            FILE_COUNT=0
          fi
          
          echo "files=$SQL_FILES" >> $GITHUB_OUTPUT
          echo "count=$FILE_COUNT" >> $GITHUB_OUTPUT
          
          echo "📊 Found $FILE_COUNT migration file(s) to check"
          if [ -n "$SQL_FILES" ]; then
            echo "Files:"
            echo "$SQL_FILES" | tr ' ' '\n' | sed 's/^/  - /'
          fi
      
      - name: Run DDL safety check
        if: steps.find-migrations.outputs.files != ''
        id: ddl-check
        uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
        with:
          sql-files: ${{ steps.find-migrations.outputs.files }}
          fail-on-error: 'false'
      
      - name: Summary
        if: always()
        run: |
          echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
          echo "📋 DDL Safety Check Summary"
          echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
          echo "Files checked: ${{ steps.find-migrations.outputs.count }}"
          if [ -n "${{ steps.ddl-check.outputs.status }}" ]; then
            echo "Status: ${{ steps.ddl-check.outputs.status }}"
            echo "Violations: ${{ steps.ddl-check.outputs.violations }}"
          else
            echo "Status: Skipped (no SQL files)"
          fi
          echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
EOF

echo "✅ Created workflow: $DEPOSIT_DIR/.github/workflows/act-ddl-test.yml"

# Create .actrc for better defaults
cat > "$DEPOSIT_DIR/.actrc" << 'EOF'
# Act configuration for better performance
-P ubuntu-latest=catthehacker/ubuntu:act-latest
--bind
--artifact-server-path /tmp/artifacts
EOF

echo "✅ Created .actrc configuration"

# Create helper script
cat > "$DEPOSIT_DIR/test-ddl-local.sh" << 'EOF'
#!/bin/bash
# Helper script to test DDL checks locally with act

echo "🧪 Testing DDL checks locally with act"
echo ""

# Check if act is available
if ! command -v act &> /dev/null; then
    echo "❌ act is not installed. Install with: brew install act"
    exit 1
fi

# Run the workflow
echo "▶️  Running DDL check workflow..."
echo ""

act push -j ddl-check --verbose

EXIT_CODE=$?

echo ""
if [ $EXIT_CODE -eq 0 ]; then
    echo "✅ DDL check completed successfully!"
else
    echo "❌ DDL check failed with exit code $EXIT_CODE"
fi

exit $EXIT_CODE
EOF

chmod +x "$DEPOSIT_DIR/test-ddl-local.sh"
echo "✅ Created helper script: $DEPOSIT_DIR/test-ddl-local.sh"

# Create sample test migrations
mkdir -p "$DEPOSIT_DIR/test-migrations"

cat > "$DEPOSIT_DIR/test-migrations/V999.1__test_safe_fk.sql" << 'EOF'
-- Safe example: Adding foreign key with NOT VALID
ALTER TABLE test_orders 
ADD CONSTRAINT fk_test_customer 
FOREIGN KEY (customer_id) REFERENCES customers(id) 
NOT VALID;

-- Validate separately
ALTER TABLE test_orders 
VALIDATE CONSTRAINT fk_test_customer;
EOF

cat > "$DEPOSIT_DIR/test-migrations/V999.2__test_unsafe_fk.sql" << 'EOF'
-- Unsafe example: Adding foreign key WITHOUT NOT VALID
-- This should be flagged by the checker
ALTER TABLE test_orders 
ADD CONSTRAINT fk_test_unsafe 
FOREIGN KEY (product_id) REFERENCES products(id);
EOF

echo "✅ Created test migrations in $DEPOSIT_DIR/test-migrations/"

# Create local action workflow
cat > "$DEPOSIT_DIR/.github/workflows/act-local-action.yml" << 'EOF'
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
      
      - name: Checkout action repository (local)
        uses: actions/checkout@v4
        with:
          repository: ytldigital/github-ytldigital-actions
          path: actions
      
      - name: Find migration files
        id: migrations
        working-directory: deposit
        run: |
          echo "🔍 Finding Flyway migrations..."
          
          MIGRATION_DIR="src/main/resources/db/migration"
          if [ -d "$MIGRATION_DIR" ]; then
            FILES=$(find "$MIGRATION_DIR" -name "V*.sql" -type f | sort | head -10 | tr '\n' ' ')
            COUNT=$(echo "$FILES" | wc -w | tr -d ' ')
          else
            FILES=""
            COUNT=0
          fi
          
          echo "files=$FILES" >> $GITHUB_OUTPUT
          echo "count=$COUNT" >> $GITHUB_OUTPUT
          echo "📊 Found $COUNT migration files"
      
      - name: Run DDL check with local action
        if: steps.migrations.outputs.files != ''
        uses: ./actions/pg-ddl-check
        with:
          sql-files: ${{ steps.migrations.outputs.files }}
          fail-on-error: 'false'
      
      - name: Summary
        if: always()
        run: |
          echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
          echo "📋 DDL Check Summary (LOCAL ACTION)"
          echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
          echo "Files checked: ${{ steps.migrations.outputs.count }}"
          echo "Action source: Local (../github-ytldigital-actions)"
          echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
EOF

echo "✅ Created local action workflow: $DEPOSIT_DIR/.github/workflows/act-local-action.yml"

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "🎉 Setup complete!"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "📁 Files created:"
echo "   - .github/workflows/act-ddl-test.yml (uses GitHub action)"
echo "   - .github/workflows/act-local-action.yml (uses local action)"
echo "   - .actrc"
echo "   - test-ddl-local.sh"
echo "   - test-migrations/V999.1__test_safe_fk.sql"
echo "   - test-migrations/V999.2__test_unsafe_fk.sql"
echo ""
echo "🚀 To test with GitHub action:"
echo "   cd $DEPOSIT_DIR"
echo "   act push -j ddl-check"
echo ""
echo "🔧 To test with LOCAL action (for development):"
echo "   cd $DEPOSIT_DIR"
echo "   act push -j ddl-check-local"
echo ""
echo "   OR use helper:"
echo "   ./test-ddl-local.sh"
echo ""
echo "📚 For more options:"
echo "   - GitHub action: $ACTION_DIR/pg-ddl-check/ACT_TESTING_GUIDE.md"
echo "   - Local action:  $ACTION_DIR/pg-ddl-check/LOCAL_ACTION_TESTING.md"
