"""Fault-isolated state observation for integration scenarios."""

from __future__ import annotations

import asyncio
from copy import deepcopy
from dataclasses import dataclass, field
import os
from typing import Any, Awaitable, Callable


SnapshotReader = Callable[[], Awaitable[Any]]


@dataclass(frozen=True, slots=True)
class SnapshotField:
    name: str
    reader: SnapshotReader
    default: Any


@dataclass(slots=True)
class ScenarioSnapshotObserver:
    enabled: bool = True
    query_timeout_s: float = 2.0
    capture_timeout_s: float = 6.0
    max_concurrency: int = 4
    _last_good: dict[tuple[str, str], Any] = field(default_factory=dict)

    @classmethod
    def from_env(cls) -> "ScenarioSnapshotObserver":
        return cls(
            enabled=str(os.getenv("SCENARIO_SNAPSHOT_ENABLED", "true")).strip().lower()
            not in {"0", "false", "no", "off"},
            query_timeout_s=max(
                0.1,
                float(os.getenv("SCENARIO_SNAPSHOT_QUERY_TIMEOUT_S", "2")),
            ),
            capture_timeout_s=max(
                0.1,
                float(os.getenv("SCENARIO_SNAPSHOT_CAPTURE_TIMEOUT_S", "6")),
            ),
            max_concurrency=max(
                1,
                int(os.getenv("SCENARIO_SNAPSHOT_MAX_CONCURRENCY", "4")),
            ),
        )

    async def capture(
        self,
        *,
        scope_key: str,
        fields: list[SnapshotField],
    ) -> tuple[dict[str, Any], list[dict[str, Any]]]:
        if not self.enabled:
            return (
                {field_spec.name: deepcopy(field_spec.default) for field_spec in fields},
                [
                    {
                        "stage": field_spec.name,
                        "error_type": "SnapshotDisabled",
                        "error": "scenario snapshot observation is disabled",
                        "stale": False,
                        "skipped": True,
                    }
                    for field_spec in fields
                ],
            )

        values: dict[str, Any] = {}
        errors: list[dict[str, Any]] = []
        semaphore = asyncio.Semaphore(self.max_concurrency)

        async def read(field_spec: SnapshotField) -> Any:
            async with semaphore:
                return await asyncio.wait_for(
                    field_spec.reader(),
                    timeout=self.query_timeout_s,
                )

        tasks = {
            asyncio.create_task(read(field_spec)): field_spec
            for field_spec in fields
        }
        done, pending = await asyncio.wait(
            tasks,
            timeout=self.capture_timeout_s,
        )

        for task in done:
            field_spec = tasks[task]
            cache_key = (scope_key, field_spec.name)
            try:
                value = task.result()
            except Exception as exc:
                value, stale = self._fallback(cache_key, field_spec.default)
                values[field_spec.name] = value
                errors.append({
                    "stage": field_spec.name,
                    "error_type": type(exc).__name__,
                    "error": str(exc),
                    "stale": stale,
                    "skipped": False,
                })
                continue

            self._last_good[cache_key] = deepcopy(value)
            values[field_spec.name] = value

        for task in pending:
            task.cancel()
            field_spec = tasks[task]
            cache_key = (scope_key, field_spec.name)
            value, stale = self._fallback(cache_key, field_spec.default)
            values[field_spec.name] = value
            errors.append({
                "stage": field_spec.name,
                "error_type": "SnapshotCaptureTimeout",
                "error": f"capture exceeded {self.capture_timeout_s:.3f}s total budget",
                "stale": stale,
                "skipped": True,
            })

        if pending:
            # A capture timeout bounds observation work, not cancellation cleanup.
            # Returning with live DB tasks would let later captures accumulate
            # checked-out connections and perturb the runtime being measured.
            await asyncio.gather(*pending, return_exceptions=True)

        ordered_values = {
            field_spec.name: values[field_spec.name]
            for field_spec in fields
        }
        errors.sort(key=lambda item: next(
            index for index, field_spec in enumerate(fields)
            if field_spec.name == item["stage"]
        ))

        return ordered_values, errors

    def _fallback(self, cache_key: tuple[str, str], default: Any) -> tuple[Any, bool]:
        if cache_key in self._last_good:
            return deepcopy(self._last_good[cache_key]), True
        return deepcopy(default), False


__all__ = ["ScenarioSnapshotObserver", "SnapshotField"]
