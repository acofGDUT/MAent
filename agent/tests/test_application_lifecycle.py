from __future__ import annotations

import asyncio
import unittest

from Mojing.runtime.hosting import ApplicationLifecycle, ManagedTaskWorker, WorkerBundle


class _Worker:
    def __init__(self) -> None:
        self.runs = 0
        self.stops = 0

    async def run(self) -> None:
        self.runs += 1
        await asyncio.Event().wait()

    def stop(self) -> None:
        self.stops += 1


class _Publisher:
    def __init__(self) -> None:
        self.starts = 0
        self.shutdowns = 0

    def start(self) -> None:
        self.starts += 1

    def shutdown(self) -> None:
        self.shutdowns += 1


class _Consumer:
    topic = "status-topic"

    def __init__(self) -> None:
        self.runs = 0
        self.stops = 0
        self.shutdowns = 0
        self.running = False
        self.stop_requested = asyncio.Event()

    async def run_forever(self) -> None:
        self.runs += 1
        self.running = True
        await self.stop_requested.wait()
        self.running = False

    def stop(self) -> None:
        self.stops += 1
        self.stop_requested.set()

    def shutdown(self) -> None:
        if self.running:
            raise RuntimeError("consumer is still running")
        self.shutdowns += 1


class _BlockingStopConsumer(_Consumer):
    def __init__(self) -> None:
        super().__init__()
        self.started = asyncio.Event()
        self.release = asyncio.Event()
        self.shutdown_while_running = False

    async def run_forever(self) -> None:
        self.runs += 1
        self.running = True
        self.started.set()
        await self.release.wait()
        self.running = False

    def shutdown(self) -> None:
        self.shutdown_while_running = self.running
        super().shutdown()


class _Cron:
    def __init__(self) -> None:
        self.starts = 0
        self.stops = 0

    def start(self) -> None:
        self.starts += 1

    async def stop(self) -> None:
        self.stops += 1


class _Redispatcher:
    def __init__(self) -> None:
        self.runs = 0
        self.stops = 0

    async def run(self) -> None:
        self.runs += 1
        await asyncio.Event().wait()

    def stop(self) -> None:
        self.stops += 1


class _Db:
    def __init__(self) -> None:
        self.closes = 0

    async def close(self) -> None:
        self.closes += 1


class _ManagedService:
    def __init__(self, db: _Db) -> None:
        self.db = db
        self.stops = 0

    async def stop(self) -> None:
        if self.db.closes:
            raise AssertionError("managed service stopped after database close")
        self.stops += 1


class ApplicationLifecycleTest(unittest.IsolatedAsyncioTestCase):
    async def test_start_and_stop_all_resources_once(self) -> None:
        worker = _Worker()
        publisher = _Publisher()
        consumer = _Consumer()
        cron = _Cron()
        db = _Db()
        managed_service = _ManagedService(db)
        lifecycle = ApplicationLifecycle(
            db=db,
            workers=WorkerBundle([ManagedTaskWorker("worker-test", worker)]),
            cron_scheduler=cron,
            mq_publishers=[publisher],
            mq_consumers=[consumer],
            managed_services=[managed_service],
        )

        worker_tasks = lifecycle._worker_tasks
        consumer_tasks = lifecycle._consumer_tasks
        await lifecycle.start()
        await lifecycle.start()
        await asyncio.sleep(0)

        self.assertIs(worker_tasks, lifecycle._worker_tasks)
        self.assertIs(consumer_tasks, lifecycle._consumer_tasks)
        self.assertEqual(worker.runs, 1)
        self.assertEqual(publisher.starts, 1)
        self.assertEqual(consumer.runs, 1)
        self.assertEqual(cron.starts, 1)
        self.assertEqual(len(worker_tasks), 1)
        self.assertEqual(len(consumer_tasks), 1)

        await lifecycle.stop()
        await lifecycle.stop()

        self.assertEqual(worker.stops, 1)
        self.assertEqual(consumer.stops, 1)
        self.assertEqual(consumer.shutdowns, 1)
        self.assertEqual(publisher.shutdowns, 1)
        self.assertEqual(cron.stops, 1)
        self.assertEqual(managed_service.stops, 1)
        self.assertEqual(db.closes, 1)
        self.assertEqual(worker_tasks, [])
        self.assertEqual(consumer_tasks, [])

    async def test_stop_waits_for_consumer_loop_before_shutdown(self) -> None:
        consumer = _BlockingStopConsumer()
        lifecycle = ApplicationLifecycle(
            db=_Db(),
            workers=WorkerBundle([]),
            mq_consumers=[consumer],
        )
        await lifecycle.start()
        await consumer.started.wait()

        stop_task = asyncio.create_task(lifecycle.stop())
        await asyncio.sleep(0)

        self.assertFalse(stop_task.done())
        self.assertEqual(consumer.shutdowns, 0)

        consumer.release.set()
        await stop_task

        self.assertEqual(consumer.shutdowns, 1)
        self.assertFalse(consumer.shutdown_while_running)

    async def test_closed_lifecycle_cannot_restart(self) -> None:
        lifecycle = ApplicationLifecycle(db=_Db(), workers=WorkerBundle([]))
        await lifecycle.stop()

        with self.assertRaisesRegex(RuntimeError, "already closed"):
            await lifecycle.start()

    async def test_start_and_stop_queued_redispatcher(self) -> None:
        redispatcher = _Redispatcher()
        lifecycle = ApplicationLifecycle(
            db=_Db(),
            workers=WorkerBundle([]),
            queued_redispatcher=redispatcher,
        )

        await lifecycle.start()
        await asyncio.sleep(0)
        self.assertEqual(redispatcher.runs, 1)
        self.assertIsNotNone(lifecycle._redispatch_task)

        await lifecycle.stop()
        self.assertEqual(redispatcher.stops, 1)
        self.assertIsNone(lifecycle._redispatch_task)


if __name__ == "__main__":
    unittest.main()
