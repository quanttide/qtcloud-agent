# 贡献指南（qtcloud-agent）

本文件放本仓长期适用的固定规则；[ROADMAP.md](ROADMAP.md) 与各 scope `ROADMAP.md` 只写业务结果与正式版规划，[TODO.md](TODO.md) 与各 scope `TODO.md` 只写预发布版本计划，不再重复这些规则。

## 1. 文档分工（固定）

- **ROADMAP 只写正式版**：业务定位、为谁创造价值、每个正式版交付的可感知业务结果、验收与非目标。不写预发布批次、不写实现任务、不写字段与端点。
- **TODO 只写预发布**：按 `v<目标正式版>-alpha.N → alpha.N → beta.1 → rc.1 → v<目标正式版>` 排版本号；只把当前 alpha 段写成可勾选任务（每条带对应位置与可跑验收），后续段只写范围与出口判据；不重列已发布历史（历史见各 scope `CHANGELOG.md`）。
- **STATUS 只写现状**：各端当前磁盘版本、已有 tag、已知缺口集中写在仓根 `STATUS.md`。ROADMAP/TODO 不写现状，只链接它；STATUS 不写未来计划。
- **根目录只引用，不复制**：根 `ROADMAP.md`、根 `TODO.md` 只做应用级索引，指向各 scope（`src/<端>`、`docs/`、`tests/`）的 ROADMAP/TODO。
- **六个 scope 并列**：`src/cli`、`src/provider`、`src/studio`、`src/site`、`docs/`、`tests/` 各自维护 README、ROADMAP、TODO、CHANGELOG；site 走自己的 `site/*` tag 线；docs 随应用交付，不单独打 tag，CHANGELOG 记文档变更；tests 只放跨端验收，不重复端内单测。
- **批次名只用版本号**：`v0.2.0-alpha.1` 等，不用 T1/T2 或自造阶段编号。
- **范围收窄时先改规划**：每个正式版只装一件可被使用者感知的业务结果；未建成的环节拆到下一正式版。
- **每条需求标注来源**：`现状`（今天真实发生，只作约束与问题背景，不当规格）/ `目标`（本版要达成）/ `推测`（待验证假设）。
- **每版必须有非目标**：明确不做什么；不做的事情不能悄悄出现在功能清单里。

## 2. 版本与发布

- 版本号与 tag 由用户确认；agent 不自行改版本字段（`Cargo.toml`、provider 版本源、`pubspec.yaml`）、不打 tag、不触发部署。
- 预发布序列一律用版本号说话：`v0.2.0-alpha.1 → alpha.2 → alpha.3 → beta.1 → rc.1 → v0.2.0`；不用 T1/T2 这类自造编号。预发布同样推包仓，不跳过发布流程任何一步。
- **正式版准入**：业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。五条全过才算正式版；未过只在预发布线内迭代。
- 发布与部署只经已有工作流（tag 触发或主分支触发），不手动触发；agent 不自行触发；部署类改动限主分支提交或 PR。
- **环境隔离**：prod / staging / dev 物理隔离，RDS、NAS、OSS、RAM 各自独立实例与凭据，不共用、不互指；禁止把生产凭据用于本地或测试。
- **身份与组织边界**：控制面按多租户组织隔离——请求按 `X-Qtcloud-Tenant` 解析组织（单组织可省，多组织缺租户头回 400，跨组织回 403）；用户凭据本地验签身份云 RS256 JWT，服务间调用用身份云服务账号（`client_credentials`）签发的服务 JWT（scope `agent:provider`、audience `qtcloud-agent`）；未配置凭据回 503，令牌不符回 401。组织档案正本在档案仓，机器工作配置只是采集源与投影。
- 缺陷热修占下一个 patch 号，原排在下个功能版整体顺延；已发 tag 不移动、不重打。
- 兼容增量走 `v0.1.x`；删除、改名、收紧契约与不兼容 schema 留 `v0.2.0`（用户明确要求某路径退出的除外）。

## 3. 产品固定规则

1. **定位：控制面 + 托管运行时**。托管运行时是被托管部署的 agent harness 实例（pi、hermes、dsh 等），按组织发放，带模型配额、组织档案（agents、skills、loops、prompts）与会话归档，是可对外售卖的单元。
2. **控制面职责**：组织档案正本投影到运行时、实例发放与状态、任务分发与验收台账、会话归档与审计。
3. **CLI 是运维客户端，不是执行器**：双模——本地模式直读本机（`session list`、`session show`、`session audit`、`registry status` 留在这），远程模式指向控制面（管实例、派任务、看验收）；非交互、机器可读输出、稳定退出码，不内置密钥。
4. **Studio 是组织管理看板**：组织管理员看本组织的实例、任务与验收台账、会话归档；不承载执行，不直读本机工作配置当正本。
5. **herdr 只是本地执行后端之一（开发期用）**：不进云端运行时；云端执行由托管实例承担。任务规格与回读验收两种后端共用同一份。
6. **不自研执行引擎**：harness 按第三方接入。
7. **不把本机工作配置当正本**：组织档案仓是正本，计划提交到平台；桶内与运行时是投影，不把投影当第二正本；机器配置只用于对照与采集，不反向写入档案仓。
8. **回读验收由控制面执行**：验收看三层远端 SHA 对本地 HEAD、目录树、体例扫描与敏感串审计；不采信执行端自报的全绿。

## 4. 工程闸门

- cli：`cd src/cli && cargo fmt --check && cargo clippy --all-targets -- -D warnings && cargo test`；版本与变更校验脚本 `scripts/validate-changelog.sh` 与 `scripts/validate-version.sh <tag-ref>`。
- provider：`cd src/provider && gofmt -l .`（无输出）、`go vet ./...`、`go test ./... -count=1`。
- studio：`export PATH=$HOME/flutter/bin:$PATH; cd src/studio && flutter analyze && flutter test`。
- site：`cd src/site && npm run lint && npm run build`。
- 提交推送按仓族三层（子模块 → 父仓 → 根仓）逐层执行；根仓只 `git add` 自己那条路径；提交前核对全量暂存清单，只提交本次相关路径。

## 5. 规划与记录

- 预发布完成后回填 CHANGELOG/TODO 的真实发布证据（commit、run、线上回读）；不把“计划”写成已完成。
- 当前版本、已有 tag、已知缺口只写入 `STATUS.md`；计划变更写 ROADMAP/TODO。AI 维护这些特殊文件的规则见仓根 `AGENTS.md`。
- `ROADMAP.md` 写业务和正式版，不写端点、字段与闸门命令（这些在 TODO 与 CONTRIBUTING）。
- 入仓前脱敏：人员信息（人名、邮箱、部门名）与部署敏感信息（域名、桶名、CDN、账号、密钥）一律移除或改写。
