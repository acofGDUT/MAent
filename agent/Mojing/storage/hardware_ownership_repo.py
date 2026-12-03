"""Resolve immutable ownership for hardware-originated conversation turns."""

from __future__ import annotations

from dataclasses import dataclass

from Mojing.storage.database import Database
from Mojing.storage.postgres_database import PostgresDatabase


@dataclass(frozen=True, slots=True)
class HardwareOwnership:
    device_id: str
    owner_user_id: str
    binding_id: str


class HardwareOwnershipRepository:
    """Read the active server-side binding for a device.

    Hardware callers are deliberately not trusted to provide an owner.  The
    returned binding is captured once at ingress and remains immutable for the
    whole turn, including media, assistant replies, and Kafka notifications.
    """

    def __init__(self, db: Database | PostgresDatabase) -> None:
        self._db = db

    async def resolve_active(self, device_id: str) -> HardwareOwnership | None:
        device_id = str(device_id or "").strip()
        if not device_id:
            return None
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                """
                SELECT b.device_id::text AS device_id,
                       b.user_id::text AS owner_user_id,
                       b.id::text AS binding_id
                FROM backend.user_device_bindings b
                WHERE b.device_id::text = $1
                  AND b.status = 'active'
                  AND b.deleted = false
                ORDER BY b.bound_at DESC, b.created_at DESC
                LIMIT 1
                """,
                device_id,
            )
        if row is None:
            return None
        return HardwareOwnership(
            device_id=str(row["device_id"]),
            owner_user_id=str(row["owner_user_id"]),
            binding_id=str(row["binding_id"]),
        )


__all__ = ["HardwareOwnership", "HardwareOwnershipRepository"]
