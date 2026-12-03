"""Default SDK turn executor for SessionIngress-driven execution."""

from __future__ import annotations

import inspect
from typing import Mapping

from simpleclaw.core.events import ErrorEvent
from simpleclaw.core.loop import ReactLoop
from simpleclaw.runtime.session_ingress_protocol import SessionIngressItem
from simpleclaw.runtime.services import RuntimeServices
from simpleclaw.runtime.session_turn_result import SessionTurnResult
from simpleclaw.sdk.assembler import AgentAssembler, AgentTurnContext, DefaultAgentAssembler
from simpleclaw.sdk.definition import AgentDefinition
from simpleclaw.sdk.stores import RuntimeStoreBundle


class DefaultSessionTurnExecutor:
    """Consume one SessionIngressItem by running a ReactLoop turn.

    This executor is intentionally business-agnostic. It gives the SDK a
    standalone default path while letting applications replace it when they need
    custom persistence, postprocess, streaming, or business side effects.
    """

    def __init__(
        self,
        *,
        definitions: Mapping[str, AgentDefinition],
        stores: RuntimeStoreBundle,
        runtime_services: RuntimeServices,
        assembler: AgentAssembler | None = None,
    ) -> None:
        self._definitions = dict(definitions)
        self._stores = stores
        self._runtime_services = runtime_services
        self._assembler = assembler or DefaultAgentAssembler()

    async def __call__(self, item: SessionIngressItem) -> SessionTurnResult:
        definition = self._resolve_definition(item)
        tenant_key = str(item.tenant_key or "")
        session_key = item.session_key
        turn_context = AgentTurnContext.from_ingress(item, definition=definition)
        history_store = self._stores.session_history_store
        if history_store is None:
            raise RuntimeError("session history store is not configured")

        snapshot = await history_store.load_messages(
            tenant_key=tenant_key,
            session_key=session_key,
        )
        context_builder = await self._assembler.build_context_builder(
            definition,
            work_item_store=self._stores.work_item_store,
            completion_event_store=self._stores.completion_event_store,
            turn_context=turn_context,
        )
        tool_registry = await _build_turn_tool_registry(
            self._assembler,
            definition,
            turn_context,
            runtime_services=self._runtime_services,
            context_builder=context_builder,
            invocation_store=self._stores.invocation_store,
            work_item_store=self._stores.work_item_store,
            tool_state_store=self._stores.tool_state_store,
            approval_store=self._stores.tool_approval_store,
        )
        loop = ReactLoop(
            llm=definition.llm,
            tool_registry=tool_registry,
            max_iterations=definition.max_iterations,
            context_builder=context_builder,
            compressor=definition.compressor,
        )
        loop.messages = list(snapshot.messages)
        loop.history_offset = snapshot.history_offset
        loop.consolidated_from = snapshot.consolidated_from
        before_abs = loop.absolute_message_count

        user_input = _input_from_item(item)
        error: str | None = None
        async for event in loop.run(
            user_input,
            query=_optional_str(item.payload_json.get("query")) or user_input,
            media=_string_list(item.payload_json.get("media")),
            model_media=_string_list(item.payload_json.get("model_media")) or None,
            persist_user_input=True,
            context_metadata=dict(turn_context.metadata),
        ):
            if isinstance(event, ErrorEvent):
                error = event.message

        if self._stores.tool_state_store is not None and tool_registry.exposure_state is not None:
            await self._stores.tool_state_store.save_exposure(
                tenant_key=tenant_key,
                session_key=session_key,
                agent_name=definition.name,
                state=tool_registry.exposure_state,
            )

        new_messages = loop.messages_since_absolute(before_abs)
        await history_store.append_messages(
            tenant_key=tenant_key,
            session_key=session_key,
            messages=new_messages,
            start_seq=before_abs,
            history_offset=loop.history_offset,
        )
        if error:
            return SessionTurnResult(
                ingress_id=item.ingress_id,
                status="failed",
                message_delta=new_messages,
                error=error,
            )
        return SessionTurnResult(
            ingress_id=item.ingress_id,
            status="delivered",
            message_delta=new_messages,
        )

    def _resolve_definition(self, item: SessionIngressItem) -> AgentDefinition:
        raw = str(item.payload_json.get("agent") or item.payload_json.get("agent_name") or "").strip()
        if raw:
            try:
                return self._definitions[raw]
            except KeyError as exc:
                raise KeyError(f"unknown agent definition: {raw}") from exc
        if len(self._definitions) == 1:
            return next(iter(self._definitions.values()))
        raise ValueError("session ingress payload must include agent when runtime has multiple agents")


def _input_from_item(item: SessionIngressItem) -> str:
    payload = item.payload_json or {}
    for key in ("content", "message", "text", "prompt", "reminder_text"):
        value = _optional_str(payload.get(key))
        if value:
            return value
    return str(item.summary or "").strip()


def _optional_str(value: object) -> str:
    return str(value).strip() if value is not None else ""


def _string_list(value: object) -> list[str]:
    if value is None:
        return []
    if isinstance(value, str):
        return [value] if value else []
    if isinstance(value, list):
        return [str(item) for item in value if str(item or "").strip()]
    return []


async def _build_turn_tool_registry(
    assembler: AgentAssembler,
    definition: AgentDefinition,
    turn_context: AgentTurnContext,
    **kwargs,
):
    """Call new assemblers with governance stores while preserving older adapters."""
    method = assembler.build_tool_registry
    try:
        signature = inspect.signature(method)
    except (TypeError, ValueError):
        return await method(definition, turn_context, **kwargs)

    if any(param.kind == inspect.Parameter.VAR_KEYWORD for param in signature.parameters.values()):
        accepted = kwargs
    else:
        accepted = {key: value for key, value in kwargs.items() if key in signature.parameters}
    return await method(definition, turn_context, **accepted)
