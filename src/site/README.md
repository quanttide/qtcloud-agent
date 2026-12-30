# 量潮智能体云介绍站（`src/site/`）

qtcloud-agent 的对外介绍单页（React + Vite 静态站）。它向访问者说明量潮智能体云是什么、解决什么问题、由哪几部分组成；代码与文案在本目录，构建产物经 `site/*` tag 触发部署流水线发布。

## scope

`site` 是与 `src/<端>` 并列的独立 scope，维护自己的特殊文件：

- [README.md](README.md)（本页）— scope 入口
- [ROADMAP.md](ROADMAP.md) — 正式版规划与读者价值
- [TODO.md](TODO.md) — 预发布批次与页面任务
- [CHANGELOG.md](CHANGELOG.md) — 变更记录与发布证据

规划口径见根 [ROADMAP.md](../../ROADMAP.md) 与 [TODO.md](../../TODO.md)，当前事实见 [STATUS.md](../../STATUS.md)，固定规则见 [CONTRIBUTING.md](../../CONTRIBUTING.md)。

## 工程闸门

```bash
cd src/site && npm run lint && npm run build
```

## 其他口径

- 站点只做对外介绍，不承载看板、管理入口或任务执行；看板归 Studio，运维归 CLI，控制面归 provider。
- 当前版本、已有 tag 与已知缺口只写在根 [STATUS.md](../../STATUS.md)；已发布变更见 [CHANGELOG.md](CHANGELOG.md)。
