"""Compatibility alias for the relocated skin diary context providers."""

from __future__ import annotations

import sys

from Mojing.subagent.skin_diary import context as _implementation

sys.modules[__name__] = _implementation
