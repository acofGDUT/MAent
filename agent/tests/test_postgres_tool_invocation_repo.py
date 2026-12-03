from __future__ import annotations

import unittest

from Mojing.storage.postgres_tool_invocation_repo import PostgresToolInvocationRepository
from simpleclaw.tools.invocation import ToolInvocationRecord


class _FakeConnection:
    def __init__(self) -> None:
        self.calls: list[tuple[str, tuple[object, ...]]] = []

    async def execute(self, sql: str, *args: object) -> str:
        self.calls.append((sql, args))
        return "INSERT 0 1"


class _AcquireContext:
    def __init__(self, connection: _FakeConnection) -> None:
        self.connection = connection

    async def __aenter__(self) -> _FakeConnection:
        return self.connection

    async def __aexit__(self, exc_type, exc, tb) -> None:
        return None


class _FakeDatabase:
    def __init__(self) -> None:
        self.connection = _FakeConnection()

    def acquire(self) -> _AcquireContext:
        return _AcquireContext(self.connection)


class PostgresToolInvocationRepositoryTest(unittest.IsolatedAsyncioTestCase):
    async def test_record_started_persists_source_message_id(self) -> None:
        database = _FakeDatabase()
        repository = PostgresToolInvocationRepository(database)  # type: ignore[arg-type]
        record = ToolInvocationRecord(
            invocation_id="invocation-1",
            tenant_key="user-1",
            session_key="chat-1",
            tool_call_id="call-1",
            tool_name="analyze_image",
            tool_category="async_task",
            execution_mode="durable",
            status="running",
            source_message_id="message-1",
        )

        await repository.record_started(record)

        sql, args = database.connection.calls[0]
        self.assertIn("source_message_id", sql)
        self.assertIn("message-1", args)


if __name__ == "__main__":
    unittest.main()
