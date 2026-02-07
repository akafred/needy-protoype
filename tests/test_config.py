"""Tests for configuration handling."""

import tempfile
from pathlib import Path

import pytest

from needy.config import NeedyConfig, CONFIG_FILENAME, DEFAULT_NATS_URL, DEFAULT_TEMP_DIR


class TestNeedyConfig:
    """Tests for NeedyConfig class."""

    def test_create_config(self):
        """Test creating a config object."""
        config = NeedyConfig(
            agent_name="test-agent",
            nats_url="nats://localhost:4222",
            temp_dir="/tmp/test",
        )
        
        assert config.agent_name == "test-agent"
        assert config.nats_url == "nats://localhost:4222"
        assert config.temp_dir == Path("/tmp/test")

    def test_create_config_with_defaults(self):
        """Test config uses defaults for optional values."""
        config = NeedyConfig(agent_name="minimal-agent")
        
        assert config.agent_name == "minimal-agent"
        assert config.nats_url == DEFAULT_NATS_URL
        assert config.temp_dir == Path(DEFAULT_TEMP_DIR)

    def test_save_and_load(self, temp_dir: Path):
        """Test saving and loading config."""
        config = NeedyConfig(
            agent_name="save-test",
            nats_url="nats://custom:4222",
            temp_dir="/custom/temp",
        )
        
        config_path = temp_dir / CONFIG_FILENAME
        config.save(config_path)
        
        # Verify file created
        assert config_path.exists()
        
        # Load and verify
        loaded = NeedyConfig.load(config_path)
        assert loaded is not None
        assert loaded.agent_name == "save-test"
        assert loaded.nats_url == "nats://custom:4222"
        assert loaded.temp_dir == Path("/custom/temp")

    def test_load_minimal_config(self, temp_dir: Path):
        """Test loading config with only required fields."""
        config_path = temp_dir / CONFIG_FILENAME
        config_path.write_text("""
[agent]
name = minimal-agent
""")
        
        loaded = NeedyConfig.load(config_path)
        assert loaded is not None
        assert loaded.agent_name == "minimal-agent"
        assert loaded.nats_url == DEFAULT_NATS_URL
        assert loaded.temp_dir == Path(DEFAULT_TEMP_DIR)

    def test_load_nonexistent_returns_none(self, temp_dir: Path):
        """Test loading nonexistent config returns None."""
        config_path = temp_dir / "nonexistent"
        loaded = NeedyConfig.load(config_path)
        assert loaded is None

    def test_load_invalid_config_returns_none(self, temp_dir: Path):
        """Test loading config without agent name returns None."""
        config_path = temp_dir / CONFIG_FILENAME
        config_path.write_text("""
[nats]
url = nats://localhost:4222
""")
        
        loaded = NeedyConfig.load(config_path)
        assert loaded is None


class TestConfigDiscovery:
    """Tests for config file discovery."""

    def test_find_config_in_cwd(self, temp_dir: Path, monkeypatch):
        """Test finding config in current directory."""
        # Create config in temp dir
        config_path = temp_dir / CONFIG_FILENAME
        config_path.write_text("[agent]\nname = cwd-agent\n")
        
        # Change to temp dir
        monkeypatch.chdir(temp_dir)
        
        found = NeedyConfig.find_config_path()
        # Use resolve() to handle macOS /var -> /private/var symlink
        assert found.resolve() == config_path.resolve()

    def test_find_config_in_home(self, temp_dir: Path, monkeypatch):
        """Test finding config in home directory."""
        # Create a mock home directory
        mock_home = temp_dir / "home"
        mock_home.mkdir()
        config_path = mock_home / CONFIG_FILENAME
        config_path.write_text("[agent]\nname = home-agent\n")
        
        # Mock home directory
        monkeypatch.setattr(Path, "home", lambda: mock_home)
        
        # Create empty cwd (no config there)
        cwd = temp_dir / "cwd"
        cwd.mkdir()
        monkeypatch.chdir(cwd)
        
        found = NeedyConfig.find_config_path()
        assert found == config_path

    def test_find_config_cwd_takes_priority(self, temp_dir: Path, monkeypatch):
        """Test that cwd config takes priority over home."""
        # Create config in both places
        cwd = temp_dir / "cwd"
        cwd.mkdir()
        cwd_config = cwd / CONFIG_FILENAME
        cwd_config.write_text("[agent]\nname = cwd-agent\n")
        
        mock_home = temp_dir / "home"
        mock_home.mkdir()
        home_config = mock_home / CONFIG_FILENAME
        home_config.write_text("[agent]\nname = home-agent\n")
        
        monkeypatch.setattr(Path, "home", lambda: mock_home)
        monkeypatch.chdir(cwd)
        
        found = NeedyConfig.find_config_path()
        # Use resolve() to handle macOS /var -> /private/var symlink
        assert found.resolve() == cwd_config.resolve()
