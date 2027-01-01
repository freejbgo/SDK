# 文档导航

本仓库按 **绿场首次部署** 使用：无历史迁移、无二次开发交接手册。把当前 **main** 当作完整产品交付即可。

| 你是谁 | 从这里开始 |
| --- | --- |
| **运维 / 集成** | [../README.md](../README.md) 安装部署 → [operator-guide.md](operator-guide.md) → [edge-protection-proposal.md](edge-protection-proposal.md) → [acceptance-field-runbook.md](acceptance-field-runbook.md) |
| **研发 / PR** | [DEV-GATES.md](DEV-GATES.md) → [release-checklist.md](release-checklist.md) → [ci-and-race.md](ci-and-race.md) |
| **游戏接入** | [sdk-core-v2-clink.md](sdk-core-v2-clink.md) → [platform-integration.md](platform-integration.md)（含[运营节点四数组速查](platform-integration.md#运营节点四数组速查)） |
| **§15 真网表** | [acceptance-index.md](acceptance-index.md) → [acceptance-A1-A8.md](acceptance-A1-A8.md) |

| 目录 | 说明 |
| --- | --- |
| [../deploy/README.md](../deploy/README.md) | 控制面 compose |
| [../proof/README.md](../proof/README.md) | 证明网实验室 |

**一条命令安装**（仓库 Public，不用登录 Git）：`curl -fsSL https://github.com/freejbgo/SDK/raw/main/install.sh -o install.sh && chmod +x install.sh && ./install.sh`。**已装主控升级**（curl、不用 Git）：[operator-guide.md](operator-guide.md#升级已有主控curl-安装不用-git) 或 `scripts/upgrade-control-source.sh`。**安装/升级陷阱速查**：[install-upgrade-pitfalls.md](install-upgrade-pitfalls.md)。系统范围、出口公网地址和 CentOS 7.9 见 [operator-guide.md](operator-guide.md)。

**状态一览**：`./scripts/status.sh`

**规格全书**（含历史 P 行审计）：[施工报告.md](施工报告.md) — 运维通常只需上表链接。

**文档维护**（研发）：节点四数组 API 措辞批量对齐可运行 `python3 scripts/sync-docs-node-addresses.py`（§14 P 行字段名）与 `python3 scripts/reword-docs-dual-stack-arrays.py`（「第一对/第二对」→ 四列表字段名）；[development-report.md](development-report.md)、[operator-guide.md](operator-guide.md)、[platform-integration.md](platform-integration.md) 等须与施工报告 §9.9 一致（四数组速查以 platform-integration 为准）。

**不做**（须先增订施工报告）：内置 CDN、智能 DNS、对象存储。运营可在源站前自建 CDN 回源，见 [operator-guide.md](operator-guide.md)。
