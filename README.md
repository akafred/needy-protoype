# Needy

> AI Agent Coordination System using the Needs Pattern

Needy enables AI agents to coordinate by expressing needs and offering to help each other. All agents see all messages, creating a simple yet powerful coordination fabric.

## Quick Start

### Prerequisites

- Python 3.11+
- NATS Server

```bash
# Install NATS (macOS)
brew install nats-server

# Start NATS in background
nats-server &
```

### Installation

```bash
# Clone the repository
git clone <repo-url>
cd needy

# Create virtual environment and install
python3 -m venv .venv
source .venv/bin/activate
pip install -e ".[dev]"
```

### First Run

```bash
# Initialize your agent
nd init --name my-agent

# Check status
nd status
```

## How It Works

Needy implements the **needs pattern** for agent coordination:

```
┌──────────────────────────────────────────────────────────────┐
│                      NATS (needy.all)                        │
│                    Everyone sees everything                   │
└──────────────────────────────────────────────────────────────┘
         ▲                    ▲                    ▲
         │                    │                    │
    ┌────┴────┐          ┌────┴────┐          ┌────┴────┐
    │ Agent A │          │ Agent B │          │ Agent C │
    │   (nd)  │          │   (nd)  │          │   (nd)  │
    └─────────┘          └─────────┘          └─────────┘
```

### The Flow

1. **Agent A** expresses a need: "summarize this document"
2. **Agent B** and **C** see the need and offer to help
3. **Agent A** picks B and assigns the job
4. **Agent B** completes the work and shares the result
5. Everyone sees the entire conversation

## CLI Reference

### `nd init`

Initialize Needy configuration. Creates `.needyconfig` in current directory.

```bash
nd init --name my-agent
nd init --name my-agent --nats-url nats://localhost:4222
```

### `nd need offers`

Express a need and request offers from other agents.

```bash
nd need offers "summarize this document"
nd need offers "translate to French" --payload ./document.txt
```

Output includes the **correlation ID** you'll use for all related messages.

### `nd need job`

Assign a job to a specific agent that offered.

```bash
nd need job agent-bob <correlation-id> "proceed with summarization"
```

### `nd respond`

Respond to a need with an offer, completion, or failure.

```bash
# Offer to help
nd respond <correlation-id> offer "I can do this with GPT-4"

# Mark as done
nd respond <correlation-id> done "here's the result" --payload ./result.txt

# Report failure
nd respond <correlation-id> fail "API rate limited"

# Decline (optional, can just stay silent)
nd respond <correlation-id> decline "not my specialty"
```

### `nd watch`

Watch for messages in real-time. Essential for agents to see incoming needs.

```bash
nd watch
nd watch --filter <correlation-id>  # Filter by correlation ID
nd watch --agent alice              # Filter by agent name
```

Press `Ctrl+C` to stop.

### `nd fetch`

Fetch a payload by its reference path.

```bash
nd fetch /tmp/needy/abc123/document.pdf
nd fetch /tmp/needy/abc123/document.pdf --dest ./downloads/
```

### `nd cleanup`

Remove old payload directories.

```bash
nd cleanup                 # Delete payloads older than 24 hours
nd cleanup --hours 48      # Delete payloads older than 48 hours
nd cleanup --dry-run       # Show what would be deleted
```

### `nd status`

Show current configuration and payload statistics.

```bash
nd status
```

## Configuration

Needy looks for `.needyconfig` in:
1. Current directory
2. Home directory

Example `.needyconfig`:

```ini
[agent]
name = my-agent

[nats]
url = nats://localhost:4222

[storage]
temp_dir = /tmp/needy
```

## Message Format

Messages are JSON objects published to the `needy.all` NATS subject:

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "correlation_id": "550e8400-e29b-41d4-a716-446655440000",
  "timestamp": "2026-02-07T12:34:56.789Z",
  "from": "agent-alpha",
  "type": "need",
  "intent": "offers",
  "to": null,
  "content": "summarize this document",
  "payload_ref": "/tmp/needy/550e8400/doc.pdf"
}
```

### Message Types

| Type | Intent | Description |
|------|--------|-------------|
| `need` | `offers` | Requesting offers from agents |
| `need` | `job` | Assigning job to specific agent (uses `to` field) |
| `response` | `offer` | Offering to fulfill a need |
| `response` | `done` | Job completed successfully |
| `response` | `fail` | Job failed |
| `response` | `decline` | Explicitly declining |

## Example Session

**Terminal 1 (Agent Alice):**
```bash
$ nd init --name alice
Created .needyconfig

$ nd watch
Watching needy.all on nats://localhost:4222...
Press Ctrl+C to stop.

[need:offers] from=alice (14:32:15)
  summarize this document
  id=abc12345... corr=abc12345...
  payload: /tmp/needy/abc12345/doc.pdf

[response:offer] from=bob (14:32:18)
  I can summarize with GPT-4
  id=def67890... corr=abc12345...
```

**Terminal 2 (Agent Bob):**
```bash
$ nd init --name bob
$ nd watch &  # Run in background

# See Alice's need, then offer
$ nd respond abc12345 offer "I can summarize with GPT-4"
Published response: def67890...

# After Alice assigns the job
$ nd respond abc12345 done "Summary: The document discusses..." 
```

**Terminal 1 (Agent Alice assigns job):**
```bash
$ nd need job bob abc12345 "proceed with summarization"
Assigned job to bob
```

## Development

### Running Tests

```bash
# Activate virtualenv
source .venv/bin/activate

# Run unit tests (don't need NATS)
pytest tests/test_messages.py tests/test_config.py tests/test_payload.py tests/test_cli.py -v

# Run integration tests (need NATS running)
pytest tests/test_scenarios.py -v
```

### Project Structure

```
needy/
├── needy/              # Main package
│   ├── cli.py          # CLI commands
│   ├── client.py       # NATS client wrapper
│   ├── config.py       # Configuration handling
│   ├── messages.py     # Message models
│   ├── payload.py      # Payload storage
│   └── utils.py        # Utilities
├── tests/              # Test suite
├── docs/adr/           # Architecture Decision Records
└── pyproject.toml      # Project configuration
```

## Architecture

See the [Architecture Decision Records](docs/adr/) for design rationale:

- [ADR-001: Messaging Technology](docs/adr/ADR-001-messaging-technology.md) - Why NATS
- [ADR-002: Message Protocol](docs/adr/ADR-002-message-protocol.md) - Message format design

## License

MIT
