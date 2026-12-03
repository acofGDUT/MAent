"""Unit tests for DeepReport subagent context assembly."""

from __future__ import annotations

import unittest

from simpleclaw.context.providers import ContextBuildContext

from Mojing.context.deep_report import DeepReportHandoffContractAttentionProvider
from Mojing.subagent.deep_report import DeepReportSubagent


class _FakeDocumentRepo:
    def __init__(self, docs: dict[tuple[str, str], str] | None = None) -> None:
        self._docs = docs or {}

    async def get(self, tenant_key: str, doc_name: str) -> str | None:
        return self._docs.get((tenant_key, doc_name))


class _FakeRuntimeTaskRepo:
    def __init__(self, *, latest=None, succeeded=None) -> None:
        self.latest = latest
        self.succeeded = succeeded

    async def find_latest_task_for(self, *, tenant_key: str, task_type: str):
        return self.latest

    async def find_latest_succeeded_task_for(self, *, tenant_key: str, task_type: str):
        return self.succeeded


class _FakeDeepResearchService:
    def __init__(self, content: dict | None = None) -> None:
        self.content = content
        self.calls = []

    async def get_service_content(self, *, task_id: str, user_id: str, session_id: str, message_id: str):
        self.calls.append({
            "task_id": task_id,
            "user_id": user_id,
            "session_id": session_id,
            "message_id": message_id,
        })
        return self.content


def _make_subagent(
    *,
    document_repo: _FakeDocumentRepo | None = None,
    runtime_task_repo=None,
    deep_research_service=None,
) -> DeepReportSubagent:
    sub = DeepReportSubagent.__new__(DeepReportSubagent)
    sub._document_repo = document_repo or _FakeDocumentRepo()  # type: ignore[attr-defined]
    sub._runtime_task_repo = runtime_task_repo  # type: ignore[attr-defined]
    sub._deep_research_service = deep_research_service  # type: ignore[attr-defined]
    return sub


def _join_sections(sections) -> str:
    return "\n".join(section.content for section in sections)


class DeepReportSubagentDynamicSectionsTests(unittest.IsolatedAsyncioTestCase):
    async def test_dynamic_context_only_injects_user_documents(self) -> None:
        sub = _make_subagent(
            document_repo=_FakeDocumentRepo({
                ("tenant-A", "USER.md"): "# 用户画像\n- 混合肌",
                ("tenant-A", "SOUL.md"): "- 不要催促",
            })
        )

        sections = await sub.fetch_dynamic_context_sections("tenant-A")

        joined = _join_sections(sections)
        self.assertIn("混合肌", joined)
        self.assertIn("用户沟通偏好", joined)
        self.assertIn("不要催促", joined)
        self.assertNotIn("当前可用深度分析报告", joined)

    async def test_dynamic_context_injects_latest_deep_report_result(self) -> None:
        task = {
            "task_id": "deep-task-1",
            "status": "succeeded",
            "tenant_key": "tenant-A",
            "session_key": "deep_report:tenant-A",
            "payload": {
                "session_id": "main:tenant-A",
                "message_id": "message-1",
            },
        }
        service = _FakeDeepResearchService({
            "content": {
                "id": "content-1",
                "content_type": "deep_report",
                "title": "深度分析报告",
                "summary": "屏障稳定性较好，重点关注泛红和作息。",
                "content_date": "2026-07-04",
                "version": 1,
            },
            "data": {
                "content_markdown": "## 核心结论\n\n继续温和清洁，减少熬夜。"
            },
        })
        sub = _make_subagent(
            document_repo=_FakeDocumentRepo({("tenant-A", "USER.md"): "# 用户画像"}),
            runtime_task_repo=_FakeRuntimeTaskRepo(latest=task),
            deep_research_service=service,
        )

        sections = await sub.fetch_dynamic_context_sections("tenant-A")

        joined = _join_sections(sections)
        self.assertIn("当前可用深度分析报告", joined)
        self.assertIn("屏障稳定性较好", joined)
        self.assertIn("核心结论", joined)
        self.assertEqual(service.calls[0]["task_id"], "deep-task-1")
        self.assertEqual(service.calls[0]["session_id"], "main:tenant-A")

    async def test_handoff_contract_requires_deep_research_tool(self) -> None:
        provider = DeepReportHandoffContractAttentionProvider()
        ctx = ContextBuildContext(
            tenant_key="tenant-A",
            history=[],
            query="",
            metadata={
                "handoff_contract": {
                    "kind": "deep_report",
                    "intent": "generate",
                    "required_tool": "deep_research",
                    "forbid_claiming_completion_without_tool": True,
                }
            },
        )

        packets = await provider.collect_attention(ctx)

        self.assertEqual(len(packets), 1)
        self.assertIn("直接调用 `deep_research`", packets[0].content)
        self.assertIn("不要说报告已经生成", packets[0].content)


if __name__ == "__main__":
    unittest.main()
