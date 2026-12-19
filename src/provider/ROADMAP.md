# provider ROADMAP

qtcloud-agent provider（`src/provider/`，Go）。当前版本 `0.1.1`：只读的注册中心对照与会话清单——`GET /api/agents` 按文件比对组织档案仓与本机 harness 配置（`ok` / `diff` / `missing` / `skip` / `unknown`），`GET /api/sessions` 读 DSH 数据目录，`GET /healthz`；数据源 `local`（默认，直读档案仓与 `~/.dsh`）与 `oss` 双驱动；无鉴权、无租户。服务尚未实际运营，路径调整直接在预发布里做。

## v0.1.2：静态资源的组织化——按组织取用档案与技能，路径去掉 /api 前缀

组织是主体：每个组织一份档案（`agents` 配置、`skills`、`loops`、`prompts`）。组织档案仓是正本，计划提交到平台；机器上的工作配置是采集源与投影。provider 把组织档案投影到组织自己的桶，对外提供只读清单与对照结果；写入只发生在档案仓更新后的同步动作，provider 不提供在线编辑。

### 做

| 项 | 验收 |
|:---|:-----|
| 路径去前缀 | `/api/agents`、`/api/sessions` 改为 `/agents`、`/sessions`；`/healthz` 不变 |
| 组织维度 | 请求按 `X-Qtcloud-Tenant` 解析组织；单组织可省、多组织缺头回 `400 tenant_required`、跨组织回 `403`；清单只含当前组织 |
| 身份校验 | 用户凭据本地验签身份云 RS256 JWT，沿用 owner / admin / member 角色；服务间调用用身份云服务账号（`client_credentials`）签发的服务 JWT（scope `agent:provider`、audience `qtcloud-agent`），`X-Qtcloud-Agent-Token` 仅作过渡；未配置凭据回 `503 service_unavailable`，令牌不符回 `401 unauthorized` |
| 桶内投影 | 组织档案镜像到自有桶：`<tenant>/agents/<agent>/…`、`<tenant>/skills/<skill>/…`、`<tenant>/loops/…`、`<tenant>/prompts/…`；桶根 `metadata.json` 记组织与结构，只描述结构，不做鉴权 |
| 技能清单 | `GET /skills` 列当前组织登记的技能（正本在语境仓 `data/context/profile/skills`，同步时投影到桶 `skills/`）：名称、说明、来源与版本钉；正文默认不返回 |
| 对照结果 | 保留 `GET /agents` 的差异语义，只报文件状态与结构差异，不回传配置正文；无本机映射的 harness 单列「无法比较」 |
| 会话清单 | `GET /sessions` 保留现状：已实现，只改路径，不改变返回形状 |
| 健康检查 | `GET /healthz` 保留 |

### 不做

- 不提供在线写面：改配置、装技能、启停技能都由档案仓更新后同步，provider 不收写入请求；
- 不扩展会话能力：`GET /sessions` 只改路径，不做归档、提炼与增删，原始会话不进默认读面；
- 不调用 pi / hermes，不做模型执行，也不把配置下发到本机。

### 下线项

| 下线项 | 替代 |
|:-------|:-----|
| `/api/agents`、`/api/sessions` 前缀 | `/agents`、`/sessions` |
| 单一全局注册中心（所有调用者共用 `data/profile/default/agents` 一份） | 按租户取用，`X-Qtcloud-Tenant` 决定清单 |
| 无鉴权的读面 | 带凭据的读面 |

### 约束

- 组织档案仓是正本，计划提交到平台；桶内是投影，provider 不把桶当第二正本；
- 机器配置是采集源，只用于对照，不反向写入档案仓；
- Lite 与 Studio 本版不改，接入放到 provider 版本之后；
- 应用层（qtcloud provider）只读本服务清单，不改配置、不装技能、不归档会话。

## 验证

```bash
cd src/provider && gofmt -l . && go vet ./... && go test ./... -count=1
```

线上验收（`provider/v0.1.2` 之后）：

- 带身份云凭据与 `X-Qtcloud-Tenant` 调 `GET /agents`、`GET /skills`，只看到当前组织的条目；
- 多组织缺租户头回 `400`，跨组织回 `403`，未配置服务令牌回 `503`；
- `GET /sessions` 返回形状与 `0.1.1` 一致，旧 `/api/*` 路径回 `404`。
