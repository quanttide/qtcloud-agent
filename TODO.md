# qtcloud-agent TODO（版本计划入口）

> 规则见 [CONTRIBUTING.md](CONTRIBUTING.md)。当前版本与线上事实见 [STATUS.md](STATUS.md)。本文件只做**各 scope 待交付批次入口**：批次基数依次为 `v0.1.2` 地基 → `v0.1.3` 单组织最早最小可售闭环 → `v0.1.4` 配额与用量及组织治理 → `v0.1.5` 客户端与交付面收口 → `v0.2.0-rc.1` 冻结回归；`src/*` 各端按自身 tag 线取预发布号（`<scope>/v0.1.2-alpha.N`，同批迭代递增，已发 tag 不重打；provider 当前批为 `v0.1.2-alpha.2`，其余各端该批为 `v0.1.2-alpha.1`），`docs/`、`tests/` 不单独打 tag 按批次基数记；`v0.2.0` 为首个正式版（契约冻结）。批次范围、任务与出口判据写在各 scope TODO；根目录不复制任务清单与批次细节。

**当前段：`v0.1.2` 批——控制面地基**（provider `v0.1.2-alpha.2`；cli、studio、site、lite 为 `v0.1.2-alpha.1`；docs、tests 按批次基数 `v0.1.2`）。下一批 `v0.1.3`：单组织最早最小可售闭环。

## 各 scope 入口

| scope | 版本计划 | 正式版规划 |
| :-- | :-- | :-- |
| provider | [src/provider/TODO.md](src/provider/TODO.md) | [src/provider/ROADMAP.md](src/provider/ROADMAP.md) |
| studio | [src/studio/TODO.md](src/studio/TODO.md) | [src/studio/ROADMAP.md](src/studio/ROADMAP.md) |
| cli | [src/cli/TODO.md](src/cli/TODO.md) | [src/cli/ROADMAP.md](src/cli/ROADMAP.md) |
| site | [src/site/TODO.md](src/site/TODO.md) | [src/site/ROADMAP.md](src/site/ROADMAP.md) |
| lite | [src/lite/TODO.md](src/lite/TODO.md) | [src/lite/ROADMAP.md](src/lite/ROADMAP.md) |
| docs | [docs/TODO.md](docs/TODO.md) | [docs/ROADMAP.md](docs/ROADMAP.md) |
| tests | [tests/TODO.md](tests/TODO.md) | [tests/ROADMAP.md](tests/ROADMAP.md) |

版本号与 tag 由用户确认；两条版本主线的业务目标见 [ROADMAP.md](ROADMAP.md)。

设计基线与丢弃项见 [docs/dev-guide/index.md](docs/dev-guide/index.md)。
