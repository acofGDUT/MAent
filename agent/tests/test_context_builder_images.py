import json
import unittest

from simpleclaw.context.builder import ContextBuilder
from simpleclaw.core.messages import AssistantMessage, MediaRef, ToolCall, ToolResultMessage, UserMessage
from simpleclaw.llm.config import VolcengineConfig
from simpleclaw.llm.volcengine import VolcengineLLM
from simpleclaw.runtime.items import (
    RuntimeFunctionCallItem,
    RuntimeFunctionOutputItem,
    RuntimeMessageItem,
)


class ContextBuilderImageHistoryTests(unittest.IsolatedAsyncioTestCase):
    async def test_first_token_opener_is_skipped_after_formal_assistant_reply(self):
        builder = ContextBuilder(["stable"], tenant_key="tenant_a")
        history = [
            UserMessage("摸起来硬硬的，有点痛，还没冒白头"),
            AssistantMessage("知道啦"),
            AssistantMessage("我看一下之前那张照片。"),
            UserMessage("那今天怎么处理？"),
        ]

        messages = await builder.build_chat_projection(history)
        assistant_messages = [m for m in messages if m["role"] == "assistant"]

        self.assertEqual([m["content"] for m in assistant_messages], ["我看一下之前那张照片。"])

    async def test_current_turn_first_token_opener_is_kept_for_continuation(self):
        builder = ContextBuilder(["stable"], tenant_key="tenant_a")
        history = [
            UserMessage("摸起来硬硬的，有点痛，还没冒白头"),
            AssistantMessage("知道啦"),
        ]

        messages = await builder.build_chat_projection(history)
        assistant_messages = [m for m in messages if m["role"] == "assistant"]

        self.assertEqual([m["content"] for m in assistant_messages], ["知道啦"])

    async def test_current_turn_first_token_opener_is_kept_across_react_followup(self):
        builder = ContextBuilder(["stable"], tenant_key="tenant_a")
        history = [
            UserMessage("你漏了我下巴的痘痘啊"),
            AssistantMessage("知道啦"),
            AssistantMessage(
                "",
                [ToolCall(id="call-1", name="load_skill", arguments={"name": "skin_diary.current_concern_review"})],
            ),
            ToolResultMessage(call_id="call-1", content="场景 skill 已激活。"),
        ]

        messages = await builder.build_chat_projection(history)
        assistant_messages = [m for m in messages if m["role"] == "assistant"]

        self.assertEqual(assistant_messages[0]["content"], "知道啦")
        self.assertEqual(assistant_messages[1]["tool_calls"][0]["function"]["name"], "load_skill")

    async def test_assistant_text_and_tool_calls_keep_their_message_ownership(self):
        builder = ContextBuilder(["stable"], tenant_key="tenant_a")
        history = [
            UserMessage("帮我看看这张照片"),
            AssistantMessage(
                "我先简单看看，再提交基础图片分析。",
                [
                    ToolCall(id="call-1", name="analyze_image", arguments={}),
                    ToolCall(id="call-2", name="record_observation", arguments={"source": "selfie"}),
                ],
            ),
        ]

        items = await builder.build_runtime_items(history)
        assistant_item = next(
            item
            for item in items
            if isinstance(item, RuntimeMessageItem) and item.role == "assistant"
        )
        call_items = [item for item in items if isinstance(item, RuntimeFunctionCallItem)]

        self.assertTrue(assistant_item.message_id)
        self.assertEqual(
            [item.parent_message_id for item in call_items],
            [assistant_item.message_id, assistant_item.message_id],
        )

        messages = await builder.build_chat_projection(history)
        assistant_messages = [message for message in messages if message["role"] == "assistant"]

        self.assertEqual(len(assistant_messages), 1)
        self.assertEqual(assistant_messages[0]["content"], "我先简单看看，再提交基础图片分析。")
        self.assertEqual(
            [call["function"]["name"] for call in assistant_messages[0]["tool_calls"]],
            ["analyze_image", "record_observation"],
        )

    async def test_historical_images_are_replaced_with_placeholder(self):
        builder = ContextBuilder(["stable"], tenant_key="tenant_a")
        history = [
            UserMessage([
                {"type": "text", "text": "我传一张正脸照片"},
                {
                    "type": "image_url",
                    "image_url": {"url": "https://example.com/face.png"},
                },
            ]),
            AssistantMessage("看到了。"),
            UserMessage("现在说说我的鼻翼泛红。"),
        ]

        messages = await builder.build_chat_projection(history)
        user_messages = [m for m in messages if m["role"] == "user"]

        self.assertEqual(user_messages[0]["content"], "我传一张正脸照片\n[用户已上传图片]")
        self.assertNotIn("https://example.com/face.png", user_messages[0]["content"])
        self.assertEqual(user_messages[1]["content"], "现在说说我的鼻翼泛红。")

    async def test_current_turn_image_is_kept(self):
        builder = ContextBuilder(["stable"], tenant_key="tenant_a")
        image_content = [
            {"type": "text", "text": "我传一张正脸照片"},
            {
                "type": "image_url",
                "image_url": {"url": "https://example.com/face.png"},
            },
        ]

        messages = await builder.build_chat_projection([UserMessage(image_content)])
        user_messages = [m for m in messages if m["role"] == "user"]

        self.assertIs(user_messages[0]["content"], image_content)

    async def test_retrieve_evidence_image_result_with_media_does_not_inject_companion_user(self):
        builder = ContextBuilder(["stable"], tenant_key="tenant_a")
        payload = {
            "ok": True,
            "action": "image_fetched",
            "image_url": "https://example.com/history.png",
            "uploaded_at": "2026-05-04 10:00:00",
            "source": "latest_known",
            "message_focus": "这是一张用户之前上传的皮肤照。",
        }
        history = [
            UserMessage("你看一下我之前那张图，痘印还明显吗？"),
            AssistantMessage(
                "我看一下之前那张照片。",
                [ToolCall(id="call-1", name="retrieve_evidence", arguments={"route": "historical_image"})],
            ),
            ToolResultMessage(
                call_id="call-1",
                content=json.dumps(payload, ensure_ascii=False),
                media=[
                    MediaRef(
                        type="image",
                        url="https://example.com/history.png",
                        media_id="img-1",
                        source="retrieve_evidence.historical_image",
                    )
                ],
            ),
        ]

        messages = await builder.build_chat_projection(history)

        self.assertEqual(messages[-1]["role"], "tool")
        self.assertFalse(_has_user_image_after_first_user(messages))

    async def test_tool_result_media_does_not_inject_companion_user(self):
        builder = ContextBuilder(["stable"], tenant_key="tenant_a")
        payload = {
            "ok": True,
            "action": "photo_ready",
            "message_focus": "照片已经返回，请基于图片继续分析。",
        }
        history = [
            UserMessage("拍一张照片看看"),
            AssistantMessage(
                "",
                [ToolCall(id="call-1", name="capture_photo", arguments={})],
            ),
            ToolResultMessage(
                call_id="call-1",
                content=json.dumps(payload, ensure_ascii=False),
                media=[
                    MediaRef(
                        type="image",
                        url="https://example.com/photo.png",
                        media_id="photo-1",
                        source="capture_photo",
                    )
                ],
            ),
        ]

        messages = await builder.build_chat_projection(history)

        self.assertEqual(messages[-1]["role"], "tool")
        self.assertFalse(_has_user_image_after_first_user(messages))

    async def test_runtime_items_keep_tool_media_owned_by_function_output(self):
        builder = ContextBuilder(["stable"], tenant_key="tenant_a")
        payload = {
            "ok": True,
            "action": "photo_ready",
            "message_focus": "照片已经返回，请基于图片继续分析。",
        }
        history = [
            UserMessage("拍一张照片看看"),
            AssistantMessage("", [ToolCall(id="call-1", name="capture_photo", arguments={})]),
            ToolResultMessage(
                call_id="call-1",
                content=json.dumps(payload, ensure_ascii=False),
                media=[MediaRef(type="image", url="https://example.com/photo.png")],
            ),
        ]

        items = await builder.build_runtime_items(history)
        outputs = [item for item in items if isinstance(item, RuntimeFunctionOutputItem)]

        self.assertEqual(len(outputs), 1)
        self.assertEqual(outputs[0].call_id, "call-1")
        self.assertEqual(outputs[0].media[0].url, "https://example.com/photo.png")

        llm = VolcengineLLM(VolcengineConfig(api_key="test"))
        converted = llm._convert_runtime_items(items)
        output_items = [item for item in converted if item.get("type") == "function_call_output"]
        self.assertEqual(len(output_items), 1)
        self.assertTrue(
            any(
                block.get("type") == "input_image"
                and block.get("image_url") == "https://example.com/photo.png"
                for block in output_items[0].get("output")
            )
        )
        self.assertFalse(any(item.get("type") == "message" and item.get("role") == "user" for item in converted[2:]))

    async def test_json_only_retrieve_evidence_image_result_does_not_inject_image(self):
        builder = ContextBuilder(["stable"], tenant_key="tenant_a")
        payload = {
            "ok": True,
            "action": "image_fetched",
            "image_url": "https://example.com/history.png",
        }
        history = [
            UserMessage("你看一下我之前那张图，痘印还明显吗？"),
            AssistantMessage(
                "我看一下之前那张照片。",
                [ToolCall(id="call-1", name="retrieve_evidence", arguments={"route": "historical_image"})],
            ),
            ToolResultMessage(call_id="call-1", content=json.dumps(payload, ensure_ascii=False)),
        ]

        messages = await builder.build_chat_projection(history)

        image_contexts = [
            m for m in messages
            if isinstance(m.get("content"), list)
            and any(part.get("image_url", {}).get("url") == "https://example.com/history.png"
                    for part in m["content"] if isinstance(part, dict))
        ]
        self.assertEqual(image_contexts, [])

    async def test_old_retrieve_evidence_image_result_does_not_reinject_image_after_new_user_turn(self):
        builder = ContextBuilder(["stable"], tenant_key="tenant_a")
        payload = {
            "ok": True,
            "action": "image_fetched",
            "image_url": "https://example.com/history.png",
        }
        history = [
            UserMessage("你看一下我之前那张图，痘印还明显吗？"),
            AssistantMessage(
                "我看一下之前那张照片。",
                [ToolCall(id="call-1", name="retrieve_evidence", arguments={"route": "historical_image"})],
            ),
            ToolResultMessage(
                call_id="call-1",
                content=json.dumps(payload, ensure_ascii=False),
                media=[
                    MediaRef(
                        type="image",
                        url="https://example.com/history.png",
                        media_id="img-1",
                        source="retrieve_evidence.historical_image",
                    )
                ],
            ),
            AssistantMessage("看到了，痘印不算突兀。"),
            UserMessage("那我今天怎么护肤？"),
        ]

        messages = await builder.build_chat_projection(history)

        image_contexts = [
            m for m in messages
            if isinstance(m.get("content"), list)
            and any(part.get("image_url", {}).get("url") == "https://example.com/history.png"
                    for part in m["content"] if isinstance(part, dict))
        ]
        self.assertEqual(image_contexts, [])


class ToolResultMediaBridgeTests(unittest.IsolatedAsyncioTestCase):
    async def test_photo_ready_result_keeps_fc_text_and_adds_model_visible_image(self):
        builder = ContextBuilder(
            ["stable"],
            tenant_key="tenant_a",
        )
        payload = {
            "ok": True,
            "action": "photo_ready",
            "command": "capture_photo",
            "command_id": "capture-1",
            "photo_url": "https://example.com/device-photo-clean.png",
        }
        history = [
            UserMessage("可以，拍吧"),
            AssistantMessage(
                "",
                [ToolCall(id="call-photo", name="device_command", arguments={"command": "capture_photo"})],
            ),
            ToolResultMessage(call_id="call-photo", content=json.dumps(payload, ensure_ascii=False)),
        ]
        history[-1].media.append(MediaRef(
            type="image",
            url="https://example.com/device-photo-clean.png",
            media_id="capture-1",
            source="device_command.capture_photo",
        ))

        messages = await builder.build_chat_projection(history)
        items = await builder.build_runtime_items(history)

        tool_messages = [message for message in messages if message["role"] == "tool"]
        self.assertEqual(tool_messages[0]["content"], json.dumps(payload, ensure_ascii=False))
        self.assertFalse(_has_user_image_after_first_user(messages))

        llm = VolcengineLLM(VolcengineConfig(api_key="test"))
        converted = llm._convert_runtime_items(items)
        self.assertTrue(any(item.get("type") == "function_call_output" for item in converted))
        self.assertTrue(
            any(
                block.get("type") == "input_image"
                and block.get("image_url") == "https://example.com/device-photo-clean.png"
                for item in converted
                if item.get("type") == "function_call_output"
                for block in (item.get("output") if isinstance(item.get("output"), list) else [])
            )
        )

    async def test_old_photo_ready_result_is_not_reinjected_after_new_user_turn(self):
        builder = ContextBuilder(
            ["stable"],
            tenant_key="tenant_a",
        )
        payload = {
            "ok": True,
            "action": "photo_ready",
            "command": "capture_photo",
            "photo_url": "https://example.com/device-photo.png",
        }
        history = [
            UserMessage("可以，拍吧"),
            AssistantMessage("", [ToolCall(id="call-photo", name="device_command", arguments={})]),
            ToolResultMessage(
                call_id="call-photo",
                content=json.dumps(payload),
                media=[
                    MediaRef(
                        type="image",
                        url="https://example.com/device-photo.png",
                        media_id="capture-1",
                        source="device_command.capture_photo",
                    )
                ],
            ),
            AssistantMessage("我看到照片了。"),
            UserMessage("那今晚怎么护理？"),
        ]

        messages = await builder.build_chat_projection(history)

        image_messages = [
            message
            for message in messages
            if isinstance(message.get("content"), list)
            and any(
                isinstance(part, dict) and part.get("type") == "image_url"
                for part in message["content"]
            )
        ]
        self.assertEqual(image_messages, [])


def _has_user_image_after_first_user(messages: list[dict]) -> bool:
    seen_first_user = False
    for message in messages:
        if message.get("role") != "user":
            continue
        if not seen_first_user:
            seen_first_user = True
            continue
        content = message.get("content")
        if isinstance(content, list) and any(
            isinstance(part, dict) and part.get("type") == "image_url"
            for part in content
        ):
            return True
    return False


if __name__ == "__main__":
    unittest.main()
