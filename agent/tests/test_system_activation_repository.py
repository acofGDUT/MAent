from __future__ import annotations

import unittest

from Mojing.storage.session_repo import SessionRepository


class _Context:
    def __init__(self, value) -> None:
        self.value = value

    async def __aenter__(self):
        return self.value

    async def __aexit__(self, exc_type, exc, traceback) -> bool:
        del exc_type, exc, traceback
        return False


class _Transaction:
    def __init__(self, conn: "_Connection") -> None:
        self.conn = conn

    async def __aenter__(self):
        self.conn.in_transaction = True
        return self

    async def __aexit__(self, exc_type, exc, traceback) -> bool:
        del exc, traceback
        self.conn.committed = exc_type is None
        self.conn.in_transaction = False
        return False


class _Connection:
    def __init__(self) -> None:
        self.in_transaction = False
        self.committed = False
        self.executed: list[str] = []

    def transaction(self) -> _Transaction:
        return _Transaction(self)

    async def execute(self, sql: str, *args):
        del args
        self.assert_in_transaction()
        self.executed.append(sql)
        return "UPDATE 1"

    async def fetchrow(self, sql: str, *args):
        del args
        self.assert_in_transaction()
        if "SELECT message_id, seq, text_content" in sql:
            return {
                "message_id": "message-existing",
                "seq": 7,
                "text_content": "已经持久化的主动消息",
            }
        raise AssertionError("existing-message recovery must not insert another message")

    def assert_in_transaction(self) -> None:
        if not self.in_transaction:
            raise AssertionError("database operation escaped the activation transaction")


class _Database:
    def __init__(self, conn: _Connection) -> None:
        self.conn = conn

    def acquire(self) -> _Context:
        return _Context(self.conn)


class SystemActivationRepositoryTest(unittest.IsolatedAsyncioTestCase):
    async def test_existing_message_still_consumes_event_in_same_transaction(self) -> None:
        conn = _Connection()
        repo = SessionRepository(_Database(conn))

        persisted = await repo.commit_system_activation(
            tenant_key="tenant-1",
            session_key="main:tenant-1",
            seq=7,
            content="本次模型重新生成的内容",
            activation_kind="skin_diary_completion",
            task_id="task-1",
            source_id="task-1",
            trace_id="trace-1",
            dedupe_key="skin-diary:task-1",
            ingress_id="ingress-1",
        )

        self.assertFalse(persisted["created"])
        self.assertEqual(persisted["content"], "已经持久化的主动消息")
        self.assertTrue(conn.committed)
        self.assertTrue(any(
            "UPDATE agent.agent_completion_events" in sql
            for sql in conn.executed
        ))


if __name__ == "__main__":
    unittest.main()
