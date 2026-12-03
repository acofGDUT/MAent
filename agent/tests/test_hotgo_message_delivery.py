from __future__ import annotations

import asyncio
import unittest

import httpx

from Mojing.delivery.activation_delivery import ActivationDeliveryService
from Mojing.delivery.hotgo.client import HotGoAgentMessageClient
from Mojing.delivery.models import ProjectionRequest, ProjectionResult


class HotGoClientTest(unittest.IsolatedAsyncioTestCase):
    async def test_sends_bearer_contract_and_parses_idempotent_response(self) -> None:
        captured: dict = {}

        async def handler(request: httpx.Request) -> httpx.Response:
            captured["authorization"] = request.headers.get("Authorization")
            captured["payload"] = __import__("json").loads(request.content)
            return httpx.Response(200, json={
                "code": "OK",
                "data": {
                    "session_id": "frontend-session",
                    "message_id": "frontend-message",
                    "message_seq": 18,
                    "created": False,
                },
            })

        client = HotGoAgentMessageClient(
            base_url="https://hotgo.example",
            token="secret-token",
            transport=httpx.MockTransport(handler),
        )
        result = await client.send(ProjectionRequest(
            user_id="frontend-user",
            session_id="frontend-session",
            content="肌肤日记已经生成。",
            idempotency_key="skin_diary_completed:task-1",
            source_id="task-1",
            trace_id="trace-1",
        ))

        self.assertEqual(captured["authorization"], "Bearer secret-token")
        self.assertEqual(captured["payload"]["source_type"], "system_activation")
        self.assertEqual(captured["payload"]["source_id"], "task-1")
        self.assertFalse(result.created)
        self.assertEqual(result.message_seq, 18)


class _SessionRepo:
    def __init__(self, target: dict[str, str] | None = None) -> None:
        self.target = target
        self.registered: list[dict] = []

    async def upsert_hotgo_delivery_target(self, **kwargs) -> None:
        self.registered.append(kwargs)

    async def get_hotgo_delivery_target(self, **kwargs):
        return self.target


class _HotGo:
    def __init__(self, *, failures: int = 0) -> None:
        self.failures = failures
        self.requests: list[ProjectionRequest] = []

    async def send(self, request: ProjectionRequest) -> ProjectionResult:
        self.requests.append(request)
        if len(self.requests) <= self.failures:
            raise RuntimeError("upstream unavailable")
        return ProjectionResult(
            session_id=request.session_id,
            message_id="message-1",
            message_seq=7,
            created=True,
            raw_response={"code": "OK"},
        )


class _BlockingHotGo(_HotGo):
    def __init__(self) -> None:
        super().__init__()
        self.started = asyncio.Event()
        self.release = asyncio.Event()

    async def send(self, request: ProjectionRequest) -> ProjectionResult:
        self.requests.append(request)
        self.started.set()
        await self.release.wait()
        return ProjectionResult(
            session_id=request.session_id,
            message_id="message-1",
            message_seq=7,
            created=True,
            raw_response={"code": "OK"},
        )


class ActivationDeliveryServiceTest(unittest.IsolatedAsyncioTestCase):
    async def test_schedule_runs_projection_in_managed_background_task(self) -> None:
        session_repo = _SessionRepo({
            "external_user_id": "frontend-user",
            "external_session_id": "frontend-session",
        })
        hotgo = _BlockingHotGo()
        service = ActivationDeliveryService(
            session_repo=session_repo,
            hotgo_client=hotgo,
            projection_enabled=True,
        )

        scheduled = service.schedule_activation_reply(
            tenant_key="tenant-1",
            internal_session_key="main:session-1",
            content="已经完成。",
            source_id="task-1",
            trace_id="trace-1",
            dedupe_key="skin-diary:task-1",
        )

        self.assertTrue(scheduled)
        self.assertEqual(service.pending_count, 1)
        await hotgo.started.wait()

        stop_task = asyncio.create_task(service.stop())
        await asyncio.sleep(0)
        self.assertFalse(stop_task.done())

        hotgo.release.set()
        await stop_task
        self.assertEqual(service.pending_count, 0)

    async def test_projects_persisted_message_to_session_target(self) -> None:
        session_repo = _SessionRepo({
            "external_user_id": "frontend-user",
            "external_session_id": "frontend-session",
        })
        hotgo = _HotGo()
        service = ActivationDeliveryService(
            session_repo=session_repo,
            hotgo_client=hotgo,
            projection_enabled=True,
        )

        delivered = await service.project_activation_reply(
            tenant_key="tenant-1",
            internal_session_key="main:session-1",
            content="已经完成。",
            source_id="task-1",
            trace_id="trace-1",
            dedupe_key="skin-diary:task-1",
        )

        self.assertTrue(delivered)
        self.assertEqual(len(hotgo.requests), 1)
        self.assertEqual(hotgo.requests[0].user_id, "frontend-user")
        self.assertEqual(hotgo.requests[0].session_id, "frontend-session")
        self.assertEqual(hotgo.requests[0].idempotency_key, "skin-diary:task-1")

    async def test_retries_direct_call_with_same_idempotency_key(self) -> None:
        session_repo = _SessionRepo({
            "external_user_id": "frontend-user",
            "external_session_id": "frontend-session",
        })
        hotgo = _HotGo(failures=1)
        service = ActivationDeliveryService(
            session_repo=session_repo,
            hotgo_client=hotgo,
            projection_enabled=True,
            max_attempts=2,
        )

        delivered = await service.project_activation_reply(
            tenant_key="tenant-1",
            internal_session_key="main:session-1",
            content="已经完成。",
            source_id="task-1",
            trace_id="trace-1",
            dedupe_key="skin-diary:task-1",
        )

        self.assertTrue(delivered)
        self.assertEqual(len(hotgo.requests), 2)
        self.assertEqual(
            {request.idempotency_key for request in hotgo.requests},
            {"skin-diary:task-1"},
        )


if __name__ == "__main__":
    unittest.main()
