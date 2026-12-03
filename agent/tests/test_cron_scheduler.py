import unittest

from Mojing.agent.background.cron_scheduler import CronScheduler


class _Repo:
    def __init__(self, *, fail_mark_done: bool = False) -> None:
        self.fail_mark_done = fail_mark_done
        self.released: list[str] = []
        self.done: list[str] = []
        self.next_runs: list[tuple[str, object]] = []

    async def release_stale_running(self, *, max_age_s: int) -> int:
        del max_age_s
        return 0

    async def claim_due_jobs(self, *, limit: int) -> list[dict]:
        del limit
        return []

    async def release_claim(self, job_id: str) -> None:
        self.released.append(job_id)

    async def mark_done(self, job_id: str) -> None:
        if self.fail_mark_done:
            raise RuntimeError("mark_done failed")
        self.done.append(job_id)

    async def update_next_run(self, job_id: str, next_run) -> None:
        self.next_runs.append((job_id, next_run))


class _Sessions:
    pass


class _ActivationService:
    def __init__(self, *, fail: bool = False) -> None:
        self.fail = fail
        self.requests = []

    async def enqueue(self, request) -> None:
        if self.fail:
            raise RuntimeError("activation failed")
        self.requests.append(request)


def _job(**overrides) -> dict:
    job = {
        "id": "cron-1",
        "tenant_key": "tenant-1",
        "session_key": "main:tenant-1",
        "cron_type": "once",
        "task": "喝水提醒",
        "run_at": "2026-07-05 10:00:00",
    }
    job.update(overrides)
    return job


class CronSchedulerTest(unittest.IsolatedAsyncioTestCase):
    async def test_execution_failure_releases_claim_and_clears_session_guard(self) -> None:
        repo = _Repo()
        scheduler = CronScheduler(
            repo,
            _Sessions(),
            activation_service=_ActivationService(fail=True),
        )
        scheduler._running_sessions.add("main:tenant-1")

        await scheduler._run_job(_job())

        self.assertEqual(repo.released, ["cron-1"])
        self.assertEqual(repo.done, [])
        self.assertNotIn("main:tenant-1", scheduler._running_sessions)

    async def test_status_update_failure_keeps_claim_but_clears_session_guard(self) -> None:
        repo = _Repo(fail_mark_done=True)
        scheduler = CronScheduler(
            repo,
            _Sessions(),
            activation_service=_ActivationService(),
        )
        scheduler._running_sessions.add("main:tenant-1")

        await scheduler._run_job(_job())

        self.assertEqual(repo.released, [])
        self.assertNotIn("main:tenant-1", scheduler._running_sessions)

