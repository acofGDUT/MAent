"""/admin/lab 回填用的 created_at 改写方法测试（无真实 PostgreSQL）。"""
import unittest
from datetime import datetime
from typing import Any

from Mojing.storage.image_repo import ImageRepository
from Mojing.services.skin_processor import SkinProcessorProfileService


class _RecordingCursor:
    def __init__(self, log: list[tuple[str, Any]]) -> None:
        self._log = log

    async def execute(self, sql: str, params: Any = None) -> None:
        self._log.append((sql, params))

    async def __aenter__(self) -> "_RecordingCursor":
        return self

    async def __aexit__(self, *exc: Any) -> None:
        return None


class _RecordingConn:
    def __init__(self, log: list[tuple[str, Any]]) -> None:
        self._log = log

    async def execute(self, sql: str, *params: Any) -> None:
        self._log.append((sql, params))


class _RecordingDb:
    def __init__(self) -> None:
        self.executed: list[tuple[str, Any]] = []

    def acquire(self) -> "_RecordingDb._Ctx":
        return self._Ctx(self.executed)

    class _Ctx:
        def __init__(self, log: list[tuple[str, Any]]) -> None:
            self._log = log

        async def __aenter__(self) -> _RecordingConn:
            return _RecordingConn(self._log)

        async def __aexit__(self, *exc: Any) -> None:
            return None


class BackdateJobTest(unittest.IsolatedAsyncioTestCase):
    async def test_backdate_job_rewrites_all_four_time_columns(self) -> None:
        db = _RecordingDb()
        repo = ImageRepository(db)  # type: ignore[arg-type]
        hist = datetime(2026, 6, 1, 4, 0, 0)

        await repo.backdate_job("job-1", created_at=hist)

        self.assertEqual(len(db.executed), 1)
        sql, params = db.executed[0]
        self.assertIn("UPDATE agent.agent_media_assets", sql)
        for col in ("created_at = $1", "updated_at = $1", "started_at = $1", "completed_at = $1"):
            self.assertIn(col, sql)
        self.assertEqual(params, (hist, "job-1"))


class BackdateProfileTest(unittest.IsolatedAsyncioTestCase):
    async def test_backdate_profile_is_noop_for_external_profile_storage(self) -> None:
        db = _RecordingDb()
        repo = SkinProcessorProfileService(db)  # type: ignore[arg-type]
        hist = datetime(2026, 6, 1, 4, 0, 0)

        await repo.backdate_profile(42, created_at=hist)

        self.assertEqual(db.executed, [])
