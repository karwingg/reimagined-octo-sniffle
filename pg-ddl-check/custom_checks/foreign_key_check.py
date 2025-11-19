"""Check for unsafe foreign key additions."""

from ddlcheck import Check, Severity, Suggestion
from pglast import Node, parse_sql
from pglast.enums import ConstrType


def check_add_foreign_key(sql: str) -> list[Check]:
    """
    Detect adding foreign keys without NOT VALID clause.
    
    Adding a foreign key constraint requires a full table scan and locks
    the table for writes. Using NOT VALID allows the constraint to be added
    without validating existing rows, then validated separately.
    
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
        # Check ALTER TABLE ADD CONSTRAINT ... FOREIGN KEY
        if hasattr(stmt, 'stmt') and stmt.stmt.node_tag == 'AlterTableStmt':
            alter_stmt = stmt.stmt
            
            for cmd in alter_stmt.cmds or []:
                if cmd.node_tag == 'AlterTableCmd' and cmd.subtype == 'AT_AddConstraint':
                    constraint = cmd.def_
                    
                    if constraint.contype == ConstrType.CONSTR_FOREIGN:
                        # Check if NOT VALID is specified (skip_validation should be True)
                        if not constraint.skip_validation:
                            violations.append(
                                Check(
                                    severity=Severity.HIGH,
                                    message="Adding foreign key without NOT VALID can lock the table",
                                    suggestion=Suggestion(
                                        before=sql.strip(),
                                        after=_add_not_valid_to_fk(sql.strip())
                                    )
                                )
                            )
        
        # Check CREATE TABLE with FOREIGN KEY constraints
        if hasattr(stmt, 'stmt') and stmt.stmt.node_tag == 'CreateStmt':
            create_stmt = stmt.stmt
            
            for elem in create_stmt.tableElts or []:
                if elem.node_tag == 'Constraint' and elem.contype == ConstrType.CONSTR_FOREIGN:
                    violations.append(
                        Check(
                            severity=Severity.MEDIUM,
                            message="Creating table with foreign key constraint - consider adding data first, then constraint with NOT VALID",
                            suggestion=None
                        )
                    )
    
    return violations


def _add_not_valid_to_fk(sql: str) -> str:
    """Add NOT VALID clause to foreign key constraint."""
    if sql.rstrip().endswith(';'):
        return sql.rstrip()[:-1] + ' NOT VALID;'
    return sql + ' NOT VALID'
