# PostgreSQL DDL Safety Check Action

A GitHub Action that validates PostgreSQL DDL migrations for unsafe operations that could cause production issues. This action uses the [ddlcheck](https://olirice.github.io/ddlcheck/) library with custom checks to detect dangerous database operations.

## Features

### Custom Safety Checks

This action includes custom check classes that extend ddlcheck:

1. **Foreign Key Constraint Detection** (`AddForeignKeyCheck`)
   - Detects `ALTER TABLE ... ADD CONSTRAINT ... FOREIGN KEY` without `NOT VALID`
   - **Risk**: Adding a foreign key requires a full table scan and exclusive lock, blocking writes
   - **Solution**: Add `NOT VALID` clause, then validate separately with `VALIDATE CONSTRAINT`

2. **Unique Constraint Validation** (`AddUniqueConstraintCheck`)
   - Detects `ALTER TABLE ... ADD CONSTRAINT ... UNIQUE` without `NOT VALID`
   - **Risk**: Creating a unique constraint validates all existing rows, causing long table locks
   - **Solution**: Use `NOT VALID` to defer validation, then validate during low-traffic period

### Built-in Checks

This action also includes all of ddlcheck's built-in safety checks for:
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
# Override severity for specific checks if needed
[severity]
add_column = "MEDIUM"
add_foreign_key = "HIGH"

# Exclude specific checks if needed
excluded_checks = ["drop_table"]
```

The custom checks (`add_foreign_key` and `add_unique_constraint`) are automatically loaded and available alongside all built-in ddlcheck checks.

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

**Problem**: This validates all existing rows immediately, locking the table and potentially causing prolonged downtime on large or hot tables.

### ✅ Safe Option 1: Creating Unique Constraint with NOT VALID

```sql
-- Step 1: Add constraint without validation
ALTER TABLE users 
ADD CONSTRAINT unique_email 
UNIQUE (email) 
NOT VALID;

-- Step 2: Validate separately (during low-traffic period)
ALTER TABLE users 
VALIDATE CONSTRAINT unique_email;
```

### ✅ Safe Option 2: Create Unique Index Concurrently

```sql
-- Step 1: Create unique index concurrently (doesn't block writes)
CREATE UNIQUE INDEX CONCURRENTLY idx_users_email ON users(email);

-- Step 2: Add constraint using the existing index
ALTER TABLE users 
ADD CONSTRAINT unique_email 
UNIQUE USING INDEX idx_users_email;
```

## How It Works

1. The action sets up Python and installs the ddlcheck library
2. Copies custom check classes to the runner
3. Uses a custom entry point script that registers the custom checks with ddlcheck
4. Scans SQL files matching your glob pattern using the ddlcheck CLI
5. Reports violations and optionally fails the workflow

The custom checks follow the ddlcheck pattern documented at: https://olirice.github.io/ddlcheck/custom_checks/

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

Custom checks are Python classes that inherit from `ddlcheck.core.Check` and implement:
- `id` property: unique identifier
- `description` property: what the check looks for
- `severity` property: default severity level
- `check_statement()` method: analyzes parsed SQL statements

Example:
```python
from typing import Any, Dict, List
from ddlcheck.core import Check
from ddlcheck.models import Issue, SeverityLevel

class MyCustomCheck(Check):
    @property
    def id(self) -> str:
        return "my_custom_check"
    
    @property
    def description(self) -> str:
        return "Detects unsafe patterns"
    
    @property
    def severity(self) -> SeverityLevel:
        return SeverityLevel.HIGH
    
    def check_statement(self, stmt: Dict[str, Any], line: int) -> List[Issue]:
        issues = []
        # ... analyze stmt ...
        if unsafe_pattern_found:
            issues.append(
                Issue(
                    check_id=self.id,
                    message="Unsafe operation detected",
                    line=line,
                    severity=self.severity,
                    suggestion="Do this instead...",
                )
            )
        return issues
```

## References

- [ddlcheck Documentation](https://olirice.github.io/ddlcheck/)
- [ddlcheck Custom Checks Guide](https://olirice.github.io/ddlcheck/custom_checks/)
- [PostgreSQL Constraint Documentation](https://www.postgresql.org/docs/current/ddl-constraints.html)
- [PostgreSQL ALTER TABLE](https://www.postgresql.org/docs/current/sql-altertable.html)
- [Safe PostgreSQL Migrations](https://www.postgresql.org/docs/current/sql-altertable.html#SQL-ALTERTABLE-NOTES)

## License

MIT

## Contributing

Contributions are welcome! Please feel free to submit issues or pull requests.

