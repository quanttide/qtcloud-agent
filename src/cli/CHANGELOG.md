# Changelog

本文件仅记录 **cli（量潮智能体云 CLI，Rust）** 的版本变更。

## [0.1.2-alpha.1] - 2026-12-30

### Added

- 任务模型与五态状态机（`src/cli/src/task.rs`）：字段与 provider 侧共用同一份规格，五态（待派 / 执行中 / 待回读 / 已验收 / 失败），公共字段只认工作负载身份、无本地 pane；`task view [--json]` 输出模型字段与五态
- CLI 双模骨架：`--mode local|remote`（默认 `local`）；远程模式为生产运维路径，配置取 `QTCLOUD_AGENT_PROVIDER_URL` 与 `QTCLOUD_AGENT_AUTH_TOKEN`（身份云 JWT），缺任一即拒绝且不降级本地；`--mode remote remote ping` 对控制面做连接自测（带 Bearer 请求 `/agents`，本地替身控制面用例覆盖 200 与 401）
- 本地模式 `registry status`（含 `--json`）、`session list/show/audit` 行为不变；`fixtures_match_expectations` 夹具用例继续通过
- `registry status --json`：输出与 provider 同形状的机器可读报告
- `tests/` 夹具一致性测试，与 provider 读同一份 `cases.json`

### Changed

- 本批收结 `cli/v0.1.0-alpha.1` 之后的未发版内容（`registry status --json`、按 `tests/SPEC.md` 对齐的对照语义与夹具一致性测试），不再单独发 0.1.0 正式版；`Cargo.toml` 版本字段与 tag 未动
- `registry status` 按 `tests/SPEC.md` 与 provider 对齐：文档跳过、YAML 结构比较、解析失败判 `unknown` 并带原因、问题数按文件计、输出差异路径
- 不再汇总「本地自定义文件」；新增 `saphyr` 依赖（YAML 1.2）

## [0.1.0-alpha.1] - 2026-11-20

首个 alpha。命令面围绕「会话取用」与「注册中心对照」两件事，其余历史命令已删。

### Added

- `session list`：按会话记录时的 `cwd` 判定归属，默认只列当前目录（含子目录）的会话，`--cwd` 换目录、`--all` 不筛、`--agent` 限定 harness、`--json` 机器读；
- `session show <id>`：跨 harness 按 id 查会话详情，给 agent、cwd、消息数、体积、最后活动与存储位置；
- `session audit <路径>`：只读扫描目录或文件，按六类（密钥形态、邮箱、人名、部署域名、桶名、家目录路径）计数，命中即退出码 1；
- `registry status`：对照注册中心与本机 agent 配置，未知 agent 单列「无法比较」，文件名按 stem 加扩展名族对齐（`.json` 与 `.jsonc` 一族），本地自定义文件默认汇总一行、`--verbose` 展开；
- 会话 reader 覆盖 dsh、pi、opencode、hermes 四家存储，读出来统一成同一记录形状；
- 退出码约定：0 有结果或一致、1 无匹配或有差异、2 用法错、3 数据源读不到；
- CI `release-cli`：`cli/*` tag 触发，检查版本与 CHANGELOG，跑 fmt、test、clippy 严格门禁与 `cargo publish --dry-run`，出三平台二进制挂到 Release，再推 crates.io。

### Changed

- 默认注册中心路径改为 `data/profile/default/agents`，provider 的默认路径同步修正；
- 退出码不再一律返回 0。

### Removed

- `dsh status`、`dsh sessions`、`dsh config` 三个子命令。
