# AGENTS.md - qtcloud-agent

本文给 AI / agent 定**特殊文件的维护规则**；产品与工程固定规则见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 特殊文件的职责

| 文件 | 只写什么 | 不写什么 |
| :-- | :-- | :-- |
| `STATUS.md` | 已核实且有日期与证据的当前事实：各端磁盘版本、已有 tag、已知缺口 | 未来计划、尚未验证的结论、方案 |
| `ROADMAP.md`、`<scope>/ROADMAP.md`（`src/<端>`、`docs`、`tests`） | 应用/scope 定位、为谁创造价值、正式版业务结果、准入与不做 | 当前版本与 tag 事实、alpha/beta/rc 批次、端点路径、字段清单 |
| `TODO.md`、`<scope>/TODO.md`（`src/<端>`、`docs`、`tests`） | 待交付批次（预发布版本）计划、任务与出口判据 | 当前基线事实、已发布版本历史、部署证据 |
| `CONTRIBUTING.md` | 长期适用的产品、数据、文档与工程固定规则 | 当前状态、版本计划、逐任务清单 |
| `<scope>/CHANGELOG.md` | 已发布版本与文档的变更历史与发布证据；docs 随应用交付不单独打 tag，CHANGELOG 记文档变更 | 未来计划 |
| `README.md` | 项目介绍、入口、目录与文档导航 | 状态细节、任务清单 |
| `AGENTS.md` | AI 维护特殊文件的规则 | 产品规划、项目现状 |

七个 scope（`src/cli`、`src/provider`、`src/studio`、`src/site`、`src/lite`、`docs/`、`tests/`）的现状统一写在根 `STATUS.md`，不按 scope 拆 STATUS 文件。

## 写作与更新规则

1. **先分类，再落笔**：当前已发生且可核实的事实 → `STATUS.md`；正式版目标与规划 → ROADMAP；下一版本批次与任务 → TODO；长期规则 → CONTRIBUTING；已发布变更 → CHANGELOG；导航 → README。同一件事只放一处，其他文件只链接。
2. **更新顺序固定**：先 `STATUS.md` 取事实 → 再端位 `TODO.md` 排批 → 再 `ROADMAP.md` 写业务结果。没有事实依据不写业务结果；没有批次不定验收。
3. **规划轮只改文档**：只写规划时只改 `.md`，不改代码、不改版本字段（`Cargo.toml`、provider 版本源、`pubspec.yaml`）、不打 tag、不部署。
4. **ROADMAP/TODO 不写现状**：它们写当前版本、tag 只在链接里；改为链接 `[STATUS.md](STATUS.md)`。ROADMAP/TODO 不得出现“当前状态 / 现状基线”小节。
5. **STATUS 只写有证据的事实**：每条当前事实写日期与证据（命令、grep、tag、CHANGELOG 条目）。没核实的不写，计划不冒充现状；STATUS 不写未来承诺。
6. **端位 TODO 顶部写死**：版本号与 tag 由用户确认；正式版准入 = 业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。批次一律用批次基数与预发布版本号说话，不用 T1/T2 编号。
7. **冲突处理**：当前事实以 `STATUS.md` 为准，未来计划以 ROADMAP/TODO 为准，已发事实以 CHANGELOG 为准。发现互相矛盾先修 STATUS 或拆清计划/现状，不要把错误照抄到另一份。
8. **不改写历史**：已发布的 CHANGELOG 条目与历史里程碑不重写；需要更正时写新的更正记录。
9. **读后再改**：改 ROADMAP/TODO/STATUS/CONTRIBUTING 前先读 `AGENTS.md`、`STATUS.md`、`CONTRIBUTING.md` 与目标文件，不以旧对话里的摘要代替磁盘现状；版本、tag 与缺口以磁盘和实际回读为准。
10. **不越发布闸门**：AI 不自行改版本字段、不打 tag、不做部署、不跑 terraform；版本号与正式发布由用户拍板。父仓/根仓指针推送需用户明示发令。

## 禁止项

- 禁止把 herdr 写成云端运行时（herdr 只是本地执行后端之一，开发期用，云端执行由托管实例承担）。
- 禁止把自研执行引擎、把本机工作配置当正本写进任何规划。
- 禁止在 ROADMAP 中写 alpha/beta/rc 批次、端点路径与字段清单；禁止在根 TODO 复制任务清单与版本细节。
- 禁止编造已发布事实、版本号、tag 或线上回读证据。
- 禁止在规划轮改代码、改版本字段、打 tag、部署，禁止 force push。
- 禁止把人员信息、部署敏感信息写进仓。
- 禁止在文档里写其他仓或其他文件的路径引用（事实只活在一处）。
