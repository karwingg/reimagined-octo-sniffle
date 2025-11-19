#!/usr/bin/env python3
"""
Custom DDL Check Runner with ddlcheck library.
Runs custom checks along with built-in ddlcheck checks.
"""

import sys
from pathlib import Path

from ddlcheck.cli import app
from ddlcheck.checks import ALL_CHECKS

# Import our custom checks
from custom_checks import AddForeignKeyCheck, AddUniqueConstraintCheck

# Add custom checks to the list of all checks
ALL_CHECKS.append(AddForeignKeyCheck)
ALL_CHECKS.append(AddUniqueConstraintCheck)

if __name__ == "__main__":
    app()

