# 第二版收尾说明（P928）

§18 **P900–P931** 在 main 上已合入的开发向能力一览；**不包含** CDN/DNS/对象存储（产品向须 **P932+** 增订，见 [v2-product-boundary.md](v2-product-boundary.md)）。入口 [README.md](../README.md)（P929）· 状态 [v2-status.sh](../scripts/v2-status.sh)（P930）· JNI 范本（P931）见 `clink_entry/entry/src/main/cpp/shield_jni_mobile.cpp.example`。

## 已交付（开发机可验证）

| 范围 | 入口 |
| --- | --- |
| 金盾 ABI / clink | [sdk-core-v2-clink.md](sdk-core-v2-clink.md) · `./proof/step6.sh` |
| v2 验收清单 | [acceptance-v2-checklist.md](acceptance-v2-checklist.md) |
| 平台矩阵 | [platform-integration.md](platform-integration.md) |
| Flutter / Unity / Cocos | `demo/flutter` · `demo/unity` · `demo/cocos` |
| 鸿蒙 DevEco | [demo/harmonyos/clink_entry](../demo/harmonyos/clink_entry/README.md) · [INTEGRATION.md](../demo/harmonyos/clink_entry/INTEGRATION.md) |
| 鸿蒙 step6 结构检查 | `./scripts/harmony-deveco-tree-check.sh` |

一键：`./scripts/no-docker-gate.sh`（无 Docker）；有 Docker 再加 `./scripts/compose-smoke.sh`。

快速状态（P930）：`./scripts/v2-status.sh`（含鸿蒙 tree-check）。

## 须现场完成（无法由 CI 替代）

| 项 | 文档 |
| --- | --- |
| §15 A1–A8 | [acceptance-field-kit.md](acceptance-field-kit.md) · `./scripts/acceptance-field-kit.sh` |
| 鸿蒙可选 A6 | [acceptance-playbook-harmonyos.md](acceptance-playbook-harmonyos.md) |

原始输出目录：`docs/acceptance-records/`（勿提交密钥）。

## 明确不做（除非 P932+ 改施工报告 §1）

CDN、智能 DNS、对象存储、速盾式控制台菜单 — 与第一版差异表一致，**当前产品线不开发**。

## 建议下一步（运营/集成）

1. 双节点 + 控面 compose 就绪 → 按 field-kit 填 A1–A8 表。  
2. 金盾迁移客户端：链 `InstanceID` + `clinkdll` / 各端 `ClinkInit`。  
3. 鸿蒙：DevEco 打开 `clink_entry`，按 INTEGRATION 接 AAR 后真机留档。  
4. 新「云产品」需求：**不要**直接开干；先增订 §18 **P932** 行与 §1 差异表。
