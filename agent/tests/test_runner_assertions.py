from script.runner.assertions import evaluate_checks, evaluate_observable_checks


def test_tool_called_count_passes_for_exact_count() -> None:
    results = evaluate_checks(
        [{"tool_called_count": "device_command:1"}],
        {"tools_called": ["device_command", "analyze_image"]},
    )

    assert results[0].passed is True
    assert "device_command_count=1" in results[0].detail


def test_tool_called_count_fails_for_repeated_tool() -> None:
    results = evaluate_checks(
        [{"tool_called_count": "device_command:1"}],
        {"tools_called": ["device_command", "analyze_image", "device_command"]},
    )

    assert results[0].passed is False
    assert "device_command_count=2" in results[0].detail


def test_tool_called_count_accepts_dict_format() -> None:
    results = evaluate_checks(
        [{"tool_called_count": {"tool": "analyze_image", "count": 2}}],
        {"tools_called": ["analyze_image", "device_command", "analyze_image"]},
    )

    assert results[0].passed is True


def test_latest_runtime_task_status_uses_newest_matching_task() -> None:
    results = evaluate_checks(
        [{"latest_runtime_task_status": {
            "task_type": "skin_diary_generation",
            "status": "succeeded",
        }}],
        {"runtime_tasks_after": [
            {"task_type": "skin_diary_generation", "status": "succeeded"},
            {"task_type": "skin_diary_generation", "status": "failed"},
        ]},
    )

    assert results[0].passed is True


def test_runtime_task_count_at_least_counts_matching_type() -> None:
    results = evaluate_checks(
        [{"runtime_task_count_at_least": {
            "task_type": "skin_diary_generation",
            "count": 2,
        }}],
        {"runtime_tasks_after": [
            {"task_type": "skin_diary_generation"},
            {"task_type": "image_analysis"},
            {"task_type": "skin_diary_generation"},
        ]},
    )

    assert results[0].passed is True


def test_latest_image_job_status_uses_newest_job() -> None:
    results = evaluate_checks(
        [{"latest_image_job_status": "succeeded"}],
        {"image_jobs_after": [
            {"job_id": "new", "status": "succeeded"},
            {"job_id": "old", "status": "failed"},
        ]},
    )

    assert results[0].passed is True


def test_snapshot_error_blocks_only_dependent_checks() -> None:
    observed, unavailable = evaluate_observable_checks(
        [
            {"latest_runtime_task_status": {
                "task_type": "skin_diary_generation",
                "status": "succeeded",
            }},
            {"dream_ledger_terminal": True},
        ],
        {
            "runtime_tasks_after": [],
            "memory_ledgers": [{"dream_status": "applied"}],
        },
        snapshot_errors=[{"phase": "after", "stage": "runtime_tasks"}],
    )

    assert [item.name for item in observed] == ["dream_ledger_terminal:True"]
    assert observed[0].passed is True
    assert [item.name for item in unavailable] == [
        "latest_runtime_task_status:{'task_type': 'skin_diary_generation', 'status': 'succeeded'}",
    ]


def test_document_snapshot_error_does_not_block_runtime_check() -> None:
    observed, unavailable = evaluate_observable_checks(
        [{"runtime_task_count_at_least": {"task_type": "image_analysis", "count": 1}}],
        {"runtime_tasks_after": [{"task_type": "image_analysis"}]},
        snapshot_errors=[{"stage": "document:USER.md"}],
    )

    assert observed[0].passed is True
    assert unavailable == []


def test_before_error_does_not_block_after_only_check() -> None:
    observed, unavailable = evaluate_observable_checks(
        [{"latest_runtime_task_status": {
            "task_type": "skin_diary_generation",
            "status": "succeeded",
        }}],
        {"runtime_tasks_after": [
            {"task_type": "skin_diary_generation", "status": "succeeded"},
        ]},
        snapshot_errors=[{"phase": "before", "stage": "runtime_tasks"}],
    )

    assert observed[0].passed is True
    assert unavailable == []


def test_before_error_blocks_delta_check() -> None:
    observed, unavailable = evaluate_observable_checks(
        [{"runtime_task_created": "skin_diary_generation"}],
        {"runtime_tasks_created": [
            {"task_type": "skin_diary_generation", "status": "succeeded"},
        ]},
        snapshot_errors=[{"phase": "before", "stage": "runtime_tasks"}],
    )

    assert observed == []
    assert unavailable[0].detail == "snapshot unavailable stages=['before:runtime_tasks']"
