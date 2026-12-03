import unittest
import sys
import types

sys.modules.setdefault("yaml", types.SimpleNamespace(
    safe_load=lambda *_args, **_kwargs: {},
    safe_dump=lambda *_args, **_kwargs: "",
))
sys.modules.setdefault("loguru", types.SimpleNamespace(logger=types.SimpleNamespace(
    info=lambda *_, **__: None,
    debug=lambda *_, **__: None,
    warning=lambda *_, **__: None,
    error=lambda *_, **__: None,
)))
sys.modules.setdefault("httpx", types.SimpleNamespace(AsyncClient=object))

from simpleclaw.context import ContextBuilder
from simpleclaw.core.messages import UserMessage
from simpleclaw.workitem import (
    ChecklistItem,
    InMemoryWorkItemStore,
    WorkItemAttentionProvider,
    WorkItemRecord,
)


class WorkItemAttentionProviderTests(unittest.IsolatedAsyncioTestCase):
    async def test_checklist_is_rendered_and_reemitted_on_status_change(self):
        store = InMemoryWorkItemStore()
        work_item = await store.create_work_item(
            WorkItemRecord(
                title="复杂调研任务",
                goal="完成三步调研并输出结论",
                tenant_key="tenant_a",
                session_key="main:tenant_a",
            )
        )
        await store.update_checklist(
            work_item.work_item_id,
            [
                ChecklistItem(
                    item_id="check_collect",
                    text="收集资料",
                    status="pending",
                ),
                ChecklistItem(
                    item_id="check_compare",
                    text="横向比较",
                    status="pending",
                ),
            ],
        )

        builder = ContextBuilder(
            ["stable"],
            attention_providers=[WorkItemAttentionProvider(store)],
            tenant_key="tenant_a",
            cache_session_key="main:tenant_a",
        )

        first = await builder.build_chat_projection([UserMessage("开始")])
        second = await builder.build_chat_projection([UserMessage("继续")])
        await store.update_checklist(
            work_item.work_item_id,
            [
                ChecklistItem(
                    item_id="check_collect",
                    text="收集资料",
                    status="in_progress",
                ),
                ChecklistItem(
                    item_id="check_compare",
                    text="横向比较",
                    status="pending",
                ),
            ],
        )
        third = await builder.build_chat_projection([UserMessage("继续")])

        first_content = "\n".join(str(message.get("content", "")) for message in first)
        second_content = "\n".join(str(message.get("content", "")) for message in second)
        third_content = "\n".join(str(message.get("content", "")) for message in third)

        self.assertIn("当前 WorkItem / Checklist 状态", first_content)
        self.assertIn("[pending] 收集资料 (check_collect)", first_content)
        self.assertNotIn("当前 WorkItem / Checklist 状态", second_content)
        self.assertIn("[in_progress] 收集资料 (check_collect)", third_content)


if __name__ == "__main__":
    unittest.main()
