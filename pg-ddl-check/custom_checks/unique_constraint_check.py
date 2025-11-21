"""Check for unsafe unique constraint creation."""

from typing import Any, Dict, List

from pglast.enums import AlterTableType, ConstrType

from ddlcheck.core import Check, get_alter_command_type, get_alter_table_commands, is_alter_table_stmt
from ddlcheck.models import Issue, SeverityLevel


class AddUniqueConstraintCheck(Check):
    """Check for unique constraints added without NOT VALID clause."""

    @property
    def id(self) -> str:
        """Return the unique identifier for this check."""
        return "add_unique_constraint"

    @property
    def description(self) -> str:
        """Return a description of what this check looks for."""
        return "Detects unique constraints added without NOT VALID clause, which can lock tables"

    @property
    def severity(self) -> SeverityLevel:
        """Return the default severity level for issues found by this check."""
        return SeverityLevel.HIGH

    def check_statement(self, stmt: Dict[str, Any], line: int) -> List[Issue]:
        """Check a single SQL statement for issues.

        Args:
            stmt: The parsed SQL statement
            line: The line number where the statement begins

        Returns:
            List of issues found in the statement
        """
        issues = []

        # Check ALTER TABLE ADD CONSTRAINT statements
        if is_alter_table_stmt(stmt):
            for cmd in get_alter_table_commands(stmt):
                cmd_type = get_alter_command_type(cmd)
                
                if cmd_type == AlterTableType.AT_AddConstraint:
                    alter_cmd = cmd["AlterTableCmd"]
                    constraint = alter_cmd.def_
                    
                    if constraint and hasattr(constraint, 'contype'):
                        if constraint.contype == ConstrType.CONSTR_UNIQUE:
                            # Check if NOT VALID is specified (skip_validation should be True)
                            # Also check if USING INDEX is used (indexname should be present), which is safe
                            if not getattr(constraint, 'skip_validation', False) and not getattr(constraint, 'indexname', None):
                                table_name = stmt.get("AlterTableStmt").relation.relname
                                
                                issues.append(
                                    Issue(
                                        check_id=self.id,
                                        message=f"UNIQUE constraint added to table '{table_name}' without NOT VALID - locks the table and may cause prolonged downtime on large or hot tables",
                                        line=line,
                                        severity=self.severity,
                                        suggestion=(
                                            "Use this safer alternative:\n\n"
                                            "1. Create unique index concurrently:\n"
                                            "   CREATE UNIQUE INDEX CONCURRENTLY idx_name ON table_name(column);\n"
                                            "2. Add constraint using the index:\n"
                                            "   ALTER TABLE table_name ADD CONSTRAINT constraint_name UNIQUE USING INDEX idx_name;"
                                        ),
                                        context={"table": table_name, "constraint_type": "UNIQUE"}
                                    )
                                )



        return issues
