"""Configuration handling for Needy."""

import configparser
from pathlib import Path
from typing import Optional

# Default paths to search for config
CONFIG_FILENAME = ".needyconfig"
DEFAULT_NATS_URL = "nats://localhost:4222"
DEFAULT_TEMP_DIR = "/tmp/needy"


class NeedyConfig:
    """Configuration for a Needy agent."""
    
    def __init__(
        self,
        agent_name: str,
        nats_url: str = DEFAULT_NATS_URL,
        temp_dir: str = DEFAULT_TEMP_DIR,
        config_path: Optional[Path] = None,
    ):
        self.agent_name = agent_name
        self.nats_url = nats_url
        self.temp_dir = Path(temp_dir)
        self.config_path = config_path

    @classmethod
    def find_config_path(cls) -> Optional[Path]:
        """Find .needyconfig file in current dir or home dir."""
        # Check current directory first
        cwd_config = Path.cwd() / CONFIG_FILENAME
        if cwd_config.exists():
            return cwd_config
        
        # Check home directory
        home_config = Path.home() / CONFIG_FILENAME
        if home_config.exists():
            return home_config
        
        return None

    @classmethod
    def load(cls, path: Optional[Path] = None) -> Optional["NeedyConfig"]:
        """Load configuration from file.
        
        Args:
            path: Explicit path to config file. If None, searches default locations.
            
        Returns:
            NeedyConfig if found and valid, None otherwise.
        """
        config_path = path or cls.find_config_path()
        if config_path is None or not config_path.exists():
            return None
        
        parser = configparser.ConfigParser()
        parser.read(config_path)
        
        # Required: agent name
        if "agent" not in parser or "name" not in parser["agent"]:
            return None
        
        agent_name = parser["agent"]["name"]
        
        # Optional: NATS URL
        nats_url = DEFAULT_NATS_URL
        if "nats" in parser and "url" in parser["nats"]:
            nats_url = parser["nats"]["url"]
        
        # Optional: temp dir
        temp_dir = DEFAULT_TEMP_DIR
        if "storage" in parser and "temp_dir" in parser["storage"]:
            temp_dir = parser["storage"]["temp_dir"]
        
        return cls(
            agent_name=agent_name,
            nats_url=nats_url,
            temp_dir=temp_dir,
            config_path=config_path,
        )

    def save(self, path: Optional[Path] = None) -> Path:
        """Save configuration to file.
        
        Args:
            path: Where to save. Defaults to current directory.
            
        Returns:
            Path where config was saved.
        """
        save_path = path or (Path.cwd() / CONFIG_FILENAME)
        
        parser = configparser.ConfigParser()
        
        parser["agent"] = {
            "name": self.agent_name,
        }
        
        parser["nats"] = {
            "url": self.nats_url,
        }
        
        parser["storage"] = {
            "temp_dir": str(self.temp_dir),
        }
        
        with open(save_path, "w") as f:
            parser.write(f)
        
        self.config_path = save_path
        return save_path


def require_config() -> NeedyConfig:
    """Load config or raise an error with helpful message.
    
    Raises:
        SystemExit: If config not found.
    """
    config = NeedyConfig.load()
    if config is None:
        import click
        raise click.ClickException(
            f"No {CONFIG_FILENAME} found. Run 'nd init' first to create one."
        )
    return config
