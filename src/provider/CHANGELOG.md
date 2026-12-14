# CHANGELOG

## [0.1.1] - 2026-12-14

### 变更

- 健康检查路径统一为 `GET /healthz`（原 `/health`）。

## [0.1.0] - 2026-12-09

### Added

- **HTTP API**：`GET /api/agents`（注册中心对照，文件状态 ok/diff/missing/skip/unknown）、`GET /api/sessions`（会话清单，覆盖 dsh / pi / opencode / hermes 四家存储）、`GET /health`（健康检查）
- **存储双驱动**：`QTCLOUD_AGENT_STORE` 切换 `local`（默认，直读第二大脑注册中心与 `~/.dsh`，测试友好）与 `oss`（多端共享）；对象前缀 `agents/`、`sessions/`、`storages/`
- **OSS 凭证链**：本地/CI 读 `ALIYUN_ACCESS_KEY_ID/SECRET`，FC 上由角色注入 `ALIBABA_CLOUD_ACCESS_KEY_ID/SECRET`（含 STS token，经 `oss.SecurityToken` 透传）；凭证缺失启动即失败，不带病上线
- **部署惯例**：`Dockerfile` 多阶段构建；`deploy-provider.yml`（`provider/*` tag 触发：vet/test 门禁 → ACR 镜像 → terraform apply）；`manifests/terraform/fc.tf`（FC 3.0 容器 + HTTP 触发 + 数据桶最小读写权限）
