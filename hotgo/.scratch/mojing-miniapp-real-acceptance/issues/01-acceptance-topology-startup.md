# 本地验收拓扑一键启动

Status: ready-for-human

Affected repositories:

- `hotgo`
- `mojing_frontend_v1`
- `mojing_agent`
- `DeepResearch`
- `SkinDiary`
- `SkinPhotoProcessor`
- `SkinProcessor`
- `SkinVault`
- `调研/vke-from-zero-example`

## Parent

[魔镜小程序真实验收流程 PRD](../PRD.md)

## User stories covered

1-5, 23

## What to build

建立并验证一条可重复的验收启动路径：集群只启动外部服务、agent 和实时依赖，本地启动 HotGo App API 和小程序 dev/watch，且小程序构建产物连接本地 HotGo。该切片完成后，验收人员可以用一条固定命令进入正确拓扑，并能看到集群服务、本地 HotGo、小程序构建产物的健康状态。

## Acceptance criteria

- [x] 启动流程会启动或确认 VKE 中 agent、Centrifuge、DeepResearch、SkinDiary、SkinPhotoProcessor、SkinProcessor、SkinVault 均 Ready。
- [x] 启动流程会确保集群 HotGo MQ consumer 在本验收拓扑中为 0 副本或明确未参与。
- [x] 本地 HotGo 使用原生 HTTP 启动方式和配置文件运行，`/ready` 能证明 PostgreSQL、Redis 等依赖可用。
- [x] 本地小程序 dev/watch 运行并生成可由微信开发者工具打开的构建产物。
- [x] 构建产物连接本地 HotGo base URL 和当前 HotGo App API 前缀。
- [x] 启动完成后输出后续验收要用的服务入口、tmux/log 查看方式和已知注意事项。
- [x] 验收证据记录命令、关键输出和任何非阻塞告警。

## Blocked by

None - can start immediately

## Implementation notes

已提供并验证本地验收启动脚本。脚本会调用 VKE test stack，默认跳过并缩容集群 HotGo MQ consumer，然后用 tmux 启动本地 HotGo HTTP 和小程序 dev/watch。

## Evidence

- [01-03-acceptance-20260708-1455.md](../evidence/01-03-acceptance-20260708-1455.md)
