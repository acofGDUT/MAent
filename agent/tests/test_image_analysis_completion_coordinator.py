from __future__ import annotations

import unittest

from Mojing.runtime.completions.image_analysis import ImageAnalysisCompletionCoordinator
from Mojing.runtime.task_types import MojingTaskType


class _RuntimeTaskRepo:
    def __init__(self) -> None:
        self.rows = {
            "task-1": {
                "task_id": "task-1",
                "tenant_key": "tenant-1",
                "session_key": "main:tenant-1",
                "trace_id": "trace-1",
                "created_at": "2026-06-30 10:00:00",
                "payload": {
                    "job_id": "job-1",
                    "tenant_key": "tenant-1",
                    "session_key": "main:tenant-1",
                    "image_id": "image-1",
                    "image": "https://example.com/a.jpg",
                    "message_id": "message-1",
                },
            }
        }
        self.failed: list[tuple[str, str, dict]] = []
        self.cancelled: list[tuple[str, dict]] = []

    async def get(self, task_id: str):
        return self.rows.get(task_id)

    async def mark_failed(self, task_id: str, error: str, **kwargs):
        self.failed.append((task_id, error, kwargs))
        return {"task_id": task_id, "status": "failed"}

    async def mark_cancelled(self, task_id: str, **kwargs):
        self.cancelled.append((task_id, kwargs))
        return {"task_id": task_id, "status": "cancelled"}


class _ImageRepo:
    def __init__(self) -> None:
        self.succeeded: list[tuple[str, object]] = []
        self.failed: list[tuple[str, str]] = []

    async def mark_succeeded(self, job_id: str, *, profile_id):
        self.succeeded.append((job_id, profile_id))

    async def mark_succeeded_for_profile(self, tenant_key: str, profile: dict):
        self.succeeded.append((tenant_key, profile.get("profile_id")))

    async def mark_failed(self, job_id: str, *, error: str):
        self.failed.append((job_id, error))


class _SkinProfileRepo:
    def __init__(self, profile: dict | None) -> None:
        self.profile = profile
        self.calls: list[dict] = []

    async def find_profile_since(self, **kwargs):
        self.calls.append(kwargs)
        return self.profile


class _Runtime:
    def __init__(self) -> None:
        self.submitted: list[tuple[object, str | None]] = []

    async def submit_task(self, task, *, summary: str | None = None):
        self.submitted.append((task, summary))
        return "queue-1"


class ImageAnalysisCompletionCoordinatorTest(unittest.IsolatedAsyncioTestCase):
    async def test_completed_enqueues_skin_profile_sync_without_succeeding_source_task(self) -> None:
        runtime_repo = _RuntimeTaskRepo()
        image_repo = _ImageRepo()
        skin_repo = _SkinProfileRepo({"profile_id": 123, "sync_status": "pending"})
        runtime = _Runtime()
        coordinator = ImageAnalysisCompletionCoordinator(
            runtime_task_repo=runtime_repo,
            image_repo=image_repo,
            skin_profile_repo=skin_repo,
            runtime=runtime,
        )

        result = await coordinator.handle_completed(
            envelope={"user_id": "tenant-1"},
            payload={
                "task_id": "task-1",
                "message_id": "message-1",
                "external_task_id": "skinprocessor:message-1",
                "business_ref_id": "content-1",
            },
        )

        self.assertEqual(result["action"], "skin_profile_sync_queued")
        self.assertEqual(image_repo.succeeded, [("job-1", 123)])
        self.assertEqual(runtime_repo.failed, [])
        self.assertEqual(len(runtime.submitted), 1)
        submitted, summary = runtime.submitted[0]
        self.assertEqual(submitted.task_type, MojingTaskType.SKIN_PROFILE_SYNC)
        self.assertEqual(submitted.payload["source"], "skin_analysis_kafka")
        self.assertEqual(submitted.payload["source_task_id"], "task-1")
        self.assertEqual(submitted.scope_key, "postprocess:tenant-1:USER.md")
        self.assertEqual(summary, "auto sync image analysis profile to USER.md")
        self.assertEqual(skin_repo.calls[0]["message_id"], "message-1")
        self.assertEqual(skin_repo.calls[0]["business_ref_id"], "content-1")

    async def test_failed_marks_runtime_task_and_image_job_failed(self) -> None:
        runtime_repo = _RuntimeTaskRepo()
        image_repo = _ImageRepo()
        coordinator = ImageAnalysisCompletionCoordinator(
            runtime_task_repo=runtime_repo,
            image_repo=image_repo,
            skin_profile_repo=_SkinProfileRepo(None),
            runtime=None,
        )

        await coordinator.handle_failed(
            envelope={"user_id": "tenant-1"},
            payload={
                "task_id": "task-1",
                "job_id": "job-1",
                "message": "cannot analyze",
            },
            error="IMAGE_ANALYSIS_FAILED: cannot analyze",
        )

        self.assertEqual(image_repo.failed, [("job-1", "IMAGE_ANALYSIS_FAILED: cannot analyze")])
        self.assertEqual(runtime_repo.failed[0][0], "task-1")
        self.assertEqual(runtime_repo.failed[0][1], "IMAGE_ANALYSIS_FAILED: cannot analyze")


if __name__ == "__main__":
    unittest.main()
