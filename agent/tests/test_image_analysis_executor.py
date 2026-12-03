from __future__ import annotations

import unittest

from simpleclaw.runtime.task_protocol import TaskEnvelope
from Mojing.runtime.executors import make_image_analysis_executor
from Mojing.runtime.kafka.skin_analysis_contract import build_skin_analysis_requested_envelope


class _ImageRepo:
    def __init__(self) -> None:
        self.running: list[str] = []
        self.wait_external: list[tuple[str, str | None, object]] = []
        self.failed: list[tuple[str, str]] = []

    async def mark_running(self, job_id: str) -> None:
        self.running.append(job_id)

    async def mark_wait_external(self, job_id: str, *, external_job_id=None, response=None) -> None:
        self.wait_external.append((job_id, external_job_id, response))

    async def mark_failed(self, job_id: str, *, error: str) -> None:
        self.failed.append((job_id, error))


def _task() -> TaskEnvelope:
    return TaskEnvelope(
        task_type="image_analysis",
        payload={
            "job_id": "job-1",
            "tenant_key": "tenant-1",
            "session_key": "session-1",
            "session_id": "origin-session-1",
            "message_id": "message-1",
            "image_id": "image-1",
            "image": "https://example.com/a.png",
            "query": "帮我看看皮肤",
            "source": "current_turn",
        },
        stream="image_analysis",
        tenant_key="tenant-1",
        session_key="session-1",
        trace_id="trace-1",
        task_id="runtime-task-1",
    )


class _MqSubmitter:
    def __init__(self, error: Exception | None = None) -> None:
        self.error = error
        self.tasks: list[TaskEnvelope] = []

    async def submit(self, task: TaskEnvelope):
        if self.error is not None:
            raise self.error
        self.tasks.append(task)
        from simpleclaw.runtime.task_protocol import TaskExecutionResult

        return TaskExecutionResult.wait_external(
            summary="skin_analysis.requested published",
            details={
                "topic": "skin_analysis",
                "external_job_id": "skinprocessor:message-1",
            },
        )


class ImageAnalysisExecutorTest(unittest.IsolatedAsyncioTestCase):
    async def test_requested_envelope_uses_runtime_task_id_as_cross_service_task_id(self) -> None:
        envelope = build_skin_analysis_requested_envelope(_task())

        self.assertEqual(envelope["schema_version"], "1.0")
        self.assertEqual(envelope["producer"], "mojing_agent")
        self.assertEqual(envelope["event_type"], "skin_analysis.requested")
        self.assertEqual(envelope["trace_id"], "trace-1")
        self.assertEqual(envelope["task_id"], "runtime-task-1")
        self.assertEqual(envelope["message_id"], "message-1")
        self.assertEqual(envelope["idempotency_key"], "skin_analysis:runtime-task-1:skin_analysis.requested")
        self.assertEqual(envelope["payload"]["task_id"], "runtime-task-1")
        self.assertEqual(envelope["payload"]["message_id"], "message-1")
        self.assertEqual(envelope["payload"]["user_id"], "tenant-1")
        self.assertEqual(envelope["payload"]["session_id"], "origin-session-1")
        self.assertEqual(envelope["payload"]["image"], "https://example.com/a.png")
        self.assertEqual(envelope["payload"]["image_id"], "image-1")
        self.assertEqual(envelope["payload"]["requested_by"], "mojing_agent")
        self.assertIsInstance(envelope["payload"]["extra"], dict)

    async def test_publishes_requested_through_mq_submitter_when_configured(self) -> None:
        submitter = _MqSubmitter()
        executor = make_image_analysis_executor(
            image_repo=None,
            mq_submitter=submitter,
        )

        result = await executor(_task())

        self.assertEqual(result.status, "wait_external")
        self.assertEqual(result.details["topic"], "skin_analysis")
        self.assertEqual(submitter.tasks[0].task_id, "runtime-task-1")

    async def test_mq_publish_failure_returns_failed_result(self) -> None:
        executor = make_image_analysis_executor(
            image_repo=None,
            mq_submitter=_MqSubmitter(RuntimeError("kafka unavailable")),
        )

        result = await executor(_task())

        self.assertEqual(result.status, "failed")
        self.assertIn("kafka unavailable", result.error)
        self.assertEqual(result.details["error_code"], "MQ_PUBLISH_FAILED")

    async def test_missing_mq_submitter_returns_configuration_failure(self) -> None:
        repo = _ImageRepo()
        executor = make_image_analysis_executor(image_repo=repo)

        result = await executor(_task())

        self.assertEqual(result.status, "failed")
        self.assertEqual(result.details["error_code"], "MQ_SUBMITTER_NOT_CONFIGURED")
        self.assertEqual(repo.running, ["job-1"])
        self.assertEqual(repo.wait_external, [])
        self.assertEqual(repo.failed, [("job-1", "skin_analysis MQ submitter is not configured")])


if __name__ == "__main__":
    unittest.main()
