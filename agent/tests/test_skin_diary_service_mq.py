from __future__ import annotations

import unittest

import pytest

from simpleclaw.runtime.task_protocol import TaskEnvelope

from Mojing.runtime.kafka.skin_diary_contract import build_skin_diary_requested_envelope

worker_module = pytest.importorskip("MojingSkinDiary.app.worker")
quality_module = pytest.importorskip("MojingSkinDiary.evals.quality_validator")
generator_module = pytest.importorskip("MojingSkinDiary.llm.generator")
contract_module = pytest.importorskip("MojingSkinDiary.mq.contract")
repository_module = pytest.importorskip("MojingSkinDiary.storage.repository")

SkinDiaryWorker = worker_module.SkinDiaryWorker
validate_skin_diary_result = quality_module.validate_skin_diary_result
SkinDiaryContentGenerator = generator_module.SkinDiaryContentGenerator
build_skin_diary_completed_envelope = contract_module.build_skin_diary_completed_envelope
build_skin_diary_failed_envelope = contract_module.build_skin_diary_failed_envelope
validate_skin_diary_requested_envelope = contract_module.validate_skin_diary_requested_envelope
PersistedSkinDiaryResult = repository_module.PersistedSkinDiaryResult
SkinDiaryPostgresRepository = repository_module.SkinDiaryPostgresRepository


def _task() -> TaskEnvelope:
    return TaskEnvelope(
        task_type="skin_diary_generation",
        payload={
            "tenant_key": "tenant-1",
            "session_id": "main:tenant-1",
            "message_id": "message-1",
            "user_md": "# USER.md\n皮肤偏干，刚完成图片分析。",
            "diary_date": "2026-06-30",
            "diary_slot": "daily",
            "query": "生成今日肌肤日记",
            "context": {
                "skin_profile": {"analysis_id": "analysis-1"},
                "image_analysis": {"profile_id": "profile-1"},
            },
        },
        stream="skin_diary_generation",
        tenant_key="tenant-1",
        session_key="main:tenant-1",
        trace_id="trace-1",
        task_id="runtime-task-1",
    )


class SkinDiaryMqContractTest(unittest.TestCase):
    def test_agent_requested_envelope_contains_user_md_and_context(self) -> None:
        envelope = build_skin_diary_requested_envelope(_task(), timestamp="2026-06-30T00:00:00Z")

        self.assertEqual(envelope["event_type"], "skin_diary.requested")
        self.assertEqual(envelope["producer"], "mojing_agent")
        self.assertEqual(envelope["task_id"], "runtime-task-1")
        self.assertEqual(envelope["message_id"], "message-1")
        self.assertEqual(envelope["idempotency_key"], "skin_diary:runtime-task-1:skin_diary.requested")
        self.assertEqual(envelope["payload"]["task_id"], "runtime-task-1")
        self.assertEqual(envelope["payload"]["message_id"], "message-1")
        self.assertIn("USER.md", envelope["payload"]["user_md"])
        self.assertEqual(envelope["payload"]["context"]["skin_profile"]["analysis_id"], "analysis-1")

        payload = validate_skin_diary_requested_envelope(envelope)
        self.assertEqual(payload["user_id"], "tenant-1")
        self.assertEqual(payload["session_id"], "main:tenant-1")
        self.assertEqual(payload["source_session_id"], "main:tenant-1")
        self.assertEqual(payload["source_message_id"], "message-1")
        self.assertEqual(payload["task_type"], "skin_diary")
        self.assertEqual(payload["trace_id"], "trace-1")

    def test_service_builds_completed_and_failed_status_envelopes(self) -> None:
        requested = build_skin_diary_requested_envelope(_task(), timestamp="2026-06-30T00:00:00Z")

        completed = build_skin_diary_completed_envelope(
            requested,
            external_task_id="skin_diary:runtime-task-1",
            result_id=123,
            result_summary="今日肌肤日记已生成",
            result_payload={"summary": "今日肌肤日记已生成"},
            completed_at="2026-06-30T00:01:00Z",
        )
        self.assertEqual(completed["event_type"], "skin_diary.completed")
        self.assertEqual(completed["payload"]["business_ref_type"], "skin_diary_result")
        self.assertEqual(completed["payload"]["business_ref_id"], "123")

        failed = build_skin_diary_failed_envelope(
            requested,
            external_task_id="skin_diary:runtime-task-1",
            error_code="MODEL_FAILED",
            message="model timeout",
            retryable=True,
            failed_at="2026-06-30T00:02:00Z",
        )
        self.assertEqual(failed["event_type"], "skin_diary.failed")
        self.assertTrue(failed["payload"]["retryable"])


class SkinDiaryWorkerTest(unittest.IsolatedAsyncioTestCase):
    async def test_worker_publishes_lifecycle_and_persists_result(self) -> None:
        requested = build_skin_diary_requested_envelope(_task(), timestamp="2026-06-30T00:00:00Z")
        publisher = _Publisher()
        repository = _Repository()

        async def generator(payload, progress):
            await progress("model", 70, "model completed")
            return {
                "state": "completed",
                "summary": "今日肌肤日记已生成",
                "diary_date": "2026-06-30",
                "card": {"title": "今日肌肤日记"},
            }

        worker = SkinDiaryWorker(generator=generator, repository=repository, publisher=publisher)

        result = await worker.handle_requested_envelope(requested)

        self.assertEqual(result["status"], "completed")
        self.assertEqual(result["result_id"], "77")
        self.assertEqual(repository.created_payloads[0]["task_id"], "runtime-task-1")
        self.assertEqual([call["tag"] for call in publisher.calls], ["accepted", "progress", "progress", "completed"])
        self.assertEqual(publisher.calls[-1]["envelope"]["payload"]["business_ref_id"], "77")


class SkinDiaryRepositoryTest(unittest.IsolatedAsyncioTestCase):
    async def test_repository_persists_job_output_and_result(self) -> None:
        conn = _Connection()
        repository = SkinDiaryPostgresRepository(_Pool(conn))

        await repository.ensure_schema()
        requested_payload = validate_skin_diary_requested_envelope(build_skin_diary_requested_envelope(_task()))
        await repository.mark_job_running(requested_payload=requested_payload)
        result = await repository.create_result(
            requested_payload=requested_payload,
            result_payload={
                "state": "completed",
                "summary": "已生成",
                "diary_date": "2026-06-30",
                "chips": [{"label": "黑头"}],
                "morning_steps": [{"order": 1, "title": "温和洁面"}],
                "evening_steps": [],
                "tool_knowledge": {"memory_patch": "记录今日护理重点"},
            },
            raw_output={"raw": True},
        )

        self.assertIn("CREATE TABLE IF NOT EXISTS service_tasks", conn.schema_sql)
        self.assertIn("CREATE TABLE IF NOT EXISTS service_contents", conn.schema_sql)
        self.assertIn("CREATE TABLE IF NOT EXISTS skin_diary_render_views", conn.schema_sql)
        self.assertEqual(result.result_id, "88")
        self.assertEqual(result.output_id, "77")
        self.assertEqual(result.job_id, "skin_diary:runtime-task-1")
        self.assertEqual(result.service_task_id, "skin_diary:runtime-task-1")
        self.assertEqual(result.content_id, "77")
        self.assertEqual(result.render_view_id, "88")
        self.assertEqual(conn.job_statuses, ["running", "succeeded"])
        self.assertEqual(conn.output_args[0], "skin_diary:runtime-task-1")
        self.assertEqual(conn.output_args[2], "skin_diary")
        self.assertIn('"memory_patch":"记录今日护理重点"', conn.output_args[9])
        self.assertEqual(conn.result_args[4], "completed")
        self.assertEqual(conn.result_args[6], '[{"label":"黑头"}]')


class SkinDiaryGeneratorTest(unittest.IsolatedAsyncioTestCase):
    async def test_generator_uses_user_md_payload_and_parses_json(self) -> None:
        requested = validate_skin_diary_requested_envelope(build_skin_diary_requested_envelope(_task()))
        seen_messages = []

        async def chat(messages):
            seen_messages.extend(messages)
            return '```json\n{"summary":"已生成","card":{"title":"今日肌肤日记"}}\n```'

        generator = SkinDiaryContentGenerator(chat=chat)
        result = await generator(requested)

        self.assertEqual(result["summary"], "已生成")
        self.assertIn("# USER.md", seen_messages[1]["content"])


class SkinDiaryQualityValidatorTest(unittest.TestCase):
    def test_accepts_valid_result_and_rejects_forbidden_terms(self) -> None:
        valid = {
            "state": "new_mild",
            "summary": "今日发现T区出油泛光明显，鼻翼两侧轻微泛红",
            "chips": [{
                "label": "T区出油",
                "isNew": True,
                "severity": "轻度",
                "analysis": "T区泛光多和油脂分泌偏活跃有关。",
                "suggestion": "早晚清洁时轻轻带过T区，白天注意清爽防护。",
            }],
            "morning_steps": [
                {"order": 1, "title": "温和清洁", "usage": "用温水湿脸，T区轻轻打圈30秒后冲净", "effect": "减少油脂堆积"},
                {"order": 2, "title": "轻薄保湿", "usage": "按压在脸颊和鼻翼，别来回搓", "effect": "帮助维持稳定"},
            ],
            "evening_steps": [
                {"order": 1, "title": "认真清洁", "usage": "鼻翼两侧轻轻带过，避免用力摩擦", "effect": "带走白天油脂"},
                {"order": 2, "title": "局部舒缓", "usage": "在鼻翼泛红处薄薄按压一层", "effect": "帮助局部稳定"},
            ],
        }
        self.assertTrue(validate_skin_diary_result(valid).ok)

        invalid = dict(valid)
        invalid["summary"] = "今日发现T区出油严重"
        report = validate_skin_diary_result(invalid)
        self.assertFalse(report.ok)
        self.assertTrue(any("forbidden term" in error for error in report.errors))


class _Publisher:
    def __init__(self) -> None:
        self.calls: list[dict] = []

    def publish(self, envelope, *, topic, tag, key):
        self.calls.append({"envelope": envelope, "topic": topic, "tag": tag, "key": key})
        return {"broker_message_id": f"mq-{tag}"}


class _Repository:
    def __init__(self) -> None:
        self.created_payloads: list[dict] = []

    async def create_result(self, *, requested_payload, result_payload, raw_output=None):
        self.created_payloads.append(requested_payload)
        return PersistedSkinDiaryResult(
            render_view_id="77",
            content_id="66",
            service_task_id=f"skin_diary:{requested_payload['task_id']}",
            task_id=requested_payload["task_id"],
            user_id=requested_payload["user_id"],
            source_session_id=requested_payload["session_id"],
            state=result_payload["state"],
            summary=result_payload["summary"],
        )


class _Pool:
    def __init__(self, conn) -> None:
        self.conn = conn

    def acquire(self):
        return _Acquire(self.conn)


class _Acquire:
    def __init__(self, conn) -> None:
        self.conn = conn

    async def __aenter__(self):
        return self.conn

    async def __aexit__(self, exc_type, exc, tb):
        return False


class _Connection:
    def __init__(self) -> None:
        self.schema_sql = ""
        self.job_statuses: list[str] = []
        self.output_args = ()
        self.result_args = ()

    async def execute(self, sql):
        self.schema_sql = sql.strip()

    async def fetchval(self, sql, *args):
        if "service_tasks" in sql:
            self.job_statuses.append(args[7])
            return args[0]
        if "service_contents" in sql:
            self.output_args = args
            return 77
        raise AssertionError(sql)

    async def fetchrow(self, sql, *args):
        self.result_args = args
        return {
            "id": 88,
            "service_content_id": args[0],
            "service_task_id": args[1],
            "user_id": args[2],
            "state": args[4],
            "summary": args[5],
        }


if __name__ == "__main__":
    unittest.main()
