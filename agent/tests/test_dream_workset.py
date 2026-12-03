from types import SimpleNamespace

import pytest

from Mojing.subagent.catalog import SubagentDescriptor, dream_conversation_subagents
from Mojing.subagent.dream.workset import DreamBusinessResultResolver, DreamWorksetBuilder
from Mojing.subagent.dream.workset.conversations import DreamConversationLoader
from Mojing.runtime.task_types import MojingTaskType


class _SessionRepo:
    async def load_messages(self, tenant_key: str, session_key: str):
        messages = {
            f"main:{tenant_key}": [
                {"role": "user", "content": "最近熬夜复习"},
                {"role": "tool", "content": '{"runtime_task_id":"task_image"}'},
            ],
            f"skin_diary:{tenant_key}": [
                {"role": "assistant", "content": "生成日记", "runtime_task_id": "task_diary"},
            ],
            f"deep_report:{tenant_key}": [
                {"role": "assistant", "content": "生成报告", "runtime_task_id": "task_report"},
            ],
        }
        return messages.get(session_key, []), 0


class _DocumentRepo:
    async def get(self, tenant_key: str, doc_name: str):
        return f"# {doc_name}"

    async def get_metadata(self, tenant_key: str, doc_name: str):
        return {"doc_name": doc_name}


class _RuntimeRepo:
    def __init__(self, tasks):
        self.tasks = {task.task_id: task for task in tasks}

    async def get(self, task_id: str):
        return self.tasks.get(task_id)


def _task(task_id: str, task_type: str, *, status: str = "succeeded", ref: str = "1"):
    return SimpleNamespace(
        task_id=task_id,
        task_type=task_type,
        status=status,
        tenant_key="tenant-1",
        session_key="main:tenant-1",
        trace_id=f"trace-{task_id}",
        business_ref_type="service_content",
        business_ref_id=ref,
        summary="done",
        input_json={
            "origin_session_key": "main:tenant-1",
            "session_id": "main:tenant-1",
            "message_id": f"message-{task_id}",
        },
        output_json={"raw": task_id},
    )


@pytest.mark.asyncio
async def test_workset_loads_main_and_both_subagent_conversations():
    tasks = [
        _task("task_image", MojingTaskType.IMAGE_ANALYSIS),
        _task("task_diary", MojingTaskType.SKIN_DIARY_GENERATION),
        _task("task_report", MojingTaskType.DEEP_RESEARCH, status="wait_external"),
    ]
    builder = DreamWorksetBuilder(
        db=object(),
        session_repo=_SessionRepo(),
        document_repo=_DocumentRepo(),
        runtime_task_repo=_RuntimeRepo(tasks),
    )
    ledger = SimpleNamespace(
        ledger_id="ledger-1",
        session_key="main:tenant-1",
        message_seq_start=0,
        message_seq_end=1,
        source_chunk=[],
        memory_actions=[],
        business_snapshot={},
        metadata={},
    )

    workset = await builder.build(tenant_key="tenant-1", ledgers=[ledger])

    assert {item.conversation_type for item in workset.conversations} == {
        "main",
        "skin_diary_subagent",
        "deep_report_subagent",
    }
    assert {item.task_id for item in workset.business_tasks} == {"task_image", "task_diary", "task_report"}
    assert workset.unresolved_task_ids == ["task_report"]
    assert workset.assets.user_md == "# USER.md"
    assert workset.assets.soul_md == "# SOUL.md"


def test_dream_conversation_catalog_excludes_background_subagents():
    descriptors = dream_conversation_subagents()

    assert {item.name for item in descriptors} == {"skin_diary", "deep_report"}
    assert all(item.mode == "chat" and item.include_in_dream for item in descriptors)


@pytest.mark.asyncio
async def test_conversation_loader_accepts_future_catalog_subagent():
    descriptor = SubagentDescriptor(
        name="future_chat",
        mode="chat",
        session_prefix="future_chat:",
        memory_source="future_chat",
        include_in_dream=True,
    )

    class _FutureSessionRepo:
        async def load_messages(self, tenant_key: str, session_key: str):
            if session_key == f"future_chat:{tenant_key}":
                return [{"role": "user", "content": "future context"}], 0
            return [], 0

    loader = DreamConversationLoader(_FutureSessionRepo(), subagents=[descriptor])
    conversations = await loader.load(tenant_key="tenant-1", ledgers=[])

    assert len(conversations) == 1
    assert conversations[0].conversation_type == "future_chat_subagent"


class _SkinService:
    async def get_service_contents_for_task(self, task, *, tenant_key: str):
        return {"kind": "image", "task_id": task.task_id, "tenant_key": tenant_key}


class _DiaryService:
    async def get_latest_result_for_task(self, task, *, tenant_key: str):
        return {"kind": "diary", "task_id": task.task_id, "tenant_key": tenant_key}


class _CabinetService:
    async def get(self, *, product_id: int, user_id: str):
        return {"kind": "cabinet", "product_id": product_id, "tenant_key": user_id}


class _DeepService:
    async def get_service_content(self, **query):
        return {"kind": "deep_report", **query}


@pytest.mark.asyncio
@pytest.mark.parametrize(
    ("task", "expected_kind"),
    [
        (_task("image", MojingTaskType.IMAGE_ANALYSIS), "image"),
        (_task("diary", MojingTaskType.SKIN_DIARY_GENERATION), "diary"),
        (_task("cabinet", MojingTaskType.CABINET_PRODUCT_RESEARCH, ref="42"), "cabinet"),
        (_task("report", MojingTaskType.DEEP_RESEARCH), "deep_report"),
    ],
)
async def test_business_result_resolver_routes_to_existing_services(task, expected_kind):
    resolver = DreamBusinessResultResolver(
        runtime_task_repo=_RuntimeRepo([task]),
        skin_profile_service=_SkinService(),
        skin_diary_service=_DiaryService(),
        skincare_cabinet_service=_CabinetService(),
        deep_research_service=_DeepService(),
    )

    result = await resolver.resolve(task_id=task.task_id, tenant_key="tenant-1")

    assert result["ok"] is True
    assert result["result"]["kind"] == expected_kind
