"""Kafka adapters for Mojing business MQ envelopes."""

from __future__ import annotations

import asyncio
from dataclasses import dataclass
import json
from typing import Any, Callable

from loguru import logger

from Mojing.runtime.kafka.deep_research_contract import DeepResearchStatusConsumer
from Mojing.runtime.kafka.skin_analysis_contract import SkinAnalysisStatusConsumer
from Mojing.runtime.kafka.skin_diary_contract import SkinDiaryStatusConsumer
from Mojing.runtime.kafka.skincare_cabinet_contract import SkincareCabinetStatusConsumer

try:
    from confluent_kafka import Consumer, KafkaException, Producer
except ImportError:  # pragma: no cover - exercised through dependency checks.
    Consumer = None  # type: ignore[assignment]
    Producer = None  # type: ignore[assignment]

    class KafkaException(Exception):
        pass


@dataclass(frozen=True)
class AgentKafkaMqSettings:
    driver: str
    bootstrap_servers: str
    topic: str
    consumer_group: str
    producer_client_id: str = "mojing-agent-producer"
    consumer_client_id: str = "mojing-agent-consumer"
    security_protocol: str = "SASL_SSL"
    sasl_mechanism: str = "SCRAM-SHA-256"
    username: str = ""
    password: str = ""
    ssl_ca_location: str = ""
    ssl_verify: bool = True
    request_timeout_s: float = 30.0
    poll_timeout_s: float = 1.0
    batch_max_messages: int = 8
    auto_offset_reset: str = "latest"


@dataclass(frozen=True)
class ConsumeResult:
    received: int
    handled: int
    committed: int
    rejected: int
    message_ids: tuple[str, ...] = ()
    rejected_message_ids: tuple[str, ...] = ()


class KafkaEnvelopePublisher:
    """Long-lived Kafka producer for JSON envelopes."""

    def __init__(
        self,
        *,
        topic: str,
        producer_config: dict[str, Any],
        flush_timeout_s: float = 10.0,
        producer_factory: Callable[[dict[str, Any]], Any] | None = None,
    ) -> None:
        self.topic = str(topic or "").strip()
        self.producer_config = dict(producer_config)
        self.flush_timeout_s = max(0.1, float(flush_timeout_s))
        self._producer_factory = producer_factory
        self._producer: Any | None = None
        if not self.topic:
            raise ValueError("Kafka topic is required")

    def start(self) -> None:
        if self._producer is not None:
            return
        if self._producer_factory is None:
            if Producer is None:
                raise RuntimeError("confluent-kafka is required when AGENT_MQ_DRIVER=kafka")
            self._producer_factory = Producer
        self._producer = self._producer_factory(self.producer_config)

    def publish(
        self,
        envelope: dict[str, Any],
        *,
        topic: str | None = None,
        tag: str | None = None,
        key: str | None = None,
    ) -> dict[str, Any]:
        del tag
        if self._producer is None:
            raise RuntimeError("Kafka producer is not started")
        topic_text = str(topic or self.topic).strip()
        key_text = str(key or envelope.get("task_id") or "").strip()
        if not topic_text:
            raise ValueError("Kafka topic is required")
        if not key_text:
            raise ValueError("Kafka message key requires top-level task_id")

        delivered: dict[str, Any] = {}

        def _delivery_callback(error: Any, message: Any) -> None:
            delivered["error"] = error
            delivered["message"] = message

        self._producer.produce(
            topic=topic_text,
            key=key_text.encode("utf-8"),
            value=json.dumps(envelope, ensure_ascii=False, separators=(",", ":")).encode("utf-8"),
            headers=[(header_key, header_value.encode("utf-8")) for header_key, header_value in _headers(envelope).items()],
            callback=_delivery_callback,
        )
        remaining = self._producer.flush(self.flush_timeout_s)
        if remaining:
            raise TimeoutError(f"Kafka produce timed out with {remaining} message(s) still queued")
        if delivered.get("error") is not None:
            raise KafkaException(delivered["error"])

        message = delivered.get("message")
        return {
            "topic": topic_text,
            "key": key_text,
            "partition": _call_or_none(message, "partition"),
            "offset": _call_or_none(message, "offset"),
        }

    def shutdown(self) -> None:
        producer = self._producer
        self._producer = None
        if producer is not None:
            producer.flush(self.flush_timeout_s)


class KafkaStatusConsumerWorker:
    """Long-running Kafka status consumer for Agent RuntimeTask updates."""

    def __init__(
        self,
        *,
        consumer: Any,
        status_consumer_repo: Any,
        status_handler: Any | None,
        topic: str,
        status_consumer: Any | None = None,
        poll_timeout_s: float = 1.0,
        batch_max_messages: int = 8,
        subscribe_on_start: bool = True,
    ) -> None:
        self.consumer = consumer
        self.status_consumer = status_consumer or SkinAnalysisStatusConsumer(status_consumer_repo, status_handler=status_handler)
        self.topic = str(topic or "").strip()
        self.poll_timeout_s = max(0.0, float(poll_timeout_s))
        self.batch_max_messages = max(1, int(batch_max_messages))
        self.subscribe_on_start = subscribe_on_start
        self._started = False
        self._running = False
        self._stopping = False
        self._closed = False

    def start(self) -> None:
        if self._started:
            return
        if self._closed:
            raise RuntimeError("Agent Kafka status consumer is already closed")
        if self.subscribe_on_start:
            self.consumer.subscribe([self.topic])
        self._started = True

    async def poll_once(self) -> ConsumeResult:
        if not self._started:
            raise RuntimeError("Agent Kafka status consumer is not started")
        received = 0
        handled = 0
        committed = 0
        rejected = 0
        message_ids: list[str] = []
        rejected_message_ids: list[str] = []

        for _ in range(self.batch_max_messages):
            if self._stopping:
                break
            message = await _await_native_call(self.consumer.poll, self.poll_timeout_s)
            if message is None:
                break
            error = message.error() if hasattr(message, "error") else None
            if error is not None:
                raise KafkaException(error)

            received += 1
            message_id = _message_header(message, "msg_id") or _decode_optional_bytes(message.key())
            if message_id:
                message_ids.append(message_id)
            try:
                envelope = decode_message_value(message)
                await self.status_consumer.handle_envelope(envelope)
                handled += 1
                await _await_native_call(self.consumer.commit, message=message, asynchronous=False)
                committed += 1
            except Exception:
                rejected += 1
                if message_id:
                    rejected_message_ids.append(message_id)
                logger.exception("Kafka status message rejected: topic={} message_id={}", self.topic, message_id)
        return ConsumeResult(
            received=received,
            handled=handled,
            committed=committed,
            rejected=rejected,
            message_ids=tuple(message_ids),
            rejected_message_ids=tuple(rejected_message_ids),
        )

    async def run_forever(self) -> None:
        if self._running:
            raise RuntimeError("Agent Kafka status consumer is already running")
        self.start()
        self._running = True
        logger.info("Kafka status consumer started: topic={}", self.topic)
        try:
            while not self._stopping:
                try:
                    await self.poll_once()
                except asyncio.CancelledError:
                    raise
                except Exception as exc:
                    logger.exception("Kafka status consumer poll failed: topic={} err={}", self.topic, exc)
                    if not self._stopping:
                        await asyncio.sleep(max(self.poll_timeout_s, 0.2))
        finally:
            self._running = False
            logger.info("Kafka status consumer loop exited: topic={}", self.topic)

    def stop(self) -> None:
        self._stopping = True

    def shutdown(self) -> None:
        self.stop()
        if self._running:
            raise RuntimeError("Agent Kafka status consumer must exit before shutdown")
        if self._closed:
            return
        self.consumer.close()
        self._closed = True
        self._started = False
        logger.info("Kafka status consumer closed: topic={}", self.topic)


async def _await_native_call(call: Callable[..., Any], /, *args: Any, **kwargs: Any) -> Any:
    """Do not let coroutine cancellation detach a still-running native call."""
    task = asyncio.create_task(asyncio.to_thread(call, *args, **kwargs))
    try:
        return await asyncio.shield(task)
    except asyncio.CancelledError:
        await asyncio.gather(task, return_exceptions=True)
        raise


def kafka_client_config(settings: AgentKafkaMqSettings, *, client_id: str, consumer: bool) -> dict[str, Any]:
    config: dict[str, Any] = {
        "bootstrap.servers": settings.bootstrap_servers,
        "client.id": client_id,
        "security.protocol": settings.security_protocol,
    }
    if settings.username.strip():
        config["sasl.username"] = settings.username.strip()
        config["sasl.password"] = settings.password
        config["sasl.mechanisms"] = settings.sasl_mechanism
    if settings.ssl_ca_location.strip():
        config["ssl.ca.location"] = settings.ssl_ca_location.strip()
    if not settings.ssl_verify:
        config["enable.ssl.certificate.verification"] = False
        config["ssl.endpoint.identification.algorithm"] = "none"
    if consumer:
        config.update(
            {
                "group.id": settings.consumer_group,
                "enable.auto.commit": False,
                "auto.offset.reset": settings.auto_offset_reset,
            }
        )
    else:
        config["request.timeout.ms"] = int(settings.request_timeout_s * 1000)
    return config


def build_agent_kafka_publisher(settings: AgentKafkaMqSettings) -> KafkaEnvelopePublisher | None:
    driver = settings.driver.strip().lower()
    if driver in {"", "disabled", "none", "off", "false"}:
        return None
    if driver != "kafka":
        raise ValueError(f"unsupported AGENT_MQ_DRIVER: {settings.driver}")
    if not settings.bootstrap_servers.strip():
        raise ValueError("AGENT_KAFKA_BOOTSTRAP_SERVERS is required when AGENT_MQ_DRIVER=kafka")
    publisher = KafkaEnvelopePublisher(
        topic=settings.topic,
        producer_config=kafka_client_config(settings, client_id=settings.producer_client_id, consumer=False),
        flush_timeout_s=settings.request_timeout_s,
    )
    return publisher


def build_agent_status_consumer(
    settings: AgentKafkaMqSettings,
    *,
    runtime_task_repo: Any,
    status_handler: Any | None = None,
    status_consumer_factory: Callable[[Any, Any | None], Any] | None = None,
    consumer_group_error: str = "AGENT_KAFKA_CONSUMER_GROUP is required when AGENT_MQ_DRIVER=kafka",
) -> KafkaStatusConsumerWorker | None:
    driver = settings.driver.strip().lower()
    if driver in {"", "disabled", "none", "off", "false"}:
        return None
    if driver != "kafka":
        raise ValueError(f"unsupported AGENT_MQ_DRIVER: {settings.driver}")
    if Consumer is None:
        raise RuntimeError("confluent-kafka is required when AGENT_MQ_DRIVER=kafka")
    if not settings.bootstrap_servers.strip():
        raise ValueError("AGENT_KAFKA_BOOTSTRAP_SERVERS is required when AGENT_MQ_DRIVER=kafka")
    if not settings.consumer_group.strip():
        raise ValueError(consumer_group_error)
    status_consumer = (
        status_consumer_factory(runtime_task_repo, status_handler)
        if status_consumer_factory is not None
        else None
    )
    return KafkaStatusConsumerWorker(
        consumer=Consumer(kafka_client_config(settings, client_id=settings.consumer_client_id, consumer=True)),
        status_consumer_repo=runtime_task_repo,
        status_handler=status_handler if status_consumer is None else None,
        status_consumer=status_consumer,
        topic=settings.topic,
        poll_timeout_s=settings.poll_timeout_s,
        batch_max_messages=settings.batch_max_messages,
    )


def build_agent_skin_analysis_status_consumer(
    settings: AgentKafkaMqSettings,
    *,
    runtime_task_repo: Any,
    status_handler: Any | None = None,
) -> KafkaStatusConsumerWorker | None:
    return build_agent_status_consumer(
        settings,
        runtime_task_repo=runtime_task_repo,
        status_handler=status_handler,
    )


def build_agent_skin_diary_status_consumer(
    settings: AgentKafkaMqSettings,
    *,
    runtime_task_repo: Any,
    status_handler: Any | None = None,
) -> KafkaStatusConsumerWorker | None:
    return build_agent_status_consumer(
        settings,
        runtime_task_repo=runtime_task_repo,
        status_handler=status_handler,
        status_consumer_factory=lambda repo, handler: SkinDiaryStatusConsumer(repo, status_handler=handler),
        consumer_group_error="AGENT_SKIN_DIARY_KAFKA_CONSUMER_GROUP or AGENT_KAFKA_CONSUMER_GROUP is required",
    )


def build_agent_deep_research_status_consumer(
    settings: AgentKafkaMqSettings,
    *,
    runtime_task_repo: Any,
    status_handler: Any | None = None,
) -> KafkaStatusConsumerWorker | None:
    return build_agent_status_consumer(
        settings,
        runtime_task_repo=runtime_task_repo,
        status_handler=status_handler,
        status_consumer_factory=lambda repo, handler: DeepResearchStatusConsumer(repo, status_handler=handler),
        consumer_group_error="AGENT_DEEP_RESEARCH_KAFKA_CONSUMER_GROUP or AGENT_KAFKA_CONSUMER_GROUP is required",
    )


def build_agent_skincare_cabinet_status_consumer(
    settings: AgentKafkaMqSettings,
    *,
    runtime_task_repo: Any,
    status_handler: Any | None = None,
) -> KafkaStatusConsumerWorker | None:
    return build_agent_status_consumer(
        settings,
        runtime_task_repo=runtime_task_repo,
        status_handler=status_handler,
        status_consumer_factory=lambda repo, handler: SkincareCabinetStatusConsumer(repo, status_handler=handler),
        consumer_group_error="AGENT_SKINCARE_CABINET_KAFKA_CONSUMER_GROUP or AGENT_KAFKA_CONSUMER_GROUP is required",
    )


def decode_message_value(message: Any) -> dict[str, Any]:
    value = json.loads(_decode_optional_bytes(message.value()) or "{}")
    if not isinstance(value, dict):
        raise ValueError("Kafka message value must be a JSON object")
    return value


def _headers(envelope: dict[str, Any]) -> dict[str, str]:
    return {
        "event_type": _required_text(envelope.get("event_type"), "event_type"),
        "schema_version": _required_text(envelope.get("schema_version"), "schema_version"),
        "trace_id": _required_text(envelope.get("trace_id"), "trace_id"),
        "idempotency_key": _required_text(envelope.get("idempotency_key"), "idempotency_key"),
        "producer": _required_text(envelope.get("producer"), "producer"),
        "task_id": _required_text(envelope.get("task_id"), "task_id"),
    }


def _message_header(message: Any, key: str) -> str:
    for header_key, header_value in message.headers() or []:
        if header_key == key:
            return _decode_optional_bytes(header_value)
    return ""


def _decode_optional_bytes(value: Any) -> str:
    if value is None:
        return ""
    if isinstance(value, bytes):
        return value.decode("utf-8")
    return str(value)


def _required_text(value: Any, field: str) -> str:
    text = str(value or "").strip()
    if not text:
        raise ValueError(f"{field} is required")
    return text


def _call_or_none(obj: Any, method_name: str) -> Any:
    if obj is None:
        return None
    method = getattr(obj, method_name, None)
    return method() if callable(method) else None
