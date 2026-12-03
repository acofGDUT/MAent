from __future__ import annotations

import asyncio
import json
import os
from pathlib import Path
from types import SimpleNamespace

import pytest

from script.runner import runner
from script.runner.snapshot_observer import ScenarioSnapshotObserver, SnapshotField


class _UnavailableDocumentRepo:
    async def get(self, tenant_key: str, name: str) -> str | None:
        del tenant_key, name
        raise TimeoutError("postgres unavailable")


class _UnusedRuntimeTaskRepo:
    async def list_recent(self, **kwargs):
        del kwargs
        raise AssertionError("snapshot circuit should skip remaining readers")


@pytest.mark.asyncio
async def test_observer_uses_last_good_value_after_timeout() -> None:
    observer = ScenarioSnapshotObserver(
        query_timeout_s=0.01,
        capture_timeout_s=0.05,
        max_concurrency=2,
    )

    async def read_current() -> list[str]:
        return ["current"]

    values, errors = await observer.capture(
        scope_key="tenant-1",
        fields=[SnapshotField("runtime_tasks", read_current, [])],
    )
    assert values["runtime_tasks"] == ["current"]
    assert errors == []

    async def read_too_slow() -> list[str]:
        await asyncio.sleep(1)
        return ["late"]

    values, errors = await observer.capture(
        scope_key="tenant-1",
        fields=[SnapshotField("runtime_tasks", read_too_slow, [])],
    )
    assert values["runtime_tasks"] == ["current"]
    assert errors[0]["error_type"] == "TimeoutError"
    assert errors[0]["stale"] is True


@pytest.mark.asyncio
async def test_observer_bounds_the_whole_capture() -> None:
    observer = ScenarioSnapshotObserver(
        query_timeout_s=1,
        capture_timeout_s=0.02,
        max_concurrency=2,
    )
    calls: list[str] = []

    def slow_reader(name: str):
        async def read():
            calls.append(name)
            await asyncio.Event().wait()

        return read

    values, errors = await observer.capture(
        scope_key="tenant-1",
        fields=[
            SnapshotField("one", slow_reader("one"), []),
            SnapshotField("two", slow_reader("two"), []),
            SnapshotField("three", slow_reader("three"), []),
        ],
    )

    assert calls == ["one", "two"]
    assert values == {"one": [], "two": [], "three": []}
    assert {item["error_type"] for item in errors} == {"SnapshotCaptureTimeout"}
    assert all(item["skipped"] is True for item in errors)


@pytest.mark.asyncio
async def test_observer_finishes_cancellation_cleanup_before_returning() -> None:
    observer = ScenarioSnapshotObserver(
        query_timeout_s=1,
        capture_timeout_s=0.01,
        max_concurrency=2,
    )
    finalized = [asyncio.Event(), asyncio.Event()]

    def cancellation_aware_reader(index: int):
        async def read():
            try:
                await asyncio.Event().wait()
            finally:
                finalized[index].set()

        return read

    _, errors = await observer.capture(
        scope_key="tenant-1",
        fields=[
            SnapshotField("one", cancellation_aware_reader(0), []),
            SnapshotField("two", cancellation_aware_reader(1), []),
        ],
    )

    assert all(event.is_set() for event in finalized)
    assert {item["error_type"] for item in errors} == {"SnapshotCaptureTimeout"}


@pytest.mark.asyncio
async def test_observer_can_be_disabled_for_latency_diagnostics() -> None:
    observer = ScenarioSnapshotObserver(enabled=False)
    called = False

    async def reader() -> list[str]:
        nonlocal called
        called = True
        return ["unexpected"]

    values, errors = await observer.capture(
        scope_key="tenant-1",
        fields=[SnapshotField("runtime_tasks", reader, [])],
    )

    assert called is False
    assert values == {"runtime_tasks": []}
    assert errors == [{
        "stage": "runtime_tasks",
        "error_type": "SnapshotDisabled",
        "error": "scenario snapshot observation is disabled",
        "stale": False,
        "skipped": True,
    }]


@pytest.mark.asyncio
async def test_runner_snapshot_degrades_instead_of_raising() -> None:
    observer = ScenarioSnapshotObserver(
        query_timeout_s=0.1,
        capture_timeout_s=0.5,
        max_concurrency=4,
    )
    container = SimpleNamespace(
        doc_repo=_UnavailableDocumentRepo(),
        runtime_task_repo=_UnusedRuntimeTaskRepo(),
    )

    snapshot = await runner._snapshot(observer, container, "tenant-1", "main:tenant-1")

    assert snapshot["runtime_tasks"] == []
    assert snapshot["session"]["message_count"] == 0
    assert len(snapshot["snapshot_errors"]) == 12
    assert snapshot["snapshot_errors"][0]["error_type"] == "TimeoutError"
    assert snapshot["snapshot_errors"][3]["error_type"] == "AssertionError"


@pytest.mark.asyncio
async def test_internal_timeout_is_not_global_scenario_deadline(monkeypatch: pytest.MonkeyPatch) -> None:
    async def fail_inside(*args, **kwargs):
        del args, kwargs
        raise TimeoutError("database command timed out")

    monkeypatch.setattr(runner, "run_scenario", fail_inside)

    with pytest.raises(TimeoutError, match="database command timed out"):
        await runner._run_scenario_with_timeout(
            Path("scenario.yaml"),
            run_dir=None,
            max_seconds=1,
        )


@pytest.mark.asyncio
async def test_global_scenario_deadline_has_distinct_error(monkeypatch: pytest.MonkeyPatch) -> None:
    async def run_slowly(*args, **kwargs):
        del args, kwargs
        await asyncio.Event().wait()

    monkeypatch.setattr(runner, "run_scenario", run_slowly)

    with pytest.raises(runner.ScenarioDeadlineExceeded):
        await runner._run_scenario_with_timeout(
            Path("scenario.yaml"),
            run_dir=None,
            max_seconds=0.01,
        )


def test_failed_turn_result_remains_reportable() -> None:
    result = runner._failed_turn_result(
        index=12,
        turn={
            "user": "继续执行后续场景",
            "phase": "measured",
            "measure": True,
        },
        error="TimeoutError: database command timed out",
    )
    result["hard_assertions"] = [
        {"name": "turn_execution", "passed": False, "detail": result["error"]},
    ]
    result["soft_checks"] = []
    result["verdict"] = "FAIL"

    compact = runner._compact_turn_for_report(result)

    assert compact["turn"] == 12
    assert compact["verdict"] == "FAIL"
    assert compact["error"] == "TimeoutError: database command timed out"
    assert compact["hard_assertions"][0]["name"] == "turn_execution"


def test_runner_uses_in_process_runtime_task_queue_by_default(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    monkeypatch.delenv("SCENARIO_RUNNER_USE_REDIS", raising=False)
    monkeypatch.setenv("RUNTIME_TASK_REDIS_URL", "redis://runtime-task/0")
    monkeypatch.setenv("REDIS_URL", "redis://legacy/0")

    runner._isolate_task_queue_for_runner()

    assert os.environ["RUNTIME_TASK_REDIS_URL"] == ""
    assert os.environ["REDIS_URL"] == ""


def test_runner_preserves_redis_queue_when_explicitly_enabled(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    monkeypatch.setenv("SCENARIO_RUNNER_USE_REDIS", "true")
    monkeypatch.setenv("RUNTIME_TASK_REDIS_URL", "redis://runtime-task/0")
    monkeypatch.setenv("REDIS_URL", "redis://legacy/0")

    runner._isolate_task_queue_for_runner()

    assert os.environ["RUNTIME_TASK_REDIS_URL"] == "redis://runtime-task/0"
    assert os.environ["REDIS_URL"] == "redis://legacy/0"


@pytest.mark.asyncio
async def test_runner_records_container_startup_failure(
    monkeypatch: pytest.MonkeyPatch,
    tmp_path: Path,
) -> None:
    async def fail_to_build_container():
        raise TimeoutError("schema initialization timed out")

    monkeypatch.setattr(runner, "build_container", fail_to_build_container)

    with pytest.raises(TimeoutError, match="schema initialization timed out"):
        await runner._run_scenario_dict(
            {
                "id": "startup_failure",
                "agent": "main",
                "turns": [],
            },
            run_dir=tmp_path,
            source="test",
        )

    log_text = (tmp_path / "startup_failure.log").read_text(encoding="utf-8")
    assert "SCENARIO START startup_failure" in log_text
    assert "SCENARIO ABORT startup_failure" in log_text
    assert "phase=container_startup" in log_text
    assert "TimeoutError: schema initialization timed out" in log_text

    report = json.loads((tmp_path / "report.json").read_text(encoding="utf-8"))
    assert report["verdict"] == "FAIL"
    assert report["failure_phase"] == "container_startup"
    assert report["error"] == "TimeoutError: schema initialization timed out"
    assert report["turns"] == []

    dialogue = (tmp_path / "dialogue.md").read_text(encoding="utf-8")
    assert "failure_phase: container_startup" in dialogue
    assert "schema initialization timed out" in dialogue
