"""Test fixtures for Needy tests."""

import asyncio
import os
import tempfile
import sys
from pathlib import Path

# Add python-proto to path so tests can import needy package
sys.path.insert(0, str(Path(__file__).parent.parent / "python-proto"))

from typing import AsyncGenerator, Generator

import pytest
import pytest_asyncio

from needy.config import NeedyConfig
from needy.client import NeedyClient


# Check if NATS is available for integration tests
def nats_available() -> bool:
    """Check if NATS server is running locally."""
    import socket
    try:
        sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        sock.settimeout(1)
        result = sock.connect_ex(("localhost", 4222))
        sock.close()
        return result == 0
    except socket.error:
        return False


# Markers for tests that need NATS
requires_nats = pytest.mark.skipif(
    not nats_available(),
    reason="NATS server not available on localhost:4222"
)


@pytest.fixture
def temp_dir() -> Generator[Path, None, None]:
    """Create a temporary directory for tests."""
    with tempfile.TemporaryDirectory() as tmpdir:
        yield Path(tmpdir)


@pytest.fixture
def config_file(temp_dir: Path) -> Generator[Path, None, None]:
    """Create a test config file."""
    config_path = temp_dir / ".needyconfig"
    config = NeedyConfig(
        agent_name="test-agent",
        nats_url="nats://localhost:4222",
        temp_dir=str(temp_dir / "payloads"),
    )
    config.save(config_path)
    yield config_path


@pytest.fixture
def test_config(temp_dir: Path) -> NeedyConfig:
    """Create a test configuration."""
    return NeedyConfig(
        agent_name="test-agent",
        nats_url="nats://localhost:4222",
        temp_dir=str(temp_dir / "payloads"),
    )


@pytest_asyncio.fixture
async def nats_client() -> AsyncGenerator[NeedyClient, None]:
    """Create a connected NATS client for tests."""
    if not nats_available():
        pytest.skip("NATS server not available")
    
    client = NeedyClient("nats://localhost:4222")
    await client.connect()
    yield client
    await client.close()


@pytest.fixture
def sample_file(temp_dir: Path) -> Path:
    """Create a sample file for payload tests."""
    file_path = temp_dir / "sample.txt"
    file_path.write_text("This is sample content for testing.")
    return file_path
