# CHANGELOG

本文件记录 `site` scope 的变更。站点走自己的 `site/*` tag 线。

## [Unreleased]

### Added

- 2026-12-30：补建 `site` scope 的 `README.md`（按 scope 体例重写）、`ROADMAP.md`、`TODO.md` 与 `CHANGELOG.md`；原只有 Vite 模板 README，无规划与变更文件。

## [0.1.0] - 2026-08-21

### Added

- 首版对外介绍单页（React + Vite）：量潮智能体云基本介绍（分析对话 / 制作技能 / 治理观测三步与页脚「正在建设中」）；部署流水线 `.github/workflows/deploy-site.yml`（`site/*` tag 触发，构建产物上传静态桶并刷新 CDN）；tag `site/v0.1.0`（commit `4ddbc0d`）。
