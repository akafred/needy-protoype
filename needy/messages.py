"""Message types for Needy protocol."""

from datetime import datetime
from enum import Enum
from typing import Optional

from pydantic import BaseModel, Field


class MessageType(str, Enum):
    """Types of messages in the Needy protocol."""
    NEED = "need"
    RESPONSE = "response"


class NeedIntent(str, Enum):
    """Intents for need-type messages."""
    OFFERS = "offers"  # Requesting offers from agents
    JOB = "job"        # Assigning a job to a specific agent


class ResponseIntent(str, Enum):
    """Intents for response-type messages."""
    OFFER = "offer"      # Offering to fulfill a need
    DONE = "done"        # Job completed successfully
    FAIL = "fail"        # Job failed
    DECLINE = "decline"  # Explicitly declining (optional)


class NeedyMessage(BaseModel):
    """Base message in the Needy protocol.
    
    All messages are broadcast to the `needy.all` NATS subject.
    Agents filter by correlation_id and 'to' field to find relevant messages.
    """
    id: str = Field(description="Unique message ID (UUID v4)")
    correlation_id: str = Field(description="ID of the original need for threading")
    timestamp: datetime = Field(description="When the message was created")
    from_agent: str = Field(alias="from", description="Agent name of the sender")
    type: MessageType = Field(description="Message type: need or response")
    intent: str = Field(description="Specific intent (offers, job, offer, done, fail, decline)")
    to: Optional[str] = Field(default=None, description="Target agent for directed messages")
    content: str = Field(description="Human-readable description")
    payload_ref: Optional[str] = Field(default=None, description="Path to external payload")

    model_config = {
        "populate_by_name": True,
        "json_schema_extra": {
            "examples": [
                {
                    "id": "550e8400-e29b-41d4-a716-446655440000",
                    "correlation_id": "550e8400-e29b-41d4-a716-446655440000",
                    "timestamp": "2026-02-07T12:34:56.789Z",
                    "from": "agent-alpha",
                    "type": "need",
                    "intent": "offers",
                    "to": None,
                    "content": "summarize this document",
                    "payload_ref": "/tmp/needy/550e8400/doc.pdf"
                }
            ]
        }
    }

    def is_for_agent(self, agent_name: str) -> bool:
        """Check if this message is directed at a specific agent."""
        return self.to is None or self.to == agent_name

    def is_need(self) -> bool:
        """Check if this is a need message."""
        return self.type == MessageType.NEED

    def is_response(self) -> bool:
        """Check if this is a response message."""
        return self.type == MessageType.RESPONSE


def create_need_offers(
    from_agent: str,
    content: str,
    payload_ref: Optional[str] = None,
) -> NeedyMessage:
    """Create a need message requesting offers."""
    from needy.utils import generate_id, now_iso
    
    msg_id = generate_id()
    return NeedyMessage(
        id=msg_id,
        correlation_id=msg_id,  # Initial need sets correlation_id = id
        timestamp=now_iso(),
        from_agent=from_agent,
        type=MessageType.NEED,
        intent=NeedIntent.OFFERS.value,
        content=content,
        payload_ref=payload_ref,
    )


def create_need_job(
    from_agent: str,
    to_agent: str,
    correlation_id: str,
    content: str,
) -> NeedyMessage:
    """Create a need message assigning a job to an agent."""
    from needy.utils import generate_id, now_iso
    
    return NeedyMessage(
        id=generate_id(),
        correlation_id=correlation_id,
        timestamp=now_iso(),
        from_agent=from_agent,
        type=MessageType.NEED,
        intent=NeedIntent.JOB.value,
        to=to_agent,
        content=content,
    )


def create_response(
    from_agent: str,
    correlation_id: str,
    intent: ResponseIntent,
    content: str,
    payload_ref: Optional[str] = None,
) -> NeedyMessage:
    """Create a response message."""
    from needy.utils import generate_id, now_iso
    
    return NeedyMessage(
        id=generate_id(),
        correlation_id=correlation_id,
        timestamp=now_iso(),
        from_agent=from_agent,
        type=MessageType.RESPONSE,
        intent=intent.value,
        content=content,
        payload_ref=payload_ref,
    )
