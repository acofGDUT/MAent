import unittest
from datetime import datetime

from Mojing.services.skin_processor import SkinProcessorProfileService
from tests.test_skin_processor_service import _FakeConn, _FakeDB


class TestListProfilesInRange(unittest.IsolatedAsyncioTestCase):
    async def test_range_returns_empty_until_skin_processor_exposes_range_api(self) -> None:
        conn = _FakeConn()
        repo = SkinProcessorProfileService(_FakeDB(conn))

        result = await repo.list_profiles_in_range(
            "tenant-1", datetime(2026, 5, 20), datetime(2026, 6, 3)
        )

        self.assertEqual(result, [])
        self.assertEqual(conn.fetch_calls, [])

    async def test_empty_returns_empty_list(self) -> None:
        conn = _FakeConn(rows=[])
        repo = SkinProcessorProfileService(_FakeDB(conn))
        result = await repo.list_profiles_in_range(
            "tenant-1", datetime(2026, 5, 20), datetime(2026, 6, 3)
        )
        self.assertEqual(result, [])


if __name__ == "__main__":
    unittest.main()
