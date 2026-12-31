# qtcloud-agent provider

量潮智能体云控制面（Go）。按组织档案正本与会话归档正本提供只读查询面，不执行模型。

## 接口

| 方法 | 路径 | 说明 |
|:-----|:-----|:-----|
| `GET` | `/agents` | 当前生效档案包里的 agents：名称、digest 与文件数（不再做本机配置对照） |
| `GET` | `/skills` | 当前生效档案包里的 skills：名称、说明、来源（source）与版本钉（version） |
| `GET` | `/sessions` | 会话归档正本（外置归档），按工作区分组 |
| `GET` | `/healthz` | 健康检查 |
| `GET` | `/livez` | 存活探针（只判进程存活） |
| `GET` | `/readyz` | 就绪探针（数据源可用且鉴权已配置） |
| `GET` | `/metrics` | Prometheus 文本指标 |

可用性判定以 `/livez` 与 `/readyz` 为准，不以 `/healthz` 为准。

## 鉴权

只认身份云凭据，满足其一即可；未配置身份云公钥时所有受保护请求回 `503 service_unavailable`，令牌缺失/无效/不符回 `401 unauthorized`：

| 凭据 | 头 | 说明 |
|:-----|:---|:-----|
| 服务 JWT | `Authorization: Bearer <token>` | 身份云服务账号（`client_credentials`）签发的 RS256 服务 JWT，scope 含 `agent:provider`、audience `qtcloud-agent` |
| 用户 JWT | `Authorization: Bearer <token>` | 本地验签身份云 RS256 用户 JWT（`QTCLOUD_AGENT_AUTH_ISSUER` / `_AUDIENCE` 配了才校验） |

v0.1 按单组织运行，不做租户维度：不要求也不校验 `X-Qtcloud-Tenant`，不读租户归属表。已退出的过渡静态令牌 `X-Qtcloud-Agent-Token` / `QTCLOUD_AGENT_TOKEN` 不再接受。

## 配置

| 环境变量 | 默认 | 说明 |
|:---------|:-----|:-----|
| `QTCLOUD_AGENT_ADDR` | `:8080` | 监听地址 |
| `QTCLOUD_AGENT_STORE` | `local` | `local` 本地目录；`oss` 走对象存储 |
| `QTCLOUD_AGENT_ROOT` | `data/agent` | 存储前缀根（档案包 `archives/`、状态 `state/`） |
| `QTCLOUD_AGENT_AUTH_PUBLIC_KEY` / `QTCLOUD_AGENT_AUTH_PUBLIC_KEY_PEM` | 无 | 身份云 RS256 公钥 PEM 路径或内容（容器部署用内容） |
| `QTCLOUD_AGENT_AUTH_ISSUER` / `QTCLOUD_AGENT_AUTH_AUDIENCE` | 无 | 可选用户 JWT `iss` / `aud` 校验 |
| `QTCLOUD_AGENT_AUTH_SERVICE_ISSUER` / `_AUDIENCE` / `_SCOPE` | `https://api.quanttide.com/qtcloud-auth` / `qtcloud-agent` / `agent:provider` | 服务 JWT 校验的 `iss` / `aud` / 必含 scope |

## 存储布局

```text
archives/current.json              当前生效档案包的版本与 digest
archives/<digest>/metadata.json    结构说明（schema、version、digest）与文件清单
archives/<digest>/agents/…         智能体
archives/<digest>/skills/…         技能（SKILL.md frontmatter 带 source 与 version）
archives/<digest>/loops/…          循环
archives/<digest>/prompts/…        提示
state/tasks/<id>.json              任务账本（五态、租约、幂等键）
state/sessions/<id>.json           会话归档正本
state/runtimes/<runtimeId>.json    运行时上报的在位档案包版本
```

档案包版本化、按 digest 标识且不可变：文件写入 `archives/<digest>/`，digest 由全部文件的路径与内容摘要按序计算；同 digest 内容不一致会被拒（`archive: immutable violation`）。运行时按 digest 拉取并回报在位版本，控制器持续对账（`archive.Reconcile`）；不再靠一次性同步脚本，也不让可变桶目录当正本。

## 本地运行

```bash
QTCLOUD_AGENT_ROOT=/path/to/state \
QTCLOUD_AGENT_AUTH_PUBLIC_KEY=/path/to/auth-pub.pem \
go run ./cmd/server
```

```bash
curl -H "Authorization: Bearer $TOKEN" localhost:8080/agents
curl -H "Authorization: Bearer $TOKEN" localhost:8080/skills
curl -H "Authorization: Bearer $TOKEN" localhost:8080/sessions
curl localhost:8080/livez
curl localhost:8080/readyz
```

## 测试

```bash
go test ./... -count=1
```

本机配置对照（`tests/SPEC.md` 与 `tests/fixtures/`）归 CLI 本地模式 `registry status`，provider 侧不再做对照用例。
