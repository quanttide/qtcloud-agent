# CHANGELOG

## [Unreleased]

### Fixed

- hermes 本机配置目录改用 `~/.hermes`（原 `~/.config/hermes` 与 CLI 及本机实际布局不一致，对照恒为缺失）

## [0.1.1] - 2026-12-09

### Fixed

- 注入的 provider 地址改指 qtcloud-agent 新函数（`qtcloudent-prod-…`，仓库级变量 `PROVIDER_BASE_URL` + 回退值双落）——原回退值是模板带入的 qtcloud-secret 机密云地址（`qtcloudret-prod-…`），线上数据调用一直 401；版本三处同笔，pubspec 从 flutter 默认 `1.0.0+1` 对齐到 `0.1.1`

## [0.1.0] - 2026-08-21

### Added

- 首版：注册中心与会话浏览 UI（Flutter Web）；provider 与认证地址经 `--dart-define`（`PROVIDER_BASE_URL` / `AUTH_BASE_URL`）注入，UI 不暴露编辑入口
- 部署：`studio/*` tag 触发 `deploy-studio.yml`，构建产物上传 OSS 静态桶 → CDN（`studio.agent.cloud.quanttide.com`）
