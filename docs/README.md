# 智能体云文档

本目录是 qtcloud-agent 的文档集合，面向集成方、运行时维护者、运维、组织管理员、组织成员与开发者。文档随应用交付，不单独打 tag；产品介绍与开发指南已建稿，其余分区内容范围先登记为规划。

| 分区 | 回答什么 | 主要读者 | 内容范围 |
| :-- | :-- | :-- | :-- |
| 产品介绍 `intro/` | 为什么要有智能体云、它替谁承担哪一段、边界在哪 | 决策者、组织管理员、新参与者 | [产品介绍入口](intro/index.md)：定位、市场意图、边界与四类角色 |
| API 参考 `api-references/` | 控制面云 API 契约 | 集成方 | 控制面云 API 参考五组：runtimes、tasks、agents、skills、sessions |
| 运行时接入 `runtime-guide/` | 托管运行时怎么接入控制面 | 运行时维护者 | 托管运行时接入指南（组织档案投影、实例发放、任务派发与回读验收） |
| CLI 使用 `cli/` | CLI 双模怎么用 | 运维与自动化 | CLI 双模使用说明（本地模式仅开发诊断、远程模式指向控制面） |
| 组织管理员 `admin-guide/` | 组织管理员怎么看本组织 | 组织管理员 | 组织管理员指南（看板视图、实例、任务与验收台账、会话归档） |
| 成员对话 `lite-guide/` | 组织成员怎么直接与本组织实例对话 | 组织成员 | 成员对话使用指南（直接对话、多轮续聊、会话由控制面归档、失败态） |
| 开发指南 `dev-guide/` | 为什么这样分、哪些设计已丢弃、scope 边界与任务契约是什么 | 开发者与 agent | [开发指南入口](dev-guide/index.md)：[云原生设计基线](dev-guide/cloud-native.md)、[scope 边界与任务契约](dev-guide/scope-boundaries.md) |

## docs scope

`docs` 是与 `src/<端>` 并列的独立 scope，维护自己的特殊文件：

- [README.md](README.md)（本页）— 分区索引与读者边界
- [ROADMAP.md](ROADMAP.md) — 正式版规划与读者价值
- [TODO.md](TODO.md) — 预发布批次与文档任务
- [CHANGELOG.md](CHANGELOG.md) — 文档变更记录

文档内容随应用版本一起交付，不单独打 tag，`CHANGELOG.md` 记文档变更、不记版本号发布。规划口径见根 [ROADMAP.md](../ROADMAP.md) 与 [TODO.md](../TODO.md)，当前事实见 [STATUS.md](../STATUS.md)。

## 其他口径

- 正式版业务定位与规划见根 [ROADMAP.md](../ROADMAP.md)，预发布计划见 [TODO.md](../TODO.md)。
- 当前版本、已有 tag 与已知缺口只写在 [STATUS.md](../STATUS.md)。
- 长期固定规则见 [CONTRIBUTING.md](../CONTRIBUTING.md)；云原生设计基线见 [dev-guide/cloud-native.md](dev-guide/cloud-native.md)；AI 维护特殊文件的规则见 [AGENTS.md](../AGENTS.md)。
- 文档若描述尚未上线的目标设计，在开头写明状态；API 参考中尚未合入的接口单列「规划中」，不得当作可调用契约。
