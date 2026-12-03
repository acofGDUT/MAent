from __future__ import annotations

import unittest

from simpleclaw.runtime.task_protocol import TaskEnvelope
from Mojing.runtime.kafka.deep_research_contract import build_deep_research_requested_envelope
from Mojing.runtime.streams import MojingTaskStream
from Mojing.runtime.task_types import MojingTaskType


class DeepResearchMqContractTest(unittest.TestCase):
    def test_requested_payload_uses_flat_agent_context(self) -> None:
        task = TaskEnvelope(
            task_type=MojingTaskType.DEEP_RESEARCH,
            payload={
                "tenant_key": "tenant-1",
                "user_id": "tenant-1",
                "session_id": "main:tenant-1",
                "message_id": "message-1",
                "user_query": "帮我生成深度分析报告",
                "user_md": "# USER.md\n肤质：混合性皮肤",
                "source_image_url": "https://example.com/face.jpg",
                "image_analysis_task_id": "image-task-1",
                "trace_id": "trace-1",
                "context": {"user_md": "should not leak"},
                "skin_profile_id": "profile-1",
                "source_task_id": "image-task-1",
            },
            stream=MojingTaskStream.DEEP_RESEARCH,
            tenant_key="tenant-1",
            session_key="deep_report:tenant-1",
            task_id="deep-task-1",
            trace_id="trace-1",
        )

        envelope = build_deep_research_requested_envelope(task, timestamp="2026-07-04T00:00:00Z")

        payload = envelope["payload"]
        self.assertEqual(payload["task_id"], "deep-task-1")
        self.assertEqual(payload["user_id"], "tenant-1")
        self.assertEqual(payload["session_id"], "main:tenant-1")
        self.assertEqual(payload["message_id"], "message-1")
        self.assertEqual(payload["user_query"], "帮我生成深度分析报告")
        self.assertEqual(payload["user_md"], "# USER.md\n肤质：混合性皮肤")
        self.assertEqual(payload["source_image_url"], "https://example.com/face.jpg")
        self.assertEqual(payload["image_analysis_task_id"], "image-task-1")
        self.assertEqual(payload["trace_id"], "trace-1")
        self.assertNotIn("context", payload)
        self.assertNotIn("skin_profile_id", payload)
        self.assertNotIn("source_task_id", payload)


if __name__ == "__main__":
    unittest.main()
