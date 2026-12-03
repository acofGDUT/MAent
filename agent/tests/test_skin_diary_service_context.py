from __future__ import annotations

import unittest

from simpleclaw.context.providers import ContextBuildContext

from Mojing.context.skin_diary import SkinDiaryResultContextProvider
from Mojing.services.skin_diary import latest_result_from_service_contents


class _RuntimeTaskRepo:
    async def find_latest_task_for(self, *, tenant_key: str, task_type: str):
        del tenant_key, task_type
        return {
            "task_id": "runtime-task-1",
            "status": "succeeded",
            "tenant_key": "tenant-1",
            "session_key": "skin_diary:tenant-1",
            "payload": {
                "message_id": "message-1",
                "session_key": "skin_diary:tenant-1",
            },
        }

    async def find_latest_succeeded_task_for(self, *, tenant_key: str, task_type: str):
        return await self.find_latest_task_for(tenant_key=tenant_key, task_type=task_type)


class _ActiveRuntimeTaskRepo(_RuntimeTaskRepo):
    async def find_latest_task_for(self, *, tenant_key: str, task_type: str):
        del tenant_key, task_type
        return {
            "task_id": "runtime-task-2",
            "status": "wait_external",
            "tenant_key": "tenant-1",
            "session_key": "skin_diary:tenant-1",
            "payload": {"message_id": "message-2"},
        }

    async def find_latest_succeeded_task_for(self, *, tenant_key: str, task_type: str):
        return await super().find_latest_task_for(tenant_key=tenant_key, task_type=task_type)


class _SkinDiaryService:
    def __init__(self) -> None:
        self.calls: list[dict[str, str]] = []

    async def get_service_contents_by_request(self, **query):
        self.calls.append(query)
        return {
            "ok": True,
            "matched": True,
            "count": 1,
            "service_contents": [
                {
                    "identity": {
                        "id": 7,
                        "service_task_id": "skin_diary:runtime-task-1",
                        "user_id": query["user_id"],
                        "task_id": query["task_id"],
                        "session_id": query["session_id"],
                        "message_id": query["message_id"],
                    },
                    "content": {
                        "content_type": "skin_diary",
                        "content_date": "2026-07-02",
                        "content_slot": "evening",
                        "generation_reason": "user_requested_after_image_analysis",
                        "summary": "今日肌肤状态稳定",
                    },
                    "data": {
                        "content_json": {
                            "display": {
                                "summary": "今日肌肤状态稳定",
                                "chips": [{
                                    "label": "黑眼圈",
                                    "isNew": False,
                                    "severity": "轻度",
                                    "analysis": "眼周有轻度暗沉。",
                                    "suggestion": "注意眼周防晒并减少摩擦。",
                                }],
                                "morning_steps": [
                                    {
                                        "order": 1,
                                        "title": "温和洁面",
                                        "usage": "用温水轻柔清洁",
                                        "effect": "减少刺激",
                                        "focus_area": "全脸",
                                    }
                                ],
                                "evening_steps": [
                                    {"order": 1, "title": "舒缓保湿", "effect": "帮助屏障稳定"}
                                ],
                            },
                            "result": {"state": "unchanged"},
                        },
                        "object_refs": [],
                        "version": 1,
                    },
                    "timestamps": {
                        "created_at": "2026-07-02T12:00:00+00:00",
                        "updated_at": "2026-07-02T12:00:00+00:00",
                    },
                }
            ],
        }

    async def get_latest_result_for_task(self, task, *, tenant_key: str):
        payload = dict((task or {}).get("payload") or {})
        query = {
            "task_id": str((task or {}).get("task_id") or ""),
            "user_id": tenant_key,
            "session_id": str((task or {}).get("session_key") or payload.get("session_key") or ""),
            "message_id": str(payload.get("message_id") or (task or {}).get("task_id") or ""),
        }
        response = await self.get_service_contents_by_request(**query)
        row = response["service_contents"][0]
        return {
            "result_id": row["identity"]["id"],
            "version": row["data"]["version"],
            "state": row["data"]["content_json"]["result"]["state"],
            "summary": row["content"]["summary"],
            "diary_date": row["content"]["content_date"],
            "diary_slot": row["content"]["content_slot"],
            "generation_reason": row["content"]["generation_reason"],
            "morning_steps": row["data"]["content_json"]["display"]["morning_steps"],
            "evening_steps": row["data"]["content_json"]["display"]["evening_steps"],
            "chips": row["data"]["content_json"]["display"]["chips"],
            "analyzed_at": row["timestamps"]["created_at"],
        }


class SkinDiaryServiceContextTest(unittest.IsolatedAsyncioTestCase):
    async def test_service_result_normalization_preserves_complete_business_result(self) -> None:
        response = await _SkinDiaryService().get_service_contents_by_request(
            task_id="runtime-task-1",
            user_id="tenant-1",
            session_id="skin_diary:tenant-1",
            message_id="message-1",
        )

        result = latest_result_from_service_contents(response["service_contents"])

        self.assertIsNotNone(result)
        assert result is not None
        self.assertEqual(result["result_id"], 7)
        self.assertEqual(result["version"], 1)
        self.assertEqual(result["state"], "unchanged")
        self.assertEqual(result["chips"][0]["label"], "黑眼圈")
        self.assertEqual(result["morning_steps"][0]["usage"], "用温水轻柔清洁")

    async def test_provider_reads_external_service_contents_by_runtime_task_request_ids(self) -> None:
        service = _SkinDiaryService()
        provider = SkinDiaryResultContextProvider(
            runtime_task_repo=_RuntimeTaskRepo(),  # type: ignore[arg-type]
            skin_diary_service=service,  # type: ignore[arg-type]
        )

        sections = await provider.collect_dynamic_context(
            ContextBuildContext(history=[], tenant_key="tenant-1"),
        )

        self.assertEqual(service.calls, [{
            "task_id": "runtime-task-1",
            "user_id": "tenant-1",
            "session_id": "skin_diary:tenant-1",
            "message_id": "message-1",
        }])
        self.assertEqual(len(sections), 1)
        self.assertIn("当前可用肌肤日记分析", sections[0].content)
        self.assertIn("今日肌肤状态稳定", sections[0].content)
        self.assertIn("状态：unchanged", sections[0].content)
        self.assertIn("黑眼圈", sections[0].content)
        self.assertIn("相对上一版：延续", sections[0].content)
        self.assertIn("注意眼周防晒并减少摩擦", sections[0].content)
        self.assertIn("晚间", sections[0].content)
        self.assertIn("温和洁面", sections[0].content)
        self.assertIn("用温水轻柔清洁", sections[0].content)
        self.assertIn("关注区域：全脸", sections[0].content)
        self.assertIn("舒缓保湿", sections[0].content)

    async def test_active_generation_keeps_previous_complete_result_in_context(self) -> None:
        service = _SkinDiaryService()
        provider = SkinDiaryResultContextProvider(
            runtime_task_repo=_ActiveRuntimeTaskRepo(),  # type: ignore[arg-type]
            skin_diary_service=service,  # type: ignore[arg-type]
        )

        sections = await provider.collect_dynamic_context(
            ContextBuildContext(history=[], tenant_key="tenant-1"),
        )

        self.assertEqual(service.calls[0]["task_id"], "runtime-task-1")
        content = sections[0].content
        self.assertIn("新版生成中", content)
        self.assertIn("上一版完整结果", content)
        self.assertIn("黑眼圈", content)
        self.assertIn("眼周有轻度暗沉", content)
        self.assertIn("用温水轻柔清洁", content)
        self.assertIn("舒缓保湿", content)


if __name__ == "__main__":
    unittest.main()
