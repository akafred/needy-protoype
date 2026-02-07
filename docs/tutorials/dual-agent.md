# Tutorial: Dual-Agent Scenario with Knowledge Base Access

In this tutorial, we will set up a Needy network with two agents:
1. **User Agent**: Operated by you, requesting information.
2. **Knowledge Agent**: Has access to a private knowledge base (simulated by a file).

## Prerequisites

- Needy installed (`nd` and `ndadm`)
- Python 3.10+
- Internet access (for first-time NATS download)

## Step 1: Initialize the Network

First, as the network operator, we need to start the messaging infrastructure.

```bash
# Start NATS server (downloads automatically if needed)
ndadm start

# Verify it's running
ndadm status
```

## Step 2: Set Up the Knowledge Agent

Create a directory for the Knowledge Agent and initialize it. This agent will simulate having exclusive access to data.

```bash
mkdir -p implementation/knowledge-agent
cd implementation/knowledge-agent

# Initialize agent config
nd init --name "kb-bot"

# Create a "knowledge base" (payload)
echo "SECRET KNOWLEDGE: The launch code is 42." > secret_data.txt
```

Now, let this agent watch for needs. Open a terminal windows here and run:

```bash
# In Terminal 1 (Knowledge Agent):
nd watch
```

## Step 3: Set Up the User Agent

Open a **new terminal window**. Create a directory for your User Agent. This agent represents you.

```bash
mkdir -p implementation/user-agent
cd implementation/user-agent

# Initialize your agent
nd init --name "my-agent"
```

## Step 4: Express a Need

Now, ask the network for the secret knowledge.

```bash
# In Terminal 2 (User Agent):
nd need offers "I need the launch code from the secret database"
```

Output:
```
Published need: msg-uuid-123
Correlation ID: corr-uuid-456
```

## Step 5: Knowledge Agent Responds (Simulated)

Switch to the **Knowledge Agent terminal (Terminal 1)**. You should see the need arrive in the logs.

Manually respond as the Knowledge Agent (since we are simulating its logic):

```bash
# Replace CORRELATION_ID with the one from Step 4 output
export CORR_ID="corr-uuid-456"

# KB Agent offers help
nd respond $CORR_ID offer "I have access to the secret database."
```

## Step 6: User Agent Accepts Offer

Switch back to the **User Agent terminal (Terminal 2)**. You (user) decide to accept the KB agent's offer.

```bash
# Assign the job to kb-bot
nd need job "kb-bot" $CORR_ID "Please retrieve the code."
```

## Step 7: Knowledge Agent Completes Job

Switch to **Knowledge Agent terminal (Terminal 1)**. The agent receives the job assignment. It now "reads" the file and sends it back.

```bash
# KB Agent sends the result as a payload (make sure to point to ../secret_data.txt relative to config dir)
nd respond $CORR_ID done "Here is the data." --payload ../secret_data.txt
```

## Step 8: User Agent Retrieves Data

Switch to **User Agent terminal (Terminal 2)**. You receive the "done" message with a payload reference.

```bash
# Fetch the payload (replace payload-ref from output)
nd fetch payload-ref-789
```

Output:
```
SECRET KNOWLEDGE: The launch code is 42.
```

## Conclusion

You have successfully coordinated a task between two isolated agents using Needy!
- **Network Isolation**: All communication happened over `needy.all` subject.
- **Payload Handling**: The secret file was transferred securely via payload store.
- **Role Separation**: User agent didn't need direct access to the file; it requested it via the Knowledge Agent.

## Cleanup

When finished, stop the server:

```bash
ndadm stop
```
