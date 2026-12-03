from __future__ import annotations

import asyncio
import json
import os
import threading
import unittest
from unittest.mock import patch

from Mojing.config import make_agent_skin_analysis_mq_settings, make_task_queue
from Mojing.runtime.kafka.kafka_adapter import (
    AgentKafkaMqSettings,
    KafkaEnvelopePublisher,
    KafkaStatusConsumerWorker,
    build_agent_kafka_publisher,
)
from tests.test_skin_analysis_mq_contract import _RuntimeTaskRepo, _status_envelope


class _DeliveredMessage:
    def partition(self) -> int:
        return 1

    def offset(self) -> int:
        return 42


class _FakeProducer:
    def __init__(self, config: dict) -> None:
        self.config = config
        self.produced: list[dict] = []
        self.flushed: list[float] = []

    def produce(self, **kwargs) -> None:
        self.produced.append(kwargs)
        callback = kwargs.get("callback")
        if callback is not None:
            callback(None, _DeliveredMessage())

    def flush(self, timeout: float):
        self.flushed.append(timeout)
        return 0


class _FakeMessage:
    def __init__(self, envelope: dict) -> None:
        self._value = json.dumps(envelope, ensure_ascii=False).encode("utf-8")
        self._key = str(envelope["task_id"]).encode("utf-8")
        self._headers = [
            ("msg_id", envelope["msg_id"].encode("utf-8")),
            ("event_type", envelope["event_type"].encode("utf-8")),
        ]

    def value(self):
        return self._value

    def key(self):
        return self._key

    def headers(self):
        return self._headers

    def error(self):
        return None


class _FakeConsumer:
    def __init__(self, messages: list[_FakeMessage]) -> None:
        self.messages = messages
        self.subscriptions: list[list[str]] = []
        self.committed: list[_FakeMessage] = []
        self.closed = False

    def subscribe(self, topics: list[str]) -> None:
        self.subscriptions.append(topics)

    def poll(self, timeout: float):
        del timeout
        if not self.messages:
            return None
        return self.messages.pop(0)

    def commit(self, *, message, asynchronous: bool) -> None:
        del asynchronous
        self.committed.append(message)

    def close(self) -> None:
        self.closed = True


class _BlockingConsumer(_FakeConsumer):
    def __init__(self) -> None:
        super().__init__([])
        self.poll_started = threading.Event()
        self.poll_release = threading.Event()
        self.polling = False
        self.closed_while_polling = False

    def poll(self, timeout: float):
        del timeout
        self.polling = True
        self.poll_started.set()
        self.poll_release.wait(timeout=5)
        self.polling = False
        return None

    def close(self) -> None:
        self.closed_while_polling = self.polling
        super().close()


class KafkaEnvelopePublisherTest(unittest.TestCase):
    def test_builder_does_not_start_publisher(self) -> None:
        settings = AgentKafkaMqSettings(
            driver="kafka",
            bootstrap_servers="127.0.0.1:9092",
            topic="skin_analysis",
            consumer_group="status-test",
        )

        publisher = build_agent_kafka_publisher(settings)

        self.assertIsNotNone(publisher)
        self.assertIsNone(publisher._producer)

    def test_publish_sends_json_with_task_key_and_headers(self) -> None:
        producers: list[_FakeProducer] = []

        def producer_factory(config: dict) -> _FakeProducer:
            producer = _FakeProducer(config)
            producers.append(producer)
            return producer

        publisher = KafkaEnvelopePublisher(
            topic="skin_analysis",
            producer_config={"bootstrap.servers": "127.0.0.1:9092"},
            producer_factory=producer_factory,
        )
        publisher.start()
        details = publisher.publish(
            {
                "schema_version": "1.0",
                "msg_id": "msg-1",
                "task_id": "runtime-task-1",
                "idempotency_key": "skin_analysis:runtime-task-1:skin_analysis.requested",
                "trace_id": "trace-1",
                "producer": "mojing_agent",
                "event_type": "skin_analysis.requested",
                "payload": {"query": "看看皮肤"},
            },
            topic="skin_analysis",
        )

        produced = producers[0].produced[0]
        self.assertEqual(produced["topic"], "skin_analysis")
        self.assertEqual(produced["key"], b"runtime-task-1")
        self.assertEqual(json.loads(produced["value"].decode("utf-8"))["payload"]["query"], "看看皮肤")
        self.assertIn(("task_id", b"runtime-task-1"), produced["headers"])
        self.assertEqual(details["partition"], 1)
        self.assertEqual(details["offset"], 42)

    def test_publish_requires_top_level_task_id(self) -> None:
        publisher = KafkaEnvelopePublisher(
            topic="skin_analysis",
            producer_config={"bootstrap.servers": "127.0.0.1:9092"},
            producer_factory=_FakeProducer,
        )
        publisher.start()

        with self.assertRaisesRegex(ValueError, "task_id"):
            publisher.publish(
                {
                    "schema_version": "1.0",
                    "msg_id": "msg-1",
                    "idempotency_key": "key-1",
                    "trace_id": "trace-1",
                    "producer": "mojing_agent",
                    "event_type": "skin_analysis.requested",
                    "payload": {},
                }
            )


class KafkaStatusConsumerWorkerTest(unittest.IsolatedAsyncioTestCase):
    async def test_worker_consumes_status_updates_runtime_task_and_commits(self) -> None:
        repo = _RuntimeTaskRepo()
        envelope = _status_envelope(
            "accepted",
            {
                "external_task_id": "skinprocessor:message-1",
                "message_id": "message-1",
                "accepted_at": "2026-06-29T00:00:02Z",
            },
        )
        consumer = _FakeConsumer([_FakeMessage(envelope)])
        worker = KafkaStatusConsumerWorker(
            consumer=consumer,
            status_consumer_repo=repo,
            status_handler=None,
            topic="skin_analysis",
            batch_max_messages=4,
        )

        worker.start()
        result = await worker.poll_once()
        worker.shutdown()

        self.assertEqual(consumer.subscriptions, [["skin_analysis"]])
        self.assertEqual(result.received, 1)
        self.assertEqual(result.handled, 1)
        self.assertEqual(result.committed, 1)
        self.assertEqual(repo.wait_external_calls[0][0], "runtime-task-1")
        self.assertEqual(len(consumer.committed), 1)
        self.assertTrue(consumer.closed)

    async def test_cancellation_waits_for_native_poll_before_shutdown(self) -> None:
        consumer = _BlockingConsumer()
        worker = KafkaStatusConsumerWorker(
            consumer=consumer,
            status_consumer_repo=_RuntimeTaskRepo(),
            status_handler=None,
            topic="skin_analysis",
        )
        run_task = asyncio.create_task(worker.run_forever())

        while not consumer.poll_started.is_set():
            await asyncio.sleep(0.01)
        run_task.cancel()
        await asyncio.sleep(0)

        self.assertFalse(run_task.done())
        self.assertFalse(consumer.closed)

        consumer.poll_release.set()
        with self.assertRaises(asyncio.CancelledError):
            await run_task
        worker.shutdown()

        self.assertTrue(consumer.closed)
        self.assertFalse(consumer.closed_while_polling)


class AgentMqConfigTest(unittest.TestCase):
    def test_agent_skin_analysis_mq_settings_read_kafka_env(self) -> None:
        with patch.dict(
            os.environ,
            {
                "AGENT_MQ_DRIVER": "kafka",
                "AGENT_KAFKA_BOOTSTRAP_SERVERS": "127.0.0.1:9092",
                "AGENT_KAFKA_PRODUCER_CLIENT_ID": "mojing-agent-producer-test",
                "AGENT_KAFKA_CONSUMER_CLIENT_ID": "mojing-agent-consumer-test",
                "AGENT_KAFKA_CONSUMER_GROUP": "mojing-agent-status-test",
                "AGENT_KAFKA_USERNAME": "user",
                "AGENT_KAFKA_PASSWORD": "pass",
                "AGENT_KAFKA_SSL_VERIFY": "false",
                "AGENT_SKIN_ANALYSIS_TOPIC": "skin_analysis",
            },
            clear=False,
        ):
            settings = make_agent_skin_analysis_mq_settings()

        self.assertEqual(settings.driver, "kafka")
        self.assertEqual(settings.bootstrap_servers, "127.0.0.1:9092")
        self.assertEqual(settings.producer_client_id, "mojing-agent-producer-test")
        self.assertEqual(settings.consumer_client_id, "mojing-agent-consumer-test")
        self.assertEqual(settings.consumer_group, "mojing-agent-status-test")
        self.assertEqual(settings.username, "user")
        self.assertEqual(settings.password, "pass")
        self.assertFalse(settings.ssl_verify)
        self.assertEqual(settings.topic, "skin_analysis")

    def test_runtime_task_queue_prefers_dedicated_redis_url(self) -> None:
        with patch.dict(
            os.environ,
            {
                "RUNTIME_TASK_REDIS_URL": "redis://runtime-task/0",
                "REDIS_URL": "redis://legacy/0",
            },
            clear=False,
        ):
            queue = make_task_queue()

        self.assertEqual(queue.__class__.__name__, "RedisTaskQueue")
        self.assertEqual(queue._url, "redis://runtime-task/0")

    def test_runtime_task_queue_uses_memory_when_redis_urls_are_empty(self) -> None:
        with patch.dict(
            os.environ,
            {
                "RUNTIME_TASK_REDIS_URL": "",
                "REDIS_URL": "",
            },
            clear=False,
        ):
            queue = make_task_queue()

        self.assertEqual(queue.__class__.__name__, "InMemoryTaskQueue")


if __name__ == "__main__":
    unittest.main()
