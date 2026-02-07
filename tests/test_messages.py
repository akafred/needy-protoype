"""Tests for message models."""

from datetime import datetime, timezone

import pytest

from needy.messages import (
    MessageType,
    NeedIntent,
    ResponseIntent,
    NeedyMessage,
    create_need_offers,
    create_need_job,
    create_response,
)


class TestNeedyMessage:
    """Tests for NeedyMessage model."""

    def test_create_basic_message(self):
        """Test creating a basic message."""
        msg = NeedyMessage(
            id="test-id-123",
            correlation_id="test-corr-123",
            timestamp=datetime.now(timezone.utc),
            from_agent="test-agent",
            type=MessageType.NEED,
            intent=NeedIntent.OFFERS.value,
            content="test content",
        )
        
        assert msg.id == "test-id-123"
        assert msg.from_agent == "test-agent"
        assert msg.type == MessageType.NEED
        assert msg.to is None
        assert msg.payload_ref is None

    def test_message_serialization(self):
        """Test message JSON serialization uses 'from' alias."""
        msg = NeedyMessage(
            id="test-id",
            correlation_id="test-corr",
            timestamp=datetime(2026, 2, 7, 12, 0, 0, tzinfo=timezone.utc),
            from_agent="agent-alpha",
            type=MessageType.NEED,
            intent=NeedIntent.OFFERS.value,
            content="test",
        )
        
        json_str = msg.model_dump_json(by_alias=True)
        assert '"from":"agent-alpha"' in json_str or '"from": "agent-alpha"' in json_str

    def test_message_deserialization(self):
        """Test message can be parsed from JSON with 'from' key."""
        data = {
            "id": "msg-1",
            "correlation_id": "corr-1",
            "timestamp": "2026-02-07T12:00:00+00:00",
            "from": "agent-beta",
            "type": "response",
            "intent": "offer",
            "content": "I can help",
        }
        
        msg = NeedyMessage.model_validate(data)
        assert msg.from_agent == "agent-beta"
        assert msg.type == MessageType.RESPONSE

    def test_is_for_agent_broadcast(self):
        """Test is_for_agent returns True for broadcast messages."""
        msg = NeedyMessage(
            id="1", correlation_id="1",
            timestamp=datetime.now(timezone.utc),
            from_agent="sender",
            type=MessageType.NEED,
            intent=NeedIntent.OFFERS.value,
            content="test",
            to=None,
        )
        
        assert msg.is_for_agent("any-agent") is True
        assert msg.is_for_agent("another-agent") is True

    def test_is_for_agent_directed(self):
        """Test is_for_agent returns True only for target agent."""
        msg = NeedyMessage(
            id="1", correlation_id="1",
            timestamp=datetime.now(timezone.utc),
            from_agent="sender",
            type=MessageType.NEED,
            intent=NeedIntent.JOB.value,
            content="test",
            to="target-agent",
        )
        
        assert msg.is_for_agent("target-agent") is True
        assert msg.is_for_agent("other-agent") is False


class TestMessageFactories:
    """Tests for message factory functions."""

    def test_create_need_offers(self):
        """Test creating a need offers message."""
        msg = create_need_offers("alice", "help me")
        
        assert msg.type == MessageType.NEED
        assert msg.intent == NeedIntent.OFFERS.value
        assert msg.from_agent == "alice"
        assert msg.content == "help me"
        assert msg.correlation_id == msg.id  # Initial need sets corr = id
        assert msg.to is None

    def test_create_need_offers_with_payload(self):
        """Test creating a need with payload reference."""
        msg = create_need_offers("alice", "process this", "/tmp/needy/abc/doc.pdf")
        
        assert msg.payload_ref == "/tmp/needy/abc/doc.pdf"

    def test_create_need_job(self):
        """Test creating a job assignment."""
        msg = create_need_job("alice", "bob", "corr-123", "go ahead")
        
        assert msg.type == MessageType.NEED
        assert msg.intent == NeedIntent.JOB.value
        assert msg.from_agent == "alice"
        assert msg.to == "bob"
        assert msg.correlation_id == "corr-123"
        assert msg.id != msg.correlation_id  # Job has different id

    def test_create_response_offer(self):
        """Test creating an offer response."""
        msg = create_response("bob", "corr-123", ResponseIntent.OFFER, "I can do it")
        
        assert msg.type == MessageType.RESPONSE
        assert msg.intent == ResponseIntent.OFFER.value
        assert msg.from_agent == "bob"
        assert msg.correlation_id == "corr-123"

    def test_create_response_done(self):
        """Test creating a done response."""
        msg = create_response(
            "bob", "corr-123", ResponseIntent.DONE, 
            "finished", "/tmp/needy/corr-123/result.txt"
        )
        
        assert msg.intent == ResponseIntent.DONE.value
        assert msg.payload_ref == "/tmp/needy/corr-123/result.txt"

    def test_create_response_fail(self):
        """Test creating a fail response."""
        msg = create_response("bob", "corr-123", ResponseIntent.FAIL, "API error")
        
        assert msg.intent == ResponseIntent.FAIL.value
        assert msg.content == "API error"


class TestMessageTypes:
    """Tests for message type enums."""

    def test_message_type_values(self):
        """Test MessageType enum values."""
        assert MessageType.NEED.value == "need"
        assert MessageType.RESPONSE.value == "response"

    def test_need_intent_values(self):
        """Test NeedIntent enum values."""
        assert NeedIntent.OFFERS.value == "offers"
        assert NeedIntent.JOB.value == "job"

    def test_response_intent_values(self):
        """Test ResponseIntent enum values."""
        assert ResponseIntent.OFFER.value == "offer"
        assert ResponseIntent.DONE.value == "done"
        assert ResponseIntent.FAIL.value == "fail"
        assert ResponseIntent.DECLINE.value == "decline"
