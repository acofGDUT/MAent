"""Tests for the Agent-side generate_skin_diary durable tool."""

from __future__ import annotations

import json
import unittest

from simpleclaw.runtime.task_protocol import TaskEnvelope

from Mojing.runtime.streams import MojingTaskStream
from Mojing.runtime.task_types import MojingTaskType
from Mojing.tools.skin_diary_generation import GenerateSkinDiaryTool


class _DocRepo:
    async def get(self, tenant_key: str, doc_name: str) -> str | None:
        del tenant_key, doc_name
        return "# USER.md\n- 肌肤偏干，刚完成图片分析。"


class GenerateSkinDiaryToolTest(unittest.IsolatedAsyncioTestCase):
    async def test_prepare_task_queues_external_generation_request(self) -> None:
        tool = GenerateSkinDiaryTool(document_repo=_DocRepo())  # type: ignore[arg-type]
        tool.set_context(
            tenant_key="tenant-1",
            session_key="skin_diary:tenant-1",
            origin_session_key="main:tenant-1",
            query="帮我生成今天的肌肤日记",
            message_id="message-1",
        )

        task = await tool.prepare_task(
            diary_date="2026-07-02",
            diary_slot="evening",
            regeneration_reason="用户明确要求生成今日肌肤日记",
        )

        self.assertIsInstance(task, TaskEnvelope)
        assert isinstance(task, TaskEnvelope)
        self.assertEqual(task.task_type, MojingTaskType.SKIN_DIARY_GENERATION)
        self.assertEqual(task.stream, MojingTaskStream.SKIN_DIARY)
        self.assertEqual(task.tenant_key, "tenant-1")
        self.assertEqual(task.session_key, "skin_diary:tenant-1")
        self.assertEqual(task.scope_key, "skin_diary_generation:tenant-1")
        self.assertEqual(task.payload["session_id"], "main:tenant-1")
        self.assertEqual(task.payload["message_id"], "message-1")
        self.assertEqual(task.payload["diary_date"], "2026-07-02")
        self.assertEqual(task.payload["diary_slot"], "evening")
        self.assertIn("USER.md", task.payload["user_md"])

        result = tool.durable_result(task, "queue-1")
        payload = json.loads(result.content)
        self.assertTrue(payload["ok"])
        self.assertEqual(payload["action"], "submitted")
        self.assertEqual(payload["runtime_task_status"], "queued")
        self.assertEqual(payload["task_id"], task.task_id)


if __name__ == "__main__":
    unittest.main()
