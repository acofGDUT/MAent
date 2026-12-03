"""Central lifecycle for Mojing background resources."""

from __future__ import annotations

import asyncio
from typing import Any

from loguru import logger

from Mojing.runtime.hosting.workers import WorkerBundle


class ApplicationLifecycle:
    def __init__(
        self,
        *,
        db: Any,
        workers: WorkerBundle,
        cron_scheduler: Any | None = None,
        mq_publishers: list[Any] | None = None,
        mq_consumers: list[Any] | None = None,
        managed_services: list[Any] | None = None,
        queued_redispatcher: Any | None = None,
    ) -> None:
        self._db = db
        self._workers = workers
        self._cron_scheduler = cron_scheduler
        self._mq_publishers = list(mq_publishers or [])
        self._mq_consumers = list(mq_consumers or [])
        self._managed_services = list(managed_services or [])
        self._queued_redispatcher = queued_redispatcher
        self._worker_tasks: list[asyncio.Task] = []
        self._consumer_tasks: list[asyncio.Task] = []
        self._redispatch_task: asyncio.Task | None = None
        self._started = False
        self._closed = False

    async def start(self) -> None:
        if self._started:
            return
        if self._closed:
            raise RuntimeError("application lifecycle is already closed")
        try:
            for publisher in self._mq_publishers:
                publisher.start()
            if self._cron_scheduler is not None:
                self._cron_scheduler.start()
            self._worker_tasks.extend(
                asyncio.create_task(item.worker.run(), name=item.name)
                for item in self._workers.items
            )
            self._consumer_tasks.extend(
                asyncio.create_task(consumer.run_forever(), name=f"kafka-{consumer.topic}")
                for consumer in self._mq_consumers
            )
            if self._queued_redispatcher is not None:
                self._redispatch_task = asyncio.create_task(
                    self._queued_redispatcher.run(),
                    name="queued-redispatch",
                )
            self._started = True
            logger.info(
                "Application lifecycle started: workers={} mq_consumers={} mq_publishers={} queued_redispatch={}",
                len(self._workers.items),
                len(self._mq_consumers),
                len(self._mq_publishers),
                self._queued_redispatcher is not None,
            )
        except Exception:
            await self.stop()
            raise

    async def stop(self) -> None:
        if self._closed:
            return
        for consumer in self._mq_consumers:
            try:
                consumer.stop()
            except Exception as exc:
                logger.warning("MQ consumer stop failed: {}", exc)
        for item in self._workers.items:
            item.worker.stop()
        if self._queued_redispatcher is not None:
            stop_redispatch = getattr(self._queued_redispatcher, "stop", None)
            if callable(stop_redispatch):
                stop_redispatch()
        if self._redispatch_task is not None:
            self._redispatch_task.cancel()
            await asyncio.gather(self._redispatch_task, return_exceptions=True)
            self._redispatch_task = None
        for task in self._worker_tasks:
            task.cancel()
        if self._worker_tasks:
            await asyncio.gather(*self._worker_tasks, return_exceptions=True)
            self._worker_tasks.clear()
        if self._consumer_tasks:
            await asyncio.gather(*self._consumer_tasks, return_exceptions=True)
            self._consumer_tasks.clear()
        if self._cron_scheduler is not None:
            await self._cron_scheduler.stop()
        for consumer in self._mq_consumers:
            try:
                consumer.shutdown()
            except Exception as exc:
                logger.warning("MQ consumer shutdown failed: {}", exc)
        for publisher in self._mq_publishers:
            try:
                publisher.shutdown()
            except Exception as exc:
                logger.warning("MQ publisher shutdown failed: {}", exc)
        for service in reversed(self._managed_services):
            stop = getattr(service, "stop", None)
            if not callable(stop):
                continue
            try:
                await stop()
            except Exception as exc:
                logger.warning("Managed service stop failed: {}", exc)
        await self._db.close()
        self._started = False
        self._closed = True
        logger.info("Application lifecycle stopped")


__all__ = ["ApplicationLifecycle"]
