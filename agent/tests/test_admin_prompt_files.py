from __future__ import annotations

import unittest
from pathlib import Path

from admin.prompt_files import make_prompt_file_map


class AdminPromptFilesTest(unittest.TestCase):
    def test_subagent_prompts_follow_owned_package_directories(self) -> None:
        subagent_root = Path("/workspace/Mojing/subagent")

        prompt_map = make_prompt_file_map(Path("/workspace/Mojing/workspace"), subagent_root)

        self.assertEqual(prompt_map["skin_diary"].path, subagent_root / "skin_diary/prompt/system.md")
        self.assertEqual(prompt_map["skin_diary_tool"].path, subagent_root / "skin_diary/prompt/tool.md")
        self.assertEqual(
            prompt_map["skin_diary_postprocess"].path,
            subagent_root / "skin_diary/prompt/postprocess.md",
        )
        self.assertEqual(prompt_map["deep_report"].path, subagent_root / "deep_report/prompt/system.md")
        self.assertEqual(
            prompt_map["deep_report_postprocess"].path,
            subagent_root / "deep_report/prompt/postprocess.md",
        )


if __name__ == "__main__":
    unittest.main()
