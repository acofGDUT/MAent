import unittest

from Mojing.runtime.kafka.skin_analysis_contract import (
    SkinAnalysisStatusConsumer,
    apply_skin_analysis_status_to_runtime_task,
    build_runtime_task_progress_update,
    normalize_skin_analysis_status_payload,
)


class _RuntimeTaskRepo:
    def __init__(self) -> None:
        self.progress_calls: list[tuple[str, dict]] = []
        self.wait_external_calls: list[tuple[str, dict]] = []
        self.succeeded_calls: list[tuple[str, dict]] = []
        self.failed_calls: list[tuple[str, tuple, dict]] = []
        self.cancelled_calls: list[tuple[str, dict]] = []
        self.rows: dict[str, dict] = {}

    async def mark_progress(self, task: str, **kwargs):
        self.progress_calls.append((task, kwargs))
        return {"task_id": task, "output_json": kwargs.get("output_patch")}

    async def mark_wait_external(self, task: str, **kwargs):
        self.wait_external_calls.append((task, kwargs))
        self.rows[task] = {"task_id": task, "status": "wait_external", "output_json": kwargs.get("output_patch")}
        return self.rows[task]

    async def mark_succeeded(self, task: str, **kwargs):
        self.succeeded_calls.append((task, kwargs))
        self.rows[task] = {"task_id": task, "status": "succeeded", "output_json": kwargs.get("output_json")}
        return self.rows[task]

    async def mark_failed(self, task: str, *args, **kwargs):
        self.failed_calls.append((task, args, kwargs))
        self.rows[task] = {"task_id": task, "status": "failed", "output_json": kwargs.get("output_patch")}
        return self.rows[task]

    async def mark_cancelled(self, task: str, **kwargs):
        self.cancelled_calls.append((task, kwargs))
        self.rows[task] = {"task_id": task, "status": "cancelled", "output_json": kwargs.get("output_patch")}
        return self.rows[task]

    async def get(self, task: str):
        return self.rows.get(task)


def _status_envelope(status: str, payload: dict) -> dict:
    return {
        "schema_version": "1.0",
        "msg_id": f"mq-{status}-1",
        "task_id": "runtime-task-1",
        "message_id": "message-1",
        "idempotency_key": f"skin_analysis:runtime-task-1:skin_analysis.{status}",
        "trace_id": "trace-1",
        "timestamp": "2026-06-29T00:00:00Z",
        "producer": "skinprocessor",
        "event_type": f"skin_analysis.{status}",
        "user_id": "339",
        "session_id": "main:session_339",
        "payload": {"status": status, **payload},
    }


class SkinAnalysisMqContractTest(unittest.TestCase):
    def test_agent_progress_normalization_preserves_unknown_extra(self) -> None:
        normalized = normalize_skin_analysis_status_payload(
            {
                "task_id": "runtime-task-1",
                "external_task_id": "skinprocessor-task-1",
                "message_id": "message-1",
                "status": "progress",
                "stage": "image_analysis",
                "progress_percent": 35,
                "message": "image quality checked",
                "sequence": 3,
                "updated_at": "2026-06-29T00:01:00Z",
                "extra": {
                    "current_step": "face_region_quality_check",
                    "unknown_future_field": {"kept": True},
                },
            }
        )

        self.assertEqual(normalized["status"], "progress")
        self.assertEqual(normalized["stage"], "image_analysis")
        self.assertEqual(normalized["progress_percent"], 35)
        self.assertEqual(normalized["extra"]["unknown_future_field"], {"kept": True})

    def test_agent_lifecycle_normalization_preserves_unknown_extra(self) -> None:
        payloads = [
            {"task_id": "task-1", "status": "accepted", "accepted_at": "2026-06-29T00:00:01Z"},
            {
                "task_id": "task-1",
                "status": "progress",
                "stage": "image_analysis",
                "progress_percent": 35,
                "message": "running",
                "updated_at": "2026-06-29T00:01:00Z",
            },
            {"task_id": "task-1", "status": "completed", "completed_at": "2026-06-29T00:03:00Z"},
            {
                "task_id": "task-1",
                "status": "failed",
                "error_code": "IMAGE_FETCH_FAILED",
                "failure_stage": "resource_fetch",
                "retryable": True,
                "failed_at": "2026-06-29T00:03:00Z",
            },
            {"task_id": "task-1", "status": "cancelled", "cancelled_at": "2026-06-29T00:02:00Z"},
        ]

        for payload in payloads:
            with self.subTest(status=payload["status"]):
                payload["extra"] = {"unknown_future_field": {"kept": True}}
                normalized = normalize_skin_analysis_status_payload(payload)
                self.assertEqual(normalized["extra"], {"unknown_future_field": {"kept": True}})

    def test_agent_builds_runtime_task_progress_update_with_extra(self) -> None:
        update = build_runtime_task_progress_update(
            {
                "task_id": "runtime-task-1",
                "external_task_id": "skinprocessor-task-1",
                "message_id": "message-1",
                "status": "progress",
                "stage": "image_analysis",
                "progress_percent": 35,
                "message": "image quality checked",
                "sequence": 3,
                "updated_at": "2026-06-29T00:01:00Z",
                "extra": {
                    "current_step": "face_region_quality_check",
                    "unknown_future_field": {"kept": True},
                },
            }
        )

        self.assertEqual(update["task"], "runtime-task-1")
        self.assertEqual(update["kwargs"]["stage_code"], "image_analysis")
        self.assertEqual(update["kwargs"]["progress_percent"], 35)
        self.assertEqual(update["kwargs"]["current_title"], "image quality checked")
        self.assertEqual(
            update["kwargs"]["output_patch"]["skinAnalysis"]["extra"]["unknown_future_field"],
            {"kept": True},
        )


class SkinAnalysisRuntimeTaskApplyTest(unittest.IsolatedAsyncioTestCase):
    async def test_progress_payload_is_written_to_runtime_task_output_patch(self) -> None:
        repo = _RuntimeTaskRepo()

        result = await apply_skin_analysis_status_to_runtime_task(
            repo,
            {
                "task_id": "runtime-task-1",
                "external_task_id": "skinprocessor-task-1",
                "message_id": "message-1",
                "status": "progress",
                "stage": "image_analysis",
                "progress_percent": 35,
                "message": "image quality checked",
                "sequence": 3,
                "updated_at": "2026-06-29T00:01:00Z",
                "extra": {"unknown_future_field": {"kept": True}},
            },
        )

        self.assertEqual(result["task_id"], "runtime-task-1")
        self.assertEqual(repo.progress_calls[0][0], "runtime-task-1")
        self.assertEqual(
            repo.progress_calls[0][1]["output_patch"]["skinAnalysis"]["extra"],
            {"unknown_future_field": {"kept": True}},
        )


class SkinAnalysisStatusConsumerTest(unittest.IsolatedAsyncioTestCase):
    async def test_requested_event_is_ignored_when_agent_consumes_shared_topic(self) -> None:
        repo = _RuntimeTaskRepo()
        consumer = SkinAnalysisStatusConsumer(repo)

        result = await consumer.handle_envelope(
            _status_envelope(
                "requested",
                {
                    "message_id": "message-1",
                    "image": "https://example.com/face.png",
                    "requested_at": "2026-06-29T00:00:01Z",
                },
            )
        )

        self.assertEqual(result, {"ignored": True, "reason": "request_event", "status": "requested"})
        self.assertEqual(repo.wait_external_calls, [])

    async def test_accepted_event_marks_runtime_task_wait_external_and_preserves_extra(self) -> None:
        repo = _RuntimeTaskRepo()
        consumer = SkinAnalysisStatusConsumer(repo)

        result = await consumer.handle_envelope(
            _status_envelope(
                "accepted",
                {
                    "external_task_id": "skinprocessor:message-1",
                    "message_id": "message-1",
                    "accepted_at": "2026-06-29T00:00:02Z",
                    "extra": {"queue": "skin-analysis"},
                },
            )
        )

        self.assertEqual(result["status"], "wait_external")
        self.assertEqual(repo.wait_external_calls[0][0], "runtime-task-1")
        self.assertEqual(repo.wait_external_calls[0][1]["external_job_id"], "skinprocessor:message-1")
        self.assertEqual(
            repo.wait_external_calls[0][1]["output_patch"]["skinAnalysis"]["extra"],
            {"queue": "skin-analysis"},
        )

    async def test_completed_event_keeps_runtime_task_wait_external_for_profile_sync(self) -> None:
        repo = _RuntimeTaskRepo()
        consumer = SkinAnalysisStatusConsumer(repo)

        result = await consumer.handle_envelope(
            _status_envelope(
                "completed",
                {
                    "external_task_id": "skinprocessor:message-1",
                    "message_id": "message-1",
                    "completed_at": "2026-06-29T00:03:00Z",
                    "business_ref_type": "skin_profile_snapshot",
                    "business_ref_id": "skin_message-1",
                    "result_summary": "肌底稳定",
                    "trace_path": "/tmp/traces/message-1",
                    "extra": {"model_version": "v3.0"},
                },
            )
        )

        self.assertEqual(result["status"], "wait_external")
        self.assertEqual(repo.wait_external_calls[0][0], "runtime-task-1")
        self.assertEqual(repo.wait_external_calls[0][1]["external_job_id"], "skinprocessor:message-1")
        self.assertEqual(repo.wait_external_calls[0][1]["summary"], "肌底稳定")
        self.assertEqual(
            repo.wait_external_calls[0][1]["output_patch"]["skinAnalysis"]["extra"],
            {"model_version": "v3.0"},
        )

    async def test_failed_and_cancelled_events_mark_runtime_task_terminal_with_extra(self) -> None:
        repo = _RuntimeTaskRepo()
        consumer = SkinAnalysisStatusConsumer(repo)

        failed = await consumer.handle_envelope(
            _status_envelope(
                "failed",
                {
                    "external_task_id": "skinprocessor:message-1",
                    "message_id": "message-1",
                    "failed_at": "2026-06-29T00:03:00Z",
                    "error_code": "IMAGE_DOWNLOAD_FAILED",
                    "message": "cannot fetch image",
                    "retryable": True,
                    "failure_stage": "resource_fetch",
                    "trace_path": "/tmp/traces/message-1",
                    "extra": {"upstream_status": 404},
                },
            )
        )
        cancelled = await consumer.handle_envelope(
            _status_envelope(
                "cancelled",
                {
                    "task_id": "runtime-task-2",
                    "external_task_id": "skinprocessor:message-2",
                    "message_id": "message-2",
                    "cancelled_at": "2026-06-29T00:04:00Z",
                    "cancel_reason": "user_cancelled",
                    "extra": {"source": "user"},
                },
            )
        )

        self.assertEqual(failed["status"], "failed")
        self.assertEqual(repo.failed_calls[0][0], "runtime-task-1")
        self.assertEqual(repo.failed_calls[0][1][0], "IMAGE_DOWNLOAD_FAILED: cannot fetch image")
        self.assertEqual(
            repo.failed_calls[0][2]["output_patch"]["skinAnalysis"]["extra"],
            {"upstream_status": 404},
        )
        self.assertEqual(cancelled["status"], "cancelled")
        self.assertEqual(repo.cancelled_calls[0][0], "runtime-task-2")
        self.assertEqual(
            repo.cancelled_calls[0][1]["output_patch"]["skinAnalysis"]["extra"],
            {"source": "user"},
        )

    async def test_duplicate_and_out_of_order_events_are_idempotent_and_terminal_safe(self) -> None:
        repo = _RuntimeTaskRepo()
        consumer = SkinAnalysisStatusConsumer(repo)
        accepted = _status_envelope(
            "accepted",
            {
                "external_task_id": "skinprocessor:message-1",
                "message_id": "message-1",
                "accepted_at": "2026-06-29T00:00:02Z",
            },
        )

        await consumer.handle_envelope(accepted)
        duplicate = await consumer.handle_envelope(accepted)

        self.assertEqual(duplicate["reason"], "duplicate")
        self.assertEqual(len(repo.wait_external_calls), 1)

        completed = _status_envelope(
            "completed",
            {
                "external_task_id": "skinprocessor:message-1",
                "message_id": "message-1",
                "completed_at": "2026-06-29T00:03:00Z",
                "business_ref_type": "skin_profile_snapshot",
                "business_ref_id": "skin_message-1",
                "result_summary": "肌底稳定",
                "trace_path": "/tmp/traces/message-1",
            },
        )
        stale_progress = _status_envelope(
            "progress",
            {
                "external_task_id": "skinprocessor:message-1",
                "message_id": "message-1",
                "stage": "model_inference",
                "progress_percent": 40,
                "message": "旧进度",
                "updated_at": "2026-06-29T00:01:00Z",
            },
        )
        stale_progress["msg_id"] = "mq-progress-stale"
        stale_progress["idempotency_key"] = "skin_analysis:runtime-task-1:skin_analysis.progress:model_inference"

        await consumer.handle_envelope(completed)
        ignored = await consumer.handle_envelope(stale_progress)

        self.assertEqual(ignored["reason"], "skin_analysis_completed")
        self.assertEqual(len(repo.progress_calls), 0)

        stale_failed = _status_envelope(
            "failed",
            {
                "external_task_id": "skinprocessor:message-1",
                "message_id": "message-1",
                "failed_at": "2026-06-29T00:04:00Z",
                "error_code": "LATE_FAILURE",
                "message": "late failed event",
            },
        )
        stale_failed["msg_id"] = "mq-failed-stale"
        stale_failed["idempotency_key"] = "skin_analysis:runtime-task-1:skin_analysis.failed:late"
        ignored_failed = await consumer.handle_envelope(stale_failed)

        self.assertEqual(ignored_failed["reason"], "skin_analysis_completed")
        self.assertEqual(len(repo.failed_calls), 0)

    async def test_terminal_task_protection_handles_runtime_task_record_objects(self) -> None:
        repo = _RuntimeTaskRepo()
        repo.rows["runtime-task-1"] = type("RuntimeTaskRecord", (), {"status": "succeeded"})()
        consumer = SkinAnalysisStatusConsumer(repo)

        ignored = await consumer.handle_envelope(
            _status_envelope(
                "progress",
                {
                    "external_task_id": "skinprocessor:message-1",
                    "message_id": "message-1",
                    "stage": "model_inference",
                    "progress_percent": 40,
                    "message": "旧进度",
                    "updated_at": "2026-06-29T00:01:00Z",
                },
            )
        )

        self.assertEqual(ignored["reason"], "terminal_task")
        self.assertEqual(len(repo.progress_calls), 0)

    async def test_progress_before_accepted_does_not_prevent_external_task_id_update(self) -> None:
        repo = _RuntimeTaskRepo()
        consumer = SkinAnalysisStatusConsumer(repo)

        await consumer.handle_envelope(
            _status_envelope(
                "progress",
                {
                    "external_task_id": "skinprocessor:message-1",
                    "message_id": "message-1",
                    "stage": "model_inference",
                    "progress_percent": 40,
                    "message": "图片理解已完成",
                    "updated_at": "2026-06-29T00:01:00Z",
                    "extra": {"finding_count": 8},
                },
            )
        )
        await consumer.handle_envelope(
            _status_envelope(
                "accepted",
                {
                    "external_task_id": "skinprocessor:message-1",
                    "message_id": "message-1",
                    "accepted_at": "2026-06-29T00:00:02Z",
                },
            )
        )

        self.assertEqual(len(repo.progress_calls), 1)
        self.assertEqual(repo.wait_external_calls[0][1]["external_job_id"], "skinprocessor:message-1")


if __name__ == "__main__":
    unittest.main()
