# PostgreSQL DDL Safety Check Action

A GitHub Action that validates PostgreSQL DDL migrations for unsafe operations that could cause production issues. This action uses [ddlcheck](https://olirice.github.io/ddlcheck/) with custom rules to detect dangerous database operations.

## Features

### Custom Safety Checks

1. **Foreign Key Constraint Detection**
   - Detects `ALTER TABLE ... ADD CONSTRAINT ... FOREIGN KEY` without `NOT VALID`
   - **Risk**: Adding a foreign key requires a full table scan and exclusive lock, blocking writes
   - **Solution**: Add `NOT VALID` clause, then validate separately with `VALIDATE CONSTRAINT`

2. **Unique Constraint Validation**
   - Detects `ALTER TABLE ... ADD CONSTRAINT ... UNIQUE` without `NOT VALID`
   - **Risk**: Creating a unique constraint validates all existing rows, causing long table locks
   - **Solution**: Use `NOT VALID` to defer validation, then validate during low-traffic period

### Built-in Checks

This action also includes ddlcheck's built-in safety checks for:
- Adding columns with defaults
- Dropping columns
- Renaming columns/tables
- Creating indexes without `CONCURRENTLY`
- And many more... (see [full list](https://olirice.github.io/ddlcheck/checks/))

## Usage

### Basic Example

```yaml
name: DDL Safety Check

on:
  pull_request:
    paths:
      - 'migrations/*.sql'
      - 'db/migrations/*.sql'

jobs:
  check-ddl:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Check DDL Safety
        uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
        with:
          sql-files: 'migrations/*.sql'
```

### Advanced Example with Custom Configuration

```yaml
name: Database Migration Check

on:
  pull_request:
    paths:
      - 'db/migrations/**/*.sql'

jobs:
  ddl-check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Check SQL Migrations
        uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
        with:
          sql-files: 'db/migrations/**/*.sql'
          config-file: '.ddlcheck.toml'
          fail-on-error: 'true'
```

### Check Only Changed Files (Recommended for PRs)

Optimize your pipeline by checking only SQL files that changed:

```yaml
name: Check Changed SQL Files

on:
  pull_request:
    branches: [main]

jobs:
  ddl-check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0  # Fetch all history for git diff
      
      - name: Get changed SQL files
        id: changed-files
        run: |
          # Get changed SQL files in this PR
          CHANGED_FILES=$(git diff --name-only --diff-filter=ACMR origin/${{ github.base_ref }}...HEAD | grep '\.sql$' || echo "")
          FILES_LIST=$(echo "$CHANGED_FILES" | tr '\n' ' ' | xargs)
          echo "files=$FILES_LIST" >> $GITHUB_OUTPUT
          
          if [ -n "$FILES_LIST" ]; then
            echo "Changed SQL files: $FILES_LIST"
          else
            echo "No SQL files changed"
          fi
      
      - name: Check changed SQL files
        if: steps.changed-files.outputs.files != ''
        uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
        with:
          sql-files: ${{ steps.changed-files.outputs.files }}
```

## Inputs

| Input | Description | Required | Default |
|-------|-------------|----------|---------|
| `sql-files` | Glob pattern for SQL files to check | Yes | - |
| `config-file` | Path to ddlcheck configuration file | No | `.ddlcheck.toml` |
| `fail-on-error` | Whether to fail if unsafe DDL is detected | No | `true` |

## Outputs

| Output | Description |
|--------|-------------|
| `violations` | Number of violations found |
| `status` | Check status (`passed` or `failed`) |

## Configuration

Create a `.ddlcheck.toml` file in your repository root to customize checks:

```toml
[checks]
enabled = true

custom_checks = [
    "custom_checks.foreign_key_check.check_add_foreign_key",
    "custom_checks.unique_constraint_check.check_create_unique_constraint_not_valid",
]

min_severity = "LOW"
```

## Examples

### ❌ Unsafe: Adding Foreign Key

```sql
ALTER TABLE orders 
ADD CONSTRAINT fk_customer 
FOREIGN KEY (customer_id) REFERENCES customers(id);
```

**Problem**: This will lock the `orders` table during validation.

### ✅ Safe: Adding Foreign Key with NOT VALID

```sql
-- Step 1: Add constraint without validation
ALTER TABLE orders 
ADD CONSTRAINT fk_customer 
FOREIGN KEY (customer_id) REFERENCES customers(id) 
NOT VALID;

-- Step 2: Validate separately (can be done during low-traffic period)
ALTER TABLE orders 
VALIDATE CONSTRAINT fk_customer;
```

### ❌ Unsafe: Creating Unique Constraint

```sql
ALTER TABLE users 
ADD CONSTRAINT unique_email 
UNIQUE (email);
```

**Problem**: This validates all existing rows immediately, locking the table.

### ✅ Safe: Creating Unique Constraint with NOT VALID

```sql
-- Step 1: Add constraint without validation
ALTER TABLE users 
ADD CONSTRAINT unique_email 
UNIQUE (email) 
NOT VALID;

-- Step 2: Validate separately
ALTER TABLE users 
VALIDATE CONSTRAINT unique_email;
```

## How It Works

1. The action sets up Python and installs ddlcheck
2. Copies custom check modules to the runner
3. Scans SQL files matching your glob pattern
4. Runs both built-in and custom checks
5. Reports violations and optionally fails the workflow

## Best Practices

1. **Always use NOT VALID for constraints on existing tables**
   - Add constraint with `NOT VALID`
   - Validate separately during maintenance window
   
2. **Create indexes concurrently**
   ```sql
   CREATE INDEX CONCURRENTLY idx_name ON table_name(column);
   ```

3. **Test migrations on staging with production-like data volume**

4. **Run ddlcheck locally before pushing**
   ```bash
   pip install ddlcheck
   ddlcheck check migrations/001_add_fk.sql
   ```

## Development

### Custom Check Structure

Custom checks are Python functions that:
- Accept SQL string as input
- Parse SQL using `pglast`
- Return list of `Check` objects with violations

Example:
```python
from ddlcheck import Check, Severity, Suggestion
from pglast import parse_sql

def my_custom_check(sql: str) -> list[Check]:
    violations = []
    tree = parse_sql(sql)
    # ... analyze tree ...
    if unsafe_pattern_found:
        violations.append(
            Check(
                severity=Severity.HIGH,
                message="Unsafe operation detected",
                suggestion=Suggestion(before=sql, after=safe_sql)
            )
        )
    return violations
```

## References

- [ddlcheck Documentation](https://olirice.github.io/ddlcheck/)
- [PostgreSQL Constraint Documentation](https://www.postgresql.org/docs/current/ddl-constraints.html)
- [PostgreSQL ALTER TABLE](https://www.postgresql.org/docs/current/sql-altertable.html)
- [Safe PostgreSQL Migrations](https://www.postgresql.org/docs/current/sql-altertable.html#SQL-ALTERTABLE-NOTES)

## License

MIT

## Contributing

Contributions are welcome! Please feel free to submit issues or pull requests.
