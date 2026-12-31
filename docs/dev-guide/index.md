# 开发指南（qtcloud-agent）

本指南给开发者与 agent 说明 qtcloud-agent 的结构边界、云原生设计基线与接口契约；产品口径见根 [ROADMAP.md](../../ROADMAP.md)，当前事实见 [STATUS.md](../../STATUS.md)，文档规则见根 [CONTRIBUTING.md](../../CONTRIBUTING.md)。

## 1. 架构总览

qtcloud-agent 是智能体云，由两半组成：

- **控制面**（provider 服务端）：组织档案投影、托管实例发放与状态、任务分发与验收账本、会话归档与审计（v0.1 单组织运行，不做租户维度）。
- **托管运行时**：被托管部署的 agent harness 实例（pi、hermes、dsh 等），按组织发放，带模型配额、组织档案与会话归档。

客户端与文档在控制面之外：

- **CLI**（`src/cli`）：运维客户端，不是执行器。生产运维只走远程控制面 API；本地模式只作开发诊断与本地 harness 调试。
- **Studio**（`src/studio`）：组织管理看板，只读控制面 API，不直读本地文件。
- **Lite**（`src/lite`）：组织成员与本组织的托管实例直接对话的轻量入口，只经控制面 API，不做管理功能（规划中，暂无代码）。
- **site**（`src/site`）：对外介绍单页。
- **docs / tests**：文档与跨端验收，随应用交付。

harness 按第三方接入，不自研执行引擎；herdr 只是本地开发后端，不进云端运行时。

## 2. 云原生设计基线（固定）

云原生基线按“状态外置、声明式对账、不可变制品、零信任凭据与身份、可观测、基础设施与应用发布分离”执行（多租户与租户隔离 v0.1 暂不做，待验收后重排）。逐条丢弃项与替代做法见 [cloud-native.md](cloud-native.md)。

## 3. scope 边界与契约

各 scope 的职责边界、禁止事项，以及任务模型、派发回执与回读验收契约见 [scope-boundaries.md](scope-boundaries.md)。

## 4. 阅读路线

1. 先读 [cloud-native.md](cloud-native.md)：哪些旧设计已被丢弃、为什么。
2. 再读 [scope-boundaries.md](scope-boundaries.md)：各 scope 做什么、不做什么，任务如何派发与验收。
3. 动手前读根 [CONTRIBUTING.md](../../CONTRIBUTING.md) 与 [STATUS.md](../../STATUS.md)，按目标 scope 的 `ROADMAP.md` / `TODO.md` 落批。
