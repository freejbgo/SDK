# §15 A6 — 三端演示检查清单

A6 要求在 **Windows / Android / iOS 真机** 上各留一套与 A1、A2 等价的证据（Init 150/170、本机 `127.0.0.1` + 源站对端）。**HarmonyOS**（P926/P927）按同标准留档，见 [acceptance-playbook-harmonyos.md](acceptance-playbook-harmonyos.md)、[clink_entry](../demo/harmonyos/clink_entry/README.md)。**A1** 见 [acceptance-playbook-A1.md](acceptance-playbook-A1.md)；**A2** 见 [acceptance-playbook-A2.md](acceptance-playbook-A2.md)。无 Docker 时可在本机先完成 **各端编译冒烟**；联调控制面后补 A1/A2 现场输出。

## 共同前提

- 控制面 HTTPS 可达；`SessionURL` 指向生产或验收环境（非 `http://` 明文）。
- 控制台已创建实例、下发规则；节点与源站按 [acceptance-A1-A8.md](acceptance-A1-A8.md) 环境前提就绪。
- 原始输出放入 `docs/acceptance-records/`，命名建议：`A6-windows-A1.txt`、`A6-android-A2-origin-log.txt` 等。

## Windows

| 步骤 | 动作 | 留档 |
| --- | --- | --- |
| 构建 | 见 [demo/windows/README.md](../demo/windows/README.md) 编 `shield.dll`（`-tags shielddll`） | 构建命令完整终端输出 |
| A1 | `Shield_Init` 正确密钥 → **150**；错误密钥 → **170**，进程 PID 不变 | 截图或 WPF 显示码 + PID 对照 |
| A2 | 游戏/demo 仅连 `127.0.0.1` + `Shield_LocalPort(0)`；源站日志对端 = 节点 egress | `ping`/`pong` 与源站 log 片段 |

```powershell
# 构建示例（在 Windows 开发机）
cd sdk-core
$env:CGO_ENABLED = "1"
go build -buildmode=c-shared -tags shielddll -o ..\demo\windows\ShieldDemo\shield.dll ./cmd/shielddll
cd ..\demo\windows\ShieldDemo
dotnet run
```

## Android

| 步骤 | 动作 | 留档 |
| --- | --- | --- |
| 构建 | [demo/android/README.md](../demo/android/README.md)：AAR + 示例 App | `gradle`/`gomobile` 成功日志 |
| A1/A2 | 与 Windows 同判定 | Logcat / 界面返回码 + 源站日志 |

## iOS（真机）

| 步骤 | 动作 | 留档 |
| --- | --- | --- |
| 构建 | [demo/ios/README.md](../demo/ios/README.md)：xcframework，**真机**运行 | Xcode 构建与设备安装记录 |
| A1/A2 | 同左 | 真机截屏 + 源站日志（勿仅用模拟器） |

## 与仓库门禁的关系（无 Docker）

| 命令 | 覆盖 |
| --- | --- |
| `./scripts/no-docker-gate.sh` | Go + console + `phase-c` + step6（含 `shielddll`；P900+ 含 `clinkdll` 冒烟，非 Windows UI） |
| `./proof/step6.sh` 内 `shielddll` | 交叉编译 c-shared 链是否断裂 |
| `./proof/step6.sh` 内 `clinkdll`（P900+） | 第二版金盾符号冒烟；**不替代** A6 三端 `Shield_*` 演示留档 |
| 各 demo README | 平台完整 A6 必做 |

## 记录表回填

将下列表粘贴进 [acceptance-A1-A8.md](acceptance-A1-A8.md) A6 节或链到 `acceptance-records/` 文件路径：

| 平台 | A1 输出（路径或摘要） | A2 输出（路径或摘要） |
| --- | --- | --- |
| Windows | | |
| Android | | |
| iOS 真机 | | |
| HarmonyOS（可选 P922） | | |
