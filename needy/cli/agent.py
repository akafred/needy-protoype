"""CLI for Needy - AI Agent Coordination System."""

import asyncio
from pathlib import Path
from typing import Optional

import click

from needy.config import NeedyConfig, require_config, CONFIG_FILENAME, DEFAULT_NATS_URL, DEFAULT_TEMP_DIR
from needy.messages import (
    NeedyMessage,
    ResponseIntent,
    create_need_offers,
    create_need_job,
    create_response,
)
from needy.client import NeedyClient, publish_message
from needy.payload import store_payload, fetch_payload, cleanup_payloads, list_payloads


@click.group()
@click.version_option()
def main():
    """Needy - AI Agent Coordination System.
    
    Coordinate AI agents using the needs pattern:
    express needs, offer to help, assign jobs, and share results.
    """
    pass


@main.command()
@click.option("--name", prompt="Agent name", help="Name for this agent")
@click.option("--nats-url", default=DEFAULT_NATS_URL, help="NATS server URL")
@click.option("--temp-dir", default=DEFAULT_TEMP_DIR, help="Temp directory for payloads")
def init(name: str, nats_url: str, temp_dir: str):
    """Initialize Needy configuration.
    
    Creates a .needyconfig file in the current directory.
    """
    config = NeedyConfig(
        agent_name=name,
        nats_url=nats_url,
        temp_dir=temp_dir,
    )
    path = config.save()
    click.echo(f"Created {path}")
    click.echo(f"Agent name: {name}")
    click.echo(f"NATS URL: {nats_url}")


@main.group()
def need():
    """Express a need or assign a job."""
    pass


@need.command("offers")
@click.argument("content")
@click.option("--payload", "-p", type=click.Path(exists=True), help="File to attach")
def need_offers(content: str, payload: Optional[str]):
    """Request offers for a need.
    
    Example: nd need offers "summarize this document" --payload ./doc.pdf
    """
    config = require_config()
    
    payload_ref = None
    if payload:
        # Create message first to get correlation_id
        msg = create_need_offers(config.agent_name, content)
        payload_ref = store_payload(config.temp_dir, msg.correlation_id, Path(payload))
        # Update message with payload reference
        msg = create_need_offers(config.agent_name, content, payload_ref)
    else:
        msg = create_need_offers(config.agent_name, content)
    
    asyncio.run(publish_message(config.nats_url, msg))
    
    click.echo(f"Published need: {msg.id}")
    click.echo(f"Correlation ID: {msg.correlation_id}")
    if payload_ref:
        click.echo(f"Payload: {payload_ref}")


@need.command("job")
@click.argument("agent")
@click.argument("correlation_id")
@click.argument("content")
def need_job(agent: str, correlation_id: str, content: str):
    """Assign a job to a specific agent.
    
    Example: nd need job agent-bob abc123 "proceed with summarization"
    """
    config = require_config()
    
    msg = create_need_job(config.agent_name, agent, correlation_id, content)
    asyncio.run(publish_message(config.nats_url, msg))
    
    click.echo(f"Assigned job to {agent}")
    click.echo(f"Message ID: {msg.id}")


@main.command()
@click.argument("correlation_id")
@click.argument("intent", type=click.Choice(["offer", "done", "fail", "decline"]))
@click.argument("content")
@click.option("--payload", "-p", type=click.Path(exists=True), help="File to attach")
def respond(correlation_id: str, intent: str, content: str, payload: Optional[str]):
    """Respond to a need.
    
    Examples:
    
      nd respond abc123 offer "I can do this with GPT-4"
      
      nd respond abc123 done "Here's the result" --payload ./result.txt
      
      nd respond abc123 fail "API rate limited"
    """
    config = require_config()
    
    payload_ref = None
    if payload:
        payload_ref = store_payload(config.temp_dir, correlation_id, Path(payload))
    
    intent_enum = ResponseIntent(intent)
    msg = create_response(config.agent_name, correlation_id, intent_enum, content, payload_ref)
    
    asyncio.run(publish_message(config.nats_url, msg))
    
    click.echo(f"Published response: {msg.id}")
    if payload_ref:
        click.echo(f"Payload: {payload_ref}")


@main.command()
@click.option("--filter", "-f", "filter_id", help="Filter by correlation ID")
@click.option("--agent", "-a", help="Filter by agent name")
def watch(filter_id: Optional[str], agent: Optional[str]):
    """Watch for messages in real-time.
    
    Press Ctrl+C to stop.
    """
    config = require_config()
    
    click.echo(f"Watching needy.all on {config.nats_url}...")
    click.echo("Press Ctrl+C to stop.\n")
    
    async def run_watch():
        async with NeedyClient(config.nats_url) as client:
            async for msg in client.watch():
                # Apply filters
                if filter_id and msg.correlation_id != filter_id:
                    continue
                if agent and msg.from_agent != agent and msg.to != agent:
                    continue
                
                # Pretty print the message
                display_message(msg)
    
    try:
        asyncio.run(run_watch())
    except KeyboardInterrupt:
        click.echo("\nStopped watching.")


def display_message(msg: NeedyMessage) -> None:
    """Pretty print a message."""
    # Header with type and intent
    type_color = "cyan" if msg.type.value == "need" else "green"
    click.echo(click.style(f"[{msg.type.value}:{msg.intent}]", fg=type_color), nl=False)
    
    # From/to
    click.echo(f" from={msg.from_agent}", nl=False)
    if msg.to:
        click.echo(f" to={msg.to}", nl=False)
    
    # Timestamp (just time part)
    time_str = msg.timestamp.strftime("%H:%M:%S")
    click.echo(click.style(f" ({time_str})", dim=True))
    
    # Content
    click.echo(f"  {msg.content}")
    
    # IDs
    click.echo(click.style(f"  id={msg.id[:8]}... corr={msg.correlation_id[:8]}...", dim=True))
    
    # Payload
    if msg.payload_ref:
        click.echo(click.style(f"  payload: {msg.payload_ref}", fg="yellow"))
    
    click.echo()  # Blank line between messages


@main.command()
@click.argument("payload_ref")
@click.option("--dest", "-d", type=click.Path(), help="Destination directory")
def fetch(payload_ref: str, dest: Optional[str]):
    """Fetch a payload by its reference.
    
    Example: nd fetch /tmp/needy/abc123/doc.pdf
    """
    try:
        dest_path = Path(dest) if dest else None
        result = fetch_payload(payload_ref, dest_path)
        
        if dest_path:
            click.echo(f"Copied to: {result}")
        else:
            click.echo(f"Payload exists at: {result}")
            click.echo(f"Size: {result.stat().st_size} bytes")
    except FileNotFoundError as e:
        raise click.ClickException(str(e))


@main.command()
@click.option("--hours", default=24, help="Delete payloads older than N hours")
@click.option("--dry-run", is_flag=True, help="Show what would be deleted")
def cleanup(hours: int, dry_run: bool):
    """Clean up old payloads.
    
    Example: nd cleanup --hours 48
    """
    config = require_config()
    
    if dry_run:
        payloads = list_payloads(config.temp_dir)
        old = [p for p in payloads if p["age_hours"] > hours]
        if old:
            click.echo(f"Would delete {len(old)} payload directories:")
            for p in old:
                click.echo(f"  {p['correlation_id']} ({p['age_hours']:.1f}h old)")
        else:
            click.echo("No payloads older than {hours} hours.")
    else:
        count = cleanup_payloads(config.temp_dir, hours)
        click.echo(f"Deleted {count} old payload directories.")


@main.command()
def status():
    """Show current configuration and status."""
    config = NeedyConfig.load()
    
    if config is None:
        click.echo(f"No {CONFIG_FILENAME} found.")
        click.echo("Run 'nd init' to create one.")
        return
    
    click.echo("Needy Configuration:")
    click.echo(f"  Config file: {config.config_path}")
    click.echo(f"  Agent name:  {config.agent_name}")
    click.echo(f"  NATS URL:    {config.nats_url}")
    click.echo(f"  Temp dir:    {config.temp_dir}")
    
    # Show payload stats
    payloads = list_payloads(config.temp_dir)
    if payloads:
        click.echo(f"\nStored payloads: {len(payloads)}")
        for p in payloads[:5]:  # Show first 5
            click.echo(f"  {p['correlation_id'][:8]}... ({len(p['files'])} files, {p['age_hours']:.1f}h old)")
        if len(payloads) > 5:
            click.echo(f"  ... and {len(payloads) - 5} more")


if __name__ == "__main__":
    main()
