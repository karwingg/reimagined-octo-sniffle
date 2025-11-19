# Quick Start Guide

## Installation

Add this action to your workflow:

```yaml
- uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
  with:
    sql-files: 'migrations/*.sql'
```

## Common Patterns

### Check All Migration Files

```yaml
- uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
  with:
    sql-files: 'db/migrations/**/*.sql'
```

### Custom Configuration

Create `.ddlcheck.toml`:

```toml
[checks]
enabled = true
min_severity = "MEDIUM"

custom_checks = [
    "custom_checks.foreign_key_check.check_add_foreign_key",
    "custom_checks.unique_constraint_check.check_create_unique_constraint_not_valid",
]
```

Use in workflow:

```yaml
- uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
  with:
    sql-files: 'migrations/*.sql'
    config-file: '.ddlcheck.toml'
```

### Check Only Changed SQL Files (Git Diff)

Perfect for PR workflows - only check SQL files that changed:

```yaml
- name: Get changed SQL files
  id: changed-files
  run: |
    # Get list of changed SQL files
    if [ "${{ github.event_name }}" == "pull_request" ]; then
      # For PRs, compare against base branch
      CHANGED_FILES=$(git diff --name-only --diff-filter=ACMR origin/${{ github.base_ref }}...HEAD | grep '\.sql$' || echo "")
    else
      # For pushes, compare against previous commit
      CHANGED_FILES=$(git diff --name-only --diff-filter=ACMR HEAD^ HEAD | grep '\.sql$' || echo "")
    fi
    
    # Convert to space-separated list
    FILES_LIST=$(echo "$CHANGED_FILES" | tr '\n' ' ' | xargs)
    echo "files=$FILES_LIST" >> $GITHUB_OUTPUT
    echo "count=$(echo $CHANGED_FILES | wc -w)" >> $GITHUB_OUTPUT
    
    if [ -n "$FILES_LIST" ]; then
      echo "Changed SQL files:"
      echo "$CHANGED_FILES"
    else
      echo "No SQL files changed"
    fi

- name: Check changed SQL files
  if: steps.changed-files.outputs.files != ''
  uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
  with:
    sql-files: ${{ steps.changed-files.outputs.files }}
```

Alternative using `tj-actions/changed-files`:

```yaml
- name: Get changed SQL files
  id: changed-sql
  uses: tj-actions/changed-files@v40
  with:
    files: |
      **/*.sql
    separator: ' '

- name: Check changed SQL files
  if: steps.changed-sql.outputs.any_changed == 'true'
  uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
  with:
    sql-files: ${{ steps.changed-sql.outputs.all_changed_files }}
```

### Don't Fail Workflow (Report Only)

```yaml
- uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
  with:
    sql-files: 'migrations/*.sql'
    fail-on-error: 'false'
```

## Safe Migration Examples

### Foreign Keys

❌ **Unsafe:**
```sql
ALTER TABLE orders 
ADD CONSTRAINT fk_customer 
FOREIGN KEY (customer_id) REFERENCES customers(id);
```

✅ **Safe:**
```sql
-- Add without validation
ALTER TABLE orders 
ADD CONSTRAINT fk_customer 
FOREIGN KEY (customer_id) REFERENCES customers(id) 
NOT VALID;

-- Validate later
ALTER TABLE orders 
VALIDATE CONSTRAINT fk_customer;
```

### Unique Constraints

❌ **Unsafe:**
```sql
ALTER TABLE users 
ADD CONSTRAINT unique_email 
UNIQUE (email);
```

✅ **Safe:**
```sql
-- Add without validation
ALTER TABLE users 
ADD CONSTRAINT unique_email 
UNIQUE (email) 
NOT VALID;

-- Validate later
ALTER TABLE users 
VALIDATE CONSTRAINT unique_email;
```

### Indexes

❌ **Unsafe:**
```sql
CREATE INDEX idx_email ON users(email);
```

✅ **Safe:**
```sql
CREATE INDEX CONCURRENTLY idx_email ON users(email);
```

## Testing Locally

```bash
# Install ddlcheck
pip install ddlcheck

# Check a migration file
ddlcheck check migrations/001_add_fk.sql

# With custom config
ddlcheck check --config .ddlcheck.toml migrations/001_add_fk.sql
```

## Troubleshooting

### Custom Checks Not Running

Ensure `.ddlcheck.toml` includes:
```toml
custom_checks = [
    "custom_checks.foreign_key_check.check_add_foreign_key",
    "custom_checks.unique_constraint_check.check_create_unique_constraint_not_valid",
]
```

### Action Failing on Safe SQL

Check the severity level in `.ddlcheck.toml`:
```toml
min_severity = "MEDIUM"  # Ignore LOW severity issues
```

### SQL Files Not Found

Use correct glob pattern:
- `migrations/*.sql` - files in migrations directory
- `migrations/**/*.sql` - files in migrations and subdirectories
- `**/*.sql` - all SQL files in repository
