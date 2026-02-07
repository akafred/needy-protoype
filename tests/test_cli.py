"""Tests for CLI commands."""

import tempfile
from pathlib import Path

import pytest
from click.testing import CliRunner

from needy.cli.agent import main
from needy.config import NeedyConfig, CONFIG_FILENAME


@pytest.fixture
def runner():
    """Create a CLI test runner."""
    return CliRunner()


@pytest.fixture
def initialized_env(temp_dir: Path):
    """Create an environment with config initialized."""
    config = NeedyConfig(
        agent_name="test-agent",
        nats_url="nats://localhost:4222",
        temp_dir=str(temp_dir / "payloads"),
    )
    config_path = temp_dir / CONFIG_FILENAME
    config.save(config_path)
    return temp_dir


class TestInitCommand:
    """Tests for the 'nd init' command."""

    def test_init_creates_config(self, runner: CliRunner):
        """Test init creates config file."""
        with runner.isolated_filesystem():
            result = runner.invoke(main, ["init", "--name", "my-agent"])
            
            assert result.exit_code == 0
            assert "Created" in result.output
            assert Path(CONFIG_FILENAME).exists()

    def test_init_with_custom_nats_url(self, runner: CliRunner):
        """Test init with custom NATS URL."""
        with runner.isolated_filesystem():
            result = runner.invoke(main, [
                "init",
                "--name", "custom-agent",
                "--nats-url", "nats://custom:4222"
            ])
            
            assert result.exit_code == 0
            
            config = NeedyConfig.load(Path(CONFIG_FILENAME))
            assert config.nats_url == "nats://custom:4222"


class TestStatusCommand:
    """Tests for the 'nd status' command."""

    def test_status_without_config(self, runner: CliRunner):
        """Test status when no config exists."""
        with runner.isolated_filesystem():
            result = runner.invoke(main, ["status"])
            
            assert result.exit_code == 0
            assert "No .needyconfig found" in result.output

    def test_status_with_config(self, runner: CliRunner):
        """Test status shows config details."""
        with runner.isolated_filesystem():
            # Create config first
            runner.invoke(main, ["init", "--name", "status-test"])
            
            result = runner.invoke(main, ["status"])
            
            assert result.exit_code == 0
            assert "status-test" in result.output
            assert "nats://" in result.output


class TestNeedCommands:
    """Tests for the 'nd need' commands."""

    def test_need_without_config_fails(self, runner: CliRunner):
        """Test need command fails without config."""
        with runner.isolated_filesystem():
            result = runner.invoke(main, ["need", "offers", "help me"])
            
            assert result.exit_code != 0
            assert "No .needyconfig found" in result.output

    def test_need_offers_help(self, runner: CliRunner):
        """Test need offers --help works."""
        result = runner.invoke(main, ["need", "offers", "--help"])
        
        assert result.exit_code == 0
        assert "Request offers for a need" in result.output

    def test_need_job_help(self, runner: CliRunner):
        """Test need job --help works."""
        result = runner.invoke(main, ["need", "job", "--help"])
        
        assert result.exit_code == 0
        assert "Assign a job" in result.output


class TestRespondCommand:
    """Tests for the 'nd respond' command."""

    def test_respond_without_config_fails(self, runner: CliRunner):
        """Test respond command fails without config."""
        with runner.isolated_filesystem():
            result = runner.invoke(main, ["respond", "corr-123", "offer", "I can help"])
            
            assert result.exit_code != 0
            assert "No .needyconfig found" in result.output

    def test_respond_help(self, runner: CliRunner):
        """Test respond --help works."""
        result = runner.invoke(main, ["respond", "--help"])
        
        assert result.exit_code == 0
        assert "Respond to a need" in result.output

    def test_respond_validates_intent(self, runner: CliRunner):
        """Test respond validates intent values."""
        with runner.isolated_filesystem():
            runner.invoke(main, ["init", "--name", "test"])
            
            # Invalid intent should fail
            result = runner.invoke(main, ["respond", "corr-123", "invalid", "content"])
            
            assert result.exit_code != 0


class TestWatchCommand:
    """Tests for the 'nd watch' command."""

    def test_watch_help(self, runner: CliRunner):
        """Test watch --help works."""
        result = runner.invoke(main, ["watch", "--help"])
        
        assert result.exit_code == 0
        assert "Watch for messages" in result.output


class TestFetchCommand:
    """Tests for the 'nd fetch' command."""

    def test_fetch_nonexistent_fails(self, runner: CliRunner):
        """Test fetch of nonexistent file fails."""
        with runner.isolated_filesystem():
            runner.invoke(main, ["init", "--name", "test"])
            
            result = runner.invoke(main, ["fetch", "/nonexistent/file.txt"])
            
            assert result.exit_code != 0
            assert "not found" in result.output.lower()


class TestCleanupCommand:
    """Tests for the 'nd cleanup' command."""

    def test_cleanup_dry_run(self, runner: CliRunner):
        """Test cleanup --dry-run works."""
        with runner.isolated_filesystem():
            runner.invoke(main, ["init", "--name", "test"])
            
            result = runner.invoke(main, ["cleanup", "--dry-run"])
            
            assert result.exit_code == 0

    def test_cleanup_help(self, runner: CliRunner):
        """Test cleanup --help works."""
        result = runner.invoke(main, ["cleanup", "--help"])
        
        assert result.exit_code == 0
        assert "Clean up old payloads" in result.output
