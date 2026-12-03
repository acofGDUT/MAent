"""Regression tests for the Volcengine provider cache lifetime."""

from __future__ import annotations

import unittest
from unittest.mock import AsyncMock, patch

from simpleclaw.llm.config import VolcengineConfig
from simpleclaw.llm.volcengine import PrefixCacheEntry, VolcengineLLM
from simpleclaw.runtime.items import RuntimeMessageItem


class VolcengineCacheTTLTest(unittest.TestCase):
    def test_prefix_and_session_cache_expire_after_one_hour(self) -> None:
        llm = VolcengineLLM(VolcengineConfig(api_key="test"))

        with patch("simpleclaw.llm.volcengine.time.time", return_value=1_000):
            body = llm._build_extra_body(cache_prefix=True, cache_enabled=True)

        self.assertEqual(VolcengineLLM._CACHE_TTL_S, 60 * 60)
        self.assertEqual(body["expire_at"], 4_600)
        self.assertEqual(body["caching"], {"type": "enabled", "prefix": True})


class VolcenginePrefixReuseTest(unittest.IsolatedAsyncioTestCase):
    async def test_reusing_prefix_does_not_cache_transient_turn_response(self) -> None:
        llm = VolcengineLLM(VolcengineConfig(api_key="test"))
        llm._ensure_prefix_cache = AsyncMock(return_value=PrefixCacheEntry(
            response_id="resp_shared_prefix",
            created_at=1_000,
            expire_at=4_600,
            prefix_hash="stable-hash",
        ))
        messages = [
            RuntimeMessageItem(
                role="system",
                content="stable\ndynamic",
                metadata={
                    "cache_stable_prefix": "stable",
                    "cache_dynamic_tail": "dynamic",
                },
            ),
            RuntimeMessageItem(role="user", content="hello"),
        ]

        kwargs, cache_debug = await llm._prepare_request(
            messages=messages,
            tools=[],
            max_tokens=128,
            temperature=0.2,
            tool_choice=None,
        )

        self.assertEqual(kwargs["previous_response_id"], "resp_shared_prefix")
        self.assertNotIn("caching", kwargs["extra_body"])
        self.assertNotIn("expire_at", kwargs["extra_body"])
        self.assertEqual(kwargs["extra_body"]["thinking"], {"type": "disabled"})
        self.assertTrue(cache_debug["reused"])


if __name__ == "__main__":
    unittest.main()
