"""Tests for App/Device prompt surface separation."""

from __future__ import annotations

from pathlib import Path

from admin.prompt_files import make_prompt_file_map
from Mojing.config import load_stable_sections


def _prompt(stage: str, surface: str) -> str:
    return "\n\n---\n\n".join(load_stable_sections(stage=stage, prompt_surface=surface))


def _dialogue_log() -> str:
    return (Path(__file__).parent / "fixtures" / "device_novice_recommendation_dialogue_log.md").read_text(
        encoding="utf-8"
    )


def test_device_surface_uses_independent_prompt_bundle() -> None:
    app_prompt = _prompt("novice", "app")
    device_prompt = _prompt("novice", "device")

    assert "硬件魔镜主 Agent" not in app_prompt
    assert "硬件魔镜主 Agent" in device_prompt
    assert "硬件魔镜语感" in device_prompt
    assert "硬件新手期：首次见面体验" in device_prompt
    assert "Soul · 闺蜜的灵魂" not in device_prompt
    assert "时期定位：新手期（初识期）" not in device_prompt


def test_device_journey_falls_back_only_inside_device_bundle() -> None:
    device_prompt = _prompt("explore", "device")

    assert "硬件新手期：首次见面体验" in device_prompt
    assert "时期定位：探索期" not in device_prompt
    assert "时期定位：新手期（初识期）" not in device_prompt


def test_device_photo_ritual_and_returned_photo_constraints() -> None:
    device_prompt = _prompt("novice", "device")

    assert "3...2...1" not in device_prompt
    assert "主 Agent 直接调用拍照工具" in device_prompt
    assert "姿态提醒、倒数和快门提示由硬件负责" in device_prompt
    assert "模型只填写 `quality`" in device_prompt
    assert 'device_command(command="capture_photo", params={"quality":"medium"})' in device_prompt
    assert "同一 Turn 的下一次 ReAct" in device_prompt
    assert "FC 文本保持不变" in device_prompt
    assert "第一次回图" in device_prompt
    assert "问一个相关短问题" in device_prompt


def test_device_prompt_handles_countdown_questions_without_overpromising() -> None:
    device_prompt = _prompt("novice", "device")

    assert "为什么没有 321" in device_prompt
    assert "快门声" in device_prompt
    assert "提示由镜子硬件侧播放" in device_prompt
    assert "不要编造次数规则、后台设置或下次补上" in device_prompt


def test_device_novice_wish_entry_and_intent_recovery_constraints() -> None:
    device_prompt = _prompt("novice", "device")

    assert "没有心愿" in device_prompt
    assert "拒绝许愿提示" in device_prompt
    assert "不代表拒绝整个新手期" in device_prompt
    assert "低压邀请看看今天皮肤状态" in device_prompt
    assert "她说好之前" in device_prompt
    assert "只有用户当前话题自然给出开口时" in device_prompt
    assert "你能干什么" in device_prompt
    assert "能力介绍本身不是同意" in device_prompt
    assert "拍照执行" in device_prompt
    assert "不能触发拍照" in device_prompt
    assert "那先看看今天出油区域" in device_prompt
    assert "可以视为同意" in device_prompt
    assert "具体肤况烦恼不是拍照同意" in device_prompt
    assert "晒红" in device_prompt
    assert "妆前" in device_prompt
    assert "不要让用户上传照片" in device_prompt
    assert "从相册选" in device_prompt


def test_device_skin_and_lifestyle_recommendation_touchpoints() -> None:
    device_prompt = _prompt("novice", "device")

    assert "肤况触点" in device_prompt
    assert "生活场景触点" in device_prompt
    assert "只读查询" in device_prompt
    assert "不必每次先问许可" in device_prompt
    assert "本轮真实查询结果" in device_prompt
    assert "不编造天气、周期、行程" in device_prompt
    assert "成分方向、质地、品类或使用标准" in device_prompt
    assert "不主动推荐具体品牌、SKU" in device_prompt
    assert "首次拍照闭环还没建立" in device_prompt
    assert "拒绝提供城市" in device_prompt
    assert "不承诺永久记住" in device_prompt


def test_device_status_prompt_exposes_volume_and_light_state_fields() -> None:
    device_prompt = _prompt("novice", "device")

    assert "用户问镜子电量、信号、在线状态、固件版本、设备名、音量、灯光亮度、色温等状态时调用" in device_prompt
    assert "`current_volume`" in device_prompt
    assert "`current_brightness`" in device_prompt
    assert "`color_temp_percentage`" in device_prompt
    assert "查询状态不要用 `device_command`" in device_prompt


def test_device_light_preset_prompt_exposes_supported_scene_modes() -> None:
    device_prompt = _prompt("novice", "device")

    assert "`light_preset_mode`" in device_prompt
    assert "约会光 `dating`" in device_prompt
    assert "卸妆光 `makeup_removal`" in device_prompt
    assert "阅读光 `reading`" in device_prompt
    assert "晚宴/晚艳光 `banquet`" in device_prompt
    assert "不要拆成亮度和色温" in device_prompt


def test_leave_room_command_exposes_user_initiated_room_exit() -> None:
    device_prompt = _prompt("novice", "device")

    assert '`device_command(command="leaveRoom")`' in device_prompt
    assert "等待硬件退出房间的 MQTT 回执" in device_prompt
    assert "用户明确说退下、再见、拜拜、关机、休眠、不聊了、我走了" in device_prompt
    assert "用户只是沉默时不调用" in device_prompt


def test_device_product_ingredient_and_diary_boundaries() -> None:
    device_prompt = _prompt("novice", "device")

    assert "在用产品触点" in device_prompt
    assert "成分触点" in device_prompt
    assert "先拆使用方法、质地、搭配和反应风险" in device_prompt
    assert "不说“买错了”“黑名单”“永久禁用”" in device_prompt
    assert "即时低风险处理" in device_prompt
    assert "成分表" in device_prompt
    assert "把瓶身给镜子看" in device_prompt
    assert "不想拍瓶身" in device_prompt
    assert "功能完成触点" in device_prompt
    assert "没有事实时不编造" in device_prompt
    assert "完成事实返回前，只能说" in device_prompt
    assert "用户明确同意刷新" in device_prompt
    assert "好了，今天的肌肤日记出来了" in device_prompt


def test_device_novice_recommendation_dialogue_log_covers_prd_scenarios() -> None:
    log = _dialogue_log()

    for scenario in [
        "S01 拒绝许愿",
        "S02 拒绝许愿",
        "S03 首次拍照前能力询问",
        "S04 明确同意后的拍照工具调用",
        "S05 照片回传后的续聊",
        "S06 肤况触点和主动只读查护肤柜",
        "S07 护肤柜无合适产品后的新品方向",
        "S08 生活场景触点",
        "S09 在用产品触点",
        "S10 成分触点",
        "S11 功能完成触点",
        "S12 肌肤日记边界",
    ]:
        assert scenario in log

    for expected in [
        "User: 没有心愿",
        "User: 随便吧",
        "User: 你能干什么",
        "Mirror: 我收到啦。",
        "Hardware: 把脸正对镜子，三二一，咔嚓。",
        "Post-tool: photo_ready + model-visible media",
        "Tool result: photo_ready + image_url",
        "Tool: analyze_image()",
        'Tool: device_command(command="capture_photo", params={"quality":"medium"})',
        "Tool: list_skincare_cabinet_products(scope=\"in_cabinet\", limit=5)",
        "Tool: check_runtime_status(target=\"skin_diary\")",
    ]:
        assert expected in log

    for forbidden in [
        "黑名单",
        "买错了",
        "永久禁用",
        "已生成首次肌肤日记",
        "操作已完成，去查看",
        "去小程序看看",
        "上传照片",
        "从相册选",
        "具体品牌",
        "SKU",
    ]:
        assert forbidden not in log


def test_admin_prompt_map_exposes_device_bundle_separately() -> None:
    workspace = Path("/tmp/workspace")
    entries = make_prompt_file_map(workspace, Path("/tmp/subagent"))

    assert entries["device_agent"].path == workspace / "device" / "Agent.md"
    assert entries["device_soul"].path == workspace / "device" / "SOUL.md"
    assert entries["device_tool"].path == workspace / "device" / "TOOL.md"
    assert entries["device_novice"].path == workspace / "device" / "journey" / "novice.md"
    assert entries["agent"].group == "App 主 Agent"
    assert entries["device_agent"].group == "硬件魔镜 Device"
