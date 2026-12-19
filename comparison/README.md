# 配置对照夹具

`SPEC.md` 是语义规范，本目录是 CLI 与 provider 共用的输入与预期。

## 结构

```text
comparison/
├── SPEC.md
├── README.md
└── fixtures/
    ├── cases.json      # 案例清单与预期
    ├── json/           # JSON 案例
    ├── jsonc/          # JSONC 案例
    ├── yaml/           # YAML 案例
    ├── skip/           # 非对照对象
    ├── invalid/        # 解析失败
    └── ...
```

每个案例目录放 `registry.<ext>` 与 `local.<ext>`；`local` 缺失表示本机没有该文件。

## 新增案例

1. 在 `fixtures/<分组>/<案例>/` 放两侧文件；
2. 在 `fixtures/cases.json` 追加一条，写清 `status`、`diffPaths`、是否应有原因；
3. 两边测试会同时读取，不用分别维护清单。

## 运行

```bash
# provider
go test ./internal/agent -run TestCompareConfigFixtures

# CLI
cargo test fixtures_match_expectations
```
