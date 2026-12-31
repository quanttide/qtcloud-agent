# qtcloud-agent 状态报告

> 更新日期：2026-12-30
> 仓库：quanttide/qtcloud-agent
> 最新提交：见 `git log -1`
> 版本记录：`src/cli/CHANGELOG.md`、`src/provider/CHANGELOG.md`、`src/studio/CHANGELOG.md`、`src/lite/CHANGELOG.md`、`src/site/CHANGELOG.md`、`docs/CHANGELOG.md`、`tests/CHANGELOG.md`
> 本文件只写当前可核实事实。正式版规划见 [ROADMAP.md](ROADMAP.md)，预发布计划见 [TODO.md](TODO.md)。

## 端位磁盘版本（逐个并列，不替用户统一版本号）

| 端位 | 版本源 | 磁盘版本（2026-12-30 核实） | 证据 |
| :-- | :-- | :-- | :-- |
| CLI (`src/cli`) | `src/cli/Cargo.toml` | `0.1.2-alpha.1` | `grep -n '^version' src/cli/Cargo.toml` 第 3 行 `version = "0.1.2-alpha.1"` |
| Provider (`src/provider`) | 无版本源文件 | 无磁盘版本字段；CHANGELOG 最新条目 `0.1.2-alpha.2` | `find src/provider -name '*version*'` 无输出；`grep -rn '0\.1\.' src/provider --include='*.go'` 无输出；`src/provider/CHANGELOG.md` 首条为 `[0.1.2-alpha.2] - 2026-12-30` |
| Studio (`src/studio`) | `src/studio/pubspec.yaml` | `0.1.1+1` | `grep -n '^version:' src/studio/pubspec.yaml` 第 19 行 `version: 0.1.1+1` |
| Lite (`src/lite`) | 无版本源（未建站） | 无磁盘版本 | `ls src/lite` 仅 `README.md` / `ROADMAP.md` / `TODO.md` / `CHANGELOG.md`（2026-12-30 立项为规划文档） |

## 已有 tag（`git tag -l`，2026-12-30 核实）

`cli/v0.1.0-alpha.1`、`cli/v0.1.2-alpha.1`、`provider/v0.1.0`、`provider/v0.1.1`、`provider/v0.1.2-alpha.1`、`provider/v0.1.2-alpha.2`、`site/v0.1.0`、`studio/v0.1.0`、`studio/v0.1.1`。

预发布发布记录（2026-12-30 推送，UTC 2026-12-31 05:25 CI 触发）：`provider/v0.1.2-alpha.2` @ `53dcf94`，Deploy Provider run `52908354124` success（质量门禁 + 镜像构建推送；应用发布已拆离，FC 未换镜像、无线上回读）；`cli/v0.1.2-alpha.1` @ `e151dd4`，release-cli run `52908387352` success（GitHub Release 带 3 个平台二进制资产）；两个 Release 均标记 prerelease。

## Scope 状态

| Scope | 版本/tag | 状态（2026-12-30 核实） |
| :-- | :-- | :-- |
| Provider (`src/provider`) | 无磁盘版本源；tag `provider/v0.1.2-alpha.2`（已发预发布） | 2026-12-30 落地 `v0.1.2-alpha.2` 地基批代码：三接口保留路径改读档案包/会话归档正本、凭据只认身份云 JWT、任务账本、不可变档案包与假运行时消费、可观测基线、发布拆离；服务尚未运营（无线上回读记录） |
| Studio (`src/studio`) | `0.1.1+1`；tags `studio/v0.1.0`、`studio/v0.1.1` | Web 运行时崩在 `Platform._environment`；repositories 直读本地文件，从未调 provider |
| CLI (`src/cli`) | `0.1.2-alpha.1`；tag `cli/v0.1.2-alpha.1` | 会话取用、审计、注册中心对照命令在位；`v0.1.2-alpha.1` 当前段已发预发布（任务模型与五态、`task view`、`--mode local|remote` 双模骨架与 `remote ping` 连接自测） |
| Site (`src/site`) | 无正式磁盘版本号（`package.json` = `0.0.0`）；tag `site/v0.1.0` | 介绍单页代码在位；本轮补建 ROADMAP/TODO/CHANGELOG（原只有模板 README） |
| Lite (`src/lite`) | 无代码、无版本、无 tag | 规划 scope 已立（README/ROADMAP/TODO/CHANGELOG，2026-12-30）；尚未建站，无部署 |
| Docs (`docs/`) | 无独立版本/tag | 已建稿：产品介绍 `docs/intro/index.md` 与开发指南 `docs/dev-guide/` 三篇；`api-references/`、`runtime-guide/`、`cli/`、`admin-guide/`、`lite-guide/` 未建 |
| Tests (`tests/`) | 无独立版本/tag | 现有配置对照夹具 32 条（`tests/fixtures/cases.json`）；跨端控制面验收未建 |

## 已知缺口（2026-12-30 核实）

- **Studio Web 运行时崩在 `Platform._environment`**：`src/studio/lib/repositories/agent_repository.dart` 与 `src/studio/lib/repositories/session_repository.dart` 直接调用 `Platform.environment`，Flutter Web 不支持该 API（证据：`grep -rn 'Platform.environment' src/studio/lib` 命中两处文件）。
- **Studio repositories 直读本地文件，从未调 provider**：`src/studio/lib/repositories/` 用 `dart:io` 直读 `data/profile` 与 `~/.dsh`；`src/studio/lib` 无 HTTP 客户端调用 provider（证据：`grep -rn 'http\|PROVIDER_BASE_URL' src/studio/lib` 无命中，`dart:io` 仅出现在两个 repository 文件）。
- **provider 服务尚未运营**：只有代码、CHANGELOG 与 `deploy-provider.yml` 流水线，无线上回读与运营记录（证据：`src/provider/CHANGELOG.md` 最新条目 `0.1.2-alpha.1`；本仓无线上回读证据）。
- **Lite 尚无代码与版本**：`src/lite/` 只有四份规划 `.md`（2026-12-30 立项），未建站、无部署、无 `lite/*` tag 与流水线（证据：`find src/lite -type f` 仅 README/ROADMAP/TODO/CHANGELOG；`git tag -l 'lite/*'` 无输出）。
- **provider 无代码版本源**：`find src/provider -iname '*version*'` 无输出；`src/provider/Dockerfile` 只用 `go build -trimpath -ldflags="-s -w"`，未注入版本变量 → 运行的服务无法自报版本，版本只活在 tag 与 `CHANGELOG.md`（证据：`grep -n ldflags src/provider/Dockerfile`）。
- **`src/cli` 无独立 README**：`ls src/cli` 只有 `CHANGELOG.md`、`ROADMAP.md`、`TODO.md`、`docs/`、`scripts/`、`src/`；入口沿用根 README 的 CLI 命令表与 `src/cli/docs/`。
- **Studio CHANGELOG 有未进 tag 的 `[Unreleased]` 条目**：`src/studio/CHANGELOG.md` 的 `[Unreleased]` 记 hermes 本机配置目录改用 `~/.hermes`（commit `287389a`），该改动未进任何 `studio/*` tag，版本字段仍为 `0.1.1+1`（证据：`git log --oneline studio/v0.1.1..HEAD -- src/studio` 包含 `287389a`；`git tag --contains 287389a` 只含 `provider/v0.1.2-alpha.1`，不含任何 `studio/*`）。

## 当前文档与规划状态

- 根 README、ROADMAP、TODO、STATUS、CONTRIBUTING、AGENTS 及 `src/cli`、`src/provider`、`src/studio`、`src/site`、`src/lite`、`docs/`、`tests/` 七个 scope 的规划文档于 2026-12-30 按控制面与托管运行时定位写入，同日多轮梳理定下：Lite 为直接对话端（无管理功能）、v0.1 控制面单组织运行不做租户维度、TODO 按预发布版本号规划（provider 当前批 `v0.1.2-alpha.2`，其余端 `v0.1.2-alpha.1`）、正式版统一写 `v0.2.0`、`/agents` `/skills` `/sessions` 保留路径重新设计（不下线）。
- 2026-12-30 已落地并发布 provider `v0.1.2-alpha.2` 地基批（tag `provider/v0.1.2-alpha.2`）与 cli `v0.1.2-alpha.1`（tag `cli/v0.1.2-alpha.1`，Cargo.toml 随发布流程改为 `0.1.2-alpha.1`）；provider 镜像已推送但 FC 未换镜像（应用发布已拆离，待基础设施收敛），故无线上回读。
