"""Agent Runtime SDK assembly layer.

The SDK layer intentionally stays above the harness primitives. It gives
applications a stable way to declare agents, assemble runtime services, and
enter sessions without hiding the underlying extension points.
"""

from simpleclaw.sdk.definition import AgentDefinition
from simpleclaw.sdk.assembler import AgentAssembler, AgentTurnContext, DefaultAgentAssembler
from simpleclaw.sdk.builder import AgentRuntimeBuilder
from simpleclaw.sdk.history import InMemorySessionHistoryStore, SessionHistorySnapshot, SessionHistoryStore
from simpleclaw.sdk.runtime import AgentRuntime
from simpleclaw.sdk.session import AgentSession
from simpleclaw.sdk.stores import RuntimeStoreBundle
from simpleclaw.sdk.turn_executor import DefaultSessionTurnExecutor
from simpleclaw.subagent.dispatch import SubagentDispatchRequest, SubagentDispatcher
from simpleclaw.subagent.definition import SubagentDefinition, SubagentToolPolicy
from simpleclaw.subagent.ephemeral import DefaultEphemeralSubagentRunner
from simpleclaw.subagent.execution import SubagentExecutionAdapter, SubagentExecutionRouter
from simpleclaw.subagent.registry import SubagentRegistry
from simpleclaw.runtime.session_ingress_protocol import SessionIngressReceipt
from simpleclaw.runtime.completion import (
    InMemoryRuntimeCompletionEventStore,
    RuntimeCompletionEvent,
    RuntimeCompletionEventStore,
    RuntimeCompletionRouter,
)
from simpleclaw.runtime.session_turn_result import (
    InMemorySessionTurnResultStore,
    SessionTurnResult,
    SessionTurnResultStore,
)

__all__ = [
    "AgentDefinition",
    "AgentAssembler",
    "AgentRuntime",
    "AgentRuntimeBuilder",
    "AgentSession",
    "AgentTurnContext",
    "DefaultAgentAssembler",
    "DefaultSessionTurnExecutor",
    "DefaultEphemeralSubagentRunner",
    "InMemorySessionHistoryStore",
    "InMemorySessionTurnResultStore",
    "InMemoryRuntimeCompletionEventStore",
    "RuntimeStoreBundle",
    "RuntimeCompletionEvent",
    "RuntimeCompletionEventStore",
    "RuntimeCompletionRouter",
    "SessionHistorySnapshot",
    "SessionHistoryStore",
    "SessionIngressReceipt",
    "SessionTurnResult",
    "SessionTurnResultStore",
    "SubagentDefinition",
    "SubagentDispatcher",
    "SubagentDispatchRequest",
    "SubagentExecutionAdapter",
    "SubagentExecutionRouter",
    "SubagentRegistry",
    "SubagentToolPolicy",
]
