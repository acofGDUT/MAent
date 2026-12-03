from __future__ import annotations

import unittest

from simpleclaw.context.providers import ContextBuildContext

from Mojing.context.providers import (
    DeepReportOutcomeAttentionProvider,
    ImageAnalysisFailureAttentionProvider,
    SkinDiaryCompletionAttentionProvider,
)


class _RuntimeTaskRepo:
    def __init__(self, latest: dict | None) -> None:
        self.latest = latest

    async def find_latest_task_for(self, *, tenant_key: str, task_type: str):
        del tenant_key, task_type
        return self.latest

    async def get(self, task_id: str):
        if self.latest and self.latest.get("task_id") == task_id:
            return self.latest
        return None


class _CompletionEventRepo:
    def __init__(self, event: dict | None) -> None:
        self.event = event
        self.consumed: list[str] = []

    async def find_oldest_pending(self, **kwargs):
        del kwargs
        return self.event

    async def mark_consumed_by_provider(self, *, event_id: str) -> None:
        self.consumed.append(event_id)


class SkinDiaryCompletionAttentionProviderTest(unittest.IsolatedAsyncioTestCase):
    async def test_context_build_exposes_event_without_consuming_it(self) -> None:
        completion_events = _CompletionEventRepo({
            "event_id": "event-1",
            "task_id": "g1",
            "status": "pending",
        })
        provider = SkinDiaryCompletionAttentionProvider(
            runtime_task_repo=_RuntimeTaskRepo({
                "task_id": "g1",
                "status": "succeeded",
                "updated_at": "2026-05-19 15:00:00",
            }),
            emission_state={},
            completion_event_repo=completion_events,
        )
        ctx = ContextBuildContext(
            tenant_key="tenant-1",
            history=[],
            query="",
            metadata={"session_key": "main:tenant-1", "entrypoint": "chat"},
        )

        packets = await provider.collect_attention(ctx)

        self.assertEqual(len(packets), 1)
        self.assertEqual(packets[0].metadata["event_id"], "event-1")
        self.assertEqual(completion_events.consumed, [])

    async def test_emits_once_when_generation_succeeds(self) -> None:
        provider = SkinDiaryCompletionAttentionProvider(
            runtime_task_repo=_RuntimeTaskRepo({
                "task_id": "g1",
                "status": "succeeded",
                "updated_at": "2026-05-19 15:00:00",
            }),
            emission_state={},
        )
        ctx = ContextBuildContext(
            tenant_key="tenant-1",
            history=[],
            query="",
            metadata={},
        )

        first = await provider.collect_attention(ctx)
        second = await provider.collect_attention(ctx)

        self.assertEqual(len(first), 1)
        self.assertIn("肌肤日记已经完成", first[0].content)
        self.assertEqual(second, [])

    async def test_does_not_emit_before_generation_succeeds(self) -> None:
        provider = SkinDiaryCompletionAttentionProvider(
            runtime_task_repo=_RuntimeTaskRepo({
                "task_id": "g1",
                "status": "running",
                "updated_at": "2026-05-19 15:00:00",
            }),
            emission_state={},
        )
        ctx = ContextBuildContext(
            tenant_key="tenant-1",
            history=[],
            query="",
            metadata={},
        )

        packets = await provider.collect_attention(ctx)

        self.assertEqual(packets, [])

    async def test_emits_once_when_generation_fails(self) -> None:
        provider = SkinDiaryCompletionAttentionProvider(
            runtime_task_repo=_RuntimeTaskRepo({
                "task_id": "g1",
                "status": "failed",
                "summary": "final_failure",
                "updated_at": "2026-05-19 15:00:00",
                "last_error": "model timeout",
            }),
            emission_state={},
        )
        ctx = ContextBuildContext(
            tenant_key="tenant-1",
            history=[],
            query="",
            metadata={},
        )

        first = await provider.collect_attention(ctx)
        second = await provider.collect_attention(ctx)

        self.assertEqual(len(first), 1)
        self.assertIn("肌肤日记没有生成成功", first[0].content)
        self.assertIn("重新生成", first[0].content)
        self.assertEqual(second, [])

    async def test_does_not_emit_for_retryable_generation_failure(self) -> None:
        provider = SkinDiaryCompletionAttentionProvider(
            runtime_task_repo=_RuntimeTaskRepo({
                "task_id": "g1",
                "status": "failed",
                "attempt": 0,
                "max_attempts": 3,
                "updated_at": "2026-05-19 15:00:00",
                "last_error": "temporary timeout",
            }),
            emission_state={},
        )
        ctx = ContextBuildContext(
            tenant_key="tenant-1",
            history=[],
            query="",
            metadata={},
        )

        packets = await provider.collect_attention(ctx)

        self.assertEqual(packets, [])

    async def test_emits_once_when_image_analysis_fails(self) -> None:
        provider = ImageAnalysisFailureAttentionProvider(
            runtime_task_repo=_RuntimeTaskRepo({
                "task_id": "img1",
                "status": "failed",
                "summary": "final_failure",
                "updated_at": "2026-05-19 15:00:00",
                "last_error": "completion timeout",
            }),
            emission_state={},
        )
        ctx = ContextBuildContext(
            tenant_key="tenant-1",
            history=[],
            query="",
            metadata={},
        )

        first = await provider.collect_attention(ctx)
        second = await provider.collect_attention(ctx)

        self.assertEqual(len(first), 1)
        self.assertIn("图片分析断掉了", first[0].content)
        self.assertIn("用刚才那张照片重新分析一次", first[0].content)
        self.assertEqual(second, [])

    async def test_emits_once_when_deep_report_succeeds(self) -> None:
        provider = DeepReportOutcomeAttentionProvider(
            runtime_task_repo=_RuntimeTaskRepo({
                "task_id": "deep1",
                "status": "succeeded",
                "updated_at": "2026-05-19 16:00:00",
            }),
            emission_state={},
        )
        ctx = ContextBuildContext(
            tenant_key="tenant-1",
            history=[],
            query="",
            metadata={},
        )

        first = await provider.collect_attention(ctx)
        second = await provider.collect_attention(ctx)

        self.assertEqual(len(first), 1)
        self.assertIn("深度分析报告已经生成完成", first[0].content)
        self.assertIn("我的报告", first[0].content)
        self.assertEqual(second, [])

    async def test_emits_once_when_deep_report_fails(self) -> None:
        provider = DeepReportOutcomeAttentionProvider(
            runtime_task_repo=_RuntimeTaskRepo({
                "task_id": "deep1",
                "status": "failed",
                "summary": "final_failure",
                "updated_at": "2026-05-19 16:00:00",
                "last_error": "business error",
            }),
            emission_state={},
        )
        ctx = ContextBuildContext(
            tenant_key="tenant-1",
            history=[],
            query="",
            metadata={},
        )

        first = await provider.collect_attention(ctx)
        second = await provider.collect_attention(ctx)

        self.assertEqual(len(first), 1)
        self.assertIn("深度分析报告没有生成成功", first[0].content)
        self.assertIn("重新生成", first[0].content)
        self.assertEqual(second, [])
