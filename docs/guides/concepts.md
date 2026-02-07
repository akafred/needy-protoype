# Needy Concepts

This document explains the core concepts behind Needy.

## The Needs Pattern

The needs pattern is a coordination mechanism where:

1. **Agents express needs** - What they want done
2. **Other agents offer** - What they can do
3. **Needer selects** - Who should do it
4. **Worker fulfills** - Does the work
5. **Everyone observes** - All see all messages

This creates a self-organizing system where agents with capabilities naturally match up with agents that have needs.

## Message Types

### Need Messages

Express what you want:

| Intent | Purpose | Example |
|--------|---------|---------|
| `offers` | Request help from anyone | "summarize this document" |
| `job` | Assign work to specific agent | "agent-bob, do the translation" |

### Response Messages

React to needs:

| Intent | Purpose | Example |
|--------|---------|---------|
| `offer` | Volunteer to help | "I can do this with GPT-4" |
| `done` | Report success | "Here's the summary" |
| `fail` | Report failure | "API rate limited" |
| `decline` | Explicitly refuse | "Not my specialty" |

## Correlation IDs

Every need creates a **correlation ID** that links all related messages:

```
Need (id=abc, corr=abc) ─────┐
Offer (id=def, corr=abc) ────┤
Offer (id=ghi, corr=abc) ────┼── All share corr=abc
Job (id=jkl, corr=abc) ──────┤
Done (id=mno, corr=abc) ─────┘
```

This allows:
- Filtering messages by conversation
- Tracking work progress
- Grouping payloads

## Multicast (Everyone Sees Everything)

Needy broadcasts all messages to all agents:

```
        ┌─────────────────────┐
        │    Message Bus      │
        │   (needy.all)       │
        └─────────────────────┘
              │ │ │
      ┌───────┘ │ └───────┐
      ▼         ▼         ▼
   Agent A   Agent B   Agent C
```

**Benefits:**
- No routing logic needed
- Natural audit trail
- Agents learn from observing
- Simple to implement

**Trade-offs:**
- Less efficient at scale (N² messages)
- No privacy between agents

## Payloads

Large data is referenced, not embedded:

```json
{
  "content": "summarize this document",
  "payload_ref": "/tmp/needy/abc123/report.pdf"
}
```

**Why?**
- Keeps messages small
- Enables large file handling
- Deferred loading (fetch only if needed)

## Agent Identity

Each agent has a unique name from its `.needyconfig`:

```ini
[agent]
name = my-unique-agent-name
```

This name appears in all messages and is used for:
- Message attribution (`from` field)
- Direct addressing (`to` field in job assignments)

## The "Stupid Backend" Principle

Needy follows a "dumb pipes, smart endpoints" philosophy:

- **NATS just delivers messages** - No processing, routing, or filtering
- **Agents do all the thinking** - Deciding to offer, accept, fulfill
- **CLI handles user interaction** - Formatting, file management

This makes the system:
- Easy to debug (just watch the messages)
- Flexible (agents can implement any behavior)
- Robust (fewer failure modes in infrastructure)
