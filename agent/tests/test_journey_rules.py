from __future__ import annotations

import unittest

from Mojing.journey.rules import record_journey_event


class _TenantStateRepo:
    def __init__(self, journey: dict | None = None) -> None:
        self.journey = journey or {"stage": "novice", "milestones": {}}
        self.saved: list[tuple[str, dict]] = []

    async def get_journey(self, tenant_key: str) -> dict:
        del tenant_key
        return {
            "stage": self.journey["stage"],
            "milestones": dict(self.journey["milestones"]),
        }

    async def save_journey(self, tenant_key: str, journey: dict) -> None:
        self.saved.append((tenant_key, journey))
        self.journey = {
            "stage": journey["stage"],
            "milestones": dict(journey["milestones"]),
        }


class JourneyRulesTest(unittest.IsolatedAsyncioTestCase):
    async def test_skin_diary_generated_promotes_novice_to_explore(self) -> None:
        repo = _TenantStateRepo()

        stage_before, stage_after = await record_journey_event(
            repo,
            "298",
            "skin_diary_generated",
        )

        self.assertEqual(stage_before, "novice")
        self.assertEqual(stage_after, "explore")
        self.assertEqual(repo.saved, [
            ("298", {
                "stage": "explore",
                "milestones": {"skin_diary_generated": True},
            }),
        ])

    async def test_skin_diary_generated_is_idempotent_after_promotion(self) -> None:
        repo = _TenantStateRepo({
            "stage": "explore",
            "milestones": {"skin_diary_generated": True},
        })

        stage_before, stage_after = await record_journey_event(
            repo,
            "298",
            "skin_diary_generated",
        )

        self.assertEqual(stage_before, "explore")
        self.assertEqual(stage_after, "explore")
        self.assertEqual(repo.saved, [])


if __name__ == "__main__":
    unittest.main()
