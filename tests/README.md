# tests

qtcloud-agent 的**跨端验收** scope：控制面可售契约、CLI 双模行为、Studio 关键流程、Lite 直接对话关键流程与云原生反例，都由这里一条命令跑完。只放跨端验收，不重复端内单测。正式版规划见 [ROADMAP.md](ROADMAP.md)，待交付批次见 [TODO.md](TODO.md)，当前事实见根 [STATUS.md](../STATUS.md)。

## 现有夹具（配置对照）

`SPEC.md` 是语义规范，`fixtures/` 是 CLI 与 provider 共用的输入与预期；原样保留（provider 的 `/agents` 不再做本机配置对照，夹具在 CLI 侧不回归）。

```text
tests/
├── SPEC.md
├── README.md
├── ROADMAP.md
├── TODO.md
├── CHANGELOG.md
└── fixtures/
    ├── cases.json      # 案例清单与预期（32 条）
    ├── json/           # JSON 案例
    ├── jsonc/          # JSONC 案例
    ├── yaml/           # YAML 案例
    ├── skip/           # 非对照对象
    ├── invalid/        # 解析失败
    └── ...
```

每个案例目录放 `registry.<ext>` 与 `local.<ext>`；`local` 缺失表示本机没有该文件。新增案例：在 `fixtures/<分组>/<案例>/` 放两侧文件，在 `fixtures/cases.json` 追加一条（写清 `status`、`diffPaths`、是否应有原因）。

## 运行

```bash
# 夹具（CLI 侧）
cd src/cli && cargo test fixtures_match_expectations

# 跨端控制面验收（v0.1.2 批起交付）
bash tests/accept-control-plane.sh
```
