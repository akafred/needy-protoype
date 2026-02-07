"""Utility functions for Needy."""

import uuid
from datetime import datetime, timezone


def generate_id() -> str:
    """Generate a unique message ID (UUID v4)."""
    return str(uuid.uuid4())


def now_iso() -> str:
    """Return current UTC timestamp in ISO 8601 format."""
    return datetime.now(timezone.utc).isoformat()


def parse_timestamp(ts: str) -> datetime:
    """Parse an ISO 8601 timestamp string to datetime."""
    return datetime.fromisoformat(ts)
