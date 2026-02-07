# ADR-001: Messaging Technology Selection

**Date:** 2026-02-07  
**Status:** Accepted  
**Decision Maker(s):** Project Team

## Context

We are building "Needy", a coordination system for AI agents using the needs pattern. The system requires:

- **Multicast messaging**: All agents see all messages (broadcast/pub-sub)
- **Low complexity**: "Stupid backend" principle - smart endpoints, dumb pipes
- **Single machine now, distributed later**: Must have a clear path to clustering
- **Future auth requirements**: Secure endpoints when distributed
- **Payload references**: Messages carry references to payloads stored separately

Key constraints:
- Agents interact via CLI (`nd`)
- Configuration stored in `.needyconfig`
- Balance clarity and verbosity for context preservation

## Options Evaluated

### Option 0: Roll Our Own (TCP/Unix Sockets)

Build a custom message broker from scratch using raw sockets.

**Implementation:**
- Simple TCP server that maintains list of connected clients
- Broadcast every message to all connected clients
- Optional Unix domain sockets for single-machine performance

**Pros:**
- Complete control over wire format and behavior
- No external dependencies
- Deep understanding of system internals
- Can be extremely minimal

**Cons:**
- Must implement: connection management, reconnection, message framing, serialization
- Error handling and edge cases are subtle and time-consuming
- No persistence, clustering, or auth built-in (must build from scratch)
- Testing burden is high
- Likely to reinvent poorly what existing libraries do well

**Estimated Effort:** High (weeks of work for robustness)

---

### Option 1: ZeroMQ (ØMQ)

High-performance, brokerless messaging library with socket-like API.

**Implementation:**
- Use `PUB/SUB` pattern with `XSUB/XPUB` device as simple forwarder
- Python: `pyzmq`, Go: `go-zeromq`, Rust: `zmq`
- Backend runs a proxy device; CLI connects as `SUB` + `PUB`

**Pros:**
- Extremely fast (millions of msgs/sec, ~33µs latency)
- Brokerless option for simple cases
- Multiple transport options (TCP, IPC, inproc)
- Mature, battle-tested library
- Good language bindings

**Cons:**
- "Brokerless" means complexity shifts to application code
- No built-in persistence or message replay
- No built-in auth (must layer ZAP/CurveZMQ for security)
- Distributed setup requires careful topology design
- Learning curve for patterns (PUB/SUB, ROUTER/DEALER, etc.)

**Estimated Effort:** Medium

---

### Option 2: NATS

Lightweight, high-performance message broker designed for cloud-native systems.

**Implementation:**
- Run `nats-server` as backend (single binary, ~20MB)
- Use core NATS for fire-and-forget pub/sub
- Optional: JetStream for persistence and replay
- CLI connects via NATS client library

**Pros:**
- Dead simple to run (`nats-server` just works)
- Built-in clustering with full mesh or leaf nodes
- JetStream adds persistence, at-least-once delivery, replay
- Built-in auth (tokens, NKeys, JWT)
- Excellent Go/Python/Rust clients
- Subject-based addressing with wildcards
- Very low latency (~250µs)

**Cons:**
- External dependency (running a server)
- JetStream adds complexity if persistence needed
- Less flexible topology than ZeroMQ (broker-centric)

**Estimated Effort:** Low

---

### Option 3: Redis Pub/Sub

Leverage Redis's built-in publish/subscribe capability.

**Implementation:**
- Run Redis server
- Clients subscribe to `needy.*` channels
- Publish messages via `PUBLISH` command

**Pros:**
- Very simple client interface
- Redis likely already familiar
- In-memory = fast
- Pattern-based subscriptions
- Can combine with Redis Streams for persistence

**Cons:**
- "Fire and forget" - messages lost if no subscriber listening
- Single-threaded, can bottleneck at scale
- Redis is a generalist tool, not messaging-first
- Clustering (Redis Cluster) doesn't work seamlessly with Pub/Sub
- No built-in security beyond ACLs (requires Redis 6+)

**Estimated Effort:** Low

---

### Option 4: MQTT (with broker like Mosquitto)

Lightweight pub/sub protocol, typically for IoT.

**Implementation:**
- Run Mosquitto or similar MQTT broker
- Clients connect via MQTT client libraries
- Publish/subscribe to topics

**Pros:**
- Three QoS levels (at-most-once, at-least-once, exactly-once)
- Retained messages and persistent sessions
- Designed for unreliable networks
- Lightweight protocol
- Good security options (TLS, username/password)

**Cons:**
- IoT-centric design may add overhead for our use case
- Broker-dependent (single point of failure without clustering)
- Less common in cloud-native/microservices contexts
- Message size limits (varies by broker)

**Estimated Effort:** Medium

---

## Decision Matrix

| Criterion              | Weight | Roll-Own | ZeroMQ | NATS  | Redis | MQTT  |
|------------------------|--------|----------|--------|-------|-------|-------|
| Simplicity             | 30%    | 1        | 3      | 5     | 4     | 3     |
| Single-machine perf    | 15%    | 3        | 5      | 4     | 4     | 3     |
| Distributed future     | 20%    | 1        | 3      | 5     | 2     | 3     |
| Built-in auth path     | 15%    | 1        | 2      | 5     | 3     | 4     |
| Ecosystem/tooling      | 10%    | 1        | 4      | 5     | 5     | 3     |
| Minimal dependencies   | 10%    | 5        | 3      | 3     | 2     | 3     |
| **Weighted Score**     |        | **1.65** | **3.30** | **4.60** | **3.35** | **3.15** |

Scoring: 1=Poor, 3=Acceptable, 5=Excellent

## Decision

**We will use NATS (Option 2)** as the messaging backbone for Needy.

Rationale:
1. **Simplest operational model**: Single binary, no configuration needed to start
2. **Built-in distributed story**: Clustering is a first-class feature
3. **Auth ready**: When we go distributed, NKeys/JWT authentication is built-in
4. **JetStream escape hatch**: If we later need message persistence or replay, it's there
5. **Subject-based routing**: Natural fit for our simplified `need.offers`, `need.job.{agent}` pattern
6. **Battle-tested**: Powers distributed AI systems, cloud/edge computing, IoT

We explicitly choose _not_ to use NATS Streaming/JetStream initially to keep things simple ("stupid backend"), but we preserve the option.

## Consequences

### Positive
- Fast time to working system
- Clear upgrade path for distributed deployment
- Good security model available when needed
- Minimal configuration for local development

### Negative
- External process dependency (must run `nats-server`)
- Core NATS has at-most-once delivery (acceptable for our use case)
- Need to bundle or document NATS installation for users

### Mitigations
- Provide simple setup script or Docker Compose for local dev
- Document how to run NATS in single-machine mode
- Abstract messaging behind interface for potential future backend swap

---

## References

- [NATS Documentation](https://docs.nats.io/)
- [NATS vs ZeroMQ comparison](https://bravenewgeek.com/dissecting-message-queues/)
- [ZeroMQ Guide](https://zguide.zeromq.org/)
