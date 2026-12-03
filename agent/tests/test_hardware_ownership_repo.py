from __future__ import annotations

import unittest

from Mojing.storage.hardware_ownership_repo import HardwareOwnershipRepository


class _Acquire:
    def __init__(self, conn):
        self.conn = conn

    async def __aenter__(self):
        return self.conn

    async def __aexit__(self, *_args):
        return None


class _Connection:
    def __init__(self, row):
        self.row = row
        self.sql = ""
        self.args = ()

    async def fetchrow(self, sql, *args):
        self.sql = sql
        self.args = args
        return self.row


class _Database:
    def __init__(self, conn):
        self.conn = conn

    def acquire(self):
        return _Acquire(self.conn)


class HardwareOwnershipRepositoryTest(unittest.IsolatedAsyncioTestCase):
    async def test_resolves_server_side_active_binding(self) -> None:
        conn = _Connection({
            "device_id": "device-1",
            "owner_user_id": "user-1",
            "binding_id": "binding-1",
        })
        repo = HardwareOwnershipRepository(_Database(conn))  # type: ignore[arg-type]
        result = await repo.resolve_active("device-1")
        self.assertIsNotNone(result)
        assert result is not None
        self.assertEqual(result.owner_user_id, "user-1")
        self.assertEqual(result.binding_id, "binding-1")
        self.assertIn("status = 'active'", conn.sql)
        self.assertEqual(conn.args, ("device-1",))

    async def test_missing_binding_returns_none(self) -> None:
        repo = HardwareOwnershipRepository(_Database(_Connection(None)))  # type: ignore[arg-type]
        self.assertIsNone(await repo.resolve_active("device-1"))


if __name__ == "__main__":
    unittest.main()
