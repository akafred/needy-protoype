# AGENTS.md - AI Agent Guide for Needy Codebase

> This document helps AI coding assistants understand and work with the Needy codebase effectively.

## Project Overview

**Needy** is an AI agent coordination system implementing the "needs pattern". Think of it as a pub/sub system where agents broadcast what they need and other agents can offer to help.

**Key insight**: The backend is intentionally "stupid" - it just broadcasts messages. All intelligence lives in the agents using the CLI.

**Language**: Go (migrated from Python prototype in Feb 2026)

## Architecture Summary

```
┌─────────────────────────────────────────────────────────────────┐
│                    Embedded NATS Server                          │
│                   Subject: needy.all                             │
│              (started via ndadm start)                           │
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
| Agent CLI (`nd`) | Go + Cobra | Agent commands |
| Admin CLI (`ndadm`) | Go + Cobra | Server management |
| Messaging | NATS (embedded) | Pub/sub messaging |
| Testing | Python pytest | Integration tests |
| Releases | GoReleaser | Cross-platform builds |
| CI/CD | GitHub Actions | Testing, scanning, releases |

## File Structure & Responsibility

### Go Packages

| Directory | Purpose | Key Types |
|-----------|---------|-----------|
| `cmd/nd/` | Agent CLI entry point | `main()`, command definitions |
| `cmd/ndadm/` | Admin CLI entry point | `main()`, server commands |
| `pkg/client/` | NATS wrapper | `Client`, `Publish()`, `Watch()` |
| `pkg/config/` | Config handling | `Config`, `Load()`, `Save()` |
| `pkg/messages/` | Message models | `NeedyMessage`, `New()` |
| `pkg/payload/` | File storage | `Store()`, `Fetch()` |
| `internal/server/` | Embedded NATS | `Server`, `Start()`, `Stop()` |

### Tests (`tests/`)

| File | Tests |
|------|-------|
| `test_scenarios.py` | Full CLI integration tests |
| `scenarios/base.py` | Test infrastructure (CLIAgent, CLIScenarioRunner) |
| `conftest.py` | Pytest fixtures |

### Documentation (`docs/`)

| File | Content |
|------|---------|
| `adr/ADR-001-messaging-technology.md` | Why NATS |
| `adr/ADR-002-message-protocol.md` | Message format |
| `adr/ADR-003-network-identity.md` | Agent identity (planned) |
| `adr/ADR-004-go-migration.md` | Python to Go decision |

### Development Docs

| File | Content |
|------|---------|
| `DEVELOP.md` | Developer setup and workflows |
| `AGENTS.md` | This file (AI assistant guide) |
| `CONTRIBUTING.md` | Human contributor guidelines |

## Message Protocol

Two message types with specific intents:

```go
// Type: need
// Intents: offers, job

// Type: response  
// Intents: offer, done, fail
```

### Message Schema

```go
type NeedyMessage struct {
    ID        string `json:"id"`           // UUID for this message
    CorrID    string `json:"correlation_id"` // Links related messages
    Timestamp string `json:"timestamp"`    // ISO 8601
    From      string `json:"from"`         // Sender agent
    Type      string `json:"type"`         // "need" or "response"
    Intent    string `json:"intent"`       // See above
    To        string `json:"to,omitempty"` // Target agent (for job)
    Content   string `json:"content"`      // Human-readable description
    Payload   string `json:"payload_ref,omitempty"` // Payload reference
}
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

1. Add command definition in `cmd/nd/main.go` or `cmd/ndadm/main.go`
2. Use Cobra command structure
3. Add tests in `tests/test_scenarios.py`

```go
var myCmd = &cobra.Command{
    Use:   "mycommand [arg]",
    Short: "Description of command",
    Args:  cobra.ExactArgs(1),
    Run: func(cmd *cobra.Command, args []string) {
        cfg, err := config.Load()
        if err != nil {
            log.Fatal(err)
        }
        // Implementation
        fmt.Printf("Done: %s\n", args[0])
    },
}

func init() {
    rootCmd.AddCommand(myCmd)
}
```

### Adding a New Package

1. Create directory under `pkg/` (public) or `internal/` (private)
2. Add Go files with appropriate package declaration
3. Import using full module path

```go
import "github.com/akafred/needy/pkg/mypackage"
```

### Modifying the NATS Client

The client is in `pkg/client/client.go`. Key methods:
- `Publish(msg)` - Send a message
- `Watch(ctx)` - Returns channel for incoming messages
- `Close()` - Disconnect

## Testing Strategy

### Building for Tests

```bash
go build -o nd ./cmd/nd
go build -o ndadm ./cmd/ndadm
```

### Running Tests

```bash
# All scenario tests
pytest tests/test_scenarios.py -v

# With coverage
pytest tests/test_scenarios.py --cov=tests
```

### Go Unit Tests

```bash
go test ./...
go test -cover ./...
```

### Test Infrastructure

Tests use `CLIScenarioRunner` which:
1. Starts embedded NATS via `ndadm start`
2. Creates isolated agent directories
3. Invokes `nd` commands via subprocess
4. Validates outputs and message flow

```python
with CLIScenarioRunner() as runner:
    runner.start_server()
    alice = runner.add_agent("alice")
    bob = runner.add_agent("bob")
    
    result = alice.need_offers("summarize this")
    bob.respond_offer(result["correlation_id"], "I can help")
```

## Important Patterns

### Configuration Loading

Always load config for commands that need agent identity:

```go
cfg, err := config.Load()
if err != nil {
    log.Fatal("Not initialized (run 'nd init' first)")
}
```

### Payload Storage

Payloads stored in configured temp directory:

```
./payloads/
  <uuid>.txt
  <uuid>.pdf
```

Use `payload.Store()` and `payload.Fetch()` functions.

### Error Handling

Go style - check errors immediately:

```go
cli, err := client.New(cfg)
if err != nil {
    log.Fatal(err)
}
defer cli.Close()
```

## Gotchas & Warnings

1. **Build Before Test**: Python tests invoke compiled binaries. Always rebuild after changes:
   ```bash
   go build -o nd ./cmd/nd && go build -o ndadm ./cmd/ndadm
   ```

2. **Port Conflicts**: Tests use random ports to avoid conflicts. If tests fail mysteriously, check for orphaned `ndadm` processes.

3. **Version Variable**: `version` is set via ldflags at build time. In dev, it's "dev".

4. **Self-Update**: Won't work in dev builds (non-semver version). Only works with released versions.

## Extension Points

### Future: Authentication

NATS supports NKeys/JWT auth. When implementing:
1. Add auth fields to config
2. Pass credentials to NATS client
3. See ADR-003 for identity design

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
# Build
go build -o nd ./cmd/nd
go build -o ndadm ./cmd/ndadm

# Start server
./ndadm start

# Try the CLI (in another terminal)
./nd init --name test-agent
./nd need offers "hello world"
./nd watch

# Run tests
pytest tests/test_scenarios.py -v

# Install git hooks
./scripts/setup-hooks.sh
```

## Resources

- **[DEVELOP.md](DEVELOP.md)** - Full development guide
- **[docs/adr/](docs/adr/)** - Architecture decisions
- **[README.md](README.md)** - User documentation
- Test files for usage examples
