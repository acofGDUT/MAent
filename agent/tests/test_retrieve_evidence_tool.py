import json
import unittest
from dataclasses import dataclass

from simpleclaw.llm.chunks import TextChunk
from simpleclaw.runtime.items import RuntimeMessageItem

from Mojing.tools.retrieve_evidence import RetrieveEvidenceTool


@dataclass
class MemoryItem:
    key: str
    content: str
    description: str = ""


class FakeLLM:
    async def stream_with_retry(self, *_, **__):
        if False:
            yield None


class SelectingLLM:
    def __init__(self, output: str = "[1]") -> None:
        self.output = output
        self.prompts: list[str] = []

    async def stream_with_retry(self, messages, *_, **__):
        assert isinstance(messages[0], RuntimeMessageItem)
        self.prompts.append(messages[0].content)
        yield TextChunk(self.output)


class FakeMemory:
    async def retrieve(self, top_k: int = 20):
        del top_k
        return [
            MemoryItem(
                key="sunscreen",
                description="用户之前询问过防晒推荐",
                content="用户偏好清爽、不搓泥、适合日常通勤的防晒。",
            )
        ]


class FakeImageRepo:
    def __init__(self) -> None:
        self.calls = 0
        self.analysis_calls = 0

    async def get_latest_succeeded_record_excluding(self, tenant_key: str, *, exclude_refs=None):
        del tenant_key
        self.calls += 1
        record = {
            "job_id": "job_1",
            "image_id": "img_1",
            "image_ref": "https://example.com/history.png",
            "status": "succeeded",
            "created_at": "2026-05-01 10:00:00",
        }
        if record["image_ref"] in set(exclude_refs or []):
            return None
        return record

    async def get_latest_analysis_record_excluding(self, tenant_key: str, *, exclude_refs=None):
        del tenant_key
        self.analysis_calls += 1
        record = {
            "job_id": "job_recent",
            "image_id": "img_recent",
            "image_ref": "https://example.com/recent-selfie.png",
            "status": "wait_external",
            "created_at": "2026-05-02 10:00:00",
        }
        if record["image_ref"] in set(exclude_refs or []):
            return None
        return record


class RetrieveEvidenceToolTest(unittest.IsolatedAsyncioTestCase):
    async def test_text_memory_route_uses_memory_retrieval(self):
        tool = RetrieveEvidenceTool(
            llm=FakeLLM(),  # type: ignore[arg-type]
            memory=FakeMemory(),  # type: ignore[arg-type]
            image_repo=FakeImageRepo(),  # type: ignore[arg-type]
        )
        tool.set_context(
            tenant_key="tenant_a",
            session_key="main:tenant_a",
            query="你之前推荐我的防晒是哪种来着？",
        )

        result = await tool.execute()
        payload = json.loads(result.content)

        self.assertEqual(payload["route"], "text_memory")
        self.assertEqual(payload["evidence_type"], "memory")
        self.assertIn("召回理由", payload["content"])
        self.assertIn("防晒", payload["content"])

    async def test_text_memory_selector_prompt_includes_content_preview(self):
        llm = SelectingLLM()
        tool = RetrieveEvidenceTool(
            llm=llm,  # type: ignore[arg-type]
            memory=FakeMemory(),  # type: ignore[arg-type]
            image_repo=FakeImageRepo(),  # type: ignore[arg-type]
        )
        tool.set_context(
            tenant_key="tenant_a",
            session_key="main:tenant_a",
            query="你之前推荐我的防晒是哪种来着？",
        )

        result = await tool.execute()
        payload = json.loads(result.content)

        self.assertIn("content_preview:", llm.prompts[0])
        self.assertIn("适合日常通勤", llm.prompts[0])
        self.assertIn("召回理由", payload["content"])

    async def test_historical_image_route_returns_image_fetched_payload_with_media(self):
        image_repo = FakeImageRepo()
        tool = RetrieveEvidenceTool(
            llm=FakeLLM(),  # type: ignore[arg-type]
            memory=FakeMemory(),  # type: ignore[arg-type]
            image_repo=image_repo,  # type: ignore[arg-type]
        )
        tool.set_context(
            tenant_key="tenant_a",
            session_key="main:tenant_a",
            query="你再看一下我之前那张照片，脸颊痘印明显吗？",
        )

        result = await tool.execute()
        payload = json.loads(result.content)

        self.assertEqual(payload["action"], "image_fetched")
        self.assertEqual(payload["route"], "historical_image")
        self.assertEqual(payload["evidence_type"], "image")
        self.assertEqual(payload["image_url"], "https://example.com/history.png")
        self.assertEqual(len(result.media), 1)
        self.assertEqual(result.media[0].type, "image")
        self.assertEqual(result.media[0].url, "https://example.com/history.png")
        self.assertEqual(result.media[0].media_id, "img_1")
        self.assertEqual(result.media[0].source, "retrieve_evidence.historical_image")
        self.assertEqual(image_repo.calls, 1)

    async def test_explicit_historical_image_route_supports_subagent_prompt(self):
        tool = RetrieveEvidenceTool(
            llm=FakeLLM(),  # type: ignore[arg-type]
            memory=FakeMemory(),  # type: ignore[arg-type]
            image_repo=FakeImageRepo(),  # type: ignore[arg-type]
        )
        tool.set_context(
            tenant_key="tenant_a",
            session_key="skin_diary:tenant_a",
            query="我重拍好了，你再复核一下",
            media=["https://example.com/current.png"],
        )

        result = await tool.execute(route="historical_image")
        payload = json.loads(result.content)

        self.assertEqual(payload["route"], "historical_image")
        self.assertEqual(payload["reason"], "tool_argument")
        self.assertEqual(payload["image_url"], "https://example.com/history.png")
        self.assertEqual(result.media[0].url, "https://example.com/history.png")

    async def test_recent_analysis_image_route_returns_active_image_payload_with_media(self):
        image_repo = FakeImageRepo()
        tool = RetrieveEvidenceTool(
            llm=FakeLLM(),  # type: ignore[arg-type]
            memory=FakeMemory(),  # type: ignore[arg-type]
            image_repo=image_repo,  # type: ignore[arg-type]
        )
        tool.set_context(
            tenant_key="tenant_a",
            session_key="main:tenant_a",
            query="我刚刚上传的那张自拍怎么样呀，是否清晰呀？",
        )

        result = await tool.execute()
        payload = json.loads(result.content)

        self.assertEqual(payload["action"], "image_fetched")
        self.assertEqual(payload["route"], "recent_analysis_image")
        self.assertEqual(payload["evidence_type"], "image")
        self.assertEqual(payload["image_url"], "https://example.com/recent-selfie.png")
        self.assertEqual(payload["analysis_status"], "wait_external")
        self.assertFalse(payload["analysis_result_ready"])
        self.assertEqual(len(result.media), 1)
        self.assertEqual(result.media[0].type, "image")
        self.assertEqual(result.media[0].url, "https://example.com/recent-selfie.png")
        self.assertEqual(result.media[0].media_id, "img_recent")
        self.assertEqual(result.media[0].source, "retrieve_evidence.recent_analysis_image")
        self.assertEqual(image_repo.analysis_calls, 1)
        self.assertEqual(image_repo.calls, 0)

    async def test_explicit_recent_analysis_image_route_is_supported(self):
        tool = RetrieveEvidenceTool(
            llm=FakeLLM(),  # type: ignore[arg-type]
            memory=FakeMemory(),  # type: ignore[arg-type]
            image_repo=FakeImageRepo(),  # type: ignore[arg-type]
        )
        tool.set_context(
            tenant_key="tenant_a",
            session_key="main:tenant_a",
            query="看看这张图",
        )

        result = await tool.execute(route="recent_analysis_image")
        payload = json.loads(result.content)

        self.assertEqual(payload["route"], "recent_analysis_image")
        self.assertEqual(payload["reason"], "tool_argument")
        self.assertEqual(payload["image_url"], "https://example.com/recent-selfie.png")
        self.assertEqual(result.media[0].url, "https://example.com/recent-selfie.png")


if __name__ == "__main__":
    unittest.main()
