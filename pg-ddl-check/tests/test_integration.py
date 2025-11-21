
import unittest
import os
from pathlib import Path
import sys

# Add project root to sys.path
sys.path.append(str(Path(__file__).parent.parent))

from pglast import parse_sql
from custom_checks.unique_constraint_check import AddUniqueConstraintCheck
from custom_checks.foreign_key_check import AddForeignKeyCheck
from ddlcheck.checks import ALL_CHECKS
from ddlcheck.models import Issue

class TestIntegration(unittest.TestCase):
    def setUp(self):
        self.fixtures_dir = Path(__file__).parent / "fixtures"
        
        # Prepare the list of checks to run
        self.checks = list(ALL_CHECKS)
        
        # Add our custom checks if they are not already in ALL_CHECKS
        check_names = [c.__name__ for c in self.checks]
        
        if "AddUniqueConstraintCheck" not in check_names:
            self.checks.append(AddUniqueConstraintCheck)
        if "AddForeignKeyCheck" not in check_names:
            self.checks.append(AddForeignKeyCheck)
            
        # Instantiate checks
        self.check_instances = [c() for c in self.checks]

    def parse_sql_file(self, filepath):
        with open(filepath, "r") as f:
            sql_content = f.read()
        
        root = parse_sql(sql_content)
        statements = []
        for raw in root:
            stmt_node = raw.stmt
            stmt_dict = {type(stmt_node).__name__: stmt_node}
            statements.append(stmt_dict)
            
        return statements

    def run_checks_on_statement(self, stmt, line_num):
        issues = []
        for check in self.check_instances:
            issues.extend(check.check_statement(stmt, line_num))
        return issues

    def test_unsafe_ddl(self):
        unsafe_dir = self.fixtures_dir / "unsafe"
        
        # Map filename to expected check ID (partial match)
        expected_violations = {
            "add_column_default_dynamic.sql": "add_column", # ddlcheck might be add_column_with_default
            "add_column_not_null.sql": "add_column",
            "alter_column_type.sql": "alter_column_type",
            "set_not_null.sql": "set_not_null",
            "add_unique_constraint.sql": "add_unique_constraint",
            "add_foreign_key.sql": "add_foreign_key",
            "drop_column.sql": "drop_column",
            "rename_column.sql": "rename_column",
            "create_index.sql": "create_index",
            "drop_table.sql": "drop_table",
        }

        for filename, expected_check_id in expected_violations.items():
            filepath = unsafe_dir / filename
            if not filepath.exists():
                print(f"Warning: Fixture {filename} not found")
                continue
                
            with self.subTest(filename=filename):
                statements = self.parse_sql_file(filepath)
                # Assume one statement per file for now
                issues = self.run_checks_on_statement(statements[0], 1)
                
                found = any(expected_check_id in i.check_id for i in issues)
                if not found:
                    print(f"Issues found in {filename}: {[i.check_id for i in issues]}")
                
                self.assertTrue(found, f"Missing expected violation '{expected_check_id}' in {filename}")

    def test_safe_ddl(self):
        safe_dir = self.fixtures_dir / "safe"
        
        for filepath in safe_dir.glob("*.sql"):
            with self.subTest(filename=filepath.name):
                statements = self.parse_sql_file(filepath)
                for i, stmt in enumerate(statements):
                    issues = self.run_checks_on_statement(stmt, 1)
                    if issues:
                        print(f"Unexpected issues in {filepath.name}: {[i.message for i in issues]}")
                    self.assertEqual(len(issues), 0, f"Statement {i} in {filepath.name} should be safe but found issues")

if __name__ == '__main__':
    unittest.main()
