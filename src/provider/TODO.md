# provider TODO（预发布版本规划）

> 规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)；正式版规划见 [ROADMAP.md](ROADMAP.md)；当前状态见 [STATUS.md](../../STATUS.md)，已发布历史见 `CHANGELOG.md`。本文件只写预发布版本计划。
>
> **版本号与 tag 由用户确认；正式版准入 = 业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。**

## 下一正式版 v0.2.0（破坏性更新，待用户发令启动预发布）

目标：provider 从只读清单升级为智能体云控制面——组织档案正本投影到托管运行时、实例发放与状态、任务分发与验收台账、会话归档与审计；按组织与身份云凭据鉴权；旧只读清单接口明确退出。

| 批次 | 范围 | 出口判据 |
| :-- | :-- | :-- |
| `v0.2.0-alpha.1`（当前段） | 任务模型与本地台账的 provider 侧契约：任务与台账的数据结构、状态机与落盘存储，与 CLI 共用同一份规格；本批不开放对外端点 | 字段与五态覆盖任务模型全部要求；单测覆盖状态机、回执校验与持久化；`gofmt -l .` 无输出、`go vet ./...`、`go test ./... -count=1` 全绿 |
| `v0.2.0-alpha.2` | provider 控制面读面（`/runtimes`、`/tasks`）与租户、身份校验（详见下方范围） | 读面按租户返回本组织实例与任务台账；租户头缺失 400、跨组织 403、无凭据 503、令牌不符 401；`go test ./... -count=1` 全绿；发布并回读 |
| `v0.2.0-alpha.3` | 接第一个托管运行时（qtcloud-pi 是托管 pi 的现成实例）：实例发放与状态、组织档案投影到实例、任务派发与回读验收、会话归档与审计读面 | 派发回执含 runtime id；回读验收由控制面执行；跨组织与越权被拒；会话归档可查、敏感串审计命中即失败；发布并回读 |
| `v0.2.0-beta.1` | 支撑 Studio 看板接 `/tasks` 与 `/runtimes`：读面与验收台账稳定、按任务可查验收结论；API 文档与跨端验收对齐 | 看板所需读面全部回读可查；`go test ./... -count=1` 全绿；发布并回读 |
| `v0.2.0-rc.1` | 只修阻塞、冻结回归（晋级门槛：仅修阻塞缺陷、回归冻结、不放新功能） | 用户发令后发布 |
| `v0.2.0` | 正式版（晋级门槛：业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令） | 用户发令后切版本与 tag |

### v0.2.0-alpha.1 任务清单

- [ ] **任务模型契约**：新增任务模型与状态机，字段按下方 `v0.2.0-alpha.2` 的「任务模型」一节；五态为待派 / 执行中 / 待回读 / 已验收 / 失败。
  - 对应位置：`src/provider/internal/task/`
  - 可跑验收：`cd src/provider && go test ./internal/task/... -count=1` 覆盖全部字段校验与五态流转；`gofmt -l .` 无输出、`go vet ./...` 全绿。
- [ ] **本地台账存储**：任务台账落盘，记录派发回执、回报与验收结论；缺 runtime 或 pane / agent / session 任一 id 不写入派成。
  - 对应位置：`src/provider/internal/task/`（存储）
  - 可跑验收：`cd src/provider && go test ./internal/task/... -count=1` 覆盖重启后记录保留、状态不回退、回执不全被拒。
- [ ] **两种后端共用一份规格**：任务规格与回读验收由托管实例与 herdr 本地开发后端共用同一份；herdr 只作本地开发后端，不进云端运行时。
  - 对应位置：`src/provider/internal/task/`、`src/provider/README.md`
  - 可跑验收：`cd src/provider && go test ./... -count=1` 含共享规格一致性用例；grep 全文无「herdr 是云端运行时」类表述。
- [ ] **既有只读行为不回归**：本批不改现有只读清单与鉴权行为，不开放新对外端点。
  - 对应位置：`src/provider/internal/`、`src/provider/cmd/server/`
  - 可跑验收：`cd src/provider && gofmt -l . && go vet ./... && go test ./... -count=1` 全绿；`git diff --stat` 不含版本字段文件（本批无版本源文件，亦不打 tag）。

### v0.2.0-alpha.2 范围与出口判据

范围：

- 控制面读面：`/runtimes`（托管实例清单与状态）、`/tasks`（任务台账与验收结论）与 `/skills` 补齐（技能清单补来源与版本钉）。
- 租户与身份校验：请求按 `X-Qtcloud-Tenant` 解析组织（单组织可省，多组织缺头 400 `tenant_required`，跨组织 403）；用户凭据本地验签身份云 RS256 JWT，服务间调用用身份云服务账号（`client_credentials`）签发的服务 JWT（scope `agent:provider`、audience `qtcloud-agent`）；未配置凭据回 503 `service_unavailable`，令牌不符回 401 `unauthorized`；旧过渡令牌 `X-Qtcloud-Agent-Token` 在本批退出。
- 任务模型（字段最小集）：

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

出口判据：读面按租户只返回本组织实例与任务台账；租户矩阵（单组织、多组织缺头、跨组织、无凭据、用户 JWT、服务 JWT）全部按上表失败码断言；回读验收用例覆盖三层远端 SHA、目录树、体例扫描与敏感串审计；`go test ./... -count=1` 全绿；发布并线上回读。

### v0.2.0-alpha.3 范围与出口判据

范围：接第一个托管运行时（qtcloud-pi 是托管 pi 的现成实例）——实例发放与状态记录；组织档案正本投影到实例（agents、skills、loops、prompts，含桶根 `metadata.json` 结构与 loops、prompts 投影）；任务派发到托管实例并回读验收；模型配额与会话归档读面。

出口判据：派发回执含 runtime id；验收结论由控制面回读给出；跨组织访问被拒；会话归档可查、敏感串审计命中即失败；`go test ./... -count=1` 全绿；发布并线上回读。

### v0.2.0-beta.1 范围与出口判据

范围：支撑 Studio 看板接 `/tasks` 与 `/runtimes`——读面与验收台账稳定，按任务可查验收结论；API 文档与跨端验收对齐。

出口判据：看板所需读面全部可查；`tests/` 跨端验收通过；`go test ./... -count=1` 全绿；发布并线上回读。

### v0.2.0-rc.1 晋级门槛

只修阻塞缺陷、冻结回归，不放新功能；release 由用户发令。

### v0.2.0 晋级门槛

业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。

## 0.x 悬挂项（来自 v0.1.2 未闭合）

v0.1.2 只有预发布 tag `provider/v0.1.2-alpha.1`，未发正式版；旧规划项逐条列事实与去向：

- **桶内投影只落了一半**：只落地 `<tenant>/agents` 与 `<tenant>/skills`；`metadata.json`、`loops`、`prompts` 未落（证据：全仓无 `metadata.json`，代码只读 `<tenant>/agents` 与 `<tenant>/skills`）。去向：并入 `v0.2.0-alpha.3` 的组织档案投影（补齐 `metadata.json`、loops、prompts）。
- **技能清单缺项**：返回名称与说明（`SKILL.md` frontmatter 的 `description`），缺来源与版本钉（证据：`src/provider/internal/skill/handler.go` 的 `Item` 仅 `Name`/`Description`）。去向：并入 `v0.2.0-alpha.2` 的 `/skills` 补齐。
- **线上回读未做**：服务尚未运营，无线上回读记录（证据：`src/provider/CHANGELOG.md` 最新条目为 `0.1.2-alpha.1`，STATUS 无运营记录）。去向：并入 `v0.2.0-alpha.2` 发布并线上回读验收。
- **过渡令牌未退出**：`X-Qtcloud-Agent-Token` 在配置 `QTCLOUD_AGENT_TOKEN` 时仍被接受，旧规划写的「仅作过渡」未收口。去向：并入 `v0.2.0-alpha.2` 的租户与身份校验（本批退出过渡令牌）。
- **Studio 接入顺延**：旧规划「接入放到 provider 版本之后」至今未做，Studio 仍直读本地文件。去向：已顺延到 `v0.2.0-beta.1`（Studio 看板接 `/tasks` 与 `/runtimes`）。

## 非目标

- 不自研执行引擎；不把本机工作配置当正本；不把 herdr 当云端运行时。
- 不做界面与看板（归 Studio）；不充当运维客户端（归 CLI）。
- 不改版本字段、不打 tag、不部署（除非用户发令）。
