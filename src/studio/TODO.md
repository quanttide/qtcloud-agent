# studio TODO（预发布版本规划）

> 规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)；正式版规划见 [ROADMAP.md](ROADMAP.md)；当前状态见 [STATUS.md](../../STATUS.md)，已发布历史见 `CHANGELOG.md`。本文件只写预发布版本计划。
>
> **版本号与 tag 由用户确认；正式版准入 = 业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。**

## 下一正式版 v0.2.0（破坏性更新，待用户发令启动预发布）

目标：Studio 成为组织管理看板——按组织看托管实例与状态、任务与验收台账、会话归档；数据经控制面读面取得，不再直读本地文件；Web 端在浏览器可用。

| 批次 | 范围 | 出口判据 |
| :-- | :-- | :-- |
| `v0.2.0-alpha.1`（当前段） | 看板骨架与运行时修复：修掉 Web 运行时崩在 `Platform._environment`；repositories 不再直读本地文件，改为可替换的数据源接口（本批用本地夹具替身）；建实例、任务、验收台账三视图与组织切换 | `flutter analyze`、`flutter test` 全绿；`flutter build web --release` 通过；`grep Platform.environment src/studio/lib` 无命中；`grep dart:io src/studio/lib/repositories` 无命中 |
| `v0.2.0-alpha.2` | 数据层按控制面读面契约（`/runtimes`、`/tasks`）适配，按组织带 `X-Qtcloud-Tenant`、按身份云 JWT 取凭据；本批仍以契约夹具验证，不接线上服务 | 数据层契约测试按读写失败码断言（缺租户头 400、跨组织 403、无凭据 503、令牌不符 401）；`flutter test` 全绿 |
| `v0.2.0-alpha.3` | 接第一个托管运行时（qtcloud-pi 是托管 pi 的现成实例）的数据视图：同契约下呈现实例状态与任务派发结果 | 契约夹具覆盖实例状态与任务派发回执显示；`flutter test` 全绿 |
| `v0.2.0-beta.1` | 看板接 `/tasks` 与 `/runtimes`：实例、任务与验收台账接真实控制面读面；组织管理员指南与看板一致 | `flutter analyze`、`flutter test` 全绿；端到端覆盖本组织可见、跨组织不可见；`flutter build web --release` 通过；发布并回读 |
| `v0.2.0-rc.1` | 只修阻塞、冻结回归（晋级门槛：仅修阻塞缺陷、回归冻结、不放新功能） | 用户发令后发布 |
| `v0.2.0` | 正式版（晋级门槛：业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令） | 用户发令后切版本与 tag |

### v0.2.0-alpha.1 任务清单

- [ ] **修 Web 运行时崩溃**：`src/studio/lib/repositories/` 去掉 `Platform.environment` 直接读取（Web 不支持 `Platform._environment`），环境配置改为 Web 可用的注入方式。
  - 对应位置：`src/studio/lib/repositories/agent_repository.dart`、`src/studio/lib/repositories/session_repository.dart`
  - 可跑验收：`cd src/studio && flutter analyze && flutter test` 全绿；`flutter build web --release` 通过；`grep -rn Platform.environment src/studio/lib` 无命中。
- [ ] **repositories 脱离本地文件直读**：数据访问改为可替换的数据源接口（本批以本地夹具替身实现），不保留 `dart:io` 直读 `data/profile` 与 `~/.dsh` 的路径。
  - 对应位置：`src/studio/lib/repositories/`、`src/studio/lib/models/`
  - 可跑验收：`cd src/studio && flutter test` 覆盖夹具数据源；`grep -rn 'dart:io' src/studio/lib/repositories` 无命中。
- [ ] **组织管理看板骨架**：三视图（实例、任务、验收台账）与会话归档入口、组织切换；只展示本组织数据，不暴露编辑写入入口。
  - 对应位置：`src/studio/lib/main.dart` 与 `src/studio/lib/` 新视图
  - 可跑验收：`cd src/studio && flutter analyze && flutter test` 覆盖三视图导航、空态与组织切换用例。
- [ ] **0.1 线 Unreleased 改动随本批收口**：`src/studio/CHANGELOG.md` 的 `[Unreleased]`（hermes 配置目录对齐，commit `287389a`）未进任何 `studio/*` tag，不再单独打 0.1.x tag，随本批一并交付结清。
  - 对应位置：`src/studio/CHANGELOG.md`
  - 可跑验收：`export PATH=$HOME/flutter/bin:$PATH; cd src/studio && flutter analyze && flutter test` 全绿；`src/studio/CHANGELOG.md` 该条归入本批交付记录，`git tag -l 'studio/*'` 无新增。
- [ ] **工程闸门与版本边界**：`flutter analyze`、`flutter test` 全绿；`src/studio/pubspec.yaml` 版本字段与 tag 不动，由用户确认后另轮处理。
  - 对应位置：`src/studio/CHANGELOG.md`
  - 可跑验收：`export PATH=$HOME/flutter/bin:$PATH; cd src/studio && flutter analyze && flutter test` 全绿；`git diff --stat` 不含 `pubspec.yaml` 版本字段。

## 非目标

- 不做执行器与模型调用；不自研执行引擎；不直读本机工作配置当正本；不把 herdr 当云端运行时。
- 不改版本字段、不打 tag、不部署（除非用户发令）。
