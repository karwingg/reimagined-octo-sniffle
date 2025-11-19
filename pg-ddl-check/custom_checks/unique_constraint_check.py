"""Check for unsafe unique constraint creation."""

from ddlcheck import Check, Severity, Suggestion
from pglast import parse_sql
from pglast.enums import ConstrType


def check_create_unique_constraint_not_valid(sql: str) -> list[Check]:
    """
    Detect creating unique constraints without NOT VALID clause.
    
    Creating a unique constraint requires validating all existing rows,
    which can lock the table. Using NOT VALID allows the constraint to be
    added without immediate validation, then validated separately with
    VALIDATE CONSTRAINT.
    
    Args:
        sql: SQL statement to check
        
    Returns:
        List of Check objects with violations found
    """
    violations = []
    
    try:
        tree = parse_sql(sql)
    except Exception:
        return violations
    
    for stmt in tree:
        # Check ALTER TABLE ADD CONSTRAINT ... UNIQUE
        if hasattr(stmt, 'stmt') and stmt.stmt.node_tag == 'AlterTableStmt':
            alter_stmt = stmt.stmt
            
            for cmd in alter_stmt.cmds or []:
                if cmd.node_tag == 'AlterTableCmd' and cmd.subtype == 'AT_AddConstraint':
                    constraint = cmd.def_
                    
                    if constraint.contype == ConstrType.CONSTR_UNIQUE:
                        # Check if NOT VALID is specified
                        if not constraint.skip_validation:
                            violations.append(
                                Check(
                                    severity=Severity.HIGH,
                                    message="Creating UNIQUE constraint without NOT VALID can lock the table during validation",
                                    suggestion=Suggestion(
                                        before=sql.strip(),
                                        after=_add_not_valid_to_unique(sql.strip())
                                    )
                                )
                            )
        
        # Check CREATE TABLE with UNIQUE constraints  
        if hasattr(stmt, 'stmt') and stmt.stmt.node_tag == 'CreateStmt':
            create_stmt = stmt.stmt
            
            for elem in create_stmt.tableElts or []:
                if elem.node_tag == 'Constraint' and elem.contype == ConstrType.CONSTR_UNIQUE:
                    violations.append(
                        Check(
                            severity=Severity.LOW,
                            message="Creating table with UNIQUE constraint - consider adding constraint separately with NOT VALID for large initial datasets",
                            suggestion=None
                        )
                    )
    
    return violations


def _add_not_valid_to_unique(sql: str) -> str:
    """Add NOT VALID clause to unique constraint."""
    if sql.rstrip().endswith(';'):
        return sql.rstrip()[:-1] + ' NOT VALID;'
    return sql + ' NOT VALID'
