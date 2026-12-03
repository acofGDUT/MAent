"""Deep report chat subagent."""

from Mojing.subagent.deep_report.agent import DeepReportSubagent
from Mojing.subagent.deep_report.context import (
    DeepReportHandoffContractAttentionProvider,
    DeepReportResultContextProvider,
    deep_report_document_provider,
)

__all__ = [
    "DeepReportHandoffContractAttentionProvider",
    "DeepReportResultContextProvider",
    "DeepReportSubagent",
    "deep_report_document_provider",
]
