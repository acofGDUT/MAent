"""SimpleClaw 子 Agent 框架层。

SubagentBase  — 子 Agent 类型的抽象接口
SubagentRunner — 无状态执行器（包装 ReactLoop，持久化由调用方负责）
"""

from simpleclaw.subagent.base import SubagentBase
from simpleclaw.subagent.definition import (
    SubagentContextPolicy,
    SubagentDefinition,
    SubagentKind,
    SubagentResultContract,
    SubagentToolPolicy,
)
from simpleclaw.subagent.dispatch import (
    SubagentDispatcher,
    SubagentDispatchRequest,
    build_subagent_run_request,
)
from simpleclaw.subagent.executor import SubagentRunExecutor, SubagentRunHandler
from simpleclaw.subagent.execution import (
    SubagentExecutionAdapter,
    SubagentExecutionRouter,
    UnsupportedSubagentExecutionAdapter,
)
from simpleclaw.subagent.registry import SubagentRegistry
from simpleclaw.subagent.runner import SubagentRunner
from simpleclaw.subagent.runtime import (
    SubagentArtifact,
    SubagentArtifactStatus,
    SubagentPermission,
    SubagentRunMode,
    SubagentRunOwnerType,
    SubagentRunRequest,
    SubagentRunResult,
    SubagentRunStatus,
    subagent_run_scope_key,
)
from simpleclaw.subagent.store import InMemorySubagentRunStore, SubagentRunStore

__all__ = [
    "SubagentBase",
    "SubagentContextPolicy",
    "SubagentDefinition",
    "SubagentDispatcher",
    "SubagentDispatchRequest",
    "SubagentKind",
    "SubagentRegistry",
    "SubagentResultContract",
    "SubagentRunExecutor",
    "SubagentRunHandler",
    "SubagentExecutionAdapter",
    "SubagentExecutionRouter",
    "SubagentRunner",
    "SubagentToolPolicy",
    "UnsupportedSubagentExecutionAdapter",
    "build_subagent_run_request",
    "SubagentArtifact",
    "SubagentArtifactStatus",
    "SubagentPermission",
    "SubagentRunMode",
    "SubagentRunOwnerType",
    "SubagentRunRequest",
    "SubagentRunResult",
    "SubagentRunStatus",
    "SubagentRunStore",
    "InMemorySubagentRunStore",
    "subagent_run_scope_key",
]
