# ADR-002: Message Protocol Design

**Date:** 2026-02-07  
**Status:** Accepted  
**Decision Maker(s):** Project Team

## Context

Needy implements the "needs pattern" for AI agent coordination:
1. An agent expresses a **need**
2. Other agents may respond with an **offer** or **response**
3. The requesting agent accepts an offer by **assigning** a job
4. The assigned agent **fulfills** the need
5. Everyone sees all messages (multicast)

Design goals:
- **Simplicity**: Minimal message types, simple state machine
- **Clarity over brevity**: Messages should be readable for debugging
- **Payload by reference**: Large content stored externally, referenced in messages
- **Correlation**: Messages must be traceable (correlation IDs)

## Simplified Flow (as discussed)

The original complex state machine (NEED → OFFER → ACCEPT → FULFILL) is simplified to:

```
Agent A: "need offers for X"          →  Broadcast
Agent B: "response: I can do X"       →  Broadcast  
Agent C: "response: I can also do X"  →  Broadcast
Agent A: "need job for B: do X"       →  Broadcast (B sees it's assigned)
Agent B: "response: done, result at Y" →  Broadcast
```

This collapses to essentially **two message types**:
- `need`: Express a need or assign a job
- `response`: Respond to a need (offer, completion, failure)

## Decision

### Message Format

Messages are JSON objects published to NATS subjects.

```json
{
  "id": "msg-uuid-v4",
  "correlation_id": "original-need-uuid",
  "timestamp": "2026-02-07T12:34:56.789Z",
  "from": "agent-name",
  "type": "need|response",
  "intent": "offers|job|offer|done|fail",
  "to": null | "agent-name",
  "content": "Human readable description of need/response",
  "payload_ref": null | "/path/to/payload"
}
```

### Field Definitions

| Field           | Type     | Required | Description |
|-----------------|----------|----------|-------------|
| `id`            | string   | Yes      | Unique message ID (UUID v4) |
| `correlation_id`| string   | Yes      | ID of the original need (same as `id` for initial need) |
| `timestamp`     | string   | Yes      | ISO 8601 timestamp |
| `from`          | string   | Yes      | Agent identifier (from `.needyconfig`) |
| `type`          | enum     | Yes      | `need` or `response` |
| `intent`        | enum     | Yes      | See below |
| `to`            | string   | No       | Target agent for directed messages |
| `content`       | string   | Yes      | Human-readable description |
| `payload_ref`   | string   | No       | Path/reference to external payload |

### Intent Values

**For `type: need`**:
- `offers` - Requesting offers from other agents
- `job` - Assigning job to specific agent (`to` must be set)

**For `type: response`**:
- `offer` - Offering to fulfill a need
- `done` - Job completed successfully
- `fail` - Job failed (content explains why)
- `decline` - Explicitly declining (optional, agents can just stay silent)

### NATS Subject Design

All messages go to a single subject for simplicity:

```
needy.all
```

Future expansion could add filtering subjects:
```
needy.need.*        # All needs
needy.response.*    # All responses  
needy.agent.{name}  # Direct to specific agent
```

But for now, "everyone sees everything" means one subject is sufficient.

### Message Flow Examples

**Flow 1: Basic Need → Offer → Job → Done**

```
A → needy.all: {id:"n1", correlation_id:"n1", type:"need", intent:"offers", 
                content:"summarize doc.pdf", payload_ref:"/tmp/needy/n1/doc.pdf"}

B → needy.all: {id:"r1", correlation_id:"n1", type:"response", intent:"offer",
                content:"I can summarize with GPT-4"}

C → needy.all: {id:"r2", correlation_id:"n1", type:"response", intent:"offer", 
                content:"I can summarize with Claude"}

A → needy.all: {id:"n2", correlation_id:"n1", type:"need", intent:"job", to:"B",
                content:"proceed with summarization"}

B → needy.all: {id:"r3", correlation_id:"n1", type:"response", intent:"done",
                content:"summary complete", payload_ref:"/tmp/needy/n1/summary.txt"}
```

**Flow 2: Need with Multiple Parallel Jobs**

```
A → needy.all: {type:"need", intent:"offers", content:"translate to 3 languages"}

B → needy.all: {type:"response", intent:"offer", content:"I can do French"}
C → needy.all: {type:"response", intent:"offer", content:"I can do German"}
D → needy.all: {type:"response", intent:"offer", content:"I can do Spanish"}

A → needy.all: {type:"need", intent:"job", to:"B", content:"do French"}
A → needy.all: {type:"need", intent:"job", to:"C", content:"do German"}  
A → needy.all: {type:"need", intent:"job", to:"D", content:"do Spanish"}

B → needy.all: {type:"response", intent:"done", content:"French done", ...}
C → needy.all: {type:"response", intent:"done", content:"German done", ...}
D → needy.all: {type:"response", intent:"done", content:"Spanish done", ...}
```

### Payload Storage

Payloads are stored in a temporary directory structure:

```
/tmp/needy/{correlation_id}/{filename}
```

- CLI creates directory on `nd need` with payload
- Payload reference is absolute path for now (single machine)
- Future: could use content-addressable storage or S3

### Agent Identity

Agent name comes from `.needyconfig`:

```ini
[agent]
name = agent-alpha
```

Created on first run of `nd` with interactive prompt.

### Correlation and Tracing

- Initial `need` sets `id` = `correlation_id`
- All subsequent messages in the flow use the original `correlation_id`
- This enables:
  - Grouping all messages for a need
  - Simple log filtering
  - Future distributed tracing integration

## Consequences

### Positive
- Only 2 message types to implement
- Human-readable JSON messages
- Clear correlation for tracing
- Flexible: agent decides on single/multiple offers
- Payload separation keeps messages small

### Negative
- No delivery guarantees (agents must handle message loss)
- No message ordering guarantees (NATS is at-most-once)
- JSON parsing overhead (acceptable for our scale)

### Mitigations
- Agents can implement retry logic if needed
- Timestamps help with ordering if required
- Future: JetStream for ordering/persistence if needed

---

## References

- [ADR-001: Messaging Technology Selection](./ADR-001-messaging-technology.md)
- [NATS Subject-Based Messaging](https://docs.nats.io/nats-concepts/subjects)
