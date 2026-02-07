"""NATS client wrapper for Needy."""

import asyncio
import json
from typing import AsyncIterator, Callable, Optional

import nats
from nats.aio.client import Client as NatsClient
from nats.aio.msg import Msg

from needy.messages import NeedyMessage

# Subject for all Needy messages
NEEDY_SUBJECT = "needy.all"


class NeedyClient:
    """Async NATS client for Needy messaging."""
    
    def __init__(self, nats_url: str = "nats://localhost:4222"):
        self.nats_url = nats_url
        self._nc: Optional[NatsClient] = None
        self._sub = None

    async def connect(self) -> None:
        """Connect to NATS server."""
        self._nc = await nats.connect(self.nats_url)

    async def close(self) -> None:
        """Close the NATS connection."""
        if self._nc:
            await self._nc.drain()
            self._nc = None

    async def publish(self, message: NeedyMessage) -> None:
        """Publish a message to the Needy subject.
        
        Args:
            message: The NeedyMessage to publish
        """
        if not self._nc:
            raise RuntimeError("Not connected to NATS")
        
        # Serialize with 'by_alias' to use 'from' instead of 'from_agent'
        payload = message.model_dump_json(by_alias=True)
        await self._nc.publish(NEEDY_SUBJECT, payload.encode())

    async def subscribe(
        self,
        callback: Callable[[NeedyMessage], None],
    ) -> None:
        """Subscribe to Needy messages with a callback.
        
        Args:
            callback: Function to call for each message
        """
        if not self._nc:
            raise RuntimeError("Not connected to NATS")

        async def message_handler(msg: Msg) -> None:
            try:
                data = json.loads(msg.data.decode())
                needy_msg = NeedyMessage.model_validate(data)
                callback(needy_msg)
            except Exception as e:
                # Log but don't crash on invalid messages
                print(f"Error parsing message: {e}")

        self._sub = await self._nc.subscribe(NEEDY_SUBJECT, cb=message_handler)

    async def watch(self) -> AsyncIterator[NeedyMessage]:
        """Watch for messages as an async iterator.
        
        Yields:
            NeedyMessage objects as they arrive
        """
        if not self._nc:
            raise RuntimeError("Not connected to NATS")

        queue: asyncio.Queue[NeedyMessage] = asyncio.Queue()

        async def message_handler(msg: Msg) -> None:
            try:
                data = json.loads(msg.data.decode())
                needy_msg = NeedyMessage.model_validate(data)
                await queue.put(needy_msg)
            except Exception as e:
                print(f"Error parsing message: {e}")

        self._sub = await self._nc.subscribe(NEEDY_SUBJECT, cb=message_handler)

        try:
            while True:
                msg = await queue.get()
                yield msg
        finally:
            if self._sub:
                await self._sub.unsubscribe()

    async def __aenter__(self) -> "NeedyClient":
        await self.connect()
        return self

    async def __aexit__(self, exc_type, exc_val, exc_tb) -> None:
        await self.close()


async def publish_message(nats_url: str, message: NeedyMessage) -> None:
    """Convenience function to publish a single message.
    
    Args:
        nats_url: NATS server URL
        message: Message to publish
    """
    async with NeedyClient(nats_url) as client:
        await client.publish(message)
