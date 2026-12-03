import asyncio
from pathlib import Path

from Mojing.agent.main.first_token import (
    FirstTokenAgent,
    _build_shared_context,
    _infer_agent_lane,
    _normalize_opener,
    _prompt_path_for_lane,
    build_first_token_context_message,
    build_first_token_continuation_instruction,
    build_first_token_user_message,
    join_first_token_reply,
)
from Mojing.api.turn_runner import _insert_opener_message, _resolve_opener_text
from Mojing.storage.subagent_store import _resolve_opener_text as _resolve_subagent_opener_text
from simpleclaw.core.messages import AssistantMessage, ToolResultMessage, UserMessage
from simpleclaw.runtime.items import RuntimeMessageItem


class _Loop:
    def __init__(self, messages):
        self.messages = messages


class _Result:
    def __init__(self, text: str):
        self.text = text


class _FirstTokenAgent:
    timeout_s = 0.01


class _Container:
    first_token_agent = _FirstTokenAgent()


class _RuntimeLLM:
    config = type("Config", (), {"model": "test"})()


def test_shared_context_uses_latest_assistant_text_and_skips_tool_results():
    messages = [
        UserMessage("之前的问题"),
        AssistantMessage("短开场"),
        AssistantMessage("", []),
        ToolResultMessage(call_id="call_1", content="工具结果不应该进 opener 上下文"),
        AssistantMessage("主 agent 最终回复"),
    ]

    ctx = _build_shared_context(messages, consolidated_from=0)

    assert ctx.last_assistant_reply == "主 agent 最终回复"
    assert "工具结果不应该进 opener 上下文" not in ctx.active_window_text
    assert "短开场" not in ctx.active_window_text
    assert "主 agent 最终回复" in ctx.active_window_text
    assert ctx.context_version == 0


def test_first_token_builds_runtime_items_with_explicit_prefix_cache_metadata():
    agent = FirstTokenAgent(llm=_RuntimeLLM())
    shared = _build_shared_context([UserMessage("旧问题")], consolidated_from=0)

    system_item, user_item = agent._build_input(
        shared,
        "新问题",
        "system prompt",
        agent_lane="main",
        prompt_surface="app",
    )

    assert isinstance(system_item, RuntimeMessageItem)
    assert system_item.role == "system"
    assert system_item.metadata["cache_stable_prefix"] == "system prompt"
    assert system_item.metadata["cache_dynamic_tail"] == ""
    assert system_item.metadata["cache_lane"] == "first_token:app:main"
    assert isinstance(user_item, RuntimeMessageItem)
    assert user_item.role == "user"
    assert "新问题" in user_item.content


def test_shared_context_uses_history_offset_as_context_version():
    messages = [
        UserMessage("新问题"),
        AssistantMessage("新回复"),
    ]

    ctx = _build_shared_context(messages, consolidated_from=0, history_offset=12)

    assert "新问题" in ctx.active_window_text
    assert ctx.context_version == 12


def test_shared_context_keeps_main_react_text_before_tool_result():
    messages = [
        UserMessage("帮我查一下之前的记录"),
        AssistantMessage("我先找一下之前的记录。"),
        ToolResultMessage(call_id="call_1", content="工具结果不应该进 opener 上下文"),
        AssistantMessage("找到啦，昨天说的是温和清洁。"),
    ]

    ctx = _build_shared_context(messages, consolidated_from=0)

    assert "我先找一下之前的记录。" in ctx.active_window_text
    assert "找到啦，昨天说的是温和清洁。" in ctx.active_window_text
    assert "工具结果不应该进 opener 上下文" not in ctx.active_window_text


def test_first_token_prompt_path_uses_agent_lane_files():
    assert _infer_agent_lane("main:334") == "main"
    assert _infer_agent_lane("skin_diary:334") == "skin_diary"
    assert _infer_agent_lane("deep-report:334") == "deep_report"
    assert _prompt_path_for_lane("skin_diary").name == "first_token.skin_diary.md"
    assert _prompt_path_for_lane("deep_report").name == "first_token.deep_report.md"
    assert _prompt_path_for_lane("unknown_lane").name == "first_token.md"
    assert _prompt_path_for_lane("main", "device").parent.name == "device"
    assert _prompt_path_for_lane("main", "device").name == "first_token.md"


def test_device_first_token_prompt_blocks_brand_sku_promises():
    prompt = Path("Mojing/workspace/device/first_token.md").read_text(encoding="utf-8")

    assert "具体品牌" in prompt
    assert "SKU" in prompt
    assert "不要说“帮你推荐品牌" in prompt
    assert "我先按方向说" in prompt


def test_device_first_token_prompt_does_not_confirm_countdown_questions():
    prompt = Path("Mojing/workspace/device/first_token.md").read_text(encoding="utf-8")

    assert "为什么没有321" in prompt
    assert "不要说“我帮你确认下”" in prompt
    assert "不要把责任说成后端/后台" in prompt
    assert "不要在第一气泡承诺调整流程" in prompt


def test_device_first_token_prompt_keeps_photo_consent_generic():
    prompt = Path("Mojing/workspace/device/first_token.md").read_text(encoding="utf-8")

    assert "最近主对话已经邀拍" in prompt
    assert "本轮用户明确同意拍照" in prompt
    assert "第一气泡也只输出通用可播报短句" in prompt
    assert "好呀，我知道啦。" in prompt
    assert "明白啦。" in prompt
    assert "不要识别或推进拍照意图" in prompt
    assert "姿态提醒、倒数和快门提示由硬件负责" in prompt
    assert "主 Agent 只调用拍照工具" in prompt
    assert "好呀，先看向镜子这边。" not in prompt


def test_device_first_token_prompt_avoids_filler_only_opener():
    prompt = Path("Mojing/workspace/device/first_token.md").read_text(encoding="utf-8")

    assert "嗯嗯" not in prompt
    assert "硬件端不要输出只有 1 到 2 个字的独立语气词" in prompt
    assert "我在呢。" in prompt
    assert "好呀，我听着呢。" in prompt
    assert "我先看看这张照片。" in prompt


def test_device_first_token_prompt_blocks_businessy_opener():
    prompt = Path("Mojing/workspace/device/first_token.md").read_text(encoding="utf-8")

    assert "不要提皮肤、痘、泛红、护肤、产品、成分、报告、分析、建议、护理重点等业务词" in prompt
    assert "不要说“帮你梳理”" in prompt
    assert "用户说“好的，麻烦你了” -> “没问题呀。”" in prompt
    assert "不要把某一句当成所有场景的默认答案" in prompt
    assert "首回复不得包含“收到”" in prompt
    assert "我收到啦" not in prompt


def test_join_first_token_reply_keeps_bubble_boundary():
    assert join_first_token_reply("我先看看", "正式回复") == "我先看看\n正式回复"
    assert join_first_token_reply("", "正式回复") == "正式回复"
    assert join_first_token_reply("我先看看", "") == "我先看看"


def test_normalize_opener_adds_sentence_end_for_short_hardware_playback():
    assert _normalize_opener("好") == "好。"
    assert _normalize_opener("好呀") == "好呀。"
    assert _normalize_opener("好呀。") == "好呀。"


def test_first_token_context_message_marks_visible_opener_as_already_sent():
    context = build_first_token_context_message("好呀，我这边马上处理啦。")
    instruction = build_first_token_continuation_instruction("好呀，我这边马上处理啦。")

    assert "已发送给用户的第一气泡" in context
    assert context.endswith("好呀，我这边马上处理啦。")
    assert "不要复述、改写或同义重复第一气泡" in instruction
    assert "只输出后续新增内容" in instruction
    assert join_first_token_reply("好呀，我这边马上处理啦。", "") == "好呀，我这边马上处理啦。"


def test_first_token_user_message_supports_pure_image_without_analysis_boundary():
    text = build_first_token_user_message("", ["https://example.com/a.jpg"])

    assert "用户本轮上传了图片" in text
    assert "不要描述图片内容" in text
    assert "不要判断清晰度" in text


def test_first_token_user_message_keeps_text_and_adds_media_signal():
    text = build_first_token_user_message("帮我看看", ["https://example.com/a.jpg"])

    assert text.startswith("帮我看看")
    assert "用户本轮上传了图片" in text


def test_insert_opener_message_after_current_user():
    loop = _Loop([
        UserMessage("旧问题"),
        AssistantMessage("旧回复"),
        UserMessage("新问题"),
        AssistantMessage("主回复"),
    ])

    _insert_opener_message(loop, messages_before=2, opener_text="我在听。")

    assert [type(m).__name__ for m in loop.messages] == [
        "UserMessage",
        "AssistantMessage",
        "UserMessage",
        "AssistantMessage",
        "AssistantMessage",
    ]
    assert loop.messages[3].content == "我在听。"
    assert loop.messages[4].content == "主回复"


def test_main_opener_waits_for_completion_after_partial_output():
    async def _run():
        buffer: list[str] = []

        async def _opener():
            buffer.append("我先")
            await asyncio.sleep(0.03)
            buffer.append("看看")
            return _Result("我先看看")

        task = asyncio.create_task(_opener())
        text, status, detail = await _resolve_opener_text(task, _Container(), buffer)

        assert text == "我先看看"
        assert status == "done_after_timeout"
        assert "first delta arrived" in detail
        assert not task.cancelled()

    asyncio.run(_run())


def test_subagent_opener_waits_for_completion_after_partial_output():
    async def _run():
        buffer: list[str] = []

        async def _opener():
            buffer.append("我先")
            await asyncio.sleep(0.03)
            buffer.append("看看")
            return _Result("我先看看")

        task = asyncio.create_task(_opener())
        text, status, detail = await _resolve_subagent_opener_text(
            opener_task=task,
            timeout_s=0.01,
            opener_buffer=buffer,
            tenant_key="tenant",
            session_key="skin_diary:tenant",
            subagent_name="skin_diary",
        )

        assert text == "我先看看"
        assert status == "done_after_timeout"
        assert "first delta arrived" in detail
        assert not task.cancelled()

    asyncio.run(_run())
