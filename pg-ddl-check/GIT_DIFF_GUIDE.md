# Git Diff Integration Guide

This guide shows how to integrate the DDL check action with git diff to check only changed SQL files in your pipeline.

## Why Use Git Diff?

✅ **Faster CI** - Only checks modified files, not entire codebase  
✅ **Relevant checks** - Focus on what's actually changing  
✅ **Better DX** - Shorter feedback loops for developers  
✅ **Cost effective** - Reduces CI/CD minutes  

## Quick Comparison

| Approach | When to Use | Pros | Cons |
|----------|-------------|------|------|
| **Check all files** | Small repos, first-time setup | Simple, catches all issues | Slow on large repos |
| **Git diff (native)** | Most cases | Fast, no dependencies | Slightly more complex |
| **tj-actions** | Complex repos, monorepos | Robust, handles edge cases | Extra dependency |

---

## Method 1: Native Git Diff (Recommended)

### For Pull Requests

```yaml
name: DDL Check on PR

on:
  pull_request:
    branches: [main]

jobs:
  check-sql:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0  # Important: fetch full history
      
      - name: Get changed SQL files
        id: changed
        run: |
          FILES=$(git diff --name-only --diff-filter=ACMR \
            origin/${{ github.base_ref }}...HEAD | grep '\.sql$' || echo "")
          echo "files=$(echo $FILES | tr '\n' ' ')" >> $GITHUB_OUTPUT
      
      - name: Check SQL
        if: steps.changed.outputs.files != ''
        uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
        with:
          sql-files: ${{ steps.changed.outputs.files }}
```

### For Direct Pushes

```yaml
name: DDL Check on Push

on:
  push:
    branches: [main]

jobs:
  check-sql:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 2  # Fetch HEAD and parent
      
      - name: Get changed SQL files
        id: changed
        run: |
          FILES=$(git diff --name-only --diff-filter=ACMR HEAD^ HEAD | grep '\.sql$' || echo "")
          echo "files=$(echo $FILES | tr '\n' ' ')" >> $GITHUB_OUTPUT
      
      - name: Check SQL
        if: steps.changed.outputs.files != ''
        uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
        with:
          sql-files: ${{ steps.changed.outputs.files }}
```

### Combined (PR and Push)

```yaml
name: DDL Check

on:
  pull_request:
    branches: [main]
  push:
    branches: [main]

jobs:
  check-sql:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      
      - name: Get changed SQL files
        id: changed
        run: |
          if [ "${{ github.event_name }}" == "pull_request" ]; then
            BASE="origin/${{ github.base_ref }}"
            HEAD="HEAD"
          else
            BASE="HEAD^"
            HEAD="HEAD"
          fi
          
          FILES=$(git diff --name-only --diff-filter=ACMR $BASE...$HEAD | grep '\.sql$' || echo "")
          echo "files=$(echo $FILES | tr '\n' ' ')" >> $GITHUB_OUTPUT
          echo "Found $(echo $FILES | wc -w) SQL file(s)"
      
      - name: Check SQL
        if: steps.changed.outputs.files != ''
        uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
        with:
          sql-files: ${{ steps.changed.outputs.files }}
```

---

## Method 2: Using tj-actions/changed-files

### Installation

```yaml
- name: Get changed SQL files
  id: changed-sql
  uses: tj-actions/changed-files@v40
  with:
    files: |
      **/*.sql
    separator: ' '
```

### Full Example

```yaml
name: DDL Check (tj-actions)

on:
  pull_request:
    branches: [main]

jobs:
  check-sql:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      
      - name: Get changed SQL files
        id: changed-sql
        uses: tj-actions/changed-files@v40
        with:
          files: |
            **/*.sql
          separator: ' '
      
      - name: Show changed files
        if: steps.changed-sql.outputs.any_changed == 'true'
        run: |
          echo "Changed files:"
          echo "${{ steps.changed-sql.outputs.all_changed_files }}"
      
      - name: Check SQL
        if: steps.changed-sql.outputs.any_changed == 'true'
        uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
        with:
          sql-files: ${{ steps.changed-sql.outputs.all_changed_files }}
```

---

## Advanced Features

### Filter Specific Directories

```yaml
- name: Get changed migration files only
  run: |
    FILES=$(git diff --name-only --diff-filter=ACMR \
      origin/${{ github.base_ref }}...HEAD | \
      grep '^migrations/.*\.sql$' || echo "")
    echo "files=$(echo $FILES | tr '\n' ' ')" >> $GITHUB_OUTPUT
```

### With PR Comments

See `examples/workflow-git-diff.yml` for a complete example with:
- PR comments with check results
- Job summaries
- Handles "no files changed" case
- Updates existing comments

### Multiple SQL Directories

```yaml
- name: Get changed SQL files
  uses: tj-actions/changed-files@v40
  with:
    files: |
      migrations/**/*.sql
      db/schema/**/*.sql
      scripts/**/*.sql
    separator: ' '
```

---

## Troubleshooting

### "No files found" on PR

**Problem:** `fetch-depth: 1` is too shallow

**Solution:** Use `fetch-depth: 0`
```yaml
- uses: actions/checkout@v4
  with:
    fetch-depth: 0
```

### Files with spaces in names

**Problem:** File names with spaces break the file list

**Solution:** Use proper quoting
```yaml
FILES=$(git diff --name-only | grep '\.sql$' | tr '\n' ' ' | xargs)
```

### "No such file or directory"

**Problem:** Git shows renamed/deleted files

**Solution:** Use `--diff-filter=ACMR` (exclude Deleted files)
```yaml
git diff --name-only --diff-filter=ACMR
```

### Action runs even when no SQL files changed

**Problem:** Missing conditional check

**Solution:** Add `if` condition
```yaml
- name: Check SQL
  if: steps.changed.outputs.files != ''
  uses: ytldigital/github-ytldigital-actions/pg-ddl-check@main
```

---

## Git Diff Flags Explained

| Flag | Description |
|------|-------------|
| `--name-only` | Show only file names |
| `--diff-filter=ACMR` | A=Added, C=Copied, M=Modified, R=Renamed |
| `HEAD^` | Previous commit |
| `origin/main...HEAD` | Between base branch and current HEAD |

---

## Performance Comparison

Example repository with 1000 SQL files:

| Method | Files Checked | Time |
|--------|---------------|------|
| All files | 1000 | ~45s |
| Git diff (5 changed) | 5 | ~3s |
| Git diff (50 changed) | 50 | ~8s |

**Result:** 93% faster for typical PRs! 🚀

---

## Complete Example

See the complete working examples in:
- `examples/workflow-git-diff.yml` - Native git with PR comments
- `examples/workflow-tj-actions.yml` - Using tj-actions library
- `examples/workflow.yml` - Basic usage
