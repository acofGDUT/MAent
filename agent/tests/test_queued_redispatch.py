from __future__ import annotations

import unittest

from Mojing.runtime.hosting.queued_redispatch import QueuedRedispatcher


def _row(**overrides):
    data = {
        "task_id": "task-1",
        "task_type": "image_analysis",
        "stream_name": "image_analysis",
        "tenant_key": "tenant-1",
        "session_key": "session-1",
        "scope_key": "scope-1",
        "trace_id": "trace-1",
        "service_role": "mojing",
        "attempt": 1,
        "max_attempts": 3,
        "created_at": "2026-12-03 10:00:00",
        "payload": {"job_id": "job-1"},
    }
    data.update(overrides)
    return data


class _Repo:
    def __init__(self, rows):
        self.rows = list(rows)
        self.claims = []
        self.finished = []
        self.released = []

    async def claim_missing_queue_message(self, *, min_age_s, limit):
        self.claims.append((min_age_s, limit))
        return list(self.rows)

    async def finish_redispatch(self, task_id, queue_message_id):
        self.finished.append((task_id, queue_message_id))
        return True

    async def release_redispatch(self, task_id):
        self.released.append(task_id)
        return True


class _Queue:
    def __init__(self, message_id="1-0", error=None):
        self.message_id = message_id
        self.error = error
        self.enqueued = []

    async def enqueue(self, task):
        self.enqueued.append(task)
        if self.error is not None:
            raise self.error
        return self.message_id


class QueuedRedispatcherTest(unittest.IsolatedAsyncioTestCase):
    async def test_redelivers_same_task_id_and_attaches_message_id(self) -> None:
        repo = _Repo([_row()])
        queue = _Queue(message_id="9-1")
        scanner = QueuedRedispatcher(task_repo=repo, task_queue=queue, min_age_s=30, batch_size=20)

        delivered = await scanner.run_once()

        self.assertEqual(delivered, 1)
        self.assertEqual(repo.claims, [(30, 20)])
        self.assertEqual(len(queue.enqueued), 1)
        task = queue.enqueued[0]
        self.assertEqual(task.task_id, "task-1")
        self.assertEqual(task.task_type, "image_analysis")
        self.assertEqual(task.stream, "image_analysis")
        self.assertEqual(task.payload, {"job_id": "job-1"})
        self.assertEqual(task.attempt, 1)
        self.assertEqual(repo.finished, [("task-1", "9-1")])
        self.assertEqual(repo.released, [])

    async def test_enqueue_failure_releases_claim(self) -> None:
        repo = _Repo([_row()])
        queue = _Queue(error=RuntimeError("redis down"))
        scanner = QueuedRedispatcher(task_repo=repo, task_queue=queue)

        delivered = await scanner.run_once()

        self.assertEqual(delivered, 0)
        self.assertEqual(repo.finished, [])
        self.assertEqual(repo.released, ["task-1"])

    async def test_empty_claim_does_not_enqueue(self) -> None:
        repo = _Repo([])
        queue = _Queue()
        scanner = QueuedRedispatcher(task_repo=repo, task_queue=queue)

        self.assertEqual(await scanner.run_once(), 0)
        self.assertEqual(queue.enqueued, [])

    async def test_missing_stream_releases_without_enqueue(self) -> None:
        repo = _Repo([_row(stream_name="")])
        queue = _Queue()
        scanner = QueuedRedispatcher(task_repo=repo, task_queue=queue)

        self.assertEqual(await scanner.run_once(), 0)
        self.assertEqual(queue.enqueued, [])
        self.assertEqual(repo.released, ["task-1"])


if __name__ == "__main__":
    unittest.main()
