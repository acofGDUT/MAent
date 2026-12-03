"""Explicit late bindings for application composition cycles."""

from __future__ import annotations

from typing import Generic, TypeVar


T = TypeVar("T")


class BindingHandle(Generic[T]):
    """Bind one dependency after both sides of a composition cycle exist."""

    def __init__(self, name: str) -> None:
        self._name = str(name or "dependency")
        self._value: T | None = None

    def bind(self, value: T) -> None:
        if self._value is not None and self._value is not value:
            raise RuntimeError(f"{self._name} is already bound")
        self._value = value

    def get(self) -> T | None:
        return self._value

    def require(self) -> T:
        if self._value is None:
            raise RuntimeError(f"{self._name} is not bound")
        return self._value


__all__ = ["BindingHandle"]
