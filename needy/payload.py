"""Payload storage utilities for Needy."""

import shutil
from pathlib import Path
from typing import Optional
import time


def get_payload_dir(temp_dir: Path, correlation_id: str) -> Path:
    """Get the payload directory for a correlation ID."""
    return temp_dir / correlation_id


def store_payload(
    temp_dir: Path,
    correlation_id: str,
    file_path: Path,
) -> str:
    """Copy a file to the payload storage directory.
    
    Args:
        temp_dir: Base temp directory (from config)
        correlation_id: The need's correlation ID
        file_path: Path to the file to store
        
    Returns:
        Reference path to the stored payload
    """
    payload_dir = get_payload_dir(temp_dir, correlation_id)
    payload_dir.mkdir(parents=True, exist_ok=True)
    
    dest_path = payload_dir / file_path.name
    shutil.copy2(file_path, dest_path)
    
    return str(dest_path)


def fetch_payload(
    payload_ref: str,
    dest_dir: Optional[Path] = None,
) -> Path:
    """Fetch a payload from its reference.
    
    Args:
        payload_ref: Path reference to the payload
        dest_dir: Where to copy the file. If None, returns the reference path.
        
    Returns:
        Path to the payload (either dest copy or original)
        
    Raises:
        FileNotFoundError: If payload doesn't exist
    """
    source_path = Path(payload_ref)
    
    if not source_path.exists():
        raise FileNotFoundError(f"Payload not found: {payload_ref}")
    
    if dest_dir is None:
        return source_path
    
    dest_dir.mkdir(parents=True, exist_ok=True)
    dest_path = dest_dir / source_path.name
    shutil.copy2(source_path, dest_path)
    
    return dest_path


def cleanup_payloads(
    temp_dir: Path,
    older_than_hours: int = 24,
) -> int:
    """Remove old payload directories.
    
    Args:
        temp_dir: Base temp directory
        older_than_hours: Delete directories older than this
        
    Returns:
        Count of directories deleted
    """
    if not temp_dir.exists():
        return 0
    
    cutoff_time = time.time() - (older_than_hours * 3600)
    deleted_count = 0
    
    for item in temp_dir.iterdir():
        if item.is_dir():
            # Check modification time
            if item.stat().st_mtime < cutoff_time:
                shutil.rmtree(item)
                deleted_count += 1
    
    return deleted_count


def list_payloads(temp_dir: Path) -> list[dict]:
    """List all stored payloads.
    
    Returns:
        List of dicts with correlation_id, files, and age info
    """
    if not temp_dir.exists():
        return []
    
    payloads = []
    now = time.time()
    
    for item in sorted(temp_dir.iterdir()):
        if item.is_dir():
            files = [f.name for f in item.iterdir() if f.is_file()]
            age_hours = (now - item.stat().st_mtime) / 3600
            payloads.append({
                "correlation_id": item.name,
                "files": files,
                "age_hours": round(age_hours, 1),
                "path": str(item),
            })
    
    return payloads
