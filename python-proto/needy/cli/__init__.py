"""Needy CLI tools."""

from .agent import main as agent_main
from .admin import main as admin_main

__all__ = ["agent_main", "admin_main"]
