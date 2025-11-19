"""Check for unsafe foreign key additions."""

from typing import Any, Dict, List

from pglast.enums import AlterTableType, ConstrType

from ddlcheck.core import Check, get_alter_command_type, get_alter_table_commands, is_alter_table_stmt
from ddlcheck.models import Issue, SeverityLevel


class AddForeignKeyCheck(Check):
    """Check for foreign keys added without NOT VALID clause."""

    @property
    def id(self) -> str:
        """Return the unique identifier for this check."""
        return "add_foreign_key"

    @property
    def description(self) -> str:
        """Return a description of what this check looks for."""
        return "Detects foreign keys added without NOT VALID clause, which can lock tables"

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
                        if constraint.contype == ConstrType.CONSTR_FOREIGN:
                            # Check if NOT VALID is specified (skip_validation should be True)
                            if not getattr(constraint, 'skip_validation', False):
                                table_name = stmt.get("AlterTableStmt").relation.relname
                                
                                issues.append(
                                    Issue(
                                        check_id=self.id,
                                        message=f"Foreign key constraint added to table '{table_name}' without NOT VALID",
                                        line=line,
                                        severity=self.severity,
                                        suggestion=(
                                            "Add NOT VALID to the constraint, then validate separately:\n"
                                            "ALTER TABLE ... ADD CONSTRAINT ... FOREIGN KEY (...) REFERENCES ... NOT VALID;\n"
                                            "ALTER TABLE ... VALIDATE CONSTRAINT ...;"
                                        ),
                                        context={"table": table_name, "constraint_type": "FOREIGN KEY"}
                                    )
                                )

        # Check CREATE TABLE with FOREIGN KEY constraints
        if "CreateStmt" in stmt:
            create_stmt = stmt["CreateStmt"]
            table_name = create_stmt.relation.relname if hasattr(create_stmt, 'relation') else "unknown"
            
            if hasattr(create_stmt, 'tableElts') and create_stmt.tableElts:
                for elem in create_stmt.tableElts:
                    if hasattr(elem, 'contype') and elem.contype == ConstrType.CONSTR_FOREIGN:
                        issues.append(
                            Issue(
                                check_id=self.id,
                                message=f"Table '{table_name}' created with foreign key constraint",
                                line=line,
                                severity=SeverityLevel.MEDIUM,
                                suggestion=(
                                    "Consider creating the table first, adding data, "
                                    "then adding the foreign key with NOT VALID"
                                ),
                                context={"table": table_name, "constraint_type": "FOREIGN KEY"}
                            )
                        )

        return issues
