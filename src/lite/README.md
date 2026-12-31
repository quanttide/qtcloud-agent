# qtcloud-agent-lite

量潮智能体云的**直接对话端**（轻量 Web，React + Vite；规划中，尚未建站）：打开页面就与本组织的托管实例直接对话。

业务规划见 [ROADMAP.md](ROADMAP.md)，版本批次计划见 [TODO.md](TODO.md)，变更历史见 [CHANGELOG.md](CHANGELOG.md)；当前版本、已有 tag 与缺口见根 [STATUS.md](../../STATUS.md)，固定规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)，AI 维护规则见 [AGENTS.md](../../AGENTS.md)。

## 业务范围

- **直接对话**：登录后直接进入对话窗，发消息、流式回显、多轮续聊。
- **对话对象是控制面发放的实例**：由控制面按登录身份解析本组织已发放的托管实例；界面不提供实例管理或配置。
- **会话由控制面归档**：对话会话保存在控制面，Lite 本地不存状态；只列出并可继续自己的历史会话。
- **失败直给**：未登录拒绝、配额超限、无权访问等直接给出失败提示。
- **不做管理**：不提供实例清单管理、配额用量视图、任务验收台账、审计管理、组织管理写操作；不做执行引擎；不直读本机或本地文件；不写生产任务账本；不拿夹具数据冒充真实对话。

## 工程闸门（建站后生效）

```bash
cd src/lite && npm run lint && npm test && npm run build
```

## 结构

```text
src/lite/
├── README.md
├── ROADMAP.md
├── TODO.md
└── CHANGELOG.md
```

## 其他口径

- 只经控制面 API 取数，凭身份云 JWT，不直读本地文件；v0.1 控制面单组织运行，不做租户维度。
- 当前版本、已有 tag 与缺口只写在根 [STATUS.md](../../STATUS.md)；`lite/*` tag 线在站点上线后启用（规划，尚无流水线）。
