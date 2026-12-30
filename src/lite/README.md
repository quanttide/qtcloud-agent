# qtcloud-agent-lite

量潮智能体云的**组织成员使用端**（轻量 Web，React + Vite；规划中，尚未建站）。

业务规划见 [ROADMAP.md](ROADMAP.md)，版本批次计划见 [TODO.md](TODO.md)，变更历史见 [CHANGELOG.md](CHANGELOG.md)；当前版本、已有 tag 与缺口见根 [STATUS.md](../../STATUS.md)，固定规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)，AI 维护规则见 [AGENTS.md](../../AGENTS.md)。

## 业务范围

- **用本组织的实例**：只看到本组织已发放给自己的托管运行时实例；看不到其他组织。
- **把请求交给实例**：在页面里选实例、把一句话或一单任务交出去；派发回执与验收结论来自控制面，不采信执行端自报。
- **看会话归档与配额用量**：只读自己的会话归档筛选与配额用量视图。
- **不做管理**：发放实例、设置配额、审计管理在 Studio 与 CLI；Lite 不承载组织管理写操作，不做执行引擎，不直读本机，不写生产任务账本。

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

- 只经控制面 API 取数，显式组织头与身份云凭据，不直读本地文件、不留缺省租户。
- 当前版本、已有 tag 与缺口只写在根 [STATUS.md](../../STATUS.md)；`lite/*` tag 线在站点上线后启用（规划，尚无流水线）。
