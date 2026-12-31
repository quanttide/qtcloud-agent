# docs CHANGELOG

本文件记录 `docs` scope 的文档变更。文档内容随应用版本交付，不单独打 tag，`CHANGELOG` 记文档变更、不记版本号发布。当前状态与版本事实见根 [STATUS.md](../STATUS.md)。

## [Unreleased]

### Added

- 2026-12-30：全篇规划一致性梳理——根 `ROADMAP.md` 第 3 节去掉预发布批次列举，只写 v0.1 可售业务顺序与 v0.2.0 首个正式版；各 ROADMAP 正式版统一写 `v0.2.0`；`docs/TODO.md`、`tests/TODO.md` 因不单独打 tag 改按批次基数记（`v0.1.2` 起），`root TODO.md` 与 `CONTRIBUTING.md` 统一「批次基数 + `<scope>/v0.1.2-alpha.N` 预发布号」表述（`src/*` 才有预发布号）；`CONTRIBUTING.md` 工程闸门的 cli 校验脚本路径改为 `src/cli/scripts/` 下实存位置、scope 并列条注明 `src/cli` 无独立 README；`AGENTS.md` 特殊文件表与规则 6 改「待交付批次（预发布版本）」措辞；`STATUS.md` 更新 docs 建稿状态（`docs/intro/index.md`、`docs/dev-guide/`）并登记三条缺口（provider 无代码版本源、provider CHANGELOG 无 `[Unreleased]`、`src/cli` 无独立 README）；`tests/README.md` 重写为跨端验收 scope 入口并保留配置对照夹具说明；`src/cli/ROADMAP.md` 版本记录只指向 STATUS 不写现状。
- 2026-12-30：provider 当前段批次号改为 `v0.1.2-alpha.2`（`provider/v0.1.2-alpha.1` 已于 2026-12-19 发出，内容为旧只读接口与租户设计；已发 tag 不移动、不重打，同批接续下一号）。同步：`src/provider/TODO.md`（批次名、悬挂项标题与去向）、`docs/TODO.md`、`tests/TODO.md`（随 provider 批为 `v0.1.2-alpha.2`）、根 `TODO.md`（批次序列注明各端号）、`CONTRIBUTING.md`（接续递增说明与退出时点改为 `v0.1.2` 批）、`docs/dev-guide/cloud-native.md`。
- 2026-12-30：TODO 改按**预发布版本**规划（用户定）——批次名即预发布版本号：`v0.1.2-alpha.1`（当前段）→ `v0.1.3-alpha.1` → `v0.1.4-alpha.1` → `v0.1.5-alpha.1` → `v0.2.0-rc.1`，tag 形如 `<scope>/v0.1.2-alpha.1`，同批迭代 `-alpha.2` 递增；正式版只在 ROADMAP（首个 `v0.2.0`）。同步改写：根 `TODO.md`、`CONTRIBUTING.md`（文档分工与版本与发布）、`docs/TODO.md`、`tests/TODO.md`、`src/{cli,provider,studio,site,lite}/TODO.md`、`docs/dev-guide/cloud-native.md`。
- 2026-12-30：租户维度暂不做（用户定）——`v0.1` 控制面按单组织运行，不要求也不校验 `X-Qtcloud-Tenant`；租户隔离/多租户移出 v0.1，待验收后重排。身份与凭据、旧只读接口下线、旧静态令牌退出仍留 `v0.1.2`；失败码由「缺租户头 400 / 跨组织 403 / 无凭据 503 / 令牌不符 401」改为「无凭据 503 / 令牌不符 401」；跨端验收的租户矩阵改为凭据矩阵。同步改写：根 `ROADMAP.md`、`CONTRIBUTING.md`、`src/provider`、`src/cli`、`src/studio`、`src/lite`、`docs/TODO.md`、`docs/ROADMAP.md`、`docs/dev-guide/`（`index.md`、`scope-boundaries.md`、`cloud-native.md` 第 5 节）、`docs/intro/index.md`、`tests/ROADMAP.md`、`tests/TODO.md`。
- 2026-12-30：Lite 规划定位收紧为**直接对话端**（用户定）：组织成员打开页面就与本组织的托管实例直接对话（多轮续聊、会话由控制面归档、失败直给），去掉实例列表管理、配额用量视图、验收台账、审计等管理功能；`src/lite/` 四件套、根 README/ROADMAP/CONTRIBUTING、`docs/README.md`、`docs/ROADMAP.md`、`docs/TODO.md`、`docs/dev-guide/`、`docs/intro/index.md` 与 `tests/` 规划同步改写；「成员使用」改名「成员对话使用指南」。
- 2026-12-30：`docs/README.md` 分区表新增「成员使用 `lite-guide/`」行，并同步 `docs/ROADMAP.md`、`docs/TODO.md`、`docs/dev-guide/scope-boundaries.md`、`docs/intro/index.md`：补齐第七个 scope `src/lite`（组织成员使用托管运行时的轻量入口）的文档规划（成员使用指南移 `v0.1.4` 批）。
- 2026-12-30：全局规划按市场意图复评重排（文档批次与实现批对齐）：`v0.1.2` 地基批只写已实现对应章节（身份与显式租户、任务模型与回读验收契约、探针与指标）并写明旧只读接口已下线，不提前建五组接口空骨架；五组接口正式章节与接入指南移到 `v0.1.3`；配额与用量、审计、组织管理员指南移 `v0.1.4`；`v0.1.5` 收口五块。`docs/dev-guide` 与根 `CONTRIBUTING` 的租户时序改为“全部接口 `v0.1.2` 起强制显式租户头，默认租户与旧只读接口同批移除”。
- 2026-12-30：新增 `docs/intro/index.md`（产品介绍）：按智能体云市场意图写定位——组织把散在个人电脑上的智能体经验变成资产，按组织发放的托管运行时实例是售卖单元，控制面提供租户隔离、身份、配额、档案分发、任务验收与回读与会话审计；并写清边界、角色与云原生基线；`docs/README.md` 分区表与入口同步。
- 2026-12-30：新增 `docs/dev-guide/`（`index.md`、`cloud-native.md`、`scope-boundaries.md`）：按云原生原则列出需丢弃的设计与替代做法（直读本机配置、本地文件任务状态、一次性同步与可变桶目录、pane 进公共契约、缺省租户与静态令牌、发布流水线跑 terraform、单一 healthz、NAS 作运行时状态），以及各 scope 边界、任务模型与回读验收契约；`docs/README.md` 分区表与入口同步。
- 2026-12-30：建立 `docs` 独立 scope，配齐 `README.md` / `ROADMAP.md` / `TODO.md` / `CHANGELOG.md`，登记内容范围：控制面云 API 参考（runtimes、tasks、agents、skills、sessions 五组）、托管运行时接入指南、CLI 双模使用说明、组织管理员指南。文档正文尚未建稿。
