# Mojing V0-V2 HotGo Skeleton

This document records the first-loop HotGo skeleton for Mojing V0-V2.

## Runtime Checks

- `GET /health`: process liveness. It returns service name, version, and `status=ok`.
- `GET /ready`: traffic readiness. It checks DB and Redis. MQ is checked only when `mojing.mq.enabled=true`; when disabled it is reported as `skipped`, so base HotGo startup is not blocked by Kafka.
- `GET /version`: service name and HotGo version.

## Configuration

The sample config is `server/manifest/config/config.example.yaml`.

Mojing-specific keys:

- `mojing.mq.enabled`: enables the external-service status consumer paths.
- `mojing.mq.driver`: current business MQ driver is `kafka`.
- `mojing.mq.skinAnalysis.topic`: defaults to `skin_analysis`.
- `mojing.mq.skinAnalysis.events`: full Kafka event names consumed by HotGo, normally `skin_analysis.accepted/progress/completed/failed/cancelled`.
- `mojing.mq.skinAnalysis.consumerGroup`: HotGo consumer group, for example `hotgo-consumer-local`.
- `mojing.mq.skinVault.topic`: defaults to `skincare_cabinet`.
- `mojing.mq.skinVault.events`: full Kafka event names consumed by HotGo, normally `skincare_cabinet.accepted/progress/completed/failed/cancelled`.
- `mojing.mq.skinVault.consumerGroup`: HotGo consumer group for SkinVault status events, for example `hotgo-skinvault-consumer-local`.
- `queue.kafka.address`: Kafka broker addresses used by the HotGo status worker.
- `queue.kafka.version`: Kafka protocol version, for example `2.0.0`.
- `queue.kafka.securityProtocol`: `PLAINTEXT`, `SASL_PLAINTEXT`, `SSL`, or `SASL_SSL`.
- `queue.kafka.saslMechanism`: optional SASL mechanism, including `PLAIN`, `SCRAM-SHA-256`, and `SCRAM-SHA-512`.
- `queue.kafka.sslCaLocation` and `queue.kafka.sslVerify`: optional TLS trust configuration for managed Kafka.
- `mojing.centrifuge.apiUrl` and `mojing.centrifuge.apiKey`: future Centrifuge HTTP publish adapter configuration.
- `mojing.legacyJavaFallback.enabled` and `mojing.legacyJavaFallback.baseUrl`: rollback target for routes that are not migrated to HotGo yet.

When `mojing.mq.enabled=true`, the default GoFrame database must point at the PostgreSQL database that contains the `backend` schema created by `docs/执行规范/决策文件夹/16-backend-schema-12-15建表执行SQL.sql`.

Do not commit real secrets. Local `server/manifest/config/config.yaml` is ignored by git and can be copied from `config.example.yaml`.

## MQ State Ingress

HotGo registers Kafka status consumers for external-service result topics. The consumer parses the common MQ envelope and handles:

- `skin_analysis.accepted`
- `skin_analysis.progress`
- `skin_analysis.completed`
- `skin_analysis.failed`
- `skin_analysis.cancelled`
- `skincare_cabinet.accepted`
- `skincare_cabinet.progress`
- `skincare_cabinet.completed`
- `skincare_cabinet.failed`
- `skincare_cabinet.cancelled`

The handler records `trace_id`, `msg_id`, `task_id`, `event_type`, `status`, `stage`, `sequence`, `error_code`, and preserves unknown `extra` fields.

Default consumer registration is controlled by `mojing.mq.enabled`. Kafka does not use lifecycle tags; HotGo filters status messages by the envelope/header `event_type` values listed in each service config. Tests can still construct the consumer directly through `NewSkinAnalysisStateConsumer` or `NewServiceStatusIngress`.

## Backend Schema Projection

The runtime worker uses `PostgresStateRecorder` for the first vertical slice:

- `backend.mq_consumed_messages`: claims each `consumer_name + idempotency_key` before side effects and records `succeeded` or `ignored`.
- `backend.backend_tasks`: upserts the user-visible task read model for `accepted/progress/completed/failed/cancelled`.
- `backend.notifications`: inserts terminal task notifications for `completed/failed/cancelled`.
- `backend.mq_outbox_messages`: reserved for HotGo producer-side reliable publishing. The status consumer does not write fake outbox rows.

The backend schema keeps internal row IDs as UUID, but MQ/business identifiers from envelopes are stored as varchar/string values: `msg_id`, `user_id`, `task_id`, and optional `session_id/message_id/content_id/render_view_id` are preserved exactly as received. A DB write error leaves the Kafka offset uncommitted so the broker can redeliver after recovery.

SkinVault status events are projected with `service_domain=skinvault` and `task_type=skincare_cabinet`; completed events create a `task_completed` notification whose action opens the projected backend task.

## Centrifuge Publisher Port

`internal/logic/mojingpush` defines the publish port and a fake Centrifuge adapter. The fake adapter supports success, failure, retry attempts, and metrics counters. A real Centrifuge HTTP adapter should implement the same port later.

## Rollback

To keep HotGo running while avoiding the new MQ path, set:

```yaml
mojing:
  mq:
    enabled: false
```

To route unfinished business paths back to the old Java/RuoYi service, keep `mojing.legacyJavaFallback.enabled=true` and point `mojing.legacyJavaFallback.baseUrl` at the old service. Route-level fallback wiring should use this config instead of hardcoding the old host.
