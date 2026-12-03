#!/bin/bash
set -euo pipefail

# 若未配置 Redis，则在容器内后台启动 Redis。
# Redis 仅用于 Agent 内部 RuntimeTask worker 调度/缓存/锁；外部异步工具事件走 Kafka。
if [ -z "${REDIS_URL:-}" ]; then
    echo "[entrypoint] 未检测到 REDIS_URL，启动内置 Redis..."
    redis-server --daemonize yes --bind 127.0.0.1
fi

# 生产环境启动 Uvicorn（ workers 建议按 CPU 核数调整，示例用 1 方便日志查看 ）
exec uvicorn Mojing.api.server:app \
    --host 0.0.0.0 \
    --port 8000 \
    --workers "${UVICORN_WORKERS:-1}" \
    --log-level "${LOG_LEVEL:-info}"
