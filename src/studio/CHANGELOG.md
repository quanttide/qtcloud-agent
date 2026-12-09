# CHANGELOG

## [0.1.0] - 2026-08-21

### Added

- 首版：注册中心与会话浏览 UI（Flutter Web）；provider 与认证地址经 `--dart-define`（`PROVIDER_BASE_URL` / `AUTH_BASE_URL`）注入，UI 不暴露编辑入口
- 部署：`studio/*` tag 触发 `deploy-studio.yml`，构建产物上传 OSS 静态桶 → CDN（`studio.agent.cloud.quanttide.com`）
