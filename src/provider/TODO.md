# provider TODO（版本批次规划）

> 规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)；正式版规划见 [ROADMAP.md](ROADMAP.md)；当前状态见 [STATUS.md](../../STATUS.md)，已发布历史见 `CHANGELOG.md`。本文件只写 provider 的版本批次计划。
>
> **版本号与 tag 由用户确认；正式版准入 = 业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。**
>
> 设计基线：云原生丢弃项与替代做法见 `docs/dev-guide/cloud-native.md`。

## v0.1 渐进线（未定稿）→ v0.2 收口线

v0.1 还没定稿：现有只读清单与鉴权调用方保持可用，按 v0.1.2 → v0.1.3 → v0.1.4 → v0.1.5 逐批把能力装上；v0.2.0 一次做破坏性收口。

| 批次 | 范围 | 出口判据 |
| :-- | :-- | :-- |
| `v0.1.2`（当前段，尚未定稿；已有预发布 tag `provider/v0.1.2-alpha.1`） | 收口 v0.1.2 线并按云原生基线打底：版本化不可变档案包（`metadata.json`、`loops`、`prompts`，控制器对账）、技能清单补来源与版本钉、过渡令牌退出与新接口强制显式租户头、任务模型与状态外置账本（数据库/对象存储，含租约与幂等）、存活/就绪探针与指标日志追踪、发布拆离（不在应用发布流水线跑 terraform）、线上回读 | 档案包按 digest 可拉取、控制器对账可测；旧过渡令牌不再被接受；任务模型字段与五态、回执、租约与幂等单测全绿；探针与指标端点可访问；发布 workflow 不再含 `terraform apply`；`gofmt -l .` 无输出、`go vet ./...`、`go test ./... -count=1` 全绿 |
| `v0.1.3` | 控制面查询接口（`/runtimes`、`/tasks`）、租户与身份校验（新接口强制显式租户头）、任务模型对外契约（按工作负载身份）、回读验收由控制面执行 | 按租户返回本组织实例与任务账本；新接口缺租户头 400、跨组织 403、无凭据 503、令牌不符 401；回读验收用例覆盖三层远端 SHA、目录树、体例扫描与敏感串审计；`go test ./... -count=1` 全绿 |
| `v0.1.4` | 接第一个托管运行时（qtcloud-pi 是托管 pi 的现成实例）：实例发放与状态、版本化档案包按 digest 投影到实例、任务按工作负载身份派发与回读验收、模型配额与会话归档审计 | 派发回执含工作负载身份（runtime id 与 attempt id / 租约）；回读验收由控制面执行；跨组织与越权被拒；会话归档可查、敏感串审计命中即失败；`go test ./... -count=1` 全绿 |
| `v0.1.5` | 支撑 Studio 看板与 CLI 远程模式对接、验收账本可按任务查；API 文档与跨端验收对齐；v0.1 功能面在此齐活 | 看板与 CLI 所需查询面全部可查；`tests/` 跨端验收通过；`go test ./... -count=1` 全绿 |
| `v0.2.0-rc.1` | 冻结回归，只修阻塞（晋级门槛：仅修阻塞缺陷、不放新功能） | 用户发令后发布 |
| `v0.2.0` | 破坏性收口正式版（晋级门槛：业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令） | 用户发令后切版本与 tag |

### v0.1.2 任务清单

原 v0.1.2 未闭合项（桶内投影、技能清单缺项、线上回读、过渡令牌退出、Studio 接入）按云原生基线改写后分别并入本表与后续批次，不再另列。

- [ ] **版本化不可变档案包与结构说明**：把组织档案做成版本化、按 digest 标识的不可变包（含 `metadata.json` 结构说明、`loops`、`prompts`），由控制器持续对账投影；不再靠一次性同步脚本，也不让可变桶目录当正本。
  - 对应位置：`src/provider/internal/store/`、`src/provider/internal/archive/`、`src/provider/README.md`
  - 可跑验收：`cd src/provider && go test ./... -count=1` 含档案包 digest、`metadata.json`、loops、prompts 与对账用例；`grep -rn "metadata.json" src/provider` 命中；实现里没有一次性同步脚本路径；README 存储布局写明按 digest 拉取。
- [ ] **技能清单补来源与版本钉**：技能清单条目在名称与说明之外，补出来源与版本钉（读 `SKILL.md` frontmatter）。
  - 对应位置：`src/provider/internal/skill/`、`src/provider/internal/skill/handler.go`
  - 可跑验收：`cd src/provider && go test ./internal/skill/... -count=1` 覆盖来源与版本钉字段；`go vet ./...` 全绿。
- [ ] **过渡令牌退出与租户头收敛**：不再接受 `X-Qtcloud-Agent-Token` / `QTCLOUD_AGENT_TOKEN` 路径，只认身份云用户 JWT 与服务 JWT；新增查询接口必须显式带 `X-Qtcloud-Tenant`（单组织也不例外）；旧只读接口的兼容期与默认租户保留到 v0.2.0 再移除，本批在 README 标注弃用。
  - 对应位置：`src/provider/internal/auth/`、`src/provider/cmd/server/`、`src/provider/README.md`
  - 可跑验收：`cd src/provider && go test ./internal/auth/... ./cmd/server/... -count=1` 覆盖旧令牌被拒、无凭据 503、新接口缺少租户头 400；README 鉴权一节移除过渡令牌并标注默认租户弃用。
- [ ] **任务模型与状态外置账本**：任务模型字段按 `v0.1.3`「任务模型」一节；五态为待派 / 执行中 / 待回读 / 已验收 / 失败；账本外置到数据库或对象存储（文件驱动仅测试夹具），带版本号、租约、幂等键；回执认工作负载身份（runtime id 与 attempt id / 租约），本地后端适配层把 pane 等本地 id 归一化后上报，不进公共字段。
  - 对应位置：`src/provider/internal/task/`
  - 可跑验收：`cd src/provider && go test ./internal/task/... -count=1` 覆盖字段校验、五态流转、回执不全被拒、租约与幂等、重启/换实例后账本仍在；grep 生产路径没有本地文件账本，文件驱动仅出现在测试夹具。
- [ ] **可观测性基线**：`/healthz` 保留，新增独立存活探针 `/livez`、就绪探针 `/readyz`（依赖可用性判定）、指标端点，结构化日志与链路追踪；可用性不以 `/healthz` 为准。
  - 对应位置：`src/provider/cmd/server/main.go`、`src/provider/internal/observability/`
  - 可跑验收：`cd src/provider && go test ./... -count=1` 覆盖 `/livez`、`/readyz`、指标端点与依赖不可用时就绪不通过；grep 源码含 `livez`、`readyz`、metrics、trace 标识。
- [ ] **发布拆离基础设施**：应用发布 workflow 只发布不可变镜像/制品；基础设施独立声明式收敛，不在 `provider/*` tag 触发的应用发布 job 里执行 `terraform apply`。
  - 对应位置：`.github/workflows/deploy-provider.yml`、`manifests/terraform/`
  - 可跑验收：`grep -n "terraform apply" .github/workflows/deploy-provider.yml` 无命中；workflow 的 tag 路径只剩门禁与镜像/制品发布；基础设施变更有独立入口且不绑定应用 tag。
- [ ] **线上回读**：发布（用户发令后）对存活/就绪、指标与凭据矩阵做真实回读，结果写进 `CHANGELOG.md`；发布前不把本项写成已完成。
  - 对应位置：`src/provider/CHANGELOG.md`
  - 可跑验收：CHANGELOG 有日期与状态码的回读记录；无记录时本项保持未勾。
- [ ] **工程闸门与版本边界**：版本字段与 tag 不动（当前 provider 无版本源文件）；本批改动记入 `CHANGELOG.md`。
  - 对应位置：`src/provider/CHANGELOG.md`、`src/provider/README.md`
  - 可跑验收：`cd src/provider && gofmt -l . && go vet ./... && go test ./... -count=1` 全绿；`git tag -l` 无新增。

### v0.1.3 范围与出口判据

范围：

- 控制面查询接口：`/runtimes`（托管实例清单与状态）与 `/tasks`（任务账本与验收结论）。
- 租户与身份校验：新接口强制显式 `X-Qtcloud-Tenant`（单组织也不例外；缺头 400 `tenant_required`，跨组织 403）；用户凭据本地验签身份云 RS256 JWT，服务间调用用身份云服务账号（`client_credentials`）签发的服务 JWT（scope `agent:provider`、audience `qtcloud-agent`）；未配置凭据回 503 `service_unavailable`，令牌不符回 401 `unauthorized`；旧只读接口兼容期保留到 v0.2.0。
- 任务模型（对外契约的最小字段集）：

| 字段 | 含义 |
| :-- | :-- |
| `id` | 任务唯一标识 |
| 一句话目的 | 这单要达成的业务结果 |
| 目标仓与层位 | 目标仓库与层位（子模块 / 父仓 / 根仓） |
| 允许改的路径 | 本次允许改动的路径范围 |
| 禁止项 | 本单不得触碰的内容 |
| 验收 checks | 验收要跑的检查 |
| 目标 | 托管实例的工作负载身份（runtime id 与 workspace）；本地开发后端在适配层映射，不进公共字段 |
| 状态 | 待派 / 执行中 / 待回读 / 已验收 / 失败 |
| 派发回执 | 工作负载身份（runtime id）与 attempt id / 租约；缺一不算派成；本地后端在适配层归一化本地 id 后上报 |
| 回报 | 执行端交回的现场结果 |
| 验收结论 | 控制面回读验收后的结论 |

- 回读验收由控制面执行：三层远端 SHA 对本地 HEAD、目录树、体例扫描、敏感串审计；不采信执行端自报的全绿。

出口判据：查询面按租户只返回本组织实例与任务账本；租户矩阵（强制显式租户头、跨组织、无凭据、用户 JWT、服务 JWT）按上表失败码断言；回读验收用例覆盖三层远端 SHA、目录树、体例扫描与敏感串审计；`/livez`、`/readyz` 与指标在发布回读中可用；`go test ./... -count=1` 全绿；发布并线上回读。

### v0.1.4 范围与出口判据

范围：接第一个托管运行时（qtcloud-pi 是托管 pi 的现成实例）——实例发放与状态记录；版本化档案包按 digest 投影到实例（agents、skills、loops、prompts，不含可变桶目录直读）；任务按工作负载身份派发到托管实例并回读验收；模型配额与会话归档、审计查询。

出口判据：派发回执含工作负载身份；验收结论由控制面回读给出；跨组织访问被拒；会话归档可查、敏感串审计命中即失败；`go test ./... -count=1` 全绿；发布并线上回读。

### v0.1.5 范围与出口判据

范围：支撑 Studio 看板与 CLI 远程模式对接——查询面与验收账本稳定，按任务可查验收结论；API 文档与跨端验收对齐；v0.1 功能面在此齐活，仍不破坏现有只读清单调用方。

出口判据：看板与 CLI 所需查询面全部可查；`tests/` 跨端验收通过；`go test ./... -count=1` 全绿；发布并线上回读。

### v0.2.0-rc.1 晋级门槛

冻结回归，只修阻塞缺陷，不放新功能；release 由用户发令。

### v0.2.0 晋级门槛

破坏性收口：旧只读对照语义与旧字段退出、旧路径清理、默认租户与旧接口可省租户头移除、租户与身份校验覆盖全部接口；生产路径无本地文件状态；业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。

## 非目标

- 不自研执行引擎；不把本机工作配置当正本；不把 herdr 当云端运行时。
- 不做界面与看板（归 Studio）；不充当运维客户端（归 CLI）。
- 不直读用户机器目录；不用本地文件作生产状态；不把本地 pane 写进公共契约；不把 NAS 当运行时状态；不在应用发布流水线里改基础设施；不靠单一 `/healthz` 做可用性判断。
- v0.1 期间不对现有只读清单调用方破坏性变更；不改版本字段、不打 tag、不部署（除非用户发令）。
