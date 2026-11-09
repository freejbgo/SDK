# §18 验收清单（P900–P953）

与 [施工报告.md §18](施工报告.md#18-第二版金盾兼容与-16-能力) 一一对应。**不**并入 [acceptance-A1-A8.md](acceptance-A1-A8.md) 的 A1–A8 记录表；真网可选留档文件名建议 `docs/acceptance-records/v2-P9xx-*.txt`（目录已 gitignore，勿提交密钥）。

总索引：[acceptance-index.md](acceptance-index.md)。

## 与 §15 的边界

| 范围 | 判据 | 留档位置 |
| --- | --- | --- |
| **A1–A8** | 第一版 `Shield_*` 接入、双节点、控面运维 | `acceptance-A1-A8.md` + `acceptance-records/A*` |
| **P900+ 玩家/SDK** | `clinkdll`、`dun*`、UDP、换节点/换端口等 | `ci.sh` / `step6.sh` / 本清单；现场可加 v2 前缀文件 |
| **P907–P909 控面/控制台** | 配额引导切断、拓扑文档、表头文案 | 集成测试 + 可选 HTTP/截图 |

`proof/step6.sh` 在 P842 之上增加 `clinkdll` 构建与 `nm` 检查，**不改变** §15 对 `shield.dll` / `Shield_*` 的 A1 判定。

## 各 P 行门禁（开发机即可）

| P | 能力 | 开发机验收 | 真网可选留档 |
| --- | --- | --- | --- |
| P900 | 金盾 C ABI、`InstanceID` 注入 | `./proof/step6.sh`（含 `clinkdll`、`nm`）；`go test ./sdk-core/...` | Windows 按 [demo/windows/README.md](../demo/windows/README.md) 编 `libclink.dll` |
| P901 | Windows 链接说明 | 读本页 + `demo/windows/README.md` | — |
| P902 | 自动换本地端口 | `sdk-core` 单测（`engine_*` / `v2_api_test`） | A2 同类流程用 `dunSetAutoChangePort` |
| P903 / P913 | PROXY 玩家 IP | `sdk-core` 单测（TCP4 + **TCP6**） | `PROXY TCP4`→`dunGetClientIP`；`PROXY TCP6`→`dunGetClientIPv6(16)` |
| P904 | UDP 转发 | `sdk-core` UDP 单测 | 规则含 UDP 后游戏协议实测 |
| P905 | 换端口/换节点关旧连接 | `sdk-core` 单测 | 换节点后旧 TLS 断开观察 |
| P906 | mobile / Unity 文档 | `go test ./sdk-core/mobile/...`；[mobile-unity-uniapp.md](mobile-unity-uniapp.md) | 各平台薄绑定冒烟 |
| P907 | 会话配额切断 | `go test ./control/...`（`*p907*`）；`ACCEPTANCE_P907_QUOTA=1 ./scripts/acceptance-http.sh`（实例 `device_limit=1` 或 `concurrency_limit=1`） | `v2-P907-session1/2-*.json` |
| P948 | P907 并发留档 | `ACCEPTANCE_P907_QUOTA=1 ACCEPTANCE_P907_CONCURRENT=1 ./scripts/acceptance-http.sh` | `v2-P907-concurrent-*` |
| P949 | 规则事务 | `go test ./control/... -run Rule -short` | forward_rules tx defer |
| P908 | 回源拆盾机拓扑 | 读 [deploy-origin-shield-topology.md](deploy-origin-shield-topology.md)；可选 `proof/compose-origin-shield.example.yaml` | 源站 `peer` 为回源盾机地址 |
| P909 | 控制台配额表头 | `./proof/step6.sh`（console 构建）；浏览器看 `/instances` 三语 | 三语截图路径记入 v2 留档 |
| P910 | §15 / §18 验收分界 | 读 acceptance-index、本页「与 §15 的边界」、A1-A8 脚注 | v2 前缀勿混 A 表 |
| P911 | P907 HTTP 留档 | `ACCEPTANCE_P907_QUOTA=1` + `acceptance-http.sh` | `v2-P907-session*.json` |
| P912 | §15 A2 playbook | [acceptance-playbook-A2.md](acceptance-playbook-A2.md) | egress / P908 脚注 |
| P914 | 平台矩阵 | 读 [platform-integration.md](platform-integration.md) | — |
| P915 | Flutter 插件 | 宿主嵌 AAR/xcframework + `Clink.start` | A6-flutter 可选留档 |
| P916 | Flutter 示例 | `shield_clink/example` + `flutter run` | 同上 |
| P917 | Unity 示例 | [demo/unity](../demo/unity/README.md) + Android 真机 | A6-unity 可选 |
| P918 | Unity iOS / Cocos | `ShieldUnityBridge.mm` + [demo/cocos](../demo/cocos/README.md) | iOS 真机构建 |
| P919 | Flutter 平台工程 | `example/android` + `example/ios` 进仓 | `flutter test` |
| P920 | §15 A1 playbook | [acceptance-playbook-A1.md](acceptance-playbook-A1.md) | 与 `acceptance-http.sh` |
| P921 | §15 A3 playbook | [acceptance-playbook-A3.md](acceptance-playbook-A3.md) | `acceptance-http.sh a3` |
| P922 | HarmonyOS 文档 | [demo/harmonyos/README.md](../demo/harmonyos/README.md) | 与 A6 脚注 |
| P923 | 产品边界 | [operator-guide.md](operator-guide.md) | CDN 等须 **P954+**（持续不做） |
| P924 | 鸿蒙 NAPI 样板 | [demo/harmonyos/napi](../demo/harmonyos/napi/README.md) | A6 可选 |
| P925 | §15 field kit | [acceptance-field-kit.md](acceptance-field-kit.md) · `./scripts/acceptance-field-kit.sh` | 真网顺序 |
| P926 | 鸿蒙 DevEco 工程 | [demo/harmonyos/clink_entry](../demo/harmonyos/clink_entry/README.md) | DevEco Open + 可选 AAR |
| P927 | 鸿蒙联调/留档 | [INTEGRATION.md](../demo/harmonyos/clink_entry/INTEGRATION.md) · [acceptance-playbook-harmonyos.md](acceptance-playbook-harmonyos.md) | `./scripts/harmony-deveco-tree-check.sh` |
| P928 | （并入 P933） | [operator-guide.md](operator-guide.md) | 同上 |
| P929 | README 入口 | [README.md](../README.md) | 链 operator-guide |
| P930 | 运维状态脚本 | `./scripts/v2-status.sh` | 含 deveco tree-check |
| P931 | 鸿蒙 JNI 范本 | [shield_jni_mobile.cpp.example](../demo/harmonyos/clink_entry/entry/src/main/cpp/shield_jni_mobile.cpp.example) | DevEco + AAR |
| P932 | 鸿蒙 tree 断言 | `./scripts/harmony-deveco-tree-check.sh` | step6 / v2-status |
| P933 | 绿场运维指南 | [operator-guide.md](operator-guide.md) · [DEV-GATES.md](DEV-GATES.md) | deploy `--env-file` |
| P934 | UDP ST1003 + align 测试 | `./scripts/phase-c.sh` | 零 staticcheck 告警 |
| P935 | §16 绿场 + P651 稳定 | `./scripts/phase-c.sh` | 施工报告 §16 无 backlog 口吻 |
| P936 | teardown UDP race | `./scripts/phase-c-race.sh` | P826 等 -race 干净 |
| P937 | shellcheck + align 计数 | `./scripts/shellcheck.sh` | `phase-c.sh` |
| P938 | CI shellcheck + race 周跑 | GHA CI + `phase-c-race` workflow | P642/P653 轮询 |
| P939 | PR 触发 race | 改 Go 包开 PR 见 race job | README CI 段 |
| P940 | race 图解 + path | [ci-and-race.md](ci-and-race.md) | PR 不含 control/proof |
| P941 | 验收索引 | [acceptance-index.md](acceptance-index.md) | P900–P941 + ci-and-race |
| P942 | 绿场文档二轮 | [docs/README.md](README.md) | 删 v2-handoff 残页 |
| P943 | control/httpapi | `go test ./control/... -short` | 1 MiB body；P907 txn 配额 |
| P944 | proof TCP | `go test -race ./proof/...` | 有界行读；并发槽 |
| P945 | control HTTP 超时 | `go test ./control/... -run P945` | P907 并发配额 |
| P946 | node-agent 有界读 | `go test ./node-agent/...` | heartbeat + gost API |
| P947 | sdk-core 有界读 | `go test -run P947 ./sdk-core` | bootstrap + PROXY v1 |
| P948 | P907 并发 HTTP | `ACCEPTANCE_P907_QUOTA=1 ACCEPTANCE_P907_CONCURRENT=1 ./scripts/acceptance-http.sh` | `v2-P907-concurrent-*` |
| P949 | 规则事务 defer | `go test ./control/... -run Rule -short` | instance_rules |
| P950 | 加固收口 | 读 [DEV-GATES.md](DEV-GATES.md) §加固；`./scripts/v2-status.sh` | 与 §15 分表不变 |
| P951 | field-kit P948 | `./scripts/acceptance-field-kit.sh --http-p948` | 需 SHIELD_INSTANCE_* + limits=1 |
| P952 | 运维指引 | 读 [operator-guide.md](operator-guide.md) §3–4 | field-kit 脚注一致 |
| P953 | 现场一页 | [acceptance-field-runbook.md](acceptance-field-runbook.md) · `--all-local-p948` | 运维主入口 |

## 推荐一键（无 Docker）

```sh
./scripts/no-docker-gate.sh
```

含 `phase-c.sh`、`step6.sh`（P900+ `clinkdll`）。

## 有 Docker 时追加

```sh
./scripts/compose-smoke.sh
export SHIELD_INSTANCE_ID='…'
export SHIELD_INSTANCE_KEY='…'
./scripts/acceptance-http.sh
```

`acceptance-http.sh` 覆盖 A1/A7 类 HTTP；**P907** 设 `ACCEPTANCE_P907_QUOTA=1` 且 limits=1；**P948** 可再加 `ACCEPTANCE_P907_CONCURRENT=1` 并行留档（1×150）。

## 仍不算第二版验收的项

- CDN / DNS / 对象存储（见 [operator-guide.md](operator-guide.md)；须 **P954+** 增订 §1）。
- 在未增订 §18 P 行前，不要把上表能力写进 A1–A8 通过标准。
