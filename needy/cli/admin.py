"""Needy Admin CLI (ndadm)."""

import click
import os
import sys
from pathlib import Path

# Add project root to path if running from source
if __name__ == "__main__":
    sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../..")))

from needy import __version__

import shutil
from needy.server import NATSServer

import os

def get_server_dir() -> Path:
    """Get the directory for NATS server installation."""
    if os.environ.get("NEEDY_SERVER_DIR"):
        return Path(os.environ["NEEDY_SERVER_DIR"])
    return Path.home() / ".needy" / "server"

@click.group()
@click.version_option(__version__, message="%(version)s")
def main():
    """Needy Admin - Operator Tools."""
    pass

@main.command()
@click.argument("network_id")
def create(network_id: str):
    """Create a new network configuration."""
    click.echo(f"Creating network: {network_id}")
    # TODO: Implement network creation logic
    click.echo("Not implemented yet.")

@main.command()
@click.option("--port", "-p", type=int, default=4222, help="Port to listen on.")
def start(port: int):
    """Start local NATS server."""
    server = NATSServer(get_server_dir())
    if server.is_running():
        click.echo("Server is already running.")
        return
        
    click.echo(f"Starting NATS server on port {port}...")
    try:
        server.ensure_installed()
        server.start(port=port)
        click.echo(f"Server started (PID: {server.status()['pid']})")
    except Exception as e:
        click.echo(f"Failed to start server: {e}", err=True)

@main.command()
def stop():
    """Stop the NATS server."""
    server = NATSServer(get_server_dir())
    if not server.is_running():
        click.echo("Server is not running.")
        return
        
    try:
        server.stop()
        click.echo("Server stopped.")
    except Exception as e:
        click.echo(f"Failed to stop server: {e}", err=True)

@main.command()
def status():
    """Check server status."""
    server = NATSServer(get_server_dir())
    status = server.status()
    
    click.echo(f"NATS Server Status:")
    click.echo(f"  Running: {status['running']}")
    if status['running']:
        click.echo(f"  PID: {status['pid']}")
        click.echo(f"  Log: {status['log_file']}")
        click.echo(f"  Data: {status['data_dir']}")
    else:
        click.echo("  Stopped")

if __name__ == "__main__":
    main()
