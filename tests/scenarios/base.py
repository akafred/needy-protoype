"""CLI-based scenario testing infrastructure for Needy."""

import asyncio
import json
import os
import subprocess
import tempfile
import threading
from dataclasses import dataclass, field
from pathlib import Path
from typing import Optional
import re

from needy.messages import NeedyMessage


@dataclass 
class CLIAgent:
    """An agent that interacts via the CLI."""
    
    name: str
    config_dir: Path
    nats_url: str = "nats://localhost:4222"
    _watch_process: Optional[subprocess.Popen] = field(default=None, repr=False)
    _watch_output: list[str] = field(default_factory=list, repr=False)
    _watch_thread: Optional[threading.Thread] = field(default=None, repr=False)

    def __post_init__(self):
        """Initialize the agent's config."""
        self.config_dir.mkdir(parents=True, exist_ok=True)
        self._init_config()

    def _init_config(self) -> None:
        """Create .needyconfig for this agent."""
        result = self._run_cli([
            "init",
            "--name", self.name,
            "--nats-url", self.nats_url,
            "--temp-dir", str(self.config_dir / "payloads"),
        ])
        if result.returncode != 0:
            raise RuntimeError(f"Failed to init agent {self.name}: {result.stderr}")

    def _run_cli(self, args: list[str], timeout: float = 10.0) -> subprocess.CompletedProcess:
        """Run an nd command for this agent."""
        env = os.environ.copy()
        return subprocess.run(
            ["python", "-m", "needy.cli.agent"] + args,
            cwd=self.config_dir,
            capture_output=True,
            text=True,
            timeout=timeout,
            env=env,
        )

    def need_offers(self, content: str, payload: Optional[Path] = None) -> dict:
        """Express a need requesting offers.
        
        Returns:
            Dict with message_id and correlation_id
        """
        args = ["need", "offers", content]
        if payload:
            args.extend(["--payload", str(payload)])
        
        result = self._run_cli(args)
        if result.returncode != 0:
            raise RuntimeError(f"need offers failed: {result.stderr}")
        
        # Parse output for IDs
        output = result.stdout
        msg_id = self._extract_id(output, "Published need:")
        corr_id = self._extract_id(output, "Correlation ID:")
        
        return {"message_id": msg_id, "correlation_id": corr_id, "output": output}

    def need_job(self, agent: str, correlation_id: str, content: str) -> dict:
        """Assign a job to an agent."""
        result = self._run_cli(["need", "job", agent, correlation_id, content])
        if result.returncode != 0:
            raise RuntimeError(f"need job failed: {result.stderr}")
        
        msg_id = self._extract_id(result.stdout, "Message ID:")
        return {"message_id": msg_id, "output": result.stdout}

    def respond(
        self, 
        correlation_id: str, 
        intent: str, 
        content: str,
        payload: Optional[Path] = None,
    ) -> dict:
        """Respond to a need."""
        args = ["respond", correlation_id, intent, content]
        if payload:
            args.extend(["--payload", str(payload)])
        
        result = self._run_cli(args)
        if result.returncode != 0:
            raise RuntimeError(f"respond failed: {result.stderr}")
        
        msg_id = self._extract_id(result.stdout, "Published response:")
        return {"message_id": msg_id, "output": result.stdout}

    def respond_offer(self, correlation_id: str, content: str) -> dict:
        """Respond with an offer."""
        return self.respond(correlation_id, "offer", content)

    def respond_done(self, correlation_id: str, content: str, payload: Optional[Path] = None) -> dict:
        """Respond that job is done."""
        return self.respond(correlation_id, "done", content, payload)

    def respond_fail(self, correlation_id: str, content: str) -> dict:
        """Respond that job failed."""
        return self.respond(correlation_id, "fail", content)

    def start_watch(self) -> None:
        """Start watching for messages in background."""
        if self._watch_process:
            return
        
        self._watch_output = []
        self._watch_process = subprocess.Popen(
            ["python", "-m", "needy.cli.agent", "watch"],
            cwd=self.config_dir,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
        )
        
        def read_output():
            while self._watch_process and self._watch_process.poll() is None:
                line = self._watch_process.stdout.readline()
                if line:
                    self._watch_output.append(line)
        
        self._watch_thread = threading.Thread(target=read_output, daemon=True)
        self._watch_thread.start()

    def stop_watch(self) -> list[str]:
        """Stop watching and return captured output."""
        if self._watch_process:
            self._watch_process.terminate()
            try:
                self._watch_process.wait(timeout=2)
            except subprocess.TimeoutExpired:
                self._watch_process.kill()
            self._watch_process = None
        
        return self._watch_output

    def get_watch_output(self) -> list[str]:
        """Get current watch output without stopping."""
        return list(self._watch_output)

    def status(self) -> str:
        """Get agent status."""
        result = self._run_cli(["status"])
        return result.stdout

    def fetch(self, payload_ref: str, dest: Optional[Path] = None) -> dict:
        """Fetch a payload."""
        args = ["fetch", payload_ref]
        if dest:
            args.extend(["--dest", str(dest)])
        
        result = self._run_cli(args)
        if result.returncode != 0:
            raise RuntimeError(f"fetch failed: {result.stderr}")
        
        return {"output": result.stdout}

    def cleanup(self, hours: int = 24, dry_run: bool = False) -> str:
        """Cleanup old payloads."""
        args = ["cleanup", "--hours", str(hours)]
        if dry_run:
            args.append("--dry-run")
        
        result = self._run_cli(args)
        return result.stdout

    @staticmethod
    def _extract_id(output: str, prefix: str) -> Optional[str]:
        """Extract an ID from CLI output."""
        for line in output.split("\n"):
            if prefix in line:
                # Extract the ID part after the prefix
                parts = line.split(prefix)
                if len(parts) > 1:
                    return parts[1].strip()
        return None


class CLIScenarioRunner:
    """Runs CLI-based test scenarios."""
    
    def __init__(self, nats_url: str = "nats://localhost:4222"):
        self.nats_url = nats_url
        self.agents: dict[str, CLIAgent] = {}
        self._temp_dir: Optional[tempfile.TemporaryDirectory] = None
        self._base_dir: Optional[Path] = None
        self._server_process: Optional[subprocess.Popen] = None

    def _run_admin(self, args: list[str]) -> subprocess.CompletedProcess:
        """Run an ndadm command."""
        env = os.environ.copy()
        if self._base_dir:
            env["NEEDY_SERVER_DIR"] = str(self._base_dir / "server")
        
        return subprocess.run(
            ["python", "-m", "needy.cli.admin"] + args,
            capture_output=True,
            text=True,
            env=env,
        )

    def start_server(self) -> None:
        """Start the NATS server using ndadm."""
        if not self._base_dir:
            raise RuntimeError("Runner not setup")
            
        # Find a free port
        import socket
        sock = socket.socket()
        sock.bind(("", 0))
        port = sock.getsockname()[1]
        sock.close()
        
        # Update runner's NATS URL so subsequent add_agent calls use it
        self.nats_url = f"nats://localhost:{port}"
            
        print(f"Starting NATS server via ndadm on port {port}...")
        result = self._run_admin(["start", "--port", str(port)])
        
        if result.returncode != 0:
            print(f"ndadm start failed: {result.stderr}")
            if "already running" not in result.stdout:
                 raise RuntimeError(f"Failed to start server: {result.stderr}")
        
        # Helper to wait for port
        import time
        for i in range(100):
            try:
                s = socket.create_connection(("localhost", port), timeout=0.1)
                s.close()
                break
            except (ConnectionRefusedError, OSError):
                time.sleep(0.1)
        else:
            print(f"ndadm output: {result.stdout}")
            print(f"ndadm stderr: {result.stderr}")
            raise RuntimeError(f"Server failed to bind to port {port}")

    def stop_server(self) -> None:
        """Stop the NATS server using ndadm."""
        self._run_admin(["stop"])

    def setup(self) -> None:
        """Set up the scenario environment."""
        self._temp_dir = tempfile.TemporaryDirectory()
        self._base_dir = Path(self._temp_dir.name)

    def cleanup(self) -> None:
        """Clean up all agents and temp files."""
        for agent in self.agents.values():
            agent.stop_watch()
        self.agents.clear()
        
        if self._server_process:
             # If we started it manually (future refactoring), kill it. 
             # But we use ndadm stop_server now.
             pass

        self.stop_server()

        if self._temp_dir:
            self._temp_dir.cleanup()
            self._temp_dir = None

    def add_agent(self, name: str) -> CLIAgent:
        """Create a new CLI agent."""
        if not self._base_dir:
            raise RuntimeError("Runner not set up. Call setup() first.")
        
        agent_dir = self._base_dir / name
        agent = CLIAgent(name, agent_dir, self.nats_url)
        self.agents[name] = agent
        return agent

    def get_agent(self, name: str) -> CLIAgent:
        """Get an agent by name."""
        return self.agents[name]

    def __enter__(self) -> "CLIScenarioRunner":
        self.setup()
        return self

    def __exit__(self, exc_type, exc_val, exc_tb) -> None:
        self.cleanup()
