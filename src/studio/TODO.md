# studio TODO（版本批次规划）

> 规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)；正式版规划见 [ROADMAP.md](ROADMAP.md)；当前状态见 [STATUS.md](../../STATUS.md)，已发布历史见 `CHANGELOG.md`。本文件只写 studio 的版本批次计划。
>
> **版本号与 tag 由用户确认；正式版准入 = 业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。**
>
> 设计基线：云原生丢弃项与替代做法见 `docs/dev-guide/cloud-native.md`。

## v0.1 渐进线（未定稿）→ v0.2 收口线

v0.1 还没定稿：看板在保留现有页面的前提下，按 v0.1.2 → v0.1.3 → v0.1.4 → v0.1.5 逐批修可用性、去本地直读、接控制面查询；v0.2.0 一次退出旧路径、收口正式契约。

| 批次 | 范围 | 出口判据 |
| :-- | :-- | :-- |
| `v0.1.2`（当前段，尚未定稿） | 看板骨架与运行时修复：修 Web 运行时崩在 `Platform._environment`；数据访问改为只经 API 的可替换接口（本批用开发期夹具替身，不进生产，不再直读本地文件）；建实例、任务、验收账本三视图与组织切换；收 `[Unreleased]` 的 hermes 配置目录修复；发布流水线拆离基础设施变更 | `flutter analyze`、`flutter test` 全绿；`flutter build web --release` 通过；`grep Platform.environment src/studio/lib` 无命中；`grep dart:io src/studio/lib/repositories` 无命中；`deploy-studio.yml` 无 `terraform apply` 与 `placeholder` |
| `v0.1.3` | 数据层按控制面查询接口（`/runtimes`、`/tasks`）契约适配，强制显式带 `X-Qtcloud-Tenant`、按身份云 JWT 取凭据；本批仍以契约夹具验证 | 数据层契约测试按失败码断言（缺租户头 400、跨组织 403、无凭据 503、令牌不符 401）；`flutter test` 全绿 |
| `v0.1.4` | 接第一个托管运行时（qtcloud-pi 是托管 pi 的现成实例）的数据视图：呈现实例状态与按工作负载身份的任务派发回执 | 契约夹具覆盖实例状态与工作负载回执显示（无本地 pane 字段）；`flutter test` 全绿 |
| `v0.1.5` | 看板接真实 `/tasks` 与 `/runtimes`：实例、任务与验收账本接控制面；组织管理员指南与看板一致 | `flutter analyze`、`flutter test` 全绿；本组织可见、跨组织不可见；`flutter build web --release` 通过 |
| `v0.2.0-rc.1` | 冻结回归，只修阻塞（晋级门槛：仅修阻塞缺陷、不放新功能） | 用户发令后发布 |
| `v0.2.0` | 破坏性收口正式版（晋级门槛：业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令） | 用户发令后切版本与 tag |

### v0.1.2 任务清单

- [ ] **修 Web 运行时崩溃**：`src/studio/lib/repositories/` 去掉 `Platform.environment` 直接读取（Web 不支持 `Platform._environment`），环境配置改为 Web 可用的注入方式。
  - 对应位置：`src/studio/lib/repositories/agent_repository.dart`、`src/studio/lib/repositories/session_repository.dart`
  - 可跑验收：`cd src/studio && flutter analyze && flutter test` 全绿；`flutter build web --release` 通过；`grep -rn Platform.environment src/studio/lib` 无命中。
- [ ] **repositories 脱离本地文件直读**：数据访问改为只经 API 的可替换数据源接口（开发期夹具替身只用于测试与本地开发，不进生产构建）；不保留 `dart:io` 直读 `data/profile` 与 `~/.dsh` 的路径。
  - 对应位置：`src/studio/lib/repositories/`、`src/studio/lib/models/`
  - 可跑验收：`cd src/studio && flutter test` 覆盖夹具数据源；`grep -rn 'dart:io' src/studio/lib/repositories` 无命中；生产构建不引用夹具替身。
- [ ] **组织管理看板骨架**：三视图（实例、任务、验收账本）与会话归档入口、组织切换；只展示本组织数据，不暴露编辑写入入口。
  - 对应位置：`src/studio/lib/main.dart` 与 `src/studio/lib/` 新视图
  - 可跑验收：`cd src/studio && flutter analyze && flutter test` 覆盖三视图导航、空态与组织切换用例。
- [ ] **收 0.1.x `[Unreleased]` 改动**：`src/studio/CHANGELOG.md` 的 `[Unreleased]`（hermes 配置目录对齐，commit `287389a`）未进任何 `studio/*` tag，不再单独发 0.1.x，随本批一并交付结清。
  - 对应位置：`src/studio/CHANGELOG.md`
  - 可跑验收：`flutter analyze && flutter test` 全绿；`src/studio/CHANGELOG.md` 该条归入本批交付记录，`git tag -l 'studio/*'` 无新增。
- [ ] **发布拆离基础设施**：`studio/*` tag 触发的发布 workflow 只构建与发布不可变制品（Web 产物与静态资源），基础设施独立声明式收敛；不再在发布 job 里跑 `terraform apply` 与 `-var image=placeholder`。
  - 对应位置：`.github/workflows/deploy-studio.yml`、`manifests/terraform/`
  - 可跑验收：`grep -nE "terraform apply|placeholder" .github/workflows/deploy-studio.yml` 无命中；tag 路径只做门禁、构建与制品发布；基础设施变更有独立入口且不绑定应用 tag。
- [ ] **工程闸门与版本边界**：`src/studio/pubspec.yaml` 版本字段与 tag 不动，由用户确认后另轮处理。
  - 对应位置：`src/studio/CHANGELOG.md`
  - 可跑验收：`export PATH=$HOME/flutter/bin:$PATH; cd src/studio && flutter analyze && flutter test` 全绿；`git diff --stat` 不含 `pubspec.yaml` 版本字段。

### v0.1.3 范围与出口判据

范围：数据层按 provider 控制面查询接口（`/runtimes`、`/tasks`）契约适配，强制显式带 `X-Qtcloud-Tenant`（单组织也不例外）、按身份云 JWT 取凭据。

出口判据：契约夹具断言缺租户头 400、跨组织 403、无凭据 503、令牌不符 401；`flutter test` 全绿。

### v0.1.4 范围与出口判据

范围：接 qtcloud-pi 实例的数据视图，呈现实例状态与按工作负载身份派发的回执（无本地 pane 字段）。

出口判据：契约夹具覆盖实例状态与工作负载回执；`flutter test` 全绿。

### v0.1.5 范围与出口判据

范围：看板接真实 `/tasks` 与 `/runtimes`；组织管理员指南与看板一致。

出口判据：`flutter analyze`、`flutter test` 全绿；本组织可见、跨组织不可见；`flutter build web --release` 通过。

### v0.2.0-rc.1 晋级门槛

冻结回归，只修阻塞缺陷，不放新功能；release 由用户发令。

### v0.2.0 晋级门槛

旧直读本地文件与旧入口彻底退出；发布不混基础设施变更；业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。

## 非目标

- 不做执行器与模型调用；不自研执行引擎；不直读本机工作配置或本地文件；不把 herdr 当云端运行时；不把 NAS 当运行时状态；不在发布流水线里改基础设施。
- 不改版本字段、不打 tag、不部署（除非用户发令）。
