from script.loadtest.deep_report_concurrency import (
    DbSnapshot,
    classify_user_state,
    parse_sse_block,
    split_sse_blocks,
    summarize_db,
)


def test_parse_sse_block_reads_mojing_chunk_event() -> None:
    event = parse_sse_block('event: message\ndata: {"type":"chunk","data":{"text":"hello"}}')

    assert event == {"type": "chunk", "data": {"text": "hello"}}


def test_split_sse_blocks_keeps_partial_tail() -> None:
    blocks, tail = split_sse_blocks(
        'data: {"type":"chunk"}\n\n'
        'data: {"type":"done"}\n\n'
        'data: {"type"'
    )

    assert blocks == ['data: {"type":"chunk"}', 'data: {"type":"done"}']
    assert tail == 'data: {"type"'


def test_classify_deep_requested_requires_image_success_and_deep_wait_external() -> None:
    snapshot = DbSnapshot(
        tasks_by_user={
            "u1": {
                "image_analysis": {"task_id": "image-1", "status": "succeeded"},
                "deep_research": {"task_id": "deep-1", "status": "wait_external"},
            }
        },
        media_by_user={},
        events_by_user={},
    )

    state = classify_user_state(snapshot, "u1", wait_for="deep_requested")

    assert state["ready"] is True
    assert state["image_succeeded"] is True
    assert state["deep_requested"] is True
    assert state["deep_terminal"] is False


def test_classify_deep_requested_rejects_missing_image_success() -> None:
    snapshot = DbSnapshot(
        tasks_by_user={
            "u1": {
                "image_analysis": {"task_id": "image-1", "status": "wait_external"},
                "deep_research": {"task_id": "deep-1", "status": "wait_external"},
            }
        },
        media_by_user={},
        events_by_user={},
    )

    state = classify_user_state(snapshot, "u1", wait_for="deep_requested")

    assert state["ready"] is False
    assert state["image_succeeded"] is False
    assert state["deep_requested"] is True


def test_completion_event_wait_mode_accepts_deep_research_failure_event() -> None:
    snapshot = DbSnapshot(
        tasks_by_user={"u1": {}},
        media_by_user={},
        events_by_user={
            "u1": [
                {
                    "activation_kind": "deep_research_failure",
                    "status": "pending",
                    "task_id": "deep-1",
                }
            ]
        },
    )

    state = classify_user_state(snapshot, "u1", wait_for="completion_event")

    assert state["ready"] is True
    assert state["completion_event"] is True


def test_summarize_db_counts_statuses() -> None:
    snapshot = DbSnapshot(
        tasks_by_user={
            "u1": {
                "image_analysis": {"task_id": "image-1", "status": "succeeded"},
                "deep_research": {"task_id": "deep-1", "status": "wait_external"},
            },
            "u2": {
                "image_analysis": {"task_id": "image-2", "status": "succeeded"},
                "deep_research": {"task_id": "deep-2", "status": "failed"},
            },
        },
        media_by_user={},
        events_by_user={},
    )

    summary = summarize_db(snapshot, ["u1", "u2"], wait_for="deep_requested")

    assert summary["ready_users"] == 2
    assert summary["image_succeeded_users"] == 2
    assert summary["deep_requested_users"] == 2
    assert summary["deep_terminal_users"] == 1
    assert summary["deep_status_counts"] == {"failed": 1, "wait_external": 1}
