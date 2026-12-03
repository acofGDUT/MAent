from __future__ import annotations

import unittest

from Mojing.journey.progression import JourneyProgressionService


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


class _Sessions:
    def __init__(self) -> None:
        self.swaps: list[tuple[str, str]] = []

    async def swap_tenant_overlay(self, tenant_key: str, stage: str) -> int:
        self.swaps.append((tenant_key, stage))
        return 1


class JourneyProgressionServiceTest(unittest.IsolatedAsyncioTestCase):
    async def test_skin_diary_generated_promotes_and_swaps_overlay(self) -> None:
        repo = _TenantStateRepo()
        sessions = _Sessions()
        service = JourneyProgressionService(tenant_state_repo=repo, sessions=sessions)

        result = await service.record_skin_diary_generated("298")

        self.assertIsNotNone(result)
        assert result is not None
        self.assertTrue(result.promoted)
        self.assertEqual(result.stage_before, "novice")
        self.assertEqual(result.stage_after, "explore")
        self.assertEqual(result.overlay_swapped, 1)
        self.assertEqual(sessions.swaps, [("298", "explore")])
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
        sessions = _Sessions()
        service = JourneyProgressionService(tenant_state_repo=repo, sessions=sessions)

        result = await service.record_skin_diary_generated("298")

        self.assertIsNotNone(result)
        assert result is not None
        self.assertFalse(result.promoted)
        self.assertEqual(result.stage_before, "explore")
        self.assertEqual(result.stage_after, "explore")
        self.assertEqual(result.overlay_swapped, 0)
        self.assertEqual(sessions.swaps, [])
        self.assertEqual(repo.saved, [])


if __name__ == "__main__":
    unittest.main()
