# 文档导航（绿场交付）

本仓库按 **main 首次部署** 使用，无历史生产迁移手册。规格唯一依据：[施工报告.md](施工报告.md)。

| 读者 | 入口 |
| --- | --- |
| 运维 / 集成 | [operator-guide.md](operator-guide.md) → [acceptance-field-runbook.md](acceptance-field-runbook.md) → [acceptance-index.md](acceptance-index.md) |
| 研发 / PR | [DEV-GATES.md](DEV-GATES.md) → [ci-and-race.md](ci-and-race.md) |
| 金盾 clink | [sdk-core-v2-clink.md](sdk-core-v2-clink.md) → [platform-integration.md](platform-integration.md) |
| §18 门禁 | [acceptance-v2-checklist.md](acceptance-v2-checklist.md) |
| 部署目录 | [../deploy/README.md](../deploy/README.md) · [../proof/README.md](../proof/README.md) |

**不做**（须施工报告 **P954+** 增订 §1）：CDN、智能 DNS、对象存储。（P953 为现场验收一页 + `--all-local-p948`，非 CDN。）
