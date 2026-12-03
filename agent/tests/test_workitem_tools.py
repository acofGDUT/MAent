import unittest
import json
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

from simpleclaw.tools.builtin.work_item import CreateWorkItemTool, UpdateChecklistTool
from simpleclaw.workitem import InMemoryWorkItemStore


class WorkItemToolTests(unittest.IsolatedAsyncioTestCase):
    async def test_update_checklist_patches_single_item(self):
        store = InMemoryWorkItemStore()
        create_tool = CreateWorkItemTool(store)
        update_tool = UpdateChecklistTool(store)

        create_result = await create_tool.execute(
            title="复杂调研任务",
            goal="完成调研并输出结论",
        )
        work_item_id = json.loads(create_result.content)["work_item"]["work_item_id"]

        initial_params = update_tool.cast_params({
            "work_item_id": work_item_id,
            "items": [
                {"item_id": "check_collect", "text": "收集资料", "status": "pending"},
                {"item_id": "check_compare", "text": "横向比较", "status": "pending"},
            ],
        })
        self.assertEqual(update_tool.validate_params(initial_params), [])
        await update_tool.execute(**initial_params)

        patch_params = update_tool.cast_params({
            "work_item_id": work_item_id,
            "items": [
                {
                    "item_id": "check_collect",
                    "status": "done",
                    "note": "资料已收集完毕",
                }
            ],
        })
        self.assertEqual(update_tool.validate_params(patch_params), [])
        patch_result = await update_tool.execute(**patch_params)

        self.assertTrue(patch_result.ok)
        checklist = await store.get_checklist(work_item_id)
        self.assertIsNotNone(checklist)
        items = {item.item_id: item for item in checklist.items}  # type: ignore[union-attr]
        self.assertEqual(items["check_collect"].text, "收集资料")
        self.assertEqual(items["check_collect"].status, "done")
        self.assertEqual(items["check_collect"].note, "资料已收集完毕")
        self.assertEqual(items["check_compare"].text, "横向比较")
        self.assertEqual(items["check_compare"].status, "pending")

    async def test_update_checklist_rejects_unknown_item_patch_without_text(self):
        store = InMemoryWorkItemStore()
        create_tool = CreateWorkItemTool(store)
        update_tool = UpdateChecklistTool(store)

        create_result = await create_tool.execute(
            title="复杂调研任务",
            goal="完成调研并输出结论",
        )
        work_item_id = json.loads(create_result.content)["work_item"]["work_item_id"]

        params = update_tool.cast_params({
            "work_item_id": work_item_id,
            "items": [{"item_id": "missing", "status": "done"}],
        })
        result = await update_tool.execute(**params)

        self.assertFalse(result.ok)
        self.assertIn("unknown checklist item_id", result.content)


if __name__ == "__main__":
    unittest.main()
