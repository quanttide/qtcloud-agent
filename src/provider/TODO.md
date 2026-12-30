# provider TODO（版本批次规划）

> 规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)；正式版规划见 [ROADMAP.md](ROADMAP.md)；当前状态见 [STATUS.md](../../STATUS.md)，已发布历史见 `CHANGELOG.md`。本文件只写 provider 的版本批次计划。
>
> **版本号与 tag 由用户确认；正式版准入 = 业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。**

## v0.1 渐进线（未定稿）→ v0.2 收口线

v0.1 还没定稿：现有只读清单与鉴权调用方保持可用，按 v0.1.2 → v0.1.3 → v0.1.4 → v0.1.5 逐批把能力装上；v0.2.0 一次做破坏性收口。

| 批次 | 范围 | 出口判据 |
| :-- | :-- | :-- |
| `v0.1.2`（当前段，尚未定稿；已有预发布 tag `provider/v0.1.2-alpha.1`） | 收口 v0.1.2 线 + 任务模型与本地台账：补齐桶内投影（`metadata.json`、`loops`、`prompts`）、技能清单补来源与版本钉、过渡令牌退出、线上回读；任务模型、状态机与本地台账落盘（本批不开放对外接口） | 投影结构与技能缺项补齐；旧过渡令牌不再被接受；任务模型字段与五态、回执校验、持久化单测全绿；`gofmt -l .` 无输出、`go vet ./...`、`go test ./... -count=1` 全绿 |
| `v0.1.3` | 控制面查询接口（`/runtimes`、`/tasks`）、租户与身份校验、任务模型对外契约、回读验收由控制面执行 | 按租户返回本组织实例与任务台账；租户头缺失 400、跨组织 403、无凭据 503、令牌不符 401；回读验收用例覆盖三层远端 SHA、目录树、体例扫描与敏感串审计；`go test ./... -count=1` 全绿 |
| `v0.1.4` | 接第一个托管运行时（qtcloud-pi 是托管 pi 的现成实例）：实例发放与状态、组织档案投影到实例、任务派发与回读验收、模型配额与会话归档审计 | 派发回执含 runtime id；回读验收由控制面执行；跨组织与越权被拒；会话归档可查、敏感串审计命中即失败；`go test ./... -count=1` 全绿 |
| `v0.1.5` | 支撑 Studio 看板与 CLI 远程模式对接、验收台账可按任务查；API 文档与跨端验收对齐 | 看板与 CLI 所需查询面全部可查；`tests/` 跨端验收通过；`go test ./... -count=1` 全绿 |
| `v0.2.0-rc.1` | 冻结回归，只修阻塞（晋级门槛：仅修阻塞缺陷、不放新功能） | 用户发令后发布 |
| `v0.2.0` | 破坏性收口正式版（晋级门槛：业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令） | 用户发令后切版本与 tag |

### v0.1.2 任务清单

原 v0.1.2 未闭合项（桶内投影、技能清单缺项、线上回读、过渡令牌退出、Studio 接入）已分别并入本表与后续批次，不再另列。

- [ ] **桶内投影补齐**：落地 `<tenant>/loops`、`<tenant>/prompts` 与桶根 `metadata.json` 结构（描述组织与结构，不做鉴权）。
  - 对应位置：`src/provider/internal/store/`、`src/provider/README.md`
  - 可跑验收：`cd src/provider && go test ./... -count=1` 含投影结构与 `metadata.json` 用例；`grep -rn metadata.json src/provider` 有命中；README 存储布局列出 loops、prompts 与 metadata。
- [ ] **技能清单补来源与版本钉**：技能清单条目在名称与说明之外，补出来源与版本钉（读 `SKILL.md` frontmatter）。
  - 对应位置：`src/provider/internal/skill/`、`src/provider/internal/skill/handler.go`
  - 可跑验收：`cd src/provider && go test ./internal/skill/... -count=1` 覆盖来源与版本钉字段；`go vet ./...` 全绿。
- [ ] **过渡令牌退出**：不再接受 `X-Qtcloud-Agent-Token` / `QTCLOUD_AGENT_TOKEN` 路径，只认身份云用户 JWT 与服务 JWT；未配置凭据回 503、令牌不符回 401。
  - 对应位置：`src/provider/internal/auth/`、`src/provider/cmd/server/`
  - 可跑验收：`cd src/provider && go test ./internal/auth/... ./cmd/server/... -count=1` 覆盖旧令牌被拒与无凭据 503；README 鉴权一节移除过渡令牌。
- [ ] **任务模型与本地台账**：新增任务模型、状态机与本地台账落盘；字段按 `v0.1.3`「任务模型」一节；五态为待派 / 执行中 / 待回读 / 已验收 / 失败；缺 runtime 或 pane / agent / session 任一 id 不算派成。
  - 对应位置：`src/provider/internal/task/`
  - 可跑验收：`cd src/provider && go test ./internal/task/... -count=1` 覆盖全部字段校验、五态流转、回执不全被拒、重启后记录保留。
- [ ] **线上回读**：发布（用户发令后）对健康检查与凭据矩阵做真实回读，结果写进 `CHANGELOG.md`；发布前不把本项写成已完成。
  - 对应位置：`src/provider/CHANGELOG.md`
  - 可跑验收：CHANGELOG 有日期与状态码的回读记录；无记录时本项保持未勾。
- [ ] **工程闸门与版本边界**：版本字段与 tag 不动（当前 provider 无版本源文件）；本批改动记入 `CHANGELOG.md`。
  - 对应位置：`src/provider/CHANGELOG.md`、`src/provider/README.md`
  - 可跑验收：`cd src/provider && gofmt -l . && go vet ./... && go test ./... -count=1` 全绿；`git tag -l` 无新增。

### v0.1.3 范围与出口判据

范围：

- 控制面查询接口：`/runtimes`（托管实例清单与状态）与 `/tasks`（任务台账与验收结论）。
- 租户与身份校验：请求按 `X-Qtcloud-Tenant` 解析组织（单组织可省，多组织缺头 400 `tenant_required`，跨组织 403）；用户凭据本地验签身份云 RS256 JWT，服务间调用用身份云服务账号（`client_credentials`）签发的服务 JWT（scope `agent:provider`、audience `qtcloud-agent`）；未配置凭据回 503 `service_unavailable`，令牌不符回 401 `unauthorized`。
- 任务模型（对外契约的最小字段集）：

| 字段 | 含义 |
| :-- | :-- |
| `id` | 任务唯一标识 |
| 一句话目的 | 这单要达成的业务结果 |
| 目标仓与层位 | 目标仓库与层位（子模块 / 父仓 / 根仓） |
| 允许改的路径 | 本次允许改动的路径范围 |
| 禁止项 | 本单不得触碰的内容 |
| 验收 checks | 验收要跑的检查 |
| 目标 | 托管实例的 workspace 或本地后端的一个 pane |
| 状态 | 待派 / 执行中 / 待回读 / 已验收 / 失败 |
| 派发回执 | runtime，或 pane / agent / session 三个 id；缺一不算派成 |
| 回报 | 执行端交回的现场结果 |
| 验收结论 | 控制面回读验收后的结论 |

- 回读验收由控制面执行：三层远端 SHA 对本地 HEAD、目录树、体例扫描、敏感串审计；不采信执行端自报的全绿。

出口判据：查询面按租户只返回本组织实例与任务台账；租户矩阵（单组织、多组织缺头、跨组织、无凭据、用户 JWT、服务 JWT）按上表失败码断言；回读验收用例覆盖三层远端 SHA、目录树、体例扫描与敏感串审计；`go test ./... -count=1` 全绿；发布并线上回读。

### v0.1.4 范围与出口判据

范围：接第一个托管运行时（qtcloud-pi 是托管 pi 的现成实例）——实例发放与状态记录；组织档案正本投影到实例（agents、skills、loops、prompts）；任务派发到托管实例并回读验收；模型配额与会话归档、审计查询。

出口判据：派发回执含 runtime id；验收结论由控制面回读给出；跨组织访问被拒；会话归档可查、敏感串审计命中即失败；`go test ./... -count=1` 全绿；发布并线上回读。

### v0.1.5 范围与出口判据

范围：支撑 Studio 看板与 CLI 远程模式对接——查询面与验收台账稳定，按任务可查验收结论；API 文档与跨端验收对齐；v0.1 功能面在此齐活，仍不破坏现有只读清单调用方。

出口判据：看板与 CLI 所需查询面全部可查；`tests/` 跨端验收通过；`go test ./... -count=1` 全绿；发布并线上回读。

### v0.2.0-rc.1 晋级门槛

冻结回归，只修阻塞缺陷，不放新功能；release 由用户发令。

### v0.2.0 晋级门槛

破坏性收口：旧只读对照语义与旧字段退出、旧路径清理、租户与身份校验覆盖全部接口；业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。

## 非目标

- 不自研执行引擎；不把本机工作配置当正本；不把 herdr 当云端运行时。
- 不做界面与看板（归 Studio）；不充当运维客户端（归 CLI）。
- v0.1 期间不做破坏性变更；不改版本字段、不打 tag、不部署（除非用户发令）。
