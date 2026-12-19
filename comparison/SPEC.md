# 配置对照规范

本规范约束 CLI（Rust）与 provider（Go）的注册中心对照行为。两边不共享实现，只共享这份规范与 `fixtures/` 下的夹具；任一侧改动语义时必须同步夹具，否则一致性测试会失败。

## 1. 对照对象

只有能解析为结构的配置文件参与内容对照。

| 扩展名 | 处理 |
|:-------|:-----|
| `.json`、`.jsonc` | 解析为结构后逐键比较 |
| `.yaml`、`.yml` | 解析为结构后逐键比较 |
| 其他（`.md`、无扩展名、图片等） | 状态 `skip`，不比对、不报缺失、不计入问题数 |

配置文件按族匹配：`.json` 与 `.jsonc` 同族，`.yaml` 与 `.yml` 同族。注册侧文件与本地侧文件同名优先，找不到同名时按「同 stem 同族」匹配。

## 2. 状态

| 状态 | 含义 | 计入问题数 |
|:-----|:-----|:----------|
| `ok` | 两侧结构一致 | 否 |
| `diff` | 两侧结构不同 | 是 |
| `missing` | 本机缺少对应配置 | 是 |
| `unknown` | 配置存在，但无法比较 | 是 |
| `skip` | 非对照对象 | 否 |

`unknown` 必须带原因。以下情形一律 `unknown`：

- 注册侧或本机侧解析失败（两侧都失败也不算 `ok`）；
- 存在 merge key（`<<`）；
- 存在非字符串键或复杂键（映射键、序列键）；
- 存在多个 YAML 文档；
- 本机未定义该 harness 的配置目录；
- 两侧格式族不同。

## 3. 规范化

### 3.1 JSON / JSONC

- 行注释 `//` 与尾逗号在解析前去掉；
- 注释与尾逗号的识别必须感知字符串与转义：字符串内的 `//`、`\"` 不参与处理；`,` 之后可以是任意空白，只要下一个非空白字符是 `}` 或 `]` 就视为尾逗号；
- 单个值之后不允许出现其他内容。

### 3.2 YAML

标量按 YAML 1.2 core schema 解析，不采用各库默认的类型推断：

- null：`null`、`~`、空标量；
- bool：仅 `true` / `false`；`yes`、`no`、`on`、`off` 是字符串；
- int：十进制（允许前导零，`010` 即 10）、`0x` 十六进制、`0o` 八进制、`0b` 二进制；
- float：常规十进制与指数形式，`.inf`、`-.inf`、`.nan`；
- 带引号或字面量样式的标量一律是字符串；
- 别名 `*` 展开为被引用的结构；出现 `<<` 不展开，判 `unknown`。

### 3.3 路径表达

- 映射：`父路径.键`，根层键不带前缀；
- 序列：`父路径[下标]`；
- 空映射与空序列各记一条：空映射与空序列互不相等；
- 整个文档为空映射时路径为 `/`。

### 3.4 值比较

- 整数与整数按整数比较；
- 浮点与浮点按数值比较，`NaN` 与 `NaN` 视为相等；
- 整数与浮点混合时按浮点比较；
- 字符串按原文比较；
- 其余类型必须同类才相等。

## 4. 计数

问题数按**文件**计：`issueCount = diff + missing + unknown` 的文件数。键级差异只作为 `diffPaths` 明细，不作为计数口径。

## 5. 输出

CLI 与 provider 都必须能输出同一形状的机器可读报告：

```json
{
  "agents": [
    {
      "name": "zed",
      "localDir": "/home/user/.config/zed",
      "localExists": true,
      "files": [
        {
          "name": "settings.json",
          "status": "diff",
          "diffPaths": ["model"],
          "reason": ""
        }
      ],
      "issueCount": 1
    }
  ]
}
```

`diffPaths` 与 `reason` 为空时省略。CLI 用 `registry status --json` 输出该形状。

## 6. 夹具

`fixtures/cases.json` 登记全部案例：

```json
{
  "id": "json/diff",
  "registry": "json/diff/registry.json",
  "local": "json/diff/local.json",
  "localExists": true,
  "status": "diff",
  "diffPaths": ["a"],
  "expectReason": false
}
```

断言必须同时比较 `status`、`diffPaths`、`reason` 是否非空，以及该状态是否计入问题数；只比 `status` 会漏掉计数与原因层面的分歧。
