"""TenantStateRepository — 读写 agent.agent_user_state.state_json。

只关心 journey 状态：stage（当前阶段）+ milestones（已完成里程碑）。
其余字段（heartbeat、cron 等）当前阶段不实现，留空。

state_json / journey 格式：
    {
        "stage": "novice" | "explore" | "mature",
        "milestones": {
            "skin_diary_generated": true
        }
    }
"""

from __future__ import annotations

import json

from Mojing.storage.database import Database

_DEFAULT_JOURNEY: dict = {"stage": "novice", "milestones": {}}


class TenantStateRepository:
    """读写 agent.agent_user_state 中的 journey 状态字段。"""

    def __init__(self, db: Database) -> None:
        self._db = db

    async def get_journey(self, tenant_key: str) -> dict:
        """返回 journey dict（不存在时返回默认值，不写 DB）。"""
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                """
                SELECT journey_stage, state_json
                FROM agent.agent_user_state
                WHERE user_id = $1
                  AND deleted = false
                LIMIT 1
                """,
                tenant_key,
            )
        if row is None:
            return dict(_DEFAULT_JOURNEY)
        data = _parse_json(row["state_json"])
        journey = data.get("journey") if isinstance(data.get("journey"), dict) else data
        if not isinstance(journey, dict):
            return dict(_DEFAULT_JOURNEY)
        return {
            "stage": journey.get("stage") or row["journey_stage"] or "novice",
            "milestones": dict(journey.get("milestones") or {}),
        }
    async def get_stage(self, tenant_key: str) -> str:
        """便捷方法：只返回当前 stage 字符串。"""
        return (await self.get_journey(tenant_key))["stage"]

    async def save_journey(self, tenant_key: str, journey: dict) -> None:
        """将 journey dict 写回 DB（upsert）。"""
        from datetime import datetime
        now = datetime.utcnow().strftime("%Y-%m-%d %H:%M:%S")
        payload = json.dumps(journey, ensure_ascii=False)

        async with self._db.acquire() as conn:
            await conn.execute(
                """
                INSERT INTO agent.agent_user_state
                    (user_id, tenant_key, journey_stage, state_json,
                     created_at, updated_at, deleted)
                VALUES
                    ($1, $1, $2, $3::jsonb,
                     now(), now(), false)
                ON CONFLICT (user_id) DO UPDATE SET
                    tenant_key = EXCLUDED.tenant_key,
                    journey_stage = EXCLUDED.journey_stage,
                    state_json = EXCLUDED.state_json,
                    updated_at = now(),
                    deleted = false
                """,
                tenant_key,
                str(journey.get("stage") or "novice"),
                payload,
            )


def _parse_json(value: object) -> dict:
    if isinstance(value, dict):
        return value
    try:
        data = json.loads(value or "{}")  # type: ignore[arg-type]
    except Exception:
        return {}
    return data if isinstance(data, dict) else {}
