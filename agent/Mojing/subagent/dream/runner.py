"""Public Dream runner entrypoint.

The legacy module remains as a compatibility import while callers migrate to
the folder-oriented Dream layout.
"""

from Mojing.subagent.dream.subagent_runner import MojingDreamSubagentRunner, load_dream_subagent_prompt

__all__ = ["MojingDreamSubagentRunner", "load_dream_subagent_prompt"]
