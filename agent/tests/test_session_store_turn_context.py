from __future__ import annotations

from types import SimpleNamespace
import unittest

from Mojing.storage.session_store import SessionStore


class _ToolIgnoringMessageID:
    def set_context(self, **kwargs) -> None:
        self.seen_query = kwargs["query"]


class SessionStoreTurnContextTest(unittest.TestCase):
    def test_set_turn_context_binds_message_id_to_every_tool(self) -> None:
        tool = _ToolIgnoringMessageID()
        loop = SimpleNamespace(
            tool_registry=SimpleNamespace(tools=[tool]),
            context_builder=None,
        )
        store = SessionStore(None, None, None)  # type: ignore[arg-type]
        store._sessions["chat-1"] = loop  # type: ignore[assignment]

        store.set_turn_context(
            "chat-1",
            tenant_key="user-1",
            query="hello",
            message_id="message-1",
        )

        self.assertEqual(tool._message_id, "message-1")  # type: ignore[attr-defined]
        self.assertEqual(tool.seen_query, "hello")


if __name__ == "__main__":
    unittest.main()
