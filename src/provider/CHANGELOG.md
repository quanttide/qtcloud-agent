# CHANGELOG

## [0.1.2-alpha.1] - 2026-12-19

### Added

- `GET /skills`：按租户列技能名称与说明（读 `SKILL.md` frontmatter）
- 服务令牌与身份云 RS256 JWT 鉴权，租户由 `X-Qtcloud-Tenant` 解析
- `src/provider/README.md`：接口、鉴权、配置与存储布局

### 修复

- `hermes` 的本机配置目录改为 `~/.hermes`（原 `~/.config/hermes` 与 CLI `agent_local_dir` 及本机实际布局不一致，对照恒为缺失）

### 变更

- 服务间凭据改为身份云服务 JWT：带 `agent:provider` scope 的 RS256 服务 token 按服务主体处理，校验 `iss`（默认 `https://api.quanttide.com/qtcloud-auth`）与 `aud`（默认 `qtcloud-agent`），租户取 `X-Qtcloud-Tenant`；`X-Qtcloud-Agent-Token` 降为过渡方案（配置 `QTCLOUD_AGENT_TOKEN` 时仍接受）；新增 `QTCLOUD_AGENT_AUTH_SERVICE_ISSUER` / `_AUDIENCE` / `_SCOPE`
- 路径去掉 `/api` 前缀：`/api/agents` → `/agents`，`/api/sessions` → `/sessions`
- 智能体与技能按租户取用：`<tenant>/agents/…`、`<tenant>/skills/…`；注册中心根改为 `QTCLOUD_AGENT_ROOT`（默认 `data/profile`）
- 配置对照按 `comparison/SPEC.md` 收紧：说明文档与其他资产不再计入差异（`skip`），解析失败判 `unknown` 并带原因，YAML 按结构比较，JSONC 识别感知字符串与转义，问题数改为按文件计，响应新增 `diffPaths` 与 `reason`
- 新增 `comparison/` 规范与跨语言夹具，provider 测试直接读取夹具
- 依赖新增 `gopkg.in/yaml.v3` v3.0.1，改用 `yaml.Node` 读取原始标量，不用库的类型推断
- 技能目录口径归一：正本在语境仓 `data/context/profile/skills`，档案仓 `default/skills` 只留指路；provider 的 `/skills` 读同步后的桶内投影

## [0.1.1] - 2026-12-14

### 变更

- 健康检查路径统一为 `GET /healthz`（原 `/health`）。

## [0.1.0] - 2026-12-09

### Added

- **HTTP API**：`GET /api/agents`（注册中心对照，文件状态 ok/diff/missing/skip/unknown）、`GET /api/sessions`（会话清单，覆盖 dsh / pi / opencode / hermes 四家存储）、`GET /health`（健康检查）
- **存储双驱动**：`QTCLOUD_AGENT_STORE` 切换 `local`（默认，直读第二大脑注册中心与 `~/.dsh`，测试友好）与 `oss`（多端共享）；对象前缀 `agents/`、`sessions/`、`storages/`
- **OSS 凭证链**：本地/CI 读 `ALIYUN_ACCESS_KEY_ID/SECRET`，FC 上由角色注入 `ALIBABA_CLOUD_ACCESS_KEY_ID/SECRET`（含 STS token，经 `oss.SecurityToken` 透传）；凭证缺失启动即失败，不带病上线
- **部署惯例**：`Dockerfile` 多阶段构建；`deploy-provider.yml`（`provider/*` tag 触发：vet/test 门禁 → ACR 镜像 → terraform apply）；`manifests/terraform/fc.tf`（FC 3.0 容器 + HTTP 触发 + 数据桶最小读写权限）
