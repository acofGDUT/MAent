"""Store and queue dependencies consumed by the Runtime SDK."""

from __future__ import annotations

from dataclasses import dataclass
from typing import TYPE_CHECKING

from simpleclaw.runtime.completion import InMemoryRuntimeCompletionEventStore
from simpleclaw.runtime.session_ingress_state import InMemorySessionIngressStore
from simpleclaw.runtime.task_queue import InMemoryTaskQueue
from simpleclaw.runtime.task_state import InMemoryRuntimeTaskStore
from simpleclaw.sdk.history import InMemorySessionHistoryStore
from simpleclaw.runtime.session_turn_result import InMemorySessionTurnResultStore
from simpleclaw.subagent.store import InMemorySubagentRunStore
from simpleclaw.harness.approval import InMemoryToolApprovalStore
from simpleclaw.tools.state import InMemoryToolStateStore
from simpleclaw.workitem.store import InMemoryWorkItemStore

if TYPE_CHECKING:
    from simpleclaw.runtime.completion import RuntimeCompletionEventStore
    from simpleclaw.runtime.session_ingress_state import SessionIngressStore
    from simpleclaw.runtime.task_queue import RedisTaskQueue
    from simpleclaw.runtime.task_state import RuntimeTaskStore
    from simpleclaw.runtime.session_turn_result import SessionTurnResultStore
    from simpleclaw.sdk.history import SessionHistoryStore
    from simpleclaw.subagent.store import SubagentRunStore
    from simpleclaw.harness.approval import ToolApprovalStore
    from simpleclaw.tools.invocation import ToolInvocationStore
    from simpleclaw.tools.state import ToolStateStore
    from simpleclaw.workitem.store import WorkItemStore


@dataclass(slots=True)
class RuntimeStoreBundle:
    """SDK-level dependency bundle for stores and queues.

    Applications can provide durable implementations. The default bundle is
    intentionally process-local and suitable only for development/tests.
    """

    task_queue: "InMemoryTaskQueue | RedisTaskQueue"
    task_state_store: "RuntimeTaskStore | None" = None
    session_ingress_store: "SessionIngressStore | None" = None
    session_history_store: "SessionHistoryStore | None" = None
    session_turn_result_store: "SessionTurnResultStore | None" = None
    completion_event_store: "RuntimeCompletionEventStore | None" = None
    subagent_run_store: "SubagentRunStore | None" = None
    invocation_store: "ToolInvocationStore | None" = None
    tool_state_store: "ToolStateStore | None" = None
    tool_approval_store: "ToolApprovalStore | None" = None
    work_item_store: "WorkItemStore | None" = None
    action_usage_store: object | None = None

    @classmethod
    def in_memory(cls) -> "RuntimeStoreBundle":
        return cls(
            task_queue=InMemoryTaskQueue(),
            task_state_store=InMemoryRuntimeTaskStore(),
            session_ingress_store=InMemorySessionIngressStore(),
            session_history_store=InMemorySessionHistoryStore(),
            session_turn_result_store=InMemorySessionTurnResultStore(),
            completion_event_store=InMemoryRuntimeCompletionEventStore(),
            subagent_run_store=InMemorySubagentRunStore(),
            tool_state_store=InMemoryToolStateStore(),
            tool_approval_store=InMemoryToolApprovalStore(),
            work_item_store=InMemoryWorkItemStore(),
        )
