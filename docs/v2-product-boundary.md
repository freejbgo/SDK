# 第二版产品边界与后续增订（P923）

§18 **P900–P932** 已覆盖：金盾 C ABI、端口映射、PROXY 玩家 IP（v4/v6）、UDP、连接迁移、移动/Flutter/Unity/Cocos/鸿蒙文档、控面配额、拓扑与 §15 分项手册。

本文 **不新增功能**，只固定 **仍不做** 的范围，以及今后如何合规加 **P933+**（产品向 CDN 等）。**P926–P932** 为鸿蒙、收尾、README、运维、JNI 范本与 tree-check，**不是** CDN。

## 仍不在 SDK / 控制台（对标速盾全家桶）

与 [施工报告.md §1](施工报告.md#1-对标与差异) 第一版差异表一致；**P932 之后无计划内开发行**；若做 CDN/DNS/OSS 须 **P933+** 增订（鸿蒙 P926–P932、收尾 P928–P931 已占用）：

| 能力 | 状态 | 说明 |
| --- | --- | --- |
| CDN 加速 | **不做** | 无回源加速、无边缘缓存控制台 |
| 智能 DNS | **不做** | 引导仍只下发接入点，不做公网解析产品 |
| 对象存储 | **不做** | 控制台无 OSS 类菜单 |
| 流量清洗 / 高防独立产品 | **不做** | 防御上限 = 在线节点带宽之和 |
| 控制台卖「速盾式」套餐 | **不做** | 运营菜单无 CDN/DNS/OSS（施工报告 §9） |

要做其中任一项：**先**在施工报告 **§1 差异表** 与 **§18 新开 P 行**（从 **P933** 起）写明路径与验收，**再**写代码；不得在未增订时实现菜单或引导字段。

## 已做但与「全家桶」无关的能力

| 项 | P 行 | 含义 |
| --- | --- | --- |
| 会话配额切断 | P907 | `device_limit` / `concurrency_limit` 引导 `code` 0 |
| 回源盾机拓扑 | P908 | 部署文档与 compose 示例，**非** CDN |
| 控制台配额文案 | P909 | 表头与 P907 一致 |
| 平台接入 | P914–P932 | 文档 / demo / DevEco / JNI 范本 / v2-status，**非** 云产品 |

## 增订流程（P933+，产品向）

1. 在 `docs/施工报告.md` §1 表与 §18 表各增一行 **P933**（或连续多行），写清 **允许修改路径** 与 **通过标准**。
2. 更新 [platform-integration.md](platform-integration.md)「仍不在本平台范围」段，把已实现项移出、把新项写明。
3. 更新 [acceptance-v2-checklist.md](acceptance-v2-checklist.md) 与 [acceptance-index.md](acceptance-index.md) 的 P 范围脚注。
4. 一行一 PR；**不**把 CDN/DNS 验收并进 §15 A1–A8 主表，除非施工报告显式要求。

## 验收分工（复习）

| 文档 | 用途 |
| --- | --- |
| [acceptance-A1-A8.md](acceptance-A1-A8.md) | 第一版 `Shield_*` 真网 A1–A8 |
| [acceptance-v2-checklist.md](acceptance-v2-checklist.md) | P900+ 开发机门禁 |
| [acceptance-field-kit.md](acceptance-field-kit.md)（P925） | 真网留档顺序与 `acceptance-field-kit.sh` |
| [v2-handoff.md](v2-handoff.md)（P928） | 第二版收尾与 §15 下一步 |
| 本页 | 产品边界，**非** 现场步骤 |

## 相关

- [sdk-core-v2-clink.md](sdk-core-v2-clink.md) — 金盾符号与 v1 并存
- [deploy-origin-shield-topology.md](deploy-origin-shield-topology.md) — P908（非 CDN）
