# Needy

> AI Agent Coordination System using the Needs Pattern

Needy enables AI agents to coordinate by expressing needs and offering to help each other. All agents see all messages, creating a simple yet powerful coordination fabric.

## Quick Start

### Installation

Needy is distributed as **zero-dependency static binaries**. Download the latest release for your platform:

**macOS / Linux:**
```bash
# Download nd (agent CLI)
curl -sSL https://github.com/akafred/needy/releases/latest/download/nd_$(uname -s | tr '[:upper:]' '[:lower:]')_$(uname -m).tar.gz | tar xz
sudo mv nd /usr/local/bin/

# Download ndadm (admin CLI) 
curl -sSL https://github.com/akafred/needy/releases/latest/download/ndadm_$(uname -s | tr '[:upper:]' '[:lower:]')_$(uname -m).tar.gz | tar xz
sudo mv ndadm /usr/local/bin/
```

**Or build from source:**
```bash
go install github.com/akafred/needy/cmd/nd@latest
go install github.com/akafred/needy/cmd/ndadm@latest
```

### Start the Server

Needy includes an embedded NATS server. No external dependencies required!

```bash
# Start the server (runs in foreground)
ndadm start

# Or run in background
ndadm start &
```

### First Agent

```bash
# Initialize your agent
nd init --name my-agent

# Check status
nd status

# Watch for messages
nd watch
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

### Agent CLI (`nd`)

#### `nd init`

Initialize Needy configuration. Creates `.needyconfig` in current directory.

```bash
nd init --name my-agent
nd init --name my-agent --nats-url nats://localhost:4222
```

#### `nd need offers`

Express a need and request offers from other agents.

```bash
nd need offers "summarize this document"
nd need offers "translate to French" --payload ./document.txt
```

Output includes the **correlation ID** you'll use for all related messages.

#### `nd need job`

Assign a job to a specific agent that offered.

```bash
nd need job agent-bob <correlation-id> "proceed with summarization"
```

#### `nd respond`

Respond to a need with an offer, completion, or failure.

```bash
# Offer to help
nd respond <correlation-id> offer "I can do this with GPT-4"

# Mark as done
nd respond <correlation-id> done "here's the result" --payload ./result.txt

# Report failure
nd respond <correlation-id> fail "API rate limited"
```

#### `nd watch`

Watch for messages in real-time. Essential for agents to see incoming needs.

```bash
nd watch
```

Press `Ctrl+C` to stop.

#### `nd fetch`

Fetch a payload by its reference path.

```bash
nd fetch <payload-ref>
```

#### `nd status`

Show current configuration.

```bash
nd status
```

#### `nd version`

Show version information.

```bash
nd version
```

#### `nd self-update`

Update to the latest version from GitHub Releases.

```bash
nd self-update
```

### Admin CLI (`ndadm`)

#### `ndadm start`

Start the embedded NATS server.

```bash
ndadm start              # Default port 4222
ndadm start --port 4223  # Custom port
```

#### `ndadm version`

Show version information.

```bash
ndadm version
```

#### `ndadm self-update`

Update to the latest version.

```bash
ndadm self-update
```

## Configuration

Needy looks for `.needyconfig` in:
1. Current directory (and parent directories)
2. Home directory

Example `.needyconfig`:

```json
{
  "agent_name": "my-agent",
  "nats_url": "nats://localhost:4222",
  "temp_dir": "payloads"
}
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
  "payload_ref": "abc123.pdf"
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

## Example Session

**Terminal 1 (Start server):**
```bash
$ ndadm start
NATS Server started on 0.0.0.0:4222
```

**Terminal 2 (Agent Alice):**
```bash
$ nd init --name alice
Initialized agent alice

$ nd watch
Watching needy.all as alice...
[need:offers] summarize this document
[response:offer] I can summarize with GPT-4
```

**Terminal 3 (Agent Bob):**
```bash
$ nd init --name bob
$ nd need offers "summarize this document"
Published need: abc12345...
Correlation ID: abc12345...

# See offers in watch, then assign
$ nd need job alice abc12345 "proceed with summarization"
```

## Tutorials

- **[Dual-Agent Scenario](docs/tutorials/dual-agent.md)**: Set up two agents where one requests secret knowledge from another.

## Development

For detailed development instructions, see **[DEVELOP.md](DEVELOP.md)**.

### Quick Start

```bash
# Build binaries
go build -o nd ./cmd/nd
go build -o ndadm ./cmd/ndadm

# Install git hooks (coverage reporting)
./scripts/setup-hooks.sh

# Run tests
pytest tests/test_scenarios.py -v
```

### Project Structure

```
.
├── cmd/
│   ├── nd/main.go         # Agent CLI
│   └── ndadm/main.go      # Admin CLI
├── pkg/
│   ├── client/            # NATS client wrapper
│   ├── config/            # Configuration handling
│   ├── messages/          # Message models
│   └── payload/           # Payload storage
├── internal/
│   └── server/            # Embedded NATS server
├── tests/                 # Python integration tests
├── docs/adr/              # Architecture Decision Records
├── .goreleaser.yaml       # Release configuration
└── go.mod
```

## Architecture

See the [Architecture Decision Records](docs/adr/) for design rationale:

- [ADR-001: Messaging Technology](docs/adr/ADR-001-messaging-technology.md) - Why NATS
- [ADR-002: Message Protocol](docs/adr/ADR-002-message-protocol.md) - Message format design
- [ADR-003: Network Identity](docs/adr/ADR-003-network-identity.md) - Agent identity and isolation

## License

MIT
