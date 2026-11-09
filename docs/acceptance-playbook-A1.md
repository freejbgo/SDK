# §15 A1 — Init 150 / 170（真网手册）

A1 证明：**正确 bootstrap 密钥** 时 SDK 返回 **150** 并开始本机监听；**错误密钥** 返回 **170** 且**进程不退出**（PID 不变）。记录表：[acceptance-A1-A8.md](acceptance-A1-A8.md#a1--init-150--170)。

金盾 `clinkStart` / Flutter `Clink.start` / Unity `ClinkStart` 与 `Shield_Init` **码表相同**（150 / 0 / 170 / 单参时可能 **2**）。§15 主档仍以 **`Shield_*` 或原生 demo 界面码** 为准；clink 可另存 `A6-*` 前缀。

## 前置

| 项 | 说明 |
| --- | --- |
| 控制面 | HTTPS **443** 可达；实例 `active` 且未过期。 |
| 规则与节点 | 至少一条规则在 trusted 节点上 **listen_ports** 就绪（否则 SDK 可能 **0** 而非 170）。 |
| 密钥 | 控制台下发的**明文** bootstrap key（非 prefix）；错误档用故意写错的字符串。 |
| SDK 构建 | `SessionURL` 在链接期 `-ldflags -X shield/sdk-core.SessionURL=…/v1/session`；金盾单参另需链接期 `InstanceID`。 |
| 记录目录 | `docs/acceptance-records/`（gitignore，勿提交密钥原文到公开仓）。 |

## 步骤 1 — HTTP 对照（推荐先做）

与 SDK 使用同一实例，在仓库根：

```sh
export SHIELD_INSTANCE_ID='<uuid>'
export SHIELD_INSTANCE_KEY='<plain-key>'
export SHIELD_CA='deploy/certs/proxy.crt'    # 或生产 CA
export SHIELD_BASE_URL='https://127.0.0.1'  # 或真网控面
./scripts/acceptance-http.sh
```

检查 `docs/acceptance-records/` 下：

| 文件 | 期望 |
| --- | --- |
| `A1-170-*.json` | 仅 `{"code":170}`（或无其他业务字段） |
| `A1-150-*.json` | `"code":150` 且含证书相关字段 |

**P907 配额**（与 A1 不同项）：`ACCEPTANCE_P907_QUOTA=1` 且 limits=1 时见 `v2-P907-session*.json`（第二次 `code` 0）。**P948 并发**：再加 `ACCEPTANCE_P907_CONCURRENT=1` → `v2-P907-concurrent-*`（1×150）。

## 步骤 2 — Windows（`Shield_*` 主路径）

1. 按 [demo/windows/README.md](../demo/windows/README.md) 构建 `shield.dll`，`SessionURL` 指向控面。
2. 运行 WPF **ShieldDemo**：
   - 填**正确** instance + key → 界面 **150**
   - 改错 key 再 Init → **170**
3. **PID 不变**：任务管理器记下 demo 进程 PID，两次 Init 后 PID 相同。
4. 留档：`A1-windows-150.txt`、`A1-windows-170.txt`（截图含码与 PID 更佳）。

## 步骤 3 — Android / iOS

按 [acceptance-playbook-A6.md](acceptance-playbook-A6.md) 各平台 demo：

- **150**：Init / `ClinkInit` 成功后的界面码或 Logcat/Xcode 日志。
- **170**：错误 key；进程/Activity 未崩。
- 文件命名：`A6-android-A1.txt`、`A6-ios-A1.txt` 或并入 A6 表。

## 步骤 4 — Flutter / Unity（可选，金盾 / 多端）

| 平台 | 操作 | 留档 |
| --- | --- | --- |
| Flutter | [example](../demo/flutter/shield_clink/example/README.md) 点「绑定隧道」；或 `ShieldSession.bind` | `A6-flutter-A1.txt` |
| Unity | 真机 `ShieldTunnel.ClinkStart` | `A6-unity-A1.txt` |

## 常见不通过

| 现象 | 排查 |
| --- | --- |
| 正确 key 却 **0** | 无就绪节点/规则、时钟、证书、`SessionURL` 非 HTTPS、5s 隧道预算耗尽。 |
| 正确 key 却 **170** | 实例停用/过期、key  revoked、哈希不匹配。 |
| **170** 后进程退出 | 违反金盾对标；检查是否 demo 外裹了一层 `Environment.Exit`。 |
| HTTP 150 但 SDK 170 | `SessionURL`/CA 与 curl 不一致；或 SDK 链的是旧 `SessionURL`。 |
| 单参 clink 返回 **2** | 未链入 `InstanceID`（重新 bind AAR/xcframework/dll）。 |

## 与 A2 / A3 顺序

1. **A1** 通过后再做 [A2](acceptance-playbook-A2.md)（本机 + 源站 `peer`）。
2. Init 成功后立刻做 [A3](acceptance-playbook-A3.md)（`acceptance-http.sh a3`）。

## 相关脚本

| 命令 | 作用 |
| --- | --- |
| `./scripts/acceptance-http.sh` | A1 HTTP 归档 |
| `./scripts/no-docker-gate.sh` | 无真网时的 Go/step6 门禁（**不**替代 A1） |
| `./scripts/compose-smoke.sh` | compose 冒烟（**不**等同 §15 A1） |

回填 [acceptance-A1-A8.md](acceptance-A1-A8.md) A1 表时贴 **未删节** 原文，时间注明 **Asia/Shanghai**。
