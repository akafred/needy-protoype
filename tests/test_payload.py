"""Tests for payload storage."""

import time
from pathlib import Path

import pytest

from needy.payload import (
    store_payload,
    fetch_payload,
    cleanup_payloads,
    list_payloads,
    get_payload_dir,
)


class TestPayloadStorage:
    """Tests for payload storage functions."""

    def test_store_payload(self, temp_dir: Path, sample_file: Path):
        """Test storing a payload."""
        correlation_id = "test-corr-123"
        
        ref = store_payload(temp_dir, correlation_id, sample_file)
        
        # Verify reference points to stored file
        stored_path = Path(ref)
        assert stored_path.exists()
        assert stored_path.name == sample_file.name
        assert correlation_id in str(stored_path)
        
        # Verify content copied
        assert stored_path.read_text() == sample_file.read_text()

    def test_store_multiple_payloads_same_correlation(self, temp_dir: Path):
        """Test storing multiple files for same correlation."""
        correlation_id = "multi-123"
        
        # Create two source files
        file1 = temp_dir / "source" / "file1.txt"
        file2 = temp_dir / "source" / "file2.txt"
        file1.parent.mkdir(parents=True)
        file1.write_text("content 1")
        file2.write_text("content 2")
        
        ref1 = store_payload(temp_dir / "storage", correlation_id, file1)
        ref2 = store_payload(temp_dir / "storage", correlation_id, file2)
        
        # Both should be in same directory
        assert Path(ref1).parent == Path(ref2).parent
        assert Path(ref1).exists()
        assert Path(ref2).exists()

    def test_fetch_payload_no_copy(self, temp_dir: Path, sample_file: Path):
        """Test fetching payload without copying."""
        correlation_id = "fetch-test"
        ref = store_payload(temp_dir, correlation_id, sample_file)
        
        result = fetch_payload(ref)
        
        assert result == Path(ref)
        assert result.exists()

    def test_fetch_payload_with_copy(self, temp_dir: Path, sample_file: Path):
        """Test fetching payload with copy to destination."""
        correlation_id = "fetch-copy-test"
        ref = store_payload(temp_dir / "storage", correlation_id, sample_file)
        
        dest_dir = temp_dir / "destination"
        result = fetch_payload(ref, dest_dir)
        
        assert result.parent == dest_dir
        assert result.exists()
        assert result.read_text() == sample_file.read_text()

    def test_fetch_nonexistent_payload(self, temp_dir: Path):
        """Test fetching nonexistent payload raises error."""
        with pytest.raises(FileNotFoundError):
            fetch_payload("/nonexistent/path/file.txt")


class TestPayloadCleanup:
    """Tests for payload cleanup functions."""

    def test_cleanup_old_payloads(self, temp_dir: Path):
        """Test cleaning up old payload directories."""
        storage_dir = temp_dir / "storage"
        
        # Create an "old" payload directory
        old_dir = storage_dir / "old-corr"
        old_dir.mkdir(parents=True)
        (old_dir / "file.txt").write_text("old content")
        
        # Create a "new" payload directory
        new_dir = storage_dir / "new-corr"
        new_dir.mkdir(parents=True)
        (new_dir / "file.txt").write_text("new content")
        
        # Make the old directory actually old by modifying mtime
        import os
        old_time = time.time() - (48 * 3600)  # 48 hours ago
        os.utime(old_dir, (old_time, old_time))
        
        # Cleanup with 24 hour threshold
        count = cleanup_payloads(storage_dir, older_than_hours=24)
        
        assert count == 1
        assert not old_dir.exists()
        assert new_dir.exists()

    def test_cleanup_empty_directory(self, temp_dir: Path):
        """Test cleanup on empty/nonexistent directory."""
        count = cleanup_payloads(temp_dir / "nonexistent")
        assert count == 0

    def test_list_payloads(self, temp_dir: Path, sample_file: Path):
        """Test listing stored payloads."""
        storage_dir = temp_dir / "storage"
        
        # Store some payloads
        store_payload(storage_dir, "corr-1", sample_file)
        store_payload(storage_dir, "corr-2", sample_file)
        
        payloads = list_payloads(storage_dir)
        
        assert len(payloads) == 2
        corr_ids = {p["correlation_id"] for p in payloads}
        assert "corr-1" in corr_ids
        assert "corr-2" in corr_ids
        
        # Each should have the file
        for p in payloads:
            assert sample_file.name in p["files"]
            assert "age_hours" in p
            assert "path" in p

    def test_list_empty_payloads(self, temp_dir: Path):
        """Test listing payloads when none exist."""
        payloads = list_payloads(temp_dir / "nonexistent")
        assert payloads == []
