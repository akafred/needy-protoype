# AGENTS.md - AI Agent Guide for Needy Codebase

> This document helps AI coding assistants understand and work with the Needy codebase effectively.

## Project Overview

**Needy** is an AI agent coordination system implementing the "needs pattern". Think of it as a pub/sub system where agents broadcast what they need and other agents can offer to help.

**Key insight**: The backend is intentionally "stupid" - it just broadcasts messages. All intelligence lives in the agents using the CLI.

## Architecture Summary

```
┌─────────────────────────────────────────────────────────────────┐
│                         NATS Server                              │
│                   Subject: needy.all                             │
│              (all messages broadcast here)                       │
└─────────────────────────────────────────────────────────────────┘
                              │
                    ┌─────────┴─────────┐
                    │                   │
              ┌─────┴─────┐       ┌─────┴─────┐
              │  nd CLI   │       │  nd CLI   │
              │ (Agent A) │       │ (Agent B) │
              └───────────┘       └───────────┘
                    │                   │
              .needyconfig        .needyconfig
```

## Tech Stack

| Component | Technology | Purpose |
|-----------|------------|---------|
| CLI | Click | Command-line interface |
| Messaging | NATS (nats-py) | Pub/sub messaging |
| Models | Pydantic v2 | Message validation |
| Testing | pytest, pytest-asyncio | Test framework |
| Packaging | Hatch (pyproject.toml) | Build system |

## File Structure & Responsibility

### Core Package (`needy/`)

| File | Purpose | Key Classes/Functions |
|------|---------|----------------------|
| `cli.py` | CLI commands | `main()`, command functions |
| `client.py` | NATS wrapper | `NeedyClient`, `publish_message()` |
| `config.py` | Config handling | `NeedyConfig`, `require_config()` |
| `messages.py` | Message models | `NeedyMessage`, `create_need_*()`, `create_response()` |
| `payload.py` | File storage | `store_payload()`, `fetch_payload()`, `cleanup_payloads()` |
| `utils.py` | Helpers | `generate_id()`, `now_iso()` |

### Tests (`tests/`)

| File | Tests |
|------|-------|
| `test_messages.py` | Message models and factories |
| `test_config.py` | Config loading/saving |
| `test_payload.py` | Payload storage |
| `test_cli.py` | CLI commands (unit) |
| `test_scenarios.py` | Integration tests (need NATS) |
| `scenarios/base.py` | CLI-based test infrastructure |

### Documentation (`docs/`)

| File | Content |
|------|---------|
| `adr/ADR-001-messaging-technology.md` | Why we chose NATS |
| `adr/ADR-002-message-protocol.md` | Message format specification |

## Message Protocol

Two message types with specific intents:

```python
# Type: need
# Intents: offers, job

# Type: response  
# Intents: offer, done, fail, decline
```

### Message Schema

```python
class NeedyMessage(BaseModel):
    id: str                    # UUID for this message
    correlation_id: str        # Links related messages
    timestamp: datetime        # ISO 8601
    from_agent: str            # Sender (alias="from" in JSON)
    type: MessageType          # "need" or "response"
    intent: str                # See above
    to: Optional[str]          # Target agent for directed messages
    content: str               # Human-readable description
    payload_ref: Optional[str] # Path to payload file
```

### Typical Flow

```
1. A: need:offers    "summarize doc"     (correlation_id = X)
2. B: response:offer "I can do it"       (correlation_id = X)
3. A: need:job       to=B "proceed"      (correlation_id = X)
4. B: response:done  "summary: ..."      (correlation_id = X)
```

## Common Tasks

### Adding a New CLI Command

1. Add command function in `needy/cli.py`
2. Decorate with `@main.command()` or add to subgroup
3. Use `require_config()` if command needs agent identity
4. Add tests in `tests/test_cli.py`

```python
@main.command()
@click.argument("arg")
def mycommand(arg: str):
    """Command description."""
    config = require_config()
    # Implementation
    click.echo(f"Done: {arg}")
```

### Adding a New Message Type

1. Add intent enum value in `needy/messages.py`
2. Create factory function if needed
3. Update CLI commands to use it
4. Add tests in `tests/test_messages.py`

### Modifying the NATS Client

The client is in `needy/client.py`. Key methods:
- `publish()` - Send a message
- `subscribe()` - Register callback for messages
- `watch()` - Async iterator for messages

All methods are async. Use `asyncio.run()` in CLI commands.

## Testing Strategy

### Unit Tests (No NATS Required)

```bash
pytest tests/test_messages.py tests/test_config.py tests/test_payload.py tests/test_cli.py
```

These use:
- Pydantic model validation
- Click's `CliRunner` for CLI testing
- Temporary directories for file tests

### Integration Tests (Require NATS)

```bash
# Start NATS first
nats-server

# Run integration tests
pytest tests/test_scenarios.py -v
```

Use `@requires_nats` marker to skip if NATS unavailable.

### CLI-Based Scenario Testing

Tests use actual CLI commands via subprocess:

```python
class CLIAgent:
    def need_offers(self, content: str) -> dict:
        # Runs: nd need offers "content"
        
    def respond_offer(self, correlation_id: str, content: str) -> dict:
        # Runs: nd respond <id> offer "content"
```

This tests the full stack as users experience it.

## Important Patterns

### Async/Sync Bridge

CLI is synchronous but NATS client is async:

```python
# In CLI command
asyncio.run(publish_message(config.nats_url, msg))
```

### Configuration Loading

Always use `require_config()` for commands that need agent identity:

```python
def mycommand():
    config = require_config()  # Raises ClickException if no config
    # Use config.agent_name, config.nats_url, etc.
```

### Payload Storage

Payloads stored in temp directory by correlation_id:

```
/tmp/needy/
  <correlation-id>/
    filename1.txt
    filename2.pdf
```

Use `store_payload()` and `fetch_payload()` functions.

## Gotchas & Warnings

1. **JSON Serialization**: Use `model_dump_json(by_alias=True)` to get `"from"` instead of `"from_agent"`

2. **macOS Paths**: `/var` symlinks to `/private/var`. Use `.resolve()` for path comparisons in tests.

3. **NATS Connection**: Always use context manager or explicit close:
   ```python
   async with NeedyClient(url) as client:
       await client.publish(msg)
   ```

4. **Test Isolation**: CLI tests use `runner.isolated_filesystem()` for clean state.

## Extension Points

### Future: Authentication

NATS supports NKeys/JWT auth. When implementing:
1. Add auth fields to config
2. Pass credentials to NATS client
3. Update ADR-001 with auth decision

### Future: Message Persistence

Enable NATS JetStream for:
- Message replay
- At-least-once delivery
- Stream persistence

### Future: Topic Filtering

Currently all messages go to `needy.all`. Could add:
- `needy.need.*` - All needs
- `needy.agent.<name>` - Direct to agent

## Quick Reference

```bash
# Run tests
source .venv/bin/activate
pytest -v

# Start NATS
nats-server

# Try the CLI
nd init --name test-agent
nd need offers "hello world"
nd watch
```

## Questions?

- Check ADRs in `docs/adr/` for design decisions
- Check test files for usage examples
- Message format defined in `needy/messages.py`
