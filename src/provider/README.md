# qtcloud-agent provider

量潮智能体云服务端（Go）。提供智能体注册中心对照、技能清单与会话清单，只读，不执行模型。

## 接口

| 方法 | 路径 | 说明 |
|:-----|:-----|:-----|
| `GET` | `/agents` | 当前租户的智能体清单，按文件对照本机 harness 配置 |
| `GET` | `/skills` | 当前租户登记的技能：名称与说明 |
| `GET` | `/sessions` | DSH 会话清单（按工作区分组） |
| `GET` | `/healthz` | 健康检查 |

对照语义（状态、YAML 与 JSONC 规范化、差异路径）见 [comparison/SPEC.md](../../comparison/SPEC.md)。

## 鉴权

两种凭据，满足其一即可：

| 凭据 | 头 | 说明 |
|:-----|:---|:-----|
| 服务 JWT | `Authorization: Bearer <token>` | 身份云服务账号（`client_credentials`）签发的 RS256 服务 JWT，scope 含 `agent:provider`、audience `qtcloud-agent`；应用层调用本服务时使用 |
| 用户 JWT | `Authorization: Bearer <token>` | 本地验签身份云 RS256 JWT，`tenants/<租户>.json` 判定归属与角色 |
| 过渡令牌 | `X-Qtcloud-Agent-Token` | **已弃用**。静态共享令牌，配置 `QTCLOUD_AGENT_TOKEN` 时仍接受，配齐身份云公钥后不再使用 |

租户由 `X-Qtcloud-Tenant` 指定；未带时取 `QTCLOUD_AGENT_TENANT`（默认 `default`）。服务 JWT 模式直接按声明的租户取清单（调用方已按用户凭据解析过租户）；用户 JWT 模式必须命中租户归属表，多租户缺头回 `400 tenant_required`，越权回 `403 forbidden`。服务未配置任何凭据时一律回 `503 service_unavailable`。

## 配置

| 环境变量 | 默认 | 说明 |
|:---------|:-----|:-----|
| `QTCLOUD_AGENT_ADDR` | `:8080` | 监听地址 |
| `QTCLOUD_AGENT_STORE` | `local` | `local` 直读文件系统；`oss` 走对象存储 |
| `QTCLOUD_AGENT_ROOT` | `data/profile` | 租户目录的父级；读取 `<tenant>/agents` 与 `<tenant>/skills` |
| `QTCLOUD_AGENT_TENANT` | `default` | 未带租户头时的默认租户 |
| `QTCLOUD_AGENT_TOKEN` | 无 | **已弃用**。过渡期静态服务令牌；不配则只能用 JWT |
| `QTCLOUD_AGENT_AUTH_PUBLIC_KEY` / `QTCLOUD_AGENT_AUTH_PUBLIC_KEY_PEM` | 无 | 身份云 RS256 公钥 PEM 路径或内容（容器部署用内容） |
| `QTCLOUD_AGENT_AUTH_ISSUER` / `QTCLOUD_AGENT_AUTH_AUDIENCE` | 无 | 可选用户 JWT `iss` / `aud` 校验 |
| `QTCLOUD_AGENT_AUTH_SERVICE_ISSUER` / `_AUDIENCE` / `_SCOPE` | `https://api.quanttide.com/qtcloud-auth` / `qtcloud-agent` / `agent:provider` | 服务 JWT 校验的 `iss` / `aud` / 必含 scope |
| `DSH_HOME` | `~/.dsh` | 会话数据目录（仅 `local`） |

## 存储布局

```text
<tenant>/agents/<agent>/…      智能体配置（注册中心）
<tenant>/skills/<skill>/SKILL.md  技能登记
tenants/<tenant>.json          租户成员表（用户 JWT 模式）
sessions/…                     会话清单（仅 local/oss 同桶）
```

技能正本在语境仓 `data/context/profile/skills`，同步时投影到 `<tenant>/skills`。

## 本地运行

```bash
QTCLOUD_AGENT_TOKEN=dev-token \
QTCLOUD_AGENT_ROOT=/path/to/profile \
go run ./cmd/server
```

```bash
curl -H 'X-Qtcloud-Agent-Token: dev-token' -H 'X-Qtcloud-Tenant: default' localhost:8080/agents
curl -H 'X-Qtcloud-Agent-Token: dev-token' -H 'X-Qtcloud-Tenant: default' localhost:8080/skills
```

## 测试

```bash
go test ./... -count=1
```

对照相关测试读取仓根的 `comparison/fixtures`，与 CLI 共用同一批案例。
