from __future__ import annotations

from types import SimpleNamespace

import pytest

from script.runner import runner


def _event(
    event_id: str,
    kind: str,
    *,
    status: str = "activated",
    consumed_by: str = "system_activation",
) -> dict:
    return {
        "event_id": event_id,
        "task_id": f"task-{event_id}",
        "activation_kind": kind,
        "status": status,
        "consumed_by": consumed_by,
        "summary": kind,
        "reminder_text": kind,
        "payload": {},
    }


@pytest.mark.asyncio
async def test_listener_delivers_only_new_durable_activations(monkeypatch: pytest.MonkeyPatch) -> None:
    rows = [_event("old-image", "image_analysis_completion")]

    async def read_events(container, *, tenant_key: str, session_key: str):
        del container, tenant_key, session_key
        return list(rows)

    monkeypatch.setattr(runner, "_read_session_completion_events", read_events)
    container = SimpleNamespace()
    await runner._start_session_event_listener(
        container,
        tenant_key="tenant-1",
        session_key="main:tenant-1",
    )

    rows.extend([
        _event("new-image-1", "image_analysis_completion"),
        _event("new-diary-1", "skin_diary_completion"),
    ])
    image_events = await runner._wait_for_buffered_session_events(
        container,
        tenant_key="tenant-1",
        session_key="main:tenant-1",
        timeout_s=0.1,
        max_events=32,
        expect_source="system_activation",
        expect_activation_kind="image_analysis_completion",
    )
    diary_events = await runner._wait_for_buffered_session_events(
        container,
        tenant_key="tenant-1",
        session_key="main:tenant-1",
        timeout_s=0.1,
        max_events=32,
        expect_source="system_activation",
        expect_activation_kind="skin_diary_completion",
    )

    assert [item["data"]["event_id"] for item in image_events] == ["new-image-1"]
    assert [item["data"]["event_id"] for item in diary_events] == ["new-diary-1"]

    rows.append(_event("new-image-2", "image_analysis_completion"))
    second_image_events = await runner._wait_for_buffered_session_events(
        container,
        tenant_key="tenant-1",
        session_key="main:tenant-1",
        timeout_s=0.1,
        max_events=32,
        expect_source="system_activation",
        expect_activation_kind="image_analysis_completion",
    )
    assert [item["data"]["event_id"] for item in second_image_events] == ["new-image-2"]


@pytest.mark.asyncio
async def test_provider_event_does_not_match_system_activation(monkeypatch: pytest.MonkeyPatch) -> None:
    rows: list[dict] = []

    async def read_events(container, *, tenant_key: str, session_key: str):
        del container, tenant_key, session_key
        return list(rows)

    monkeypatch.setattr(runner, "_read_session_completion_events", read_events)
    container = SimpleNamespace()
    await runner._start_session_event_listener(
        container,
        tenant_key="tenant-1",
        session_key="main:tenant-1",
    )
    rows.append(_event(
        "provider-image",
        "image_analysis_completion",
        status="provider_consumed",
        consumed_by="provider",
    ))

    system_events = await runner._wait_for_buffered_session_events(
        container,
        tenant_key="tenant-1",
        session_key="main:tenant-1",
        timeout_s=0.01,
        max_events=32,
        expect_source="system_activation",
        expect_activation_kind="image_analysis_completion",
    )
    provider_events = await runner._wait_for_buffered_session_events(
        container,
        tenant_key="tenant-1",
        session_key="main:tenant-1",
        timeout_s=0.1,
        max_events=32,
        expect_source="provider",
        expect_activation_kind="image_analysis_completion",
    )

    assert system_events == []
    assert [item["data"]["event_id"] for item in provider_events] == ["provider-image"]


@pytest.mark.asyncio
async def test_pending_event_is_delivered_after_activation(monkeypatch: pytest.MonkeyPatch) -> None:
    rows = [_event(
        "pending-image",
        "image_analysis_completion",
        status="pending",
        consumed_by="",
    )]

    async def read_events(container, *, tenant_key: str, session_key: str):
        del container, tenant_key, session_key
        return list(rows)

    monkeypatch.setattr(runner, "_read_session_completion_events", read_events)
    container = SimpleNamespace()
    await runner._start_session_event_listener(
        container,
        tenant_key="tenant-1",
        session_key="main:tenant-1",
    )
    rows[0] = _event("pending-image", "image_analysis_completion")

    events = await runner._wait_for_buffered_session_events(
        container,
        tenant_key="tenant-1",
        session_key="main:tenant-1",
        timeout_s=0.1,
        max_events=32,
        expect_source="system_activation",
        expect_activation_kind="image_analysis_completion",
    )

    assert [item["data"]["event_id"] for item in events] == ["pending-image"]


@pytest.mark.asyncio
async def test_listener_recovers_baseline_without_replaying_old_events(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    rows = [_event("old-image", "image_analysis_completion")]
    attempts = 0

    async def read_events(container, *, tenant_key: str, session_key: str):
        nonlocal attempts
        del container, tenant_key, session_key
        attempts += 1
        if attempts == 1:
            raise TimeoutError("postgres unavailable")
        return list(rows)

    monkeypatch.setattr(runner, "_read_session_completion_events", read_events)
    container = SimpleNamespace()
    await runner._start_session_event_listener(
        container,
        tenant_key="tenant-1",
        session_key="main:tenant-1",
    )

    old_events = await runner._wait_for_buffered_session_events(
        container,
        tenant_key="tenant-1",
        session_key="main:tenant-1",
        timeout_s=0.01,
        max_events=32,
        expect_source="system_activation",
        expect_activation_kind="image_analysis_completion",
    )
    rows.append(_event("new-image", "image_analysis_completion"))
    new_events = await runner._wait_for_buffered_session_events(
        container,
        tenant_key="tenant-1",
        session_key="main:tenant-1",
        timeout_s=0.1,
        max_events=32,
        expect_source="system_activation",
        expect_activation_kind="image_analysis_completion",
    )

    assert old_events == []
    assert [item["data"]["event_id"] for item in new_events] == ["new-image"]
