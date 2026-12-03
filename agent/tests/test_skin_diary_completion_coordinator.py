from __future__ import annotations

import unittest

from Mojing.runtime.completions.skin_diary import SkinDiaryCompletionCoordinator


class _RuntimeTaskRepo:
    def __init__(self) -> None:
        self.succeeded: list[tuple[str, dict]] = []
        self.failed: list[tuple[str, str, dict]] = []
        self.cancelled: list[tuple[str, dict]] = []

    async def mark_succeeded(self, task_id: str, **kwargs):
        self.succeeded.append((task_id, kwargs))
        return {
            "task_id": task_id,
            "tenant_key": "tenant-1",
            "session_key": "skin_diary:tenant-1",
            "status": "succeeded",
        }

    async def mark_failed(self, task_id: str, error: str, **kwargs):
        self.failed.append((task_id, error, kwargs))
        return {
            "task_id": task_id,
            "tenant_key": "tenant-1",
            "session_key": "skin_diary:tenant-1",
            "status": "failed",
        }

    async def mark_cancelled(self, task_id: str, **kwargs):
        self.cancelled.append((task_id, kwargs))
        return {
            "task_id": task_id,
            "tenant_key": "tenant-1",
            "session_key": "skin_diary:tenant-1",
            "status": "cancelled",
        }


class _ActivationService:
    def __init__(self) -> None:
        self.requests = []

    async def enqueue(self, request):
        self.requests.append(request)
        return "activation-1"


class _JourneyProgression:
    def __init__(self) -> None:
        self.skin_diary_generated: list[str] = []

    async def record_skin_diary_generated(self, tenant_key: str) -> None:
        self.skin_diary_generated.append(tenant_key)


class SkinDiaryCompletionCoordinatorTest(unittest.IsolatedAsyncioTestCase):
    async def test_completed_marks_succeeded_and_enqueues_activation(self) -> None:
        runtime_repo = _RuntimeTaskRepo()
        activation_service = _ActivationService()
        journey_progression = _JourneyProgression()
        coordinator = SkinDiaryCompletionCoordinator(
            runtime_task_repo=runtime_repo,
            activation_service=activation_service,  # type: ignore[arg-type]
            journey_progression=journey_progression,
        )

        await coordinator.handle_completed(
            envelope={
                "task_id": "diary-task-1",
                "user_id": "tenant-1",
                "session_id": "skin_diary:tenant-1",
            },
            payload={
                "task_id": "diary-task-1",
                "business_ref_type": "service_content",
                "business_ref_id": "content-1",
                "result_summary": "今日肌肤日记已生成",
            },
            output_patch={"skinDiary": {"status": "completed"}},
        )

        self.assertEqual(runtime_repo.succeeded[0][0], "diary-task-1")
        self.assertEqual(runtime_repo.succeeded[0][1]["business_ref_type"], "service_content")
        self.assertEqual(runtime_repo.succeeded[0][1]["business_ref_id"], "content-1")
        self.assertEqual(len(activation_service.requests), 1)
        request = activation_service.requests[0]
        self.assertEqual(request.activation_kind, "skin_diary_completion")
        self.assertEqual(request.session_key, "main:tenant-1")
        self.assertEqual(request.task_id, "diary-task-1")
        self.assertEqual(request.business_ref_type, "service_content")
        self.assertEqual(request.business_ref_id, "content-1")
        self.assertEqual(journey_progression.skin_diary_generated, ["tenant-1"])

    async def test_failed_marks_failed_and_enqueues_failure_activation(self) -> None:
        runtime_repo = _RuntimeTaskRepo()
        activation_service = _ActivationService()
        coordinator = SkinDiaryCompletionCoordinator(
            runtime_task_repo=runtime_repo,
            activation_service=activation_service,  # type: ignore[arg-type]
        )

        await coordinator.handle_failed(
            envelope={"task_id": "diary-task-1", "user_id": "tenant-1"},
            payload={"task_id": "diary-task-1", "message": "model failed"},
            error="SKIN_DIARY_FAILED: model failed",
            output_patch={"skinDiary": {"status": "failed"}},
        )

        self.assertEqual(runtime_repo.failed[0][0], "diary-task-1")
        self.assertEqual(runtime_repo.failed[0][1], "SKIN_DIARY_FAILED: model failed")
        self.assertEqual(len(activation_service.requests), 1)
        request = activation_service.requests[0]
        self.assertEqual(request.activation_kind, "skin_diary_generation_failure")
        self.assertEqual(request.task_id, "diary-task-1")


if __name__ == "__main__":
    unittest.main()
