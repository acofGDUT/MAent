import unittest
from datetime import datetime

import httpx

from Mojing.services.skin_processor import SkinProcessorProfileService


class _FakeConn:
    def __init__(self, rows=None, meta=None):
        self.rows = rows or []
        self.meta = meta
        self.fetch_calls = []
        self.fetchrow_calls = []
        self.executed = []

    async def fetch(self, sql, *params):
        self.fetch_calls.append((sql, params))
        return self.rows

    async def fetchrow(self, sql, *params):
        self.fetchrow_calls.append((sql, params))
        return self.meta

    async def execute(self, sql, *params):
        self.executed.append((sql, params))
        return "OK"

    async def __aenter__(self):
        return self

    async def __aexit__(self, *exc):
        return False


class _FakeAcquire:
    def __init__(self, conn):
        self.conn = conn

    async def __aenter__(self):
        return self.conn

    async def __aexit__(self, *exc):
        return False


class _FakeDB:
    def __init__(self, conn):
        self.conn = conn

    def acquire(self):
        return _FakeAcquire(self.conn)


def _service_row(*, profile_id="content-1", created_at=None):
    report = {
        "tab1_radar": {
            "skinAttribute": {
                "stage": {"name": "初熟肌"},
                "toneType": {"name": "暖调"},
                "oilType": {"name": "混合肌"},
            },
            "overallState": "整体稳定",
            "advantages": ["纹理细腻"],
        },
        "tab2_signals": {
            "signals": [{"signalCode": "blackhead", "severity": "轻度", "locationText": "鼻翼"}],
        },
    }
    created_at = created_at or datetime(2026, 7, 1, 9)
    return {
        "profile_id": profile_id,
        "content_id": profile_id,
        "service_task_id": "task-row-1",
        "summary": "整体稳定",
        "content_json": [],
        "object_refs": [
            {"type": "source_image", "url": "https://example.com/face.png"},
            {"type": "normalized_report", "value": report},
        ],
        "created_at": created_at,
        "updated_at": created_at,
        "service_task_row_id": "task-row-1",
        "external_task_id": "runtime-task-1",
        "input_params": {
            "user_id": "tenant-1",
            "message_id": "message-1",
            "image": "https://example.com/face.png",
            "normalized_session_id": "main:tenant-1",
        },
        "trace_id": "trace-1",
        "status": "completed",
        "stage": "completed",
    }


def _api_payload(*, profile_id="content-1"):
    row = _service_row(profile_id=profile_id)
    return {
        "query": {
            "task_id": "runtime-task-1",
            "user_id": "tenant-1",
            "session_id": "main:tenant-1",
            "message_id": "message-1",
        },
        "service_task": {
            "id": "task-row-1",
            "task_id": "runtime-task-1",
            "user_id": "tenant-1",
            "source_session_id": "main:tenant-1",
            "source_message_id": "message-1",
            "task_type": "skin_analysis",
            "status": "completed",
            "stage": "completed",
            "input_params": row["input_params"],
            "trace_id": "trace-1",
        },
        "contents_count": 1,
        "service_contents": [{
            "id": row["profile_id"],
            "service_task_id": row["service_task_id"],
            "user_id": "tenant-1",
            "content_type": "skin_analysis_result",
            "content_date": None,
            "content_slot": None,
            "generation_reason": None,
            "title": None,
            "summary": row["summary"],
            "content_markdown": None,
            "content_json": row["content_json"],
            "object_refs": row["object_refs"],
            "formatted_content_json": row["content_json"],
            "formatted_object_refs": row["object_refs"],
            "version": 1,
            "created_at": "2026-07-01T09:00:00",
            "updated_at": "2026-07-01T09:00:00",
            }],
    }


class SkinProcessorProfileServiceTest(unittest.IsolatedAsyncioTestCase):
    async def test_find_profile_since_maps_skin_processor_content_to_profile_row(self) -> None:
        seen_params = {}

        def handler(request: httpx.Request) -> httpx.Response:
            nonlocal seen_params
            seen_params = dict(request.url.params)
            return httpx.Response(200, json=_api_payload())

        conn = _FakeConn()
        repo = SkinProcessorProfileService(
            _FakeDB(conn),
            base_url="http://skinprocessor.test",
            transport=httpx.MockTransport(handler),
        )

        profile = await repo.find_profile_since(
            tenant_key="tenant-1",
            since="2026-07-01 08:00:00",
            task_id="runtime-task-1",
            session_id="main:tenant-1",
            message_id="message-1",
        )

        self.assertIsNotNone(profile)
        assert profile is not None
        self.assertEqual(profile["profile_id"], "content-1")
        self.assertEqual(profile["image_url"], "https://example.com/face.png")
        self.assertEqual(profile["skin_attribute_json"]["oilType"]["name"], "混合肌")
        self.assertEqual(profile["overall_state"], "整体稳定")
        self.assertEqual(profile["advantages_json"], ["纹理细腻"])
        self.assertEqual(profile["signals_json"][0]["signalCode"], "blackhead")
        self.assertEqual(seen_params["task_id"], "runtime-task-1")
        self.assertEqual(seen_params["user_id"], "tenant-1")
        self.assertEqual(seen_params["session_id"], "main:tenant-1")
        self.assertEqual(seen_params["message_id"], "message-1")
        self.assertEqual(conn.fetch_calls, [])

    async def test_get_block_meta_reads_agent_cursor(self) -> None:
        conn = _FakeConn(
            meta={
                "source_ref_id": "content-1",
                "sync_status": "synced",
                "metadata_json": {"content_hash": "hash-1"},
                "updated_at": datetime(2026, 7, 1, 10),
            }
        )
        repo = SkinProcessorProfileService(_FakeDB(conn))

        meta = await repo.get_block_meta("tenant-1", "Learned Skin Profile")

        self.assertEqual(meta["last_profile_id"], "content-1")
        self.assertEqual(meta["content_hash"], "hash-1")
        self.assertTrue(any("CREATE TABLE IF NOT EXISTS agent.agent_document_block_meta" in sql for sql, _ in conn.executed))

    async def test_maps_formatted_content_json_when_normalized_report_is_absent(self) -> None:
        payload = _api_payload()
        content = payload["service_contents"][0]
        content["formatted_object_refs"] = [{"type": "trace_path", "path": "data/traces/message-1"}]
        content["object_refs"] = content["formatted_object_refs"]
        content["formatted_content_json"] = [{
            "overview_json": {"skinAttribute": {"stage": "年轻肌"}},
            "decode_json": {"signals": [{"name": "黑头"}]},
            "track_json": {"talentTags": [{"label": "纹理细腻"}]},
        }]
        content["content_json"] = content["formatted_content_json"]

        def handler(request: httpx.Request) -> httpx.Response:
            return httpx.Response(200, json=payload)

        conn = _FakeConn()
        repo = SkinProcessorProfileService(
            _FakeDB(conn),
            base_url="http://skinprocessor.test",
            transport=httpx.MockTransport(handler),
        )

        profile = await repo.find_profile_since(
            tenant_key="tenant-1",
            since="2026-07-01 08:00:00",
            task_id="runtime-task-1",
            session_id="main:tenant-1",
            message_id="message-1",
        )

        assert profile is not None
        self.assertEqual(profile["skin_attribute_json"], {"stage": "年轻肌"})
        self.assertEqual(profile["advantages_json"], ["纹理细腻"])
        self.assertEqual(profile["signals_json"], [{"name": "黑头"}])


if __name__ == "__main__":
    unittest.main()
