from __future__ import annotations

import unittest

from simpleclaw.context.providers import ContextBuildContext

from Mojing.runtime.task_types import MojingTaskType
from Mojing.context.runtime_tasks.skin_diary import (
    SkinDiaryHandoffRuntimeTaskAttentionProvider,
)


class _RuntimeTaskRepo:
    def __init__(
        self,
        latest: dict | None = None,
        *,
        tasks: dict[str, dict | None] | None = None,
    ) -> None:
        self.latest = latest
        self.tasks = tasks or {}

    async def find_latest_task_for(self, *, tenant_key: str, task_type: str):
        del tenant_key
        if self.tasks:
            return self.tasks.get(task_type)
        if task_type == MojingTaskType.IMAGE_ANALYSIS:
            return self.latest
        return None


class _ActionUsageRepo:
    def __init__(self, counts: dict[str, int]) -> None:
        self.counts = counts

    async def get_counts(self, tenant_key: str, action_key: str) -> dict[str, int]:
        del tenant_key, action_key
        return dict(self.counts)


class _CompletionEventRepo:
    def __init__(self, event: dict | None) -> None:
        self.event = event
        self.calls: list[dict] = []
        self.consumed: list[str] = []

    async def find_oldest_pending(
        self,
        *,
        tenant_key: str,
        session_key: str | None = None,
        activation_kinds: tuple[str, ...] | list[str],
    ) -> dict | None:
        self.calls.append({
            "tenant_key": tenant_key,
            "session_key": session_key,
            "activation_kinds": tuple(activation_kinds),
        })
        return self.event

    async def mark_consumed_by_provider(self, *, event_id: str) -> None:
        self.consumed.append(event_id)


class SkinDiaryRuntimeTaskProviderTest(unittest.IsolatedAsyncioTestCase):
    async def test_emits_auto_generation_started_fact_when_count_is_zero(self) -> None:
        provider = SkinDiaryHandoffRuntimeTaskAttentionProvider(
            runtime_task_repo=_RuntimeTaskRepo({"task_id": "t1", "status": "succeeded", "updated_at": "2026-05-19 10:00:00"}),
            action_usage_repo=_ActionUsageRepo({"submitted_count": 0, "succeeded_count": 0, "failed_count": 0}),
            emission_state={},
        )
        ctx = ContextBuildContext(
            tenant_key="tenant-1",
            history=[],
            query="基础分析完毕了吗？",
            metadata={},
        )

        packets = await provider.collect_attention(ctx)

        self.assertEqual(len(packets), 1)
        self.assertIn("首次肌肤日记同步提示", packets[0].content)
        self.assertIn("肌肤日记已经由系统自动开始触发", packets[0].content)
        self.assertIn("如果此前没有向用户同步过", packets[0].content)

    async def test_emits_refresh_fact_when_count_is_positive(self) -> None:
        provider = SkinDiaryHandoffRuntimeTaskAttentionProvider(
            runtime_task_repo=_RuntimeTaskRepo({"task_id": "t1", "status": "succeeded", "updated_at": "2026-05-19 10:00:00"}),
            action_usage_repo=_ActionUsageRepo({"submitted_count": 2, "succeeded_count": 1, "failed_count": 0}),
            emission_state={},
        )
        ctx = ContextBuildContext(
            tenant_key="tenant-1",
            history=[],
            query="那今天的护理方向呢？",
            metadata={},
        )

        packets = await provider.collect_attention(ctx)

        self.assertEqual(len(packets), 1)
        self.assertIn("已使用过肌肤日记", packets[0].content)
        self.assertIn("skin_diary.offer_refresh", packets[0].content)
        self.assertIn("先回应用户当前问题", packets[0].content)
        self.assertIn("只有用户明确同意或主动要求更新", packets[0].content)

    async def test_does_not_emit_when_image_completion_event_is_already_consumed(self) -> None:
        completion_repo = _CompletionEventRepo(event=None)
        provider = SkinDiaryHandoffRuntimeTaskAttentionProvider(
            runtime_task_repo=_RuntimeTaskRepo({
                "task_id": "img-1",
                "status": "succeeded",
                "updated_at": "2026-05-19 10:00:00",
            }),
            action_usage_repo=_ActionUsageRepo({"submitted_count": 2, "succeeded_count": 1, "failed_count": 0}),
            emission_state={},
            completion_event_repo=completion_repo,
        )
        ctx = ContextBuildContext(
            tenant_key="tenant-1",
            history=[],
            query="那今天的护理方向呢？",
            metadata={"session_key": "main:tenant-1"},
        )

        packets = await provider.collect_attention(ctx)

        self.assertEqual(packets, [])
        self.assertEqual(completion_repo.calls, [{
            "tenant_key": "tenant-1",
            "session_key": "main:tenant-1",
            "activation_kinds": ("image_analysis_completion",),
        }])

    async def test_emits_with_pending_image_completion_event_without_consuming_it(self) -> None:
        completion_repo = _CompletionEventRepo(event={
            "event_id": "evt-1",
            "task_id": "img-1",
            "activation_kind": "image_analysis_completion",
            "status": "pending",
        })
        provider = SkinDiaryHandoffRuntimeTaskAttentionProvider(
            runtime_task_repo=_RuntimeTaskRepo({
                "task_id": "img-1",
                "status": "succeeded",
                "updated_at": "2026-05-19 10:00:00",
            }),
            action_usage_repo=_ActionUsageRepo({"submitted_count": 2, "succeeded_count": 1, "failed_count": 0}),
            emission_state={},
            completion_event_repo=completion_repo,
        )
        ctx = ContextBuildContext(
            tenant_key="tenant-1",
            history=[],
            query="那今天的护理方向呢？",
            metadata={"session_key": "main:tenant-1"},
        )

        packets = await provider.collect_attention(ctx)

        self.assertEqual(len(packets), 1)
        self.assertIn("已使用过肌肤日记", packets[0].content)
        self.assertEqual(completion_repo.consumed, [])

    async def test_does_not_emit_when_pending_image_completion_event_is_for_another_task(self) -> None:
        provider = SkinDiaryHandoffRuntimeTaskAttentionProvider(
            runtime_task_repo=_RuntimeTaskRepo({
                "task_id": "img-1",
                "status": "succeeded",
                "updated_at": "2026-05-19 10:00:00",
            }),
            action_usage_repo=_ActionUsageRepo({"submitted_count": 2, "succeeded_count": 1, "failed_count": 0}),
            emission_state={},
            completion_event_repo=_CompletionEventRepo(event={
                "event_id": "evt-1",
                "task_id": "img-2",
                "activation_kind": "image_analysis_completion",
                "status": "pending",
            }),
        )
        ctx = ContextBuildContext(
            tenant_key="tenant-1",
            history=[],
            query="那今天的护理方向呢？",
            metadata={"session_key": "main:tenant-1"},
        )

        packets = await provider.collect_attention(ctx)

        self.assertEqual(packets, [])

    async def test_does_not_emit_refresh_when_diary_task_already_covers_image_analysis(self) -> None:
        provider = SkinDiaryHandoffRuntimeTaskAttentionProvider(
            runtime_task_repo=_RuntimeTaskRepo(tasks={
                MojingTaskType.IMAGE_ANALYSIS: {
                    "task_id": "img-1",
                    "status": "succeeded",
                    "completed_at": "2026-05-19 10:00:00",
                },
                MojingTaskType.SKIN_DIARY_GENERATION: {
                    "task_id": "diary-1",
                    "status": "running",
                    "created_at": "2026-05-19 10:00:05",
                },
            }),
            action_usage_repo=_ActionUsageRepo({"submitted_count": 1, "succeeded_count": 0, "failed_count": 0}),
            emission_state={},
        )
        ctx = ContextBuildContext(
            tenant_key="tenant-1",
            history=[],
            query="那今天的护理方向呢？",
            metadata={},
        )

        packets = await provider.collect_attention(ctx)

        self.assertEqual(packets, [])

    async def test_does_not_emit_refresh_when_auto_dispatch_is_queued_for_image_analysis(self) -> None:
        provider = SkinDiaryHandoffRuntimeTaskAttentionProvider(
            runtime_task_repo=_RuntimeTaskRepo(tasks={
                MojingTaskType.IMAGE_ANALYSIS: {
                    "task_id": "img-1",
                    "status": "succeeded",
                    "completed_at": "2026-05-19 10:00:10",
                },
                MojingTaskType.SUBAGENT_DISPATCH: {
                    "task_id": "dispatch-1",
                    "status": "queued",
                    "created_at": "2026-05-19 10:00:00",
                    "payload": {
                        "source": "skin_profile_sync",
                        "action_key": "skin_diary.handoff",
                    },
                },
            }),
            action_usage_repo=_ActionUsageRepo({"submitted_count": 1, "succeeded_count": 0, "failed_count": 0}),
            emission_state={},
        )
        ctx = ContextBuildContext(
            tenant_key="tenant-1",
            history=[],
            query="那今天的护理方向呢？",
            metadata={},
        )

        packets = await provider.collect_attention(ctx)

        self.assertEqual(packets, [])

    async def test_does_not_emit_before_image_analysis_succeeds(self) -> None:
        provider = SkinDiaryHandoffRuntimeTaskAttentionProvider(
            runtime_task_repo=_RuntimeTaskRepo({"task_id": "t1", "status": "wait_external", "updated_at": "2026-05-19 10:00:00"}),
            action_usage_repo=_ActionUsageRepo({"submitted_count": 0, "succeeded_count": 0, "failed_count": 0}),
            emission_state={},
        )
        ctx = ContextBuildContext(
            tenant_key="tenant-1",
            history=[],
            query="现在呢？",
            metadata={},
        )

        packets = await provider.collect_attention(ctx)

        self.assertEqual(packets, [])
