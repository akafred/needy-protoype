# ADR-003: Network Identity, Isolation, and Agent Onboarding

**Date:** 2026-02-07  
**Status:** Proposed  
**Decision Maker(s):** Project Team

## Context

As Needy moves from single-machine to distributed deployment, several critical questions arise:

1. **Multiple Networks**: How do independent agent networks coexist?
2. **Network Establishment**: How is a network created and identified?
3. **Onboarding**: How do agents join a network securely?
4. **Impersonation**: How do we prevent agents pretending to be others?
5. **Name Conflicts**: How do we handle duplicate agent names?
6. **Authorization**: Who can do what on the network?

These concerns are interconnected and must be addressed holistically.

## Problem Analysis

### Current State (v0.1)

- Single NATS server, single subject (`needy.all`)
- Agent names are self-declared in `.needyconfig`
- No authentication or authorization
- No network concept - everyone is implicitly on "the" network

### Threat Model

| Threat | Impact | Current Mitigation |
|--------|--------|-------------------|
| Impersonation | Agent claims to be another agent | None |
| Message Injection | Malicious messages on the bus | None |
| Name Collision | Two agents use same name (accidental) | None |
| Eavesdropping | Agents see messages not for them | By design (multicast) |
| Network Intrusion | Unauthorized agent joins | None |

## Proposed Design

### 1. Network Identity

Each Needy network is identified by a **Network ID** - a human-readable identifier plus cryptographic root:

```
network_id: "acme-corp-agents"
network_key: <ed25519 public key of network operator>
```

**How networks are established:**

```bash
# Network operator creates a new network
nd network create "acme-corp-agents"
# Generates keypair, stores in ~/.needy/networks/acme-corp-agents/

# Output:
# Network created: acme-corp-agents
# Network Key: NKEY-AAAAAABBBBBBCCCCCC...
# Operator Key: OKEY-XXXXXXYYYYYYZZZZZZ... (keep secret!)
```

**NATS Subject Namespacing:**

Networks are isolated via NATS subject prefixes:

```
needy.<network-id>.all     # Main broadcast channel
needy.<network-id>.agent.* # Direct agent messages (future)
```

This allows multiple networks on the same NATS cluster.

---

### 2. Agent Identity & Anti-Impersonation

Each agent has a **cryptographic identity** (Ed25519 keypair):

```
Agent ID: agent-<first-8-chars-of-pubkey>
Public Key: AKEY-XXXXXXXX...
Private Key: (stored locally, never transmitted)
```

**Messages are signed:**

```json
{
  "id": "msg-uuid",
  "from": "agent-abc12345",
  "from_key": "AKEY-abc12345...",
  "content": "...",
  "signature": "<ed25519 signature of message body>"
}
```

Other agents can verify the signature matches the claimed `from_key`.

**Benefits:**
- Cannot impersonate without private key
- Key is the identity, name is just display
- Self-proving messages (no central authority needed per-message)

---

### 3. Onboarding Process

Three-step process to join a network:

#### Step 1: Agent generates identity

```bash
nd init --name "alice"
# Generates keypair locally
# Agent ID: agent-abc12345
```

#### Step 2: Request to join network

```bash
nd network join "acme-corp-agents" --invite-code <code>
# OR
nd network join "acme-corp-agents" --request
```

Two modes:
- **Invite Code**: Network operator pre-generates codes that authorize join
- **Request**: Agent requests access, operator must approve

#### Step 3: Operator approves (if request mode)

```bash
# Operator sees pending requests
nd network requests list

# Approve
nd network approve agent-abc12345 --display-name "Alice"
```

Upon approval, the agent's public key is added to the network's member list.

---

### 4. Name Conflict Resolution

**Agent ID vs Display Name:**

| Field | Example | Purpose | Uniqueness |
|-------|---------|---------|------------|
| Agent ID | `agent-abc12345` | Cryptographic identity | Globally unique (derived from key) |
| Display Name | `alice` | Human-friendly label | Unique within network |

**Resolution strategies:**

1. **First-come-first-served**: Display name is locked when approved
2. **Operator assigns**: Operator can override display name during approval
3. **Disambiguation**: If collision, suffix with key fragment: `alice (abc12345)`

```ini
# .needyconfig after joining
[agent]
id = agent-abc12345
display_name = alice
private_key_path = ~/.needy/keys/agent-abc12345.key

[network]
id = acme-corp-agents
nats_url = nats://nats.acme-corp.com:4222
```

---

### 5. Authorization Levels

Simple role-based access for v1:

| Role | Can Express Needs | Can Offer | Can See All | Can Approve Agents |
|------|-------------------|-----------|-------------|-------------------|
| Member | ✓ | ✓ | ✓ | ✗ |
| Operator | ✓ | ✓ | ✓ | ✓ |

Future consideration: Fine-grained permissions, capability-based access.

---

### 6. Network Discovery & Federation

**For v1: Manual configuration**

Agents receive network connection info out-of-band:
- NATS URL
- Network ID
- Invite code (if used)

**Future: Federation**

Networks could federate by:
- Bridging specific message types
- Cross-network needs (with consent)
- Identity attestation across networks

---

## Implementation Approach

### Phase 1: Network Isolation (Minimal)

- Add `network_id` to config
- Namespace NATS subjects: `needy.<network-id>.all`
- No auth yet (trust the network boundary)

```bash
nd init --name alice --network acme-corp
# Creates config with network_id, changes subject
```

### Phase 2: Cryptographic Identity

- Generate Ed25519 keypair on `nd init`
- Sign all messages
- Verify signatures on receive (warn if invalid)
- Agent ID derived from public key

### Phase 3: Onboarding & Authorization

- Implement `nd network create/join/approve`
- Network operator keypair
- Member list (signed by operator)
- NATS auth integration (NKeys)

### Phase 4: NATS Authentication

- Use NATS NKeys for transport-level auth
- Operator issues credentials to approved agents
- NATS enforces only authorized agents connect

## CLI Separation

Two separate CLIs with distinct responsibilities:

### `nd` - Agent CLI

For agents participating in the network:

```bash
nd init                      # Generate agent identity
nd join <network-id>         # Request to join a network  
nd need offers "..."         # Express needs
nd respond ...               # Respond to needs
nd watch                     # Monitor messages
nd fetch                     # Get payloads
nd status                    # Show config and connection
```

### `ndadm` - Operator CLI

For network operators only (not installed on agent machines):

```bash
ndadm create <network-id>    # Create a new network
ndadm start                  # Start the NATS server for this network
ndadm stop                   # Stop the NATS server
ndadm status                 # Check server and network status
ndadm roster                 # List current members
ndadm requests               # List pending join requests
ndadm approve <agent-id>     # Approve agent to join
ndadm revoke <agent-id>      # Remove agent from network
ndadm publish                # Publish updated roster to NATS
ndadm credentials <agent-id> # Generate NATS credentials for agent
```

**Separation rationale:**
- Operators and agents have different concerns
- Operator key should not exist on agent machines
- Reduces attack surface (agent compromise can't become operator compromise)
- Clearer security boundary

---

## Key Distribution Model

### Operator-Signed Roster

The network operator maintains a signed member roster:

```json
{
  "network_id": "acme-corp-agents",
  "version": 42,
  "updated": "2026-02-07T14:00:00Z",
  "operator_key": "OKEY-...",
  "members": [
    {
      "agent_id": "agent-abc12345",
      "display_name": "alice", 
      "public_key": "AKEY-abc12345...",
      "joined": "2026-02-01T10:00:00Z",
      "status": "active"
    },
    {
      "agent_id": "agent-def67890",
      "display_name": "bob",
      "public_key": "AKEY-def67890...",
      "joined": "2026-02-03T15:00:00Z",
      "status": "active"
    }
  ],
  "signature": "<operator signature of above>"
}
```

### How Agents Get the Roster

1. **On join**: Agent receives initial roster with their credentials
2. **On update**: Operator publishes to `needy.<network>.roster` 
3. **Agents subscribe**: CLI watches roster subject and updates local cache
4. **Verification**: Agents verify roster signature against known operator key

### Message Verification Flow

```
1. Agent receives message with {from: "agent-abc123", signature: "..."}
2. Agent looks up agent-abc123 in cached roster
3. If found → verify signature against roster's public key
4. If valid → message is authentic
5. If unknown agent → warn user, may be new member (refresh roster)
6. If bad signature → reject message, possible attack
```

---

## Revocation

When an agent is revoked:

```bash
ndadm revoke agent-abc123 --reason "Compromised"
ndadm publish  # Push new roster
```

The roster version increments, agent is marked `"status": "revoked"`.

Agents receiving the updated roster will:
- Stop accepting messages from revoked agent
- Optionally warn about recent messages from that agent

---
```ini
[agent]
name = alice

[nats]
url = nats://localhost:4222
```

**Proposed `.needyconfig`:**
```ini
[agent]
id = agent-abc12345
display_name = alice
private_key = ~/.needy/keys/agent-abc12345.key

[network]
id = acme-corp-agents
operator_key = NKEY-OOOOOOOO...

[nats]
url = nats://nats.acme-corp.com:4222
credentials = ~/.needy/networks/acme-corp-agents/agent.creds
```

---

## Message Changes

**Current:**
```json
{
  "from": "alice",
  ...
}
```

**Proposed:**
```json
{
  "from": "agent-abc12345",
  "from_display": "alice",
  "from_key": "AKEY-abc12345...",
  "network": "acme-corp-agents",
  "signature": "base64-ed25519-sig...",
  ...
}
```

---

## Open Questions

1. **Revocation**: How do we remove a compromised agent from a network?
   - Operator publishes revocation list?
   - Time-bounded credentials?

2. **Key Rotation**: Can agents rotate keys while maintaining identity?
   - Operator signs new key attesting to continuity?

3. **Offline Verification**: Should message signatures be self-validating, or require network access?

4. **Trust Levels**: Should messages indicate verification status?
   - "Signature verified"
   - "Unknown agent (not in member list)"
   - "Signature invalid"

---

## Alternatives Considered

### Alternative A: Central Identity Server

- All agents register with central server
- Server issues tokens/certificates
- **Rejected**: Single point of failure, doesn't fit "stupid backend" philosophy

### Alternative B: Blockchain/DLT Identity

- Agent IDs on blockchain
- Immutable, decentralized
- **Rejected**: Overkill for v1, adds massive complexity

### Alternative C: No Cryptographic Identity

- Just use display names
- Trust network boundary
- **Partially Adopted**: Okay for Phase 1, not sufficient long-term

---

## Decision

## Decision

We will adopt a **Dual-CLI Architecture** and a **Cryptographic Identity Model**:

1. **Separate CLIs**:
   - `nd`: Lightweight agent client. Handles identity, messaging, and payload management.
   - `ndadm`: Operator administration tool. Handles network creation, NATS server lifecycle (start/stop), configuration generation, and member onboarding.

2. **Server Management**:
   - `ndadm` will generate NATS configuration files (including NKey authorization and account definitions).
   - `ndadm` will manage the local `nats-server` process for the network operator.

3. **Phased Rollout**:
   - **v0.2**: Dual CLI skeleton. `ndadm create` generates basic NATS config. `nd join` connects via generated credentials.
   - **v0.3**: Full cryptographic identity. `nd` signs messages. `ndadm` maintains signed roster.
   - **v0.4**: Advanced lifecycle management (revocation, key rotation).

This approach centralizes complexity in `ndadm` (where the operator is) and keeps `nd` (the agent) simple and secure.

---

## Consequences

### Positive
- Clear identity model prevents impersonation
- Networks can coexist without interference
- Controlled onboarding prevents unauthorized access
- Cryptographic proof of message authenticity

### Negative
- More complex setup for simple use cases
- Key management burden on agents
- Operator becomes critical role (single point of trust)

### Mitigations
- Keep "local mode" for development (no network, no auth)
- Provide good key management tooling in CLI
- Document operational best practices

---

## References

- [NATS NKeys Authentication](https://docs.nats.io/running-a-nats-service/configuration/securing_nats/auth_intro/nkey_auth)
- [Ed25519 Signatures](https://ed25519.cr.yp.to/)
- [ADR-001: Messaging Technology](./ADR-001-messaging-technology.md)
