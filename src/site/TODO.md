# site TODO（版本批次规划）

> 规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)；正式版规划见 [ROADMAP.md](ROADMAP.md)；当前状态见 [STATUS.md](../../STATUS.md)，已发布历史见 `CHANGELOG.md`。本文件只写 site 的版本批次计划。
>
> **版本号与 tag 由用户确认；正式版准入 = 业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。**

## 预发布线（未定稿）→ v0.2 首个正式版

v0.1 还没定稿（逐批发预发布版本）：介绍页在保留 `site/v0.1.0` 现有页面的前提下，v0.1.2-alpha.1 一次改稿到新定位，v0.1.5-alpha.1 随定稿对齐；v0.1.3-alpha.1、v0.1.4-alpha.1 不单列站点批次，随实现事实酌改、不占版本出口；v0.2.0 收口为唯一口径。

| 批次 | 范围 | 出口判据 |
| :-- | :-- | :-- |
| `v0.1.2-alpha.1`（当前段，尚未定稿） | 介绍单页文案改稿一次到定位：控制面 + 托管运行时，按组织发放的托管实例带模型配额、组织档案与会话归档；发布流水线拆离基础设施变更；不动版本字段与 tag | `cd src/site && npm run lint && npm run build` 全绿；页面文案命中控制面与托管运行时定位词，不写端点与字段；`src/site/package.json` 版本字段未改；`deploy-site.yml` 无 `terraform apply` 与 `placeholder` |
| `v0.1.5-alpha.1` | 随 v0.1 收口与 docs 定稿对齐口径（配额、用量、审计等新增事实） | 页面与 docs 组织管理员指南、CLI 说明不冲突；`npm run lint && npm run build` 通过 |
| `v0.2.0-rc.1` | 冻结回归，只修页面错误（晋级门槛：仅修错误、冻结） | 用户发令后发布 |
| `v0.2.0` | 首个正式版（晋级门槛：业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令） | 用户发令后切版本与 tag |

### v0.1.2-alpha.1 任务清单

- [ ] **介绍单页改稿**：`src/site/src/App.tsx` 的标题、tagline、痛点、三步流程与页脚改为控制面 + 托管运行时定位（按组织发放的托管实例带模型配额、组织档案与会话归档）；只做介绍，不写端点与字段。
  - 对应位置：`src/site/src/App.tsx`
  - 可跑验收：`cd src/site && npm run lint && npm run build` 通过；grep 页面含「控制面」「托管运行时」定位词，不含 `/runtimes`、`/tasks` 等端点路径。
- [ ] **变更记录与版本边界**：本轮页面改动记入 `src/site/CHANGELOG.md` 的 `[Unreleased]`；`src/site/package.json` 版本字段与 tag 不动，由用户确认后另轮处理。
  - 对应位置：`src/site/CHANGELOG.md`
  - 可跑验收：`src/site/CHANGELOG.md` 有本轮日期条目；`git diff --stat` 不含 `src/site/package.json` 版本字段；`git tag -l 'site/*'` 无新增。
- [ ] **发布拆离基础设施**：`site/*` tag 触发的发布 workflow 只构建与发布不可变静态制品；基础设施独立声明式收敛；不再在发布 job 里跑 `terraform apply` 与 `-var image=placeholder`。
  - 对应位置：`.github/workflows/deploy-site.yml`、`manifests/terraform/`
  - 可跑验收：`grep -nE "terraform apply|placeholder" .github/workflows/deploy-site.yml` 无命中；tag 路径只做门禁、构建与制品发布；基础设施变更有独立入口且不绑定应用 tag。

### v0.1.5-alpha.1 范围与出口判据

范围：随 v0.1 收口与 docs 定稿对齐口径（配额、用量、审计等新增事实）。

出口判据：页面与 docs 组织管理员指南、CLI 说明不冲突；`npm run lint && npm run build` 通过。

### v0.2.0-rc.1 晋级门槛

冻结回归，只修页面错误；release 由用户发令。

### v0.2.0 晋级门槛

旧定位口径退出；业务结果成立 / 契约冻结 / 安全隐私 / 版本事实一致 / 用户发令。

## 非目标

- 不做看板、管理入口与任务执行；不做控制面接口。
- 不写端点、字段与内部实现；不把 herdr 写成云端运行时；不在应用发布流水线里改基础设施。
- 不单独逐批占版本出口（v0.1.3-alpha.1、v0.1.4-alpha.1 只随实现事实酌改）。
- 不改版本字段、不打 tag、不部署（除非用户发令）。
