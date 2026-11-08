# §15 验收索引（A1–A8）

主记录表：[acceptance-A1-A8.md](acceptance-A1-A8.md)。原始输出目录：[acceptance-records/](acceptance-records/)（不提交密钥）。

## 门禁与脚本

| 场景 | 命令 |
| --- | --- |
| 无 Docker 深挖 | `./scripts/no-docker-gate.sh` |
| 含 race | `./scripts/phase-c-race.sh` |
| 双 compose 冒烟 | `./scripts/compose-smoke.sh` |
| HTTP 留档 | `./scripts/acceptance-http.sh` |
| A4 采样 | `./scripts/acceptance-a4-sample.sh` |

## 分项手册

| 项 | 手册 |
| --- | --- |
| A4 / A5 | [acceptance-playbook-A4-A5.md](acceptance-playbook-A4-A5.md) · [ops/node-agent-stop.example.md](ops/node-agent-stop.example.md) · [ops/node-agent-stop-k8s.example.md](ops/node-agent-stop-k8s.example.md) |
| A6 | [acceptance-playbook-A6.md](acceptance-playbook-A6.md) |
| A7 / A8 | [acceptance-playbook-A7-A8.md](acceptance-playbook-A7-A8.md) |
| Deploy 绿场 | [../deploy/README.md](../deploy/README.md) |
| Proof 栈 | [../proof/README.md](../proof/README.md) |

## 施工报告

功能与 P 行定义：[施工报告.md](施工报告.md) §14–§15（§15 表与本索引 A1–A8 一一对应）。

## 第二版玩家 SDK（P900+）

金盾 `clinkdll` 与 §18 验收范围：[sdk-core-v2-clink.md](sdk-core-v2-clink.md)。**不**并入上表 A1–A8；step6 仅冒烟构建。
