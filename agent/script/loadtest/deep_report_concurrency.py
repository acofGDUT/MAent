#!/usr/bin/env python3
"""Concurrent deep-report lifecycle load test through /agent/ingress.

This script is intentionally separate from script.runner. The scenario runner
is a behavior regression harness and serializes runs; this script drives the
real HTTP/SSE ingress with many independent users, then checks the Agent
PostgreSQL tables for the image_analysis -> deep_research lifecycle.
"""

from __future__ import annotations

import argparse
import asyncio
import csv
import json
import os
import re
import time
import uuid
from dataclasses import asdict, dataclass, field
from datetime import UTC, datetime
from pathlib import Path
from typing import Any, Literal

import httpx
from dotenv import load_dotenv


PROJECT_ROOT = Path(__file__).resolve().parents[2]
DEFAULT_IMAGE_URL = "https://mojing-photo-cat.tos-cn-guangzhou.volces.com/test-photos/user290_face_20260406.png"

TURN_1 = "我这几天痘痘反复，黑眼圈也一直在，感觉怎么护理都没用，有点焦虑。"
TURN_3 = "等等分析完成了以后，也帮我同步一下深度分析报告吧。"

READY_DEEP_REQUESTED = {"wait_external", "succeeded", "failed", "cancelled"}
TERMINAL_STATUSES = {"succeeded", "failed", "cancelled"}
COMPLETION_ACTIVATIONS = {"deep_research_completion", "deep_research_failure"}
WaitMode = Literal["deep_requested", "deep_terminal", "completion_event"]


@dataclass(slots=True)
class TurnResult:
    turn_no: int
    label: str
    message: str
    media_count: int
    ok: bool
    status_code: int | None
    ttft_s: float | None
    total_s: float
    chunks: int
    done: bool
    error: str | None = None
    reply_preview: str = ""


@dataclass(slots=True)
class UserResult:
    index: int
    tenant_key: str
    session_id: str
    ok: bool
    turns: list[TurnResult] = field(default_factory=list)
    error: str | None = None

    @property
    def total_s(self) -> float:
        return sum(turn.total_s for turn in self.turns)


@dataclass(slots=True)
class DbSnapshot:
    tasks_by_user: dict[str, dict[str, dict[str, Any]]]
    media_by_user: dict[str, dict[str, Any]]
    events_by_user: dict[str, list[dict[str, Any]]]


class JsonlWriter:
    def __init__(self, path: Path) -> None:
        self.path = path
        self.path.parent.mkdir(parents=True, exist_ok=True)
        self._lock = asyncio.Lock()

    async def write(self, item: dict[str, Any]) -> None:
        line = json.dumps(_json_safe(item), ensure_ascii=False)
        async with self._lock:
            with self.path.open("a", encoding="utf-8") as handle:
                handle.write(line + "\n")


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description="Run a real concurrent deep-report lifecycle load test.",
    )
    parser.add_argument("--base-url", default="http://127.0.0.1:8000")
    parser.add_argument("--users", type=int, default=50)
    parser.add_argument("--concurrency", type=int, default=50)
    parser.add_argument("--ramp-ms", type=int, default=0, help="Delay between user starts.")
    parser.add_argument("--turn-timeout-s", type=float, default=240.0)
    parser.add_argument("--poll-timeout-s", type=float, default=1800.0)
    parser.add_argument("--poll-interval-s", type=float, default=5.0)
    parser.add_argument(
        "--wait-for",
        choices=["deep_requested", "deep_terminal", "completion_event"],
        default="deep_requested",
        help=(
            "deep_requested: image_analysis succeeded and deep_research reached wait_external; "
            "deep_terminal: deep_research terminal; completion_event: proactive completion/failure event exists."
        ),
    )
    parser.add_argument("--image-url", default=DEFAULT_IMAGE_URL)
    parser.add_argument("--tenant-prefix", default="lt_deep_report")
    parser.add_argument("--run-id", default="")
    parser.add_argument("--out-dir", default="")
    parser.add_argument(
        "--postgres-dsn",
        default="",
        help="Defaults to AGENT_POSTGRES_DSN after loading .env.",
    )
    parser.add_argument(
        "--no-db",
        action="store_true",
        help="Only measure HTTP/SSE turns. The verdict will be INCONCLUSIVE.",
    )
    parser.add_argument(
        "--no-health-check",
        action="store_true",
        help="Skip GET /health preflight.",
    )
    parser.add_argument("--think-ms", type=int, default=250, help="Delay between turns per user.")
    return parser.parse_args()


async def main() -> int:
    load_dotenv(PROJECT_ROOT / ".env")
    args = parse_args()
    run_id = _run_id(args.run_id)
    out_dir = Path(args.out_dir) if args.out_dir else _default_out_dir(run_id)
    out_dir.mkdir(parents=True, exist_ok=True)

    config = _config_for_report(args, run_id, out_dir)
    (out_dir / "config.json").write_text(
        json.dumps(config, ensure_ascii=False, indent=2),
        encoding="utf-8",
    )

    if not args.no_health_check:
        await check_health(args.base_url)

    postgres_dsn = args.postgres_dsn.strip() or os.getenv("AGENT_POSTGRES_DSN", "").strip()
    if not args.no_db:
        if not postgres_dsn:
            raise SystemExit("AGENT_POSTGRES_DSN is required unless --no-db is set")
        await check_agent_tables(postgres_dsn)

    started_at = datetime.now(UTC)
    events = JsonlWriter(out_dir / "events.jsonl")
    tenant_keys = [
        _tenant_key(args.tenant_prefix, run_id, index)
        for index in range(1, max(1, int(args.users)) + 1)
    ]

    user_results = await run_users(
        args=args,
        run_id=run_id,
        tenant_keys=tenant_keys,
        events=events,
    )

    db_snapshot: DbSnapshot | None = None
    db_summary: dict[str, Any] = {
        "enabled": not args.no_db,
        "wait_for": args.wait_for,
    }
    if not args.no_db:
        db_snapshot, db_summary = await poll_db_until_ready(
            postgres_dsn=postgres_dsn,
            tenant_keys=tenant_keys,
            wait_for=args.wait_for,
            timeout_s=float(args.poll_timeout_s),
            interval_s=float(args.poll_interval_s),
        )

    finished_at = datetime.now(UTC)
    report = build_report(
        config=config,
        started_at=started_at,
        finished_at=finished_at,
        user_results=user_results,
        db_snapshot=db_snapshot,
        db_summary=db_summary,
        wait_for=args.wait_for,
        db_enabled=not args.no_db,
    )
    report_path = out_dir / "report.json"
    report_path.write_text(json.dumps(report, ensure_ascii=False, indent=2, default=str), encoding="utf-8")
    write_users_csv(out_dir / "users.csv", user_results, db_snapshot, wait_for=args.wait_for)

    print_summary(report, report_path)
    return 0 if report["verdict"] == "PASS" else 2


async def run_users(
    *,
    args: argparse.Namespace,
    run_id: str,
    tenant_keys: list[str],
    events: JsonlWriter,
) -> list[UserResult]:
    timeout = httpx.Timeout(float(args.turn_timeout_s), connect=10.0)
    limits = httpx.Limits(max_connections=max(1, int(args.concurrency)) + 10)
    semaphore = asyncio.Semaphore(max(1, int(args.concurrency)))

    async with httpx.AsyncClient(timeout=timeout, limits=limits) as client:
        tasks = [
            asyncio.create_task(
                run_one_user(
                    client=client,
                    args=args,
                    run_id=run_id,
                    index=index,
                    tenant_key=tenant_key,
                    semaphore=semaphore,
                    events=events,
                )
            )
            for index, tenant_key in enumerate(tenant_keys, start=1)
        ]
        return list(await asyncio.gather(*tasks))


async def run_one_user(
    *,
    client: httpx.AsyncClient,
    args: argparse.Namespace,
    run_id: str,
    index: int,
    tenant_key: str,
    semaphore: asyncio.Semaphore,
    events: JsonlWriter,
) -> UserResult:
    if args.ramp_ms > 0:
        await asyncio.sleep((index - 1) * int(args.ramp_ms) / 1000.0)

    session_id = tenant_key
    result = UserResult(index=index, tenant_key=tenant_key, session_id=session_id, ok=True)
    async with semaphore:
        turns = [
            ("concern", TURN_1, []),
            ("image_upload", "", [args.image_url]),
            ("ask_deep_report_after_analysis", TURN_3, []),
        ]
        for turn_no, (label, message, media) in enumerate(turns, start=1):
            turn = await post_sse_turn(
                client=client,
                base_url=args.base_url,
                run_id=run_id,
                user_index=index,
                tenant_key=tenant_key,
                session_id=session_id,
                turn_no=turn_no,
                label=label,
                message=message,
                media=media,
            )
            result.turns.append(turn)
            await events.write({
                "kind": "turn_result",
                "run_id": run_id,
                "tenant_key": tenant_key,
                "session_id": session_id,
                "turn": asdict(turn),
            })
            if not turn.ok:
                result.ok = False
                result.error = turn.error or f"turn {turn_no} failed"
                break
            if args.think_ms > 0 and turn_no < len(turns):
                await asyncio.sleep(int(args.think_ms) / 1000.0)
    return result


async def post_sse_turn(
    *,
    client: httpx.AsyncClient,
    base_url: str,
    run_id: str,
    user_index: int,
    tenant_key: str,
    session_id: str,
    turn_no: int,
    label: str,
    message: str,
    media: list[str],
) -> TurnResult:
    started = time.perf_counter()
    chunks: list[str] = []
    first_chunk_at: float | None = None
    done = False
    error: str | None = None
    status_code: int | None = None
    payload = {
        "message_type": "user_message",
        "source": "app",
        "tenant_key": tenant_key,
        "session_id": session_id,
        "origin_session_id": session_id,
        "message_id": f"{tenant_key}-t{turn_no}",
        "message": message,
        "media": media,
        "delivery": {"mode": "sse", "format": "mojing"},
        "prompt_surface": "app",
        "metadata": {
            "loadtest": "deep_report_concurrency",
            "run_id": run_id,
            "user_index": user_index,
            "turn_label": label,
        },
    }

    try:
        async with client.stream(
            "POST",
            f"{base_url.rstrip('/')}/agent/ingress",
            json=payload,
            headers={"Accept": "text/event-stream"},
        ) as response:
            status_code = response.status_code
            if status_code >= 400:
                body = await response.aread()
                error = body.decode("utf-8", errors="replace")[:1000]
                return _turn_result(
                    turn_no=turn_no,
                    label=label,
                    message=message,
                    media=media,
                    started=started,
                    first_chunk_at=first_chunk_at,
                    chunks=chunks,
                    done=done,
                    status_code=status_code,
                    error=error,
                )

            buffer = ""
            async for raw in response.aiter_text():
                buffer += raw
                blocks, buffer = split_sse_blocks(buffer)
                for block in blocks:
                    event = parse_sse_block(block)
                    if event is None:
                        continue
                    event_type = str(event.get("type") or "")
                    if event_type == "chunk":
                        text = str((event.get("data") or {}).get("text") or "")
                        if text:
                            chunks.append(text)
                            if first_chunk_at is None:
                                first_chunk_at = time.perf_counter()
                    elif event_type == "done":
                        done = True
                    elif event_type == "error":
                        error = str((event.get("data") or {}).get("error") or "unknown")
    except Exception as exc:
        error = str(exc) or exc.__class__.__name__

    return _turn_result(
        turn_no=turn_no,
        label=label,
        message=message,
        media=media,
        started=started,
        first_chunk_at=first_chunk_at,
        chunks=chunks,
        done=done,
        status_code=status_code,
        error=error,
    )


def split_sse_blocks(buffer: str) -> tuple[list[str], str]:
    blocks: list[str] = []
    while "\n\n" in buffer:
        block, buffer = buffer.split("\n\n", 1)
        blocks.append(block)
    return blocks, buffer


def parse_sse_block(block: str) -> dict[str, Any] | None:
    data_lines: list[str] = []
    for line in block.splitlines():
        if line.startswith("data:"):
            data_lines.append(line.removeprefix("data:").strip())
    if not data_lines:
        return None
    raw_data = "\n".join(data_lines).strip()
    if not raw_data or raw_data == "[DONE]":
        return None
    try:
        parsed = json.loads(raw_data)
    except json.JSONDecodeError:
        return None
    return parsed if isinstance(parsed, dict) else None


def _turn_result(
    *,
    turn_no: int,
    label: str,
    message: str,
    media: list[str],
    started: float,
    first_chunk_at: float | None,
    chunks: list[str],
    done: bool,
    status_code: int | None,
    error: str | None,
) -> TurnResult:
    total_s = time.perf_counter() - started
    reply = "".join(chunks)
    ok = status_code is not None and status_code < 400 and done and not error
    return TurnResult(
        turn_no=turn_no,
        label=label,
        message=message,
        media_count=len(media),
        ok=ok,
        status_code=status_code,
        ttft_s=(first_chunk_at - started) if first_chunk_at is not None else None,
        total_s=total_s,
        chunks=len(chunks),
        done=done,
        error=error,
        reply_preview=reply[:500],
    )


async def check_health(base_url: str) -> None:
    async with httpx.AsyncClient(timeout=10.0) as client:
        response = await client.get(f"{base_url.rstrip('/')}/health")
        response.raise_for_status()


async def check_agent_tables(postgres_dsn: str) -> None:
    import asyncpg

    conn = await asyncpg.connect(dsn=postgres_dsn)
    try:
        row = await conn.fetchrow(
            """
            SELECT
              to_regclass('agent.agent_runtime_tasks') AS runtime_tasks,
              to_regclass('agent.agent_media_assets') AS media_assets,
              to_regclass('agent.agent_completion_events') AS completion_events
            """
        )
    finally:
        await conn.close()
    missing = [key for key, value in dict(row or {}).items() if value is None]
    if missing:
        raise SystemExit(f"Missing Agent PostgreSQL tables: {', '.join(missing)}")


async def poll_db_until_ready(
    *,
    postgres_dsn: str,
    tenant_keys: list[str],
    wait_for: WaitMode,
    timeout_s: float,
    interval_s: float,
) -> tuple[DbSnapshot, dict[str, Any]]:
    import asyncpg

    deadline = time.monotonic() + max(1.0, timeout_s)
    pool = await asyncpg.create_pool(dsn=postgres_dsn, min_size=1, max_size=2)
    last_snapshot: DbSnapshot | None = None
    last_summary: dict[str, Any] = {}
    last_print_at = 0.0
    try:
        while True:
            snapshot = await fetch_db_snapshot(pool, tenant_keys)
            summary = summarize_db(snapshot, tenant_keys, wait_for=wait_for)
            last_snapshot = snapshot
            last_summary = summary
            now = time.monotonic()
            if summary["ready_users"] >= summary["total_users"]:
                summary["timed_out"] = False
                return snapshot, summary
            if now >= deadline:
                summary["timed_out"] = True
                return snapshot, summary
            if now - last_print_at >= 30.0:
                print(
                    "db progress: "
                    f"ready={summary['ready_users']}/{summary['total_users']} "
                    f"image_succeeded={summary['image_succeeded_users']} "
                    f"deep_requested={summary['deep_requested_users']} "
                    f"deep_terminal={summary['deep_terminal_users']} "
                    f"completion_events={summary['completion_event_users']}"
                )
                last_print_at = now
            await asyncio.sleep(max(1.0, interval_s))
    finally:
        await pool.close()
    if last_snapshot is None:
        last_snapshot = DbSnapshot({}, {}, {})
    return last_snapshot, last_summary


async def fetch_db_snapshot(pool: Any, tenant_keys: list[str]) -> DbSnapshot:
    async with pool.acquire() as conn:
        task_rows = await conn.fetch(
            """
            SELECT DISTINCT ON (user_id, task_type)
                   user_id, task_id, task_type, stream_name, session_id,
                   status, trace_id, external_task_id, business_ref_type,
                   business_ref_id, output_summary, last_error,
                   created_at, updated_at, completed_at
            FROM agent.agent_runtime_tasks
            WHERE user_id = ANY($1::text[])
              AND task_type IN ('image_analysis', 'deep_research', 'subagent_dispatch')
              AND deleted = false
            ORDER BY user_id, task_type, created_at DESC, updated_at DESC
            """,
            tenant_keys,
        )
        media_rows = await conn.fetch(
            """
            SELECT DISTINCT ON (user_id)
                   user_id, media_id, session_id, media_url, latest_analysis_status,
                   latest_analysis_external_task_id, summary_text, last_error,
                   created_at, updated_at, completed_at
            FROM agent.agent_media_assets
            WHERE user_id = ANY($1::text[])
              AND media_type = 'image'
              AND deleted = false
            ORDER BY user_id, created_at DESC, updated_at DESC
            """,
            tenant_keys,
        )
        event_rows = await conn.fetch(
            """
            SELECT user_id, event_id, task_id, task_type, activation_kind,
                   status, business_ref_type, business_ref_id, summary,
                   activation_ingress_id, created_at, updated_at, consumed_at
            FROM agent.agent_completion_events
            WHERE user_id = ANY($1::text[])
              AND deleted = false
            ORDER BY user_id, created_at DESC, updated_at DESC
            """,
            tenant_keys,
        )

    tasks_by_user: dict[str, dict[str, dict[str, Any]]] = {}
    for row in task_rows:
        item = _record_to_dict(row)
        tasks_by_user.setdefault(str(item["user_id"]), {})[str(item["task_type"])] = item

    media_by_user = {
        str(item["user_id"]): item
        for item in (_record_to_dict(row) for row in media_rows)
    }

    events_by_user: dict[str, list[dict[str, Any]]] = {}
    for row in event_rows:
        item = _record_to_dict(row)
        events_by_user.setdefault(str(item["user_id"]), []).append(item)

    return DbSnapshot(
        tasks_by_user=tasks_by_user,
        media_by_user=media_by_user,
        events_by_user=events_by_user,
    )


def summarize_db(snapshot: DbSnapshot, tenant_keys: list[str], *, wait_for: WaitMode) -> dict[str, Any]:
    per_user = {
        tenant_key: classify_user_state(snapshot, tenant_key, wait_for=wait_for)
        for tenant_key in tenant_keys
    }
    ready_users = sum(1 for state in per_user.values() if state["ready"])
    return {
        "enabled": True,
        "wait_for": wait_for,
        "total_users": len(tenant_keys),
        "ready_users": ready_users,
        "image_succeeded_users": sum(1 for state in per_user.values() if state["image_succeeded"]),
        "deep_requested_users": sum(1 for state in per_user.values() if state["deep_requested"]),
        "deep_terminal_users": sum(1 for state in per_user.values() if state["deep_terminal"]),
        "completion_event_users": sum(1 for state in per_user.values() if state["completion_event"]),
        "deep_status_counts": _count_values(state.get("deep_status") for state in per_user.values()),
        "image_status_counts": _count_values(state.get("image_status") for state in per_user.values()),
        "per_user": per_user,
    }


def classify_user_state(snapshot: DbSnapshot, tenant_key: str, *, wait_for: WaitMode) -> dict[str, Any]:
    tasks = snapshot.tasks_by_user.get(tenant_key, {})
    image_task = tasks.get("image_analysis") or {}
    deep_task = tasks.get("deep_research") or {}
    media = snapshot.media_by_user.get(tenant_key) or {}
    events = snapshot.events_by_user.get(tenant_key) or []

    image_status = str(
        image_task.get("status")
        or media.get("latest_analysis_status")
        or ""
    )
    media_status = str(media.get("latest_analysis_status") or "")
    deep_status = str(deep_task.get("status") or "")
    image_succeeded = image_status == "succeeded" or media_status == "succeeded"
    deep_requested = deep_status in READY_DEEP_REQUESTED
    deep_terminal = deep_status in TERMINAL_STATUSES
    completion_event = any(str(event.get("activation_kind") or "") in COMPLETION_ACTIVATIONS for event in events)

    if wait_for == "deep_terminal":
        ready = deep_terminal
    elif wait_for == "completion_event":
        ready = completion_event
    else:
        ready = image_succeeded and deep_requested

    return {
        "ready": ready,
        "image_succeeded": image_succeeded,
        "deep_requested": deep_requested,
        "deep_terminal": deep_terminal,
        "completion_event": completion_event,
        "image_status": image_status or None,
        "media_status": media_status or None,
        "deep_status": deep_status or None,
        "image_task_id": image_task.get("task_id"),
        "deep_task_id": deep_task.get("task_id"),
        "deep_last_error": deep_task.get("last_error"),
        "completion_event_count": len(events),
    }


def build_report(
    *,
    config: dict[str, Any],
    started_at: datetime,
    finished_at: datetime,
    user_results: list[UserResult],
    db_snapshot: DbSnapshot | None,
    db_summary: dict[str, Any],
    wait_for: WaitMode,
    db_enabled: bool,
) -> dict[str, Any]:
    http_ok = sum(1 for item in user_results if item.ok)
    http_total = len(user_results)
    http_summary = {
        "total_users": http_total,
        "ok_users": http_ok,
        "failed_users": http_total - http_ok,
        "turn_status_counts": _turn_status_counts(user_results),
        "ttft_s": _latency_summary(
            turn.ttft_s
            for user in user_results
            for turn in user.turns
            if turn.ttft_s is not None
        ),
        "turn_total_s": _latency_summary(turn.total_s for user in user_results for turn in user.turns),
        "user_total_s": _latency_summary(user.total_s for user in user_results),
    }

    if not db_enabled:
        verdict = "INCONCLUSIVE" if http_ok == http_total else "FAIL"
    elif http_ok != http_total:
        verdict = "FAIL"
    elif db_summary.get("ready_users") == db_summary.get("total_users") and not db_summary.get("timed_out"):
        verdict = "PASS"
    else:
        verdict = "FAIL"

    per_user_db = db_summary.get("per_user") if isinstance(db_summary.get("per_user"), dict) else {}
    per_user = []
    for user in user_results:
        db_state = per_user_db.get(user.tenant_key, {})
        per_user.append({
            "index": user.index,
            "tenant_key": user.tenant_key,
            "session_id": user.session_id,
            "http_ok": user.ok,
            "http_error": user.error,
            "turns": [asdict(turn) for turn in user.turns],
            "db": db_state,
        })

    return {
        "report_format": "deep_report_concurrency_v1",
        "verdict": verdict,
        "started_at": started_at.isoformat(),
        "finished_at": finished_at.isoformat(),
        "elapsed_s": (finished_at - started_at).total_seconds(),
        "config": config,
        "http_summary": http_summary,
        "db_summary": _strip_per_user(db_summary),
        "wait_for": wait_for,
        "per_user": per_user,
        "db_raw_counts": _raw_counts(db_snapshot) if db_snapshot is not None else {},
    }


def write_users_csv(path: Path, users: list[UserResult], snapshot: DbSnapshot | None, *, wait_for: WaitMode) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("w", newline="", encoding="utf-8") as handle:
        writer = csv.DictWriter(
            handle,
            fieldnames=[
                "index",
                "tenant_key",
                "http_ok",
                "http_error",
                "image_status",
                "deep_status",
                "ready",
                "completion_event_count",
                "user_total_s",
            ],
        )
        writer.writeheader()
        for user in users:
            state = classify_user_state(snapshot, user.tenant_key, wait_for=wait_for) if snapshot else {}
            writer.writerow({
                "index": user.index,
                "tenant_key": user.tenant_key,
                "http_ok": user.ok,
                "http_error": user.error or "",
                "image_status": state.get("image_status") or "",
                "deep_status": state.get("deep_status") or "",
                "ready": state.get("ready", ""),
                "completion_event_count": state.get("completion_event_count", ""),
                "user_total_s": f"{user.total_s:.3f}",
            })


def print_summary(report: dict[str, Any], report_path: Path) -> None:
    http = report["http_summary"]
    db = report.get("db_summary") or {}
    print()
    print(f"verdict={report['verdict']} elapsed={report['elapsed_s']:.1f}s")
    print(f"http users ok={http['ok_users']}/{http['total_users']}")
    if db.get("enabled"):
        print(
            "db ready="
            f"{db.get('ready_users')}/{db.get('total_users')} "
            f"image_succeeded={db.get('image_succeeded_users')} "
            f"deep_requested={db.get('deep_requested_users')} "
            f"deep_terminal={db.get('deep_terminal_users')} "
            f"completion_events={db.get('completion_event_users')}"
        )
        print(f"deep_status_counts={db.get('deep_status_counts')}")
    else:
        print("db checks disabled")
    print(f"report={report_path}")


def _config_for_report(args: argparse.Namespace, run_id: str, out_dir: Path) -> dict[str, Any]:
    return {
        "run_id": run_id,
        "base_url": args.base_url,
        "users": max(1, int(args.users)),
        "concurrency": max(1, int(args.concurrency)),
        "ramp_ms": int(args.ramp_ms),
        "turn_timeout_s": float(args.turn_timeout_s),
        "poll_timeout_s": float(args.poll_timeout_s),
        "poll_interval_s": float(args.poll_interval_s),
        "wait_for": args.wait_for,
        "image_url": args.image_url,
        "tenant_prefix": args.tenant_prefix,
        "out_dir": str(out_dir),
        "db_enabled": not args.no_db,
    }


def _default_out_dir(run_id: str) -> Path:
    return PROJECT_ROOT / ".scratch" / "loadtest" / "deep-report-concurrency" / run_id


def _run_id(value: str) -> str:
    raw = str(value or "").strip()
    if not raw:
        raw = datetime.now(UTC).strftime("%Y%m%dT%H%M%SZ") + "_" + uuid.uuid4().hex[:6]
    cleaned = re.sub(r"[^A-Za-z0-9_.-]+", "_", raw)
    return cleaned.strip("._-") or uuid.uuid4().hex[:8]


def _tenant_key(prefix: str, run_id: str, index: int) -> str:
    safe_prefix = re.sub(r"[^A-Za-z0-9_.-]+", "_", str(prefix or "lt_deep_report")).strip("._-")
    return f"{safe_prefix}_{run_id}_{index:03d}"


def _record_to_dict(row: Any) -> dict[str, Any]:
    return {key: _json_safe(value) for key, value in dict(row).items()}


def _json_safe(value: Any) -> Any:
    if isinstance(value, datetime):
        return value.isoformat()
    if isinstance(value, bytes):
        return value.decode("utf-8", errors="replace")
    if isinstance(value, dict):
        return {key: _json_safe(item) for key, item in value.items()}
    if isinstance(value, list):
        return [_json_safe(item) for item in value]
    return value


def _count_values(values: Any) -> dict[str, int]:
    counts: dict[str, int] = {}
    for value in values:
        key = str(value or "missing")
        counts[key] = counts.get(key, 0) + 1
    return dict(sorted(counts.items()))


def _turn_status_counts(users: list[UserResult]) -> dict[str, int]:
    counts: dict[str, int] = {}
    for user in users:
        for turn in user.turns:
            key = f"turn_{turn.turn_no}:{'ok' if turn.ok else 'failed'}"
            counts[key] = counts.get(key, 0) + 1
    return dict(sorted(counts.items()))


def _latency_summary(values: Any) -> dict[str, float | int | None]:
    nums = sorted(float(value) for value in values if value is not None)
    if not nums:
        return {"count": 0, "min": None, "p50": None, "p95": None, "max": None}
    return {
        "count": len(nums),
        "min": nums[0],
        "p50": _percentile(nums, 0.50),
        "p95": _percentile(nums, 0.95),
        "max": nums[-1],
    }


def _percentile(nums: list[float], q: float) -> float:
    if not nums:
        return 0.0
    idx = min(len(nums) - 1, max(0, int(round((len(nums) - 1) * q))))
    return nums[idx]


def _strip_per_user(summary: dict[str, Any]) -> dict[str, Any]:
    return {key: value for key, value in summary.items() if key != "per_user"}


def _raw_counts(snapshot: DbSnapshot | None) -> dict[str, int]:
    if snapshot is None:
        return {}
    return {
        "users_with_tasks": len(snapshot.tasks_by_user),
        "users_with_media": len(snapshot.media_by_user),
        "users_with_completion_events": len(snapshot.events_by_user),
        "runtime_task_rows": sum(len(tasks) for tasks in snapshot.tasks_by_user.values()),
        "completion_event_rows": sum(len(events) for events in snapshot.events_by_user.values()),
    }


if __name__ == "__main__":
    raise SystemExit(asyncio.run(main()))
