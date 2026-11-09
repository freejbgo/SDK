# §15 验收索引（A1–A8）

主记录表：[acceptance-A1-A8.md](acceptance-A1-A8.md)。原始输出目录：[acceptance-records/](acceptance-records/)（不提交密钥）。

绿场入口：[operator-guide.md](operator-guide.md) · 文档地图：[README.md](README.md) · 开发：[DEV-GATES.md](DEV-GATES.md) · CI/race：[ci-and-race.md](ci-and-race.md)

## 门禁与脚本

| 场景 | 命令 |
| --- | --- |
| 状态摘要 | `./scripts/v2-status.sh` |
| 双 compose 冒烟 | `./scripts/compose-smoke.sh` |
| HTTP 留档 | `./scripts/acceptance-http.sh`（P907：`ACCEPTANCE_P907_QUOTA=1`；P948：`ACCEPTANCE_P907_CONCURRENT=1`） |
| §15 套件 | [acceptance-field-runbook.md](acceptance-field-runbook.md) · `acceptance-field-kit.sh`（P953：`--all-local-p948`） |
| A4 采样 | `./scripts/acceptance-a4-sample.sh` |

## 分项手册

| 项 | 手册 |
| --- | --- |
| A1 | [acceptance-playbook-A1.md](acceptance-playbook-A1.md) |
| A2 | [acceptance-playbook-A2.md](acceptance-playbook-A2.md) |
| A3 | [acceptance-playbook-A3.md](acceptance-playbook-A3.md) |
| A4 / A5 | [acceptance-playbook-A4-A5.md](acceptance-playbook-A4-A5.md) · [ops/node-agent-stop.example.md](ops/node-agent-stop.example.md) · [ops/node-agent-stop-k8s.example.md](ops/node-agent-stop-k8s.example.md) |
| A6 | [acceptance-playbook-A6.md](acceptance-playbook-A6.md)（含 A2 三端） |
| 鸿蒙（可选） | [acceptance-playbook-harmonyos.md](acceptance-playbook-harmonyos.md)（P927） |
| A7 / A8 | [acceptance-playbook-A7-A8.md](acceptance-playbook-A7-A8.md) |
| Deploy 绿场 | [../deploy/README.md](../deploy/README.md) |
| Proof 栈 | [../proof/README.md](../proof/README.md) |

## 施工报告

功能与 P 行定义：[施工报告.md](施工报告.md) §14–§15（§15 表与本索引 A1–A8 一一对应）。

## §18 交付文档（P900–P953）

| 文档 | 内容 |
| --- | --- |
| [acceptance-field-runbook.md](acceptance-field-runbook.md) | **运维：现场验收一页（P953）** |
| [README.md](README.md) | 文档地图 |
| [operator-guide.md](operator-guide.md) | 绿场部署与验收（主入口） |
| [acceptance-v2-checklist.md](acceptance-v2-checklist.md) | P900–P953 开发机门禁 |
| [DEV-GATES.md](DEV-GATES.md) | P950 加固收口速查 |
| [ci-and-race.md](ci-and-race.md) | CI 与 `go test -race` 何时跑 |
| [platform-integration.md](platform-integration.md) | 全平台矩阵 |
| [sdk-core-v2-clink.md](sdk-core-v2-clink.md) | 金盾 `clinkdll` |

§15 **A1–A8** 只验第一版 `Shield_*` 真网；§18 留档用 `acceptance-records/v2-*`，不与 A 表混用。产品向 CDN/DNS/OSS **不做**，须 **P954+** 增订施工报告。
