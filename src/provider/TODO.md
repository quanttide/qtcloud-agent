# provider TODO（版本批次规划）

> 规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)；正式版规划见 [ROADMAP.md](ROADMAP.md)；当前状态见 [STATUS.md](../../STATUS.md)，已发布历史见 `CHANGELOG.md`。本文件只写 provider 的版本批次计划。
>
> **版本号与 tag 由用户确认；正式版准入 = 业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。**
>
> 设计基线：云原生丢弃项与替代做法见 `docs/dev-guide/cloud-native.md`。

## 预发布线（未定稿）→ v0.2 首个正式版

v0.1 还没定稿（逐批发预发布版本）、不承诺接口兼容（服务尚未运营、无外部调用方）：v0.1 控制面按单组织运行，不做租户维度（租户隔离待 v0.1 验收后重排）；v0.1.2-alpha.2 做地基并把旧只读接口（`/agents`、`/skills`、`/sessions`）保留路径重新设计、退出旧静态令牌，v0.1.3-alpha.1 交单组织最早最小可售闭环，v0.1.4-alpha.1 补配额与用量及治理，v0.1.5-alpha.1 支撑客户端与交付面；v0.2.0 冻结可售契约。

| 批次 | 范围 | 出口判据 |
| :-- | :-- | :-- |
| `v0.1.2-alpha.2`（当前段，尚未定稿；同批上一号 `provider/v0.1.2-alpha.1` 已发，内容为旧只读接口与租户设计，本批接续用 alpha.2，已发 tag 不重打） | 控制面地基并切掉遗留：`/agents`、`/skills`、`/sessions` 保留路径重新设计（不再直读本机目录或可变桶目录，不再做本机配置对照；改读版本化档案包与会话归档正本，`/skills` 补来源与版本钉）、旧静态令牌退出（只认身份云用户 JWT 与服务 JWT）、请求不再按租户维度取数（v0.1 单组织运行）；任务模型与状态外置账本（数据库/对象存储，含租约与幂等）；版本化不可变档案包（`metadata.json`、agents、skills、loops、prompts）与控制器对账，并用最小本地假运行时按 digest 消费验证；存活/就绪探针与指标日志追踪；发布拆离（不在应用发布流水线跑 terraform）；线上回读 | 三个接口保留可访问且数据源为档案包/会话归档正本（不读本机目录或可变桶目录）；无凭据 503、令牌不符 401；旧静态令牌被拒；不要求租户头、不因缺租户头报错；任务模型字段与五态、回执、租约、幂等单测全绿；档案包按 digest 可拉取并被假运行时消费、控制器对账用例通过；`/livez`、`/readyz`、指标端点可访问；发布 workflow 无 `terraform apply`；`gofmt -l .` 无输出、`go vet ./...`、`go test ./... -count=1` 全绿 |
| `v0.1.3-alpha.1` | **单组织最早最小可售闭环**：接第一个托管运行时（qtcloud-pi 是托管 pi 的现成实例）——实例发放与状态；档案包按 digest 投影到实例；控制面查询面（新增 `/runtimes`、`/tasks`；`/agents`、`/skills`、`/sessions` 接真数据）；任务按工作负载身份派发并回读验收；会话归档可查 | 单个组织跑通「发实例 → 投影 → 派一单任务 → 回执含工作负载身份（runtime id 与 attempt id / 租约）→ 控制面回读验收（三层远端 SHA、目录树、体例扫描、敏感串审计）→ 会话归档可查」；查询面只返回当前已发放组织的实例；匿名被拒；`go test ./... -count=1` 全绿；发布并线上回读 |
| `v0.1.4-alpha.1` | 配额、用量与治理：按组织与实例的模型配额与限流；用量计量与读面；会话归档审计查询（敏感串审计命中即失败）；验收账本按任务可查；运行时生命周期（发放、停用、状态） | 配额可设可限、用量可查、超限被拒；凭据矩阵（无凭据、用户 JWT、服务 JWT、令牌不符）全过；审计命中即失败；按任务可查验收结论；`go test ./... -count=1` 全绿；发布并线上回读 |
| `v0.1.5-alpha.1` | 客户端与交付面支撑：看板与 CLI 远程模式所需查询面稳定；验收账本与归档读面收口；API 文档与跨端验收对齐；v0.1 功能面在此齐活 | 看板与 CLI 所需查询面全部可查；v0.1 可售能力项逐条有实现与验收；`tests/` 跨端验收通过；`go test ./... -count=1` 全绿；发布并线上回读 |
| `v0.2.0-rc.1` | 冻结回归，只修阻塞（晋级门槛：仅修阻塞缺陷、不放新功能） | 用户发令后发布 |
| `v0.2.0` | 首个正式版，契约冻结（晋级门槛：可售契约逐条冻结并线上回读 + 业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令） | 用户发令后切版本与 tag |

### v0.1.2-alpha.2 任务清单

- [x] **`/agents`、`/skills`、`/sessions` 保留路径重新设计与身份收敛**：三个接口不下线、不 404、保留原路径：`/agents` 不再做「注册中心 vs 本机配置对照」（该能力归 CLI 本地模式 `registry status`），改为按组织档案正本（版本化不可变档案包）列出已落地 agents 与版本/digest；`/skills` 不再读 `<tenant>/skills` 桶目录，改为读档案包里的 skills 并补来源与版本钉；`/sessions` 不再直读 `sessions/` 目录或 `~/.dsh`，改为读会话归档正本（外置归档）。不再接受 `X-Qtcloud-Agent-Token` / `QTCLOUD_AGENT_TOKEN`，只认身份云用户 JWT（本地验签 RS256）与服务 JWT（`client_credentials`，scope `agent:provider`、audience `qtcloud-agent`）；未配置凭据回 503，令牌不符回 401；v0.1 按单组织运行，不做租户维度（不要求 `X-Qtcloud-Tenant`，也不因缺租户头报错；原 `QTCLOUD_AGENT_TENANT` 默认值分支与租户过滤退场）；README 同步。
  - 对应位置：`src/provider/cmd/server/`、`src/provider/internal/agent/`、`src/provider/internal/skill/`、`src/provider/internal/session/`、`src/provider/internal/auth/`、`src/provider/internal/config/`、`src/provider/README.md`
  - 可跑验收：`cd src/provider && go test ./internal/agent/... ./internal/skill/... ./internal/session/... ./internal/auth/... ./cmd/server/... -count=1` 覆盖 `/agents`、`/skills`、`/sessions` 三个路由仍返回 200 且数据源为档案包与会话归档正本；grep 生产路径无 `ListDir("sessions")`、无 `tenant + "/skills"`、无本机目录对照；无凭据 503、令牌不符 401、旧静态令牌被拒、不带租户头可访问；`grep -rn "QTCLOUD_AGENT_TOKEN" src/provider --include='*.go'` 无命中；README 鉴权一节只剩两种 JWT。
- [x] **任务模型与状态外置账本**：任务模型字段按 `v0.1.3-alpha.1`「任务模型」一节；五态为待派 / 执行中 / 待回读 / 已验收 / 失败；账本外置到数据库或对象存储（文件驱动仅测试夹具），带版本号、租约、幂等键；回执认工作负载身份（runtime id 与 attempt id / 租约），本地后端适配层把 pane 等本地 id 归一化后上报，不进公共字段。
  - 对应位置：`src/provider/internal/task/`
  - 可跑验收：`cd src/provider && go test ./internal/task/... -count=1` 覆盖字段校验、五态流转、回执不全被拒、租约与幂等、换实例后账本仍在；grep 生产路径没有本地文件账本，文件驱动仅出现在测试夹具。
- [x] **版本化不可变档案包与最小消费验证**：组织档案做成版本化、按 digest 标识的不可变包（含 `metadata.json` 结构说明与 agents、skills、loops、prompts），控制器持续对账；本批用最小本地假运行时按 digest 拉取并回报在位版本，不让包无消费方空转；不再靠一次性同步脚本，也不让可变桶目录当正本。
  - 对应位置：`src/provider/internal/store/`、`src/provider/internal/archive/`、`src/provider/README.md`
  - 可跑验收：`cd src/provider && go test ./... -count=1` 含档案包 digest、`metadata.json`、agents/skills/loops/prompts、控制器对账与假运行时消费用例；`grep -rn "metadata.json" src/provider` 命中；实现里没有一次性同步脚本路径；README 存储布局写明按 digest 拉取。
- [x] **可观测性基线**：`/healthz` 保留，新增独立存活探针 `/livez`、就绪探针 `/readyz`（依赖可用性判定）、指标端点、结构化日志与链路追踪；可用性不以 `/healthz` 为准。
  - 对应位置：`src/provider/cmd/server/main.go`、`src/provider/internal/observability/`
  - 可跑验收：`cd src/provider && go test ./... -count=1` 覆盖 `/livez`、`/readyz`、指标端点与依赖不可用时就绪不通过；grep 源码含 `livez`、`readyz`、metrics、trace 标识。
- [x] **发布拆离基础设施**：应用发布 workflow 只发布不可变镜像/制品；基础设施独立声明式收敛，不在 `provider/*` tag 触发的应用发布 job 里执行 `terraform apply`。
  - 对应位置：`.github/workflows/deploy-provider.yml`、`manifests/terraform/`
  - 可跑验收：`grep -n "terraform apply" .github/workflows/deploy-provider.yml` 无命中；workflow 的 tag 路径只剩门禁与镜像/制品发布；基础设施变更有独立入口且不绑定应用 tag。
- [ ] **线上回读**：发布（用户发令后）对存活/就绪、指标与凭据矩阵做真实回读，结果写进 `CHANGELOG.md`；发布前不把本项写成已完成。
  - 对应位置：`src/provider/CHANGELOG.md`
  - 可跑验收：CHANGELOG 有日期与状态码的回读记录；无记录时本项保持未勾。
- [x] **工程闸门与版本边界**：版本字段与 tag 不动（当前 provider 无版本源文件）；本批改动记入 `CHANGELOG.md`。
  - 对应位置：`src/provider/CHANGELOG.md`、`src/provider/README.md`
  - 可跑验收：`cd src/provider && gofmt -l . && go vet ./... && go test ./... -count=1` 全绿；`git tag -l` 无新增。

- 发布证据（2026-12-30 预发布）：tag `provider/v0.1.2-alpha.2` @ `53dcf94`；Deploy Provider run `52908354124` success（质量门禁 + 镜像构建推送）。应用发布已拆离基础设施：tag 不再执行 Terraform apply，FC 未换镜像，线上回读仍待（本项保持未勾）。

## 0.x 悬挂项（来自 provider/v0.1.2-alpha.1 未闭合）

同批只有预发布 tag `provider/v0.1.2-alpha.1`（本批接续号 `v0.1.2-alpha.2`，已发 tag 不移动、不重打），未发正式版；旧规划项逐条列事实与去向：

- **桶内投影只落了一半**：只落地 `<tenant>/agents` 与 `<tenant>/skills`；`metadata.json`、`loops`、`prompts` 未落（证据：代码里无 `metadata.json`，只读 `<tenant>/agents` 与 `<tenant>/skills`）。去向：不再补旧桶目录；`/agents`、`/skills` 在 `v0.1.2-alpha.2` 重设计为读版本化不可变档案包（`metadata.json`、agents、skills、loops、prompts 统一承载）。
- **技能清单缺项**：返回名称与说明（`SKILL.md` frontmatter 的 `description`），缺来源与版本钉（证据：`src/provider/internal/skill/handler.go` 的 `Item` 仅 `Name`/`Description`）。去向：并入 `v0.1.2-alpha.2` 的 `/skills` 重设计（补来源与版本钉）。
- **线上回读未做**：服务尚未运营，无线上回读记录（证据：`src/provider/CHANGELOG.md` 最新条目为 `0.1.2-alpha.1`，STATUS 无运营记录）。去向：并入 `v0.1.2-alpha.2` 发布并线上回读验收。
- **过渡令牌未退出**：`X-Qtcloud-Agent-Token` 在配置 `QTCLOUD_AGENT_TOKEN` 时仍被接受，旧规划写的「仅作过渡」未收口。去向：并入 `v0.1.2-alpha.2` 身份收敛（本批退出）。
- **Studio 接入顺延**：旧规划「接入放到 provider 版本之后」至今未做，Studio 仍直读本地文件。去向：并入 `v0.1.3-alpha.1` Studio 数据层契约适配与首个托管实例真实读面（不用夹具演示）。

### v0.1.3-alpha.1 范围与出口判据

范围：

- 接第一个托管运行时（qtcloud-pi 是托管 pi 的现成实例）：实例发放与状态记录；档案包按 digest 投影到实例（agents、skills、loops、prompts，不含可变桶目录直读）。
- 控制面查询面：新增 `/runtimes`（托管实例清单与状态）、`/tasks`（任务账本与验收结论）；`/agents`、`/skills`、`/sessions` 接真数据（档案包、会话归档正本）。
- 任务按工作负载身份派发到托管实例，控制面回读验收。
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

出口判据：单个组织跑通「发实例 → 投影 → 派一单任务 → 回执 → 回读验收 → 会话归档可查」；无凭据 503、令牌不符 401 全部断言；`go test ./... -count=1` 全绿；发布并线上回读。

### v0.1.4-alpha.1 范围与出口判据

范围：按组织与实例的模型配额与限流；用量计量与读面；会话归档审计查询（敏感串审计命中即失败）；验收账本按任务可查；运行时生命周期（发放、停用、状态）。

出口判据：配额可设可限、用量可查、超限被拒；凭据矩阵全过；审计命中即失败；按任务可查验收结论；`go test ./... -count=1` 全绿；发布并线上回读。

### v0.1.5-alpha.1 范围与出口判据

范围：支撑 Studio 看板与 CLI 远程模式——查询面与验收账本稳定、按任务可查验收结论、归档与配额读面可用；API 文档与跨端验收对齐；v0.1 可售能力项逐条齐活。

出口判据：看板与 CLI 所需查询面全部可查；`tests/` 跨端验收通过；`go test ./... -count=1` 全绿；发布并线上回读。

### v0.2.0-rc.1 晋级门槛

冻结回归，只修阻塞缺陷，不放新功能；release 由用户发令。

### v0.2.0 晋级门槛

契约冻结：可售契约逐条冻结并线上回读——身份与凭据、配额与用量计量、实例发放与状态、档案包 digest 与对账、任务模型与派发回执（工作负载身份）、回读验收、会话归档与审计、探针/指标/日志/追踪；停用 v0.1 的开发期替身路径与预发布别名；业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。

## 非目标

- 不自研执行引擎；不把本机工作配置当正本；不把 herdr 当云端运行时。
- 不做界面与看板（归 Studio）；不充当运维客户端（归 CLI）。
- 不直读用户机器目录；不用本地文件作生产状态；不把本地 pane 写进公共契约；不把 NAS 当运行时状态；不在应用发布流水线里改基础设施；不靠单一 `/healthz` 做可用性判断；旧接口保留路径但语义按新口径重设计，不为旧语义保留兼容期。
- 不改版本字段、不打 tag、不部署（除非用户发令）。
