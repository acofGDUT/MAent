"""Compatibility alias for the relocated deep report context providers."""

from __future__ import annotations

import sys

from Mojing.subagent.deep_report import context as _implementation

sys.modules[__name__] = _implementation
