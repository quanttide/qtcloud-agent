# tests TODO（版本批次计划）

> 本文件只写 `tests` scope 的版本批次计划；正式版规划见 [ROADMAP.md](ROADMAP.md)，当前状态见根 [STATUS.md](../STATUS.md)，变更历史见 [CHANGELOG.md](CHANGELOG.md)。tests 不单独打 tag，随应用版本交付。
>
> **版本号与 tag 由用户确认；正式版准入 = 业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。**

## v0.1 渐进线（未定稿）→ v0.2 收口线

v0.1 还没定稿：跨端验收随能力逐批建立，按 v0.1.2 → v0.1.3 → v0.1.4 → v0.1.5 推进；v0.2.0 收口为完整套件。

| 批次 | 测试范围 | 出口判据 |
| :-- | :-- | :-- |
| `v0.1.2`（当前段，尚未定稿） | provider 契约与鉴权矩阵、云原生丢弃项反例、CLI 双模行为的跨端验收夹具与命令骨架；保留现有配置对照夹具原文（`README.md`、`SPEC.md`、`fixtures/cases.json` 原样） | 跨端验收夹具与命令可跑；鉴权矩阵全组断言通过；丢弃项反例有断言（无本地生产账本、无静态令牌、发布流无 terraform）；原有夹具 32 条不回归；每个场景自备前置、可单跑 |
| `v0.1.3` | 控制面查询接口（`/runtimes`、`/tasks`）与租户、身份校验的跨端断言；CLI 远程模式对接查询接口 | 新接口缺租户头（含单组织）400、跨组织 403、无凭据 503、令牌不符 401 全部有真实断言；失败可定位到端；`/livez`、`/readyz` 与指标探针可验 |
| `v0.1.4` | 接第一个托管运行时（qtcloud-pi 是托管 pi 的现成实例）的跨端断言：实例发放与状态、按工作负载身份的任务派发回执、回读验收由控制面执行、档案包按 digest 拉取 | 派发回执含工作负载身份（runtime id 与 attempt id / 租约，无本地 pane 字段）；回读验收覆盖三层远端 SHA、目录树、体例扫描与敏感串审计；不采信执行端自报 |
| `v0.1.5` | 完整跨端闭环：provider 控制面 + CLI 双模 + Studio 看板关键流程（本组织可见、跨组织不可见） | 一条命令跑完跨端套件；全部断言来自真实组件返回或退出码；`flutter test` 侧由 studio 提供 |
| `v0.2.0-rc.1` | 冻结回归，不新增场景（晋级门槛：仅修阻塞、全套重复通过） | 用户发令后冻结 |
| `v0.2.0` | 破坏性收口正式版（晋级门槛：业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令） | 在正式候选上跑全套并与根 STATUS 一致 |

### v0.1.2 任务清单

- [ ] **跨端夹具骨架与命令**：在 `tests/` 建跨端验收命令（本地栈：provider + 组织/身份夹具，临时数据目录与随机端口），保留现有 `tests/README.md`、`tests/SPEC.md`、`tests/fixtures/cases.json` 原文，在其上新增控制面夹具目录与清单。
  - 对应位置：`tests/`（新建命令脚本与 `tests/fixtures/` 新增目录）
  - 可跑验收：`bash tests/accept-control-plane.sh`（本批新建）跑完并输出结论；`cd src/provider && go test ./internal/agent -run TestCompareConfigFixtures` 与 `cd src/cli && cargo test fixtures_match_expectations` 全绿，原有 32 条夹具不回归。
- [ ] **provider 契约与鉴权矩阵夹具**：强制显式租户头（含单组织）、跨组织、无凭据、服务 JWT 与用户 JWT 全组；只用合成组织夹具，不接生产库与真实账号。
  - 对应位置：`tests/fixtures/` 鉴权矩阵清单、`tests/accept-control-plane.sh`
  - 可跑验收：一条命令跑完矩阵；缺租户头 400、跨组织 403、无凭据 503、令牌不符 401 各有断言；越权用例有反例。
- [ ] **CLI 双模行为验收**：本地模式仅开发诊断与远程模式指向控制面的行为区分；本地模式不写生产任务账本；本地模式不因远程配置改变现有输出。
  - 对应位置：`tests/accept-control-plane.sh` 双模用例
  - 可跑验收：本地模式跑 `session list`、`session audit`、`registry status`（夹具目录）输出与现有一致且不存在持久化任务账本文件；远程模式用例在本批用本地替身控制面，未实现部分显式标注。
- [ ] **云原生丢弃项反例**：生产路径无本地文件任务账本、无缺省租户与静态令牌、应用发布流无 `terraform apply` 与 placeholder、服务有存活/就绪探针与指标；命令静态检查加运行断言。
  - 对应位置：`tests/accept-control-plane.sh`、`tests/fixtures/` 反例清单
  - 可跑验收：一条命令跑完反例：旧静态令牌被拒；新接口缺租户头 400；workflow 静态 grep 无 `terraform apply`；`/livez`、`/readyz`、指标端点响应；不依赖本地文件状态。
- [ ] **运行说明与结果记录**：运行命令与跳过条件写进 `tests/TODO.md`；本批验收结果记入 `tests/CHANGELOG.md` 的 `Unreleased`（日期与证据）。
  - 对应位置：`tests/TODO.md`、`tests/CHANGELOG.md`
  - 可跑验收：`tests/TODO.md` 含运行命令与跳过条件；`tests/CHANGELOG.md` 有本轮日期条目；`git tag -l` 无新增 tests tag。

## 运行命令与跳过条件（本批）

- 跨端验收：`bash tests/accept-control-plane.sh`（需本地 provider 可构建，临时数据目录与随机端口）。
- 跳过条件：无 Go 工具链或端口全部占用时直接失败并回报原因，不用 mock 替代被测链路。
- 现有夹具：`cd src/provider && go test ./internal/agent -run TestCompareConfigFixtures`；`cd src/cli && cargo test fixtures_match_expectations`。

### v0.1.3 范围与出口判据

范围：控制面查询接口（`/runtimes`、`/tasks`）与租户、身份校验的跨端断言；CLI 远程模式对接查询接口。

出口判据：新接口缺租户头（含单组织）400、跨组织 403、无凭据 503、令牌不符 401 全部有真实断言；探针与指标可验；失败可定位到端。

### v0.1.4 范围与出口判据

范围：qtcloud-pi 实例发放与状态、任务派发回执、控制面回读验收。

出口判据：派发回执含 runtime id；回读验收覆盖三层远端 SHA、目录树、体例扫描与敏感串审计；不采信执行端自报。

### v0.1.5 范围与出口判据

范围：provider 控制面 + CLI 双模 + Studio 看板关键流程的完整跨端闭环。

出口判据：一条命令跑完跨端套件；全部断言来自真实组件返回或退出码；Studio 侧由 `flutter test` 提供。

### v0.2.0-rc.1 晋级门槛

冻结回归，不新增场景；release 由用户发令。

### v0.2.0 晋级门槛

在正式候选上跑全套并留存证据；业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。

## 非目标

- 不在本 scope 重写 cli/provider/studio 的单元测试。
- 不使用生产 profile、真实 token、真实组织数据或线上链接。
- 不用 mock 替代被测链路；外部依赖可替代，业务结果必须来自真实组件。
- 不改版本字段、不打 tag、不部署（除非用户发令）。

## 相关

- [正式版规划](ROADMAP.md) · [变更历史](CHANGELOG.md) · [根 STATUS](../STATUS.md) · [根 TODO](../TODO.md) · [配置对照规范](SPEC.md)
