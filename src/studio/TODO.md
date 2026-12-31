# studio TODO（版本批次规划）

> 规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)；正式版规划见 [ROADMAP.md](ROADMAP.md)；当前状态见 [STATUS.md](../../STATUS.md)，已发布历史见 `CHANGELOG.md`。本文件只写 studio 的版本批次计划。
>
> **版本号与 tag 由用户确认；正式版准入 = 业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。**
>
> 设计基线：云原生丢弃项与替代做法见 `docs/dev-guide/cloud-native.md`。

## 预发布线（未定稿）→ v0.2 首个正式版

v0.1 还没定稿（逐批发预发布版本）：看板按 v0.1.2-alpha.1 先止血（修崩溃、脱本地直读）→ v0.1.3-alpha.1 数据层按控制面契约适配并接首个真实实例读面 → v0.1.4-alpha.1 三视图与配额用量接真数据 → v0.1.5-alpha.1 收口；v0.2.0 冻结正式契约。

| 批次 | 范围 | 出口判据 |
| :-- | :-- | :-- |
| `v0.1.2-alpha.1`（当前段，尚未定稿） | 止血：修 Web 运行时崩在 `Platform._environment`；数据访问改为只经 API 的可替换接口（去掉 `dart:io` 直读本地文件，本批先接只读占位/健康检查，不拿夹具数据演三视图）；收 `[Unreleased]` 的 hermes 配置目录修复；发布流水线拆离基础设施变更 | `flutter analyze`、`flutter test` 全绿；`flutter build web --release` 通过；`grep Platform.environment src/studio/lib` 无命中；`grep dart:io src/studio/lib/repositories` 无命中；`deploy-studio.yml` 无 `terraform apply` 与 `placeholder`；界面不以夹具数据冒充实例与任务 |
| `v0.1.3-alpha.1` | 数据层按控制面查询面（`/runtimes`、`/tasks`、`/agents`、`/skills`、`/sessions`）契约适配，按身份云 JWT 取凭据（v0.1 单组织运行，不要求租户头）；接第一个托管实例（qtcloud-pi）的真实读面 | 契约夹具按失败码断言（无凭据 503、令牌不符 401）；真实实例数据可见；`flutter test` 全绿 |
| `v0.1.4-alpha.1` | 组织管理看板接真数据：实例、任务、验收账本三视图 + 配额与用量视图（v0.1 单组织运行，不做组织切换） | `flutter analyze`、`flutter test` 全绿；数据与当前组织一致；配额与用量显示；`flutter build web --release` 通过 |
| `v0.1.5-alpha.1` | 看板收口：管理员指南与看板逐项对上；v0.1 看板功能面齐活 | `flutter analyze`、`flutter test`、`flutter build web --release` 全绿；指南与看板一致 |
| `v0.2.0-rc.1` | 冻结回归，只修阻塞（晋级门槛：仅修阻塞缺陷、不放新功能） | 用户发令后发布 |
| `v0.2.0` | 首个正式版，契约冻结（晋级门槛：可售契约逐条冻结 + 业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令） | 用户发令后切版本与 tag |

### v0.1.2-alpha.1 任务清单

- [ ] **修 Web 运行时崩溃**：`src/studio/lib/repositories/` 去掉 `Platform.environment` 直接读取（Web 不支持 `Platform._environment`），环境配置改为 Web 可用的注入方式。
  - 对应位置：`src/studio/lib/repositories/agent_repository.dart`、`src/studio/lib/repositories/session_repository.dart`
  - 可跑验收：`cd src/studio && flutter analyze && flutter test` 全绿；`flutter build web --release` 通过；`grep -rn Platform.environment src/studio/lib` 无命中。
- [ ] **repositories 脱离本地文件直读**：数据访问改为只经 API 的可替换数据源接口（本批先接只读占位/健康检查），不保留 `dart:io` 直读 `data/profile` 与 `~/.dsh` 的路径；不把夹具数据当实例与任务展示。
  - 对应位置：`src/studio/lib/repositories/`、`src/studio/lib/models/`
  - 可跑验收：`cd src/studio && flutter test` 覆盖数据源接口；`grep -rn 'dart:io' src/studio/lib/repositories` 无命中；界面无夹具数据视图。
- [ ] **收 0.1.x `[Unreleased]` 改动**：`src/studio/CHANGELOG.md` 的 `[Unreleased]`（hermes 配置目录对齐，commit `287389a`）未进任何 `studio/*` tag，不再单独发 0.1.x，随本批一并交付结清。
  - 对应位置：`src/studio/CHANGELOG.md`
  - 可跑验收：`flutter analyze && flutter test` 全绿；`src/studio/CHANGELOG.md` 该条归入本批交付记录，`git tag -l 'studio/*'` 无新增。
- [ ] **发布拆离基础设施**：`studio/*` tag 触发的发布 workflow 只构建与发布不可变制品（Web 产物与静态资源），基础设施独立声明式收敛；不再在发布 job 里跑 `terraform apply` 与 `-var image=placeholder`。
  - 对应位置：`.github/workflows/deploy-studio.yml`、`manifests/terraform/`
  - 可跑验收：`grep -nE "terraform apply|placeholder" .github/workflows/deploy-studio.yml` 无命中；tag 路径只做门禁、构建与制品发布；基础设施变更有独立入口且不绑定应用 tag。
- [ ] **工程闸门与版本边界**：`src/studio/pubspec.yaml` 版本字段与 tag 不动，由用户确认后另轮处理。
  - 对应位置：`src/studio/CHANGELOG.md`
  - 可跑验收：`export PATH=$HOME/flutter/bin:$PATH; cd src/studio && flutter analyze && flutter test` 全绿；`git diff --stat` 不含 `pubspec.yaml` 版本字段。

### v0.1.3-alpha.1 范围与出口判据

范围：数据层按 provider 控制面查询面（`/runtimes`、`/tasks`、`/agents`、`/skills`、`/sessions`）契约适配，按身份云 JWT 取凭据（v0.1 单组织运行，不要求租户头）；接 qtcloud-pi 实例的真实读面。

出口判据：契约夹具断言无凭据 503、令牌不符 401；真实实例数据可见；`flutter test` 全绿。

### v0.1.4-alpha.1 范围与出口判据

范围：三视图（实例、任务、验收账本）与配额、用量视图接真数据（v0.1 单组织运行，不做组织切换）。

出口判据：`flutter analyze`、`flutter test` 全绿；数据与当前组织一致；配额与用量显示；`flutter build web --release` 通过。

### v0.1.5-alpha.1 范围与出口判据

范围：看板收口；组织管理员指南与看板逐项对上。

出口判据：`flutter analyze`、`flutter test`、`flutter build web --release` 全绿；指南与看板一致。

### v0.2.0-rc.1 晋级门槛

冻结回归，只修阻塞缺陷，不放新功能；release 由用户发令。

### v0.2.0 晋级门槛

开发期替身与占位路径清零；可售契约逐条冻结并线上回读；业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。

## 非目标

- 不做执行器与模型调用；不自研执行引擎；不直读本机工作配置或本地文件；不把 herdr 当云端运行时；不把 NAS 当运行时状态；不在发布流水线里改基础设施；不拿夹具数据冒充真实实例与任务。
- 不改版本字段、不打 tag、不部署（除非用户发令）。
