# §15 验收索引（A1–A8）

主记录表：[acceptance-A1-A8.md](acceptance-A1-A8.md)。原始输出目录：[acceptance-records/](acceptance-records/)（不提交密钥）。

## 门禁与脚本

| 场景 | 命令 |
| --- | --- |
| 无 Docker 深挖 | `./scripts/no-docker-gate.sh` |
| 含 race | `./scripts/phase-c-race.sh` |
| 双 compose 冒烟 | `./scripts/compose-smoke.sh` |
| HTTP 留档 | `./scripts/acceptance-http.sh`（P907：`ACCEPTANCE_P907_QUOTA=1`） |
| §15 套件 | `./scripts/acceptance-field-kit.sh`（P925） |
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

## 第二版（P900–P930，§18）

| 文档 | 内容 |
| --- | --- |
| [acceptance-v2-checklist.md](acceptance-v2-checklist.md) | P900–P930 门禁与 §15 边界 |
| [README.md](../README.md) | P929 仓库入口与 v2 摘要 |
| [v2-handoff.md](v2-handoff.md) | P928 第二版收尾与现场下一步 |
| [v2-product-boundary.md](v2-product-boundary.md) | P923 CDN/DNS/OSS **不做**；产品向 **P931+** |
| [v2-status.sh](../scripts/v2-status.sh) | P930 第二版状态 + 鸿蒙 tree-check |
| [acceptance-field-kit.md](acceptance-field-kit.md) | P925 真网顺序 + [acceptance-field-kit.sh](../scripts/acceptance-field-kit.sh) |
| [sdk-core-v2-clink.md](sdk-core-v2-clink.md) | 金盾符号、`clinkdll` 差异 |
| [mobile-unity-uniapp.md](mobile-unity-uniapp.md) | P906 Unity / uni-app |
| [platform-integration.md](platform-integration.md) | P914 矩阵 · P915 Flutter · P922 HarmonyOS |
| [deploy-origin-shield-topology.md](deploy-origin-shield-topology.md) | P908 可选拓扑 |

**§15 A1–A8** 仍只验收第一版 `Shield_*` 真网留档；第二版在开发机以 `ci.sh` / `step6.sh` + 上表为准，现场记录用 `acceptance-records/v2-*` 前缀，**不与** A1–A8 混表。

§18 表内 **P900–P930** 已合入 main；**CDN/DNS/OSS 不做**；产品向变更须 **P931+**（见 [v2-product-boundary.md](v2-product-boundary.md)）。
