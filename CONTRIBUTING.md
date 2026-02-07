# Contributing to Needy

## Development Setup

```bash
# Clone and setup
git clone <repo-url>
cd needy
python3 -m venv .venv
source .venv/bin/activate
pip install -e ".[dev]"
```

## Running Tests

```bash
# Unit tests (no external dependencies)
pytest tests/test_messages.py tests/test_config.py tests/test_payload.py tests/test_cli.py -v

# Integration tests (need NATS running)
nats-server &  # Start NATS
pytest tests/test_scenarios.py -v
```

## Code Style

- Use type hints for all function parameters and returns
- Pydantic v2 for data models
- Click for CLI commands
- pytest with async support for testing

## Adding Features

1. **New CLI Command**: Add to `needy/cli.py`, test in `tests/test_cli.py`
2. **New Message Type**: Update `needy/messages.py`, test in `tests/test_messages.py`
3. **Architecture Decision**: Document in `docs/adr/ADR-NNN-*.md`

## Architecture Decision Records

We document significant decisions using [Nygard-style ADRs](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions):

- **Status**: Proposed → Accepted/Rejected → Deprecated/Superseded
- **Context**: What problem are we solving?
- **Decision**: What did we decide?
- **Consequences**: What are the trade-offs?

See existing ADRs in `docs/adr/` for examples.

## Pull Request Process

1. Ensure all tests pass
2. Add tests for new functionality
3. Update documentation (README, AGENTS.md) if needed
4. Create ADR for architectural changes
