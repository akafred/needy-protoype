"""NATS server management."""

import asyncio
import os
import platform
import shutil
import subprocess
import tarfile
import zipfile
from pathlib import Path
from typing import Optional
from urllib.request import urlretrieve

# NATS server version
NATS_VERSION = "2.10.11"


class NATSServer:
    """Manages the NATS server process."""

    def __init__(self, work_dir: Path):
        self.work_dir = work_dir
        self.bin_dir = work_dir / "bin"
        self.config_dir = work_dir / "config"
        self.data_dir = work_dir / "data"
        self.pid_file = work_dir / "nats.pid"
        self.log_file = work_dir / "nats.log"
        self._process: Optional[subprocess.Popen] = None

    def ensure_installed(self) -> None:
        """Download and install NATS server if not present."""
        self.bin_dir.mkdir(parents=True, exist_ok=True)
        nats_bin = self.bin_dir / "nats-server"
        
        if nats_bin.exists():
            return

        print(f"Downloading NATS server v{NATS_VERSION}...")
        
        system = platform.system().lower()
        machine = platform.machine().lower()
        
        if system == "darwin":
            os_name = "darwin"
        elif system == "linux":
            os_name = "linux"
        elif system == "windows":
            os_name = "windows"
        else:
            raise RuntimeError(f"Unsupported OS: {system}")
            
        if machine in ("x86_64", "amd64"):
            arch = "amd64"
        elif machine in ("arm64", "aarch64"):
            arch = "arm64"
        else:
            raise RuntimeError(f"Unsupported architecture: {machine}")
            
        url = f"https://github.com/nats-io/nats-server/releases/download/v{NATS_VERSION}/nats-server-v{NATS_VERSION}-{os_name}-{arch}.zip"
        if system != "windows":
            url = url.replace(".zip", ".tar.gz")
            
        archive_path = self.work_dir / "nats-server.archive"
        urlretrieve(url, archive_path)
        
        print("Extracting...")
        if url.endswith(".zip"):
            with zipfile.ZipFile(archive_path, "r") as z:
                z.extractall(self.work_dir)
        else:
            with tarfile.open(archive_path, "r:gz") as t:
                t.extractall(self.work_dir)
                
        # Move binary to bin dir
        extracted_dir = self.work_dir / f"nats-server-v{NATS_VERSION}-{os_name}-{arch}"
        shutil.move(extracted_dir / "nats-server", nats_bin)
        
        # Cleanup
        shutil.rmtree(extracted_dir)
        archive_path.unlink()
        
        # Make executable
        nats_bin.chmod(0o755)
        print("Installation complete.")

    def start(self, config_file: Optional[Path] = None, port: int = 4222) -> None:
        """Start the NATS server."""
        if self.is_running():
            print("Server is already running.")
            return

        self.ensure_installed()
        self.data_dir.mkdir(parents=True, exist_ok=True)
        
        cmd = [str(self.bin_dir / "nats-server")]
        if config_file:
            cmd.extend(["-c", str(config_file)])
        else:
            # Default dev mode ports
            cmd.extend(["-p", str(port), "-m", "8222"])
            
        # Store data in our dir
        cmd.extend(["-sd", str(self.data_dir)])
            
        print(f"Starting NATS server: {' '.join(cmd)}")
        
        with open(self.log_file, "w") as log:
            self._process = subprocess.Popen(
                cmd,
                stdout=log,
                stderr=subprocess.STDOUT,
                text=True
            )
            
        # Save PID
        self.pid_file.write_text(str(self._process.pid))
        print(f"Server started with PID {self._process.pid}")

    def stop(self) -> None:
        """Stop the NATS server."""
        if not self.is_running():
            print("Server is not running.")
            return
            
        pid = int(self.pid_file.read_text().strip())
        try:
            os.kill(pid, 15)  # SIGTERM
            print(f"Stopped server (PID {pid})")
        except ProcessLookupError:
            print(f"Process {pid} not found, cleaning up PID file.")
        
        if self.pid_file.exists():
            self.pid_file.unlink()

    def is_running(self) -> bool:
        """Check if server is running."""
        if not self.pid_file.exists():
            return False
            
        pid = int(self.pid_file.read_text().strip())
        try:
            os.kill(pid, 0)  # Check if process exists
            return True
        except ProcessLookupError:
            # Process died but PID file remains
            self.pid_file.unlink()
            return False

    def status(self) -> dict:
        """Get server status."""
        running = self.is_running()
        return {
            "running": running,
            "pid": self.pid_file.read_text().strip() if running else None,
            "log_file": str(self.log_file),
            "data_dir": str(self.data_dir),
            "version": NATS_VERSION
        }
