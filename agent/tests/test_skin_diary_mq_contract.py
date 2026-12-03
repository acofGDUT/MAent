from __future__ import annotations

import unittest

from Mojing.runtime.kafka.skin_diary_contract import SkinDiaryStatusConsumer


class SkinDiaryStatusConsumerTest(unittest.IsolatedAsyncioTestCase):
    async def test_ignores_agent_requested_event_on_same_topic(self) -> None:
        consumer = SkinDiaryStatusConsumer(runtime_task_repo=object())

        result = await consumer.handle_envelope(
            {
                "event_type": "skin_diary.requested",
                "task_id": "task-1",
                "payload": {"task_id": "task-1"},
            }
        )

        self.assertEqual(result, {"ignored": True, "reason": "request_event", "status": "requested"})
