from __future__ import annotations

from unittest.mock import patch

from Mojing.config import (
    make_cabinet_import_url,
    make_device_command_url,
    make_device_status_url,
    make_hotgo_agent_message_base_url,
)


def test_hotgo_service_base_url_drives_all_internal_callbacks() -> None:
    with patch.dict("os.environ", {"HOTGO_SERVICE_BASE_URL": "http://hotgo-api/"}, clear=True):
        assert make_hotgo_agent_message_base_url() == "http://hotgo-api"
        assert make_device_command_url() == "http://hotgo-api/internal/agent/device-commands"
        assert make_device_status_url() == "http://hotgo-api/internal/agent/device-status"


def test_explicit_device_url_can_override_hotgo_service_base_url() -> None:
    with patch.dict(
        "os.environ",
        {
            "HOTGO_SERVICE_BASE_URL": "http://hotgo-api",
            "DEVICE_COMMAND_API_URL": "https://override.example/device/command",
        },
        clear=True,
    ):
        assert make_device_command_url() == "https://override.example/device/command"


def test_cabinet_import_url_is_derived_from_skinvault_service() -> None:
    with patch.dict("os.environ", {"SKINVAULT_SERVICE_BASE_URL": "http://skinvault-api/"}, clear=True):
        assert make_cabinet_import_url() == (
            "http://skinvault-api/api/cabinet/products/import-by-name"
        )
