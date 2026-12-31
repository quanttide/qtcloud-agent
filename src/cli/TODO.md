# cli TODO（版本批次规划）

> 规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)；正式版规划见 [ROADMAP.md](ROADMAP.md)；当前状态见 [STATUS.md](../../STATUS.md)，已发布历史见 `CHANGELOG.md`。本文件只写 cli 的版本批次计划。
>
> **版本号与 tag 由用户确认；正式版准入 = 业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。**
>
> 设计基线：云原生丢弃项与替代做法见 `docs/dev-guide/cloud-native.md`。

## 预发布线（未定稿）→ v0.2 首个正式版

v0.1 还没定稿（逐批发预发布版本）：本地模式现有命令保持可用（仅开发诊断），按 v0.1.2-alpha.1 → v0.1.3-alpha.1 → v0.1.4-alpha.1 → v0.1.5-alpha.1 逐批把远程运维装上；v0.2.0 冻结双模正式契约。

| 批次 | 范围 | 出口判据 |
| :-- | :-- | :-- |
| `v0.1.2-alpha.1`（当前段，尚未定稿；0.1.0 线只有预发布 tag） | CLI 双模骨架（远程模式为生产运维路径，本批连本地替身控制面做连接自测）+ 任务模型视图（字段与 provider 侧共用一份且不含本地 pane）+ 收 `cli/v0.1.0-alpha.1` 之后从未发版的 `[Unreleased]` 改动 | 双模路由用例通过；缺凭据时远程模式拒绝而不降级本地；CLI 不落生产任务账本；本地模式现有命令输出不变；任务模型公共字段无 `pane`；`cargo fmt --check`、`cargo clippy --all-targets -- -D warnings`、`cargo test` 全绿 |
| `v0.1.3-alpha.1` | 远程模式接真实控制面（与 provider 同批）：实例与任务查询（`/runtimes`、`/tasks`、`/agents`、`/skills`、`/sessions`），按身份云 JWT 取凭据（v0.1 单组织运行，不要求租户头） | 远程模式可列实例、任务账本、档案与会话归档；无凭据 503、令牌不符 401 与服务端一致；`cargo test` 全绿 |
| `v0.1.4-alpha.1` | 远程派任务与治理视图：按工作负载身份派任务、看回执与验收结论；配额与用量查看 | 派发回执含工作负载身份（runtime id 与 attempt id / 租约）；验收结论来自控制面回读；配额与用量可查；越权被拒；`cargo test` 全绿 |
| `v0.1.5-alpha.1` | 与 Studio 看板同源查询；双模功能面在 v0.1 收齐 | 远程模式与看板看到同一份实例、任务账本与配额用量；`cargo test` 全绿 |
| `v0.2.0-rc.1` | 冻结回归，只修阻塞（晋级门槛：仅修阻塞缺陷、不放新功能） | 用户发令后发布 |
| `v0.2.0` | 首个正式版，契约冻结（晋级门槛：可售契约逐条冻结 + 业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令） | 用户发令后切版本与 tag |

### v0.1.2-alpha.1 任务清单

- [x] **任务模型视图**：新增任务模型与视图，字段与 provider 侧共用同一份规格（完整字段见 `src/provider/TODO.md` 的 `v0.1.3-alpha.1` 任务模型一节）；五态为待派 / 执行中 / 待回读 / 已验收 / 失败；公共字段只认工作负载身份，不含本地 pane。
  - 对应位置：`src/cli/src/`（任务模型与状态机）
  - 可跑验收：`cd src/cli && cargo test` 覆盖创建、校验与五态流转；grep 任务模型公共字段无 `pane`；`cargo fmt --check && cargo clippy --all-targets -- -D warnings` 全绿。
- [x] **CLI 双模骨架**：新增模式开关与配置来源——远程模式为生产运维路径（指向控制面，按身份云 JWT 取凭据，不要求租户头），本批以本地替身控制面做连接自测；本地模式仅开发诊断，保留 `session list`、`session show`、`session audit`、`registry status` 现有行为；任务状态只读控制面账本，CLI 不落生产任务账本。
  - 对应位置：`src/cli/src/main.rs` 与 `src/cli/src/`
  - 可跑验收：`cd src/cli && cargo test` 双模路由用例通过；现有 `tests/fixtures/cases.json` 夹具用例 `fixtures_match_expectations` 通过；grep 生产路径没有持久化任务台账文件；`cargo test` 覆盖缺凭据时远程模式拒绝而非降级本地。
- [x] **收 0.1.0 线未发版内容**：`[Unreleased]` 中已落盘的 `registry status --json`、按 `tests/SPEC.md` 对齐的对照语义与夹具一致性测试随本批一并交付结清；不再单独发 0.1.0 正式版。
  - 对应位置：`src/cli/CHANGELOG.md`
  - 可跑验收：`cd src/cli && cargo test` 含 `fixtures_match_expectations`；`bash scripts/validate-changelog.sh` 通过；`git tag -l 'cli/v0.1.0*'` 无新增。
- [x] **工程闸门与版本边界**：版本字段（`src/cli/Cargo.toml`）与 tag 不动，由用户确认后另轮处理。
  - 对应位置：`src/cli/CHANGELOG.md`
  - 可跑验收：`cd src/cli && cargo fmt --check && cargo clippy --all-targets -- -D warnings && cargo test` 全绿；`git diff --stat` 不含 `Cargo.toml` 版本字段。

- 发布证据（2026-12-30 预发布）：tag `cli/v0.1.2-alpha.1` @ `e151dd4`；`release-cli` run `52908387352` success（GitHub Release 带 3 个平台二进制资产）；Cargo.toml 版本随发布流程改为 `0.1.2-alpha.1`。

### v0.1.3-alpha.1 范围与出口判据

范围：远程模式对接口 provider 控制面查询面（`/runtimes`、`/tasks`、`/agents`、`/skills`、`/sessions`），按身份云 JWT 取凭据（v0.1 单组织运行，不要求租户头）；失败语义与服务端一致；不引入本地降级路径。

出口判据：远程模式可列实例、任务账本、档案与会话归档；无凭据 503、令牌不符 401 各有一致失败；`cargo test` 全绿。

### v0.1.4-alpha.1 范围与出口判据

范围：远程模式按工作负载身份派任务、看回执与验收结论；配额与用量查看。

出口判据：派发回执含工作负载身份（runtime id 与 attempt id / 租约）；验收结论来自控制面回读；配额与用量可查；无权访问被拒；`cargo test` 全绿。

### v0.1.5-alpha.1 范围与出口判据

范围：与 Studio 看板同源查询，双模功能面在 v0.1 收齐；不破坏本地模式现有命令。

出口判据：远程模式与看板看到同一份实例、任务账本与配额用量；`cargo test` 全绿。

### v0.2.0-rc.1 晋级门槛

冻结回归，只修阻塞缺陷，不放新功能；release 由用户发令。

### v0.2.0 晋级门槛

双模正式契约冻结：旧本地别名与旧输出口径退出、公共契约无 pane 字段、无本地生产账本、无共享静态令牌、本地替身控制面路径停用；可售契约逐条冻结并线上回读；业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。

## 非目标

- 不做执行器、不执行模型、不自研执行引擎；不内置密钥。
- 不把本机工作配置当正本；herdr 不进云端运行时；不落生产任务账本；公共契约不带 pane；不留共享静态令牌。
- herdr 本地后端适配属开发期工具，不占版本批次、不进云端、不写进公共契约；任务规格与回读验收两种后端共用同一份。
- 不改版本字段、不打 tag、不部署（除非用户发令）。
