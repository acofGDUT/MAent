from __future__ import annotations

import unittest

from Mojing.runtime.activations.targeting import resolve_main_activation_session


class ActivationTargetingTest(unittest.TestCase):
    def test_preserves_source_main_session(self) -> None:
        self.assertEqual(
            resolve_main_activation_session(
                tenant_key="tenant-1",
                source_session_key="main:frontend-session-9",
            ),
            "main:frontend-session-9",
        )

    def test_subagent_source_falls_back_to_tenant_main_session(self) -> None:
        self.assertEqual(
            resolve_main_activation_session(
                tenant_key="tenant-1",
                source_session_key="skin_diary:tenant-1",
            ),
            "main:tenant-1",
        )


if __name__ == "__main__":
    unittest.main()
