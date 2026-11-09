# §15 A3 — 无源站泄漏（真网手册）

A3 证明：**客户源站主机名与源站 IP** 不出现在游戏安装包、本地引导 JSON、SDK/游戏 stderr 等可检索面。记录表：[acceptance-A1-A8.md](acceptance-A1-A8.md#a3--无源站泄漏)。

真网夹具主机名默认为 **`origin-9f3c.example`**（与 proof/deploy 一致）；运营环境请用控制台规则里的 **真实** `originHost`，并在留档中写明 `NEEDLE_HOST` / `ORIGIN_IP`。

## 前置

| 项 | 说明 |
| --- | --- |
| A1 | 已通过 Init，且已拉取含 `accessPoints` 的引导（或本地缓存 JSON）。 |
| 已知泄漏面 | 本次交付的 **安装目录**、**bootstrap 落盘路径**、**demo 日志/stderr**、可选 **strings** 扫 native 库。 |
| 禁止误报 | 验收 **现场填表**里可以写源站名；**客户端产物**里不能出现。 |

## 步骤 1 — 脚本（推荐）

仓库根：

```sh
export ORIGIN_HOST='origin-9f3c.example'   # 生产换成规则里的 originHost
export ORIGIN_IP='<源站 IPv4 或留空>'      # 可选第二针
./scripts/acceptance-http.sh a3 \
  path/to/bootstrap.json \
  path/to/sdk-stderr.log \
  path/to/install-tree/
```

- 每个 PATH 若是**目录**，脚本仍会 `grep -F` 该路径字符串本身；**目录内递归**请用手动 `grep -rF`（见下）。
- 全部无匹配 → 各段输出 `ok: no …`；任一匹配 → 非零退出 **A3 不通过**。

将终端原文写入 `docs/acceptance-records/A3-grep-$(date +%Y%m%d-%H%M%S)-CST.txt`。

## 步骤 2 — 逐项检索

### 引导 JSON

Init 成功后 SDK 写入或内存持有的 JSON（路径因平台而异；Windows demo 可在界面导出或查文档路径）：

```sh
NEEDLE='origin-9f3c.example'
grep -F "$NEEDLE" path/to/bootstrap.json && echo FAIL || echo ok
# 源站 IP（若已知）
grep -F "$ORIGIN_IP" path/to/bootstrap.json && echo FAIL || echo ok
```

期望 JSON 仅含 **节点 host / nodePort** 等接入信息，**不含** `originHost` 字面量。

### stderr / Logcat / Xcode

```sh
grep -F "$NEEDLE" path/to/stderr.log; echo exit:$?
grep -F "$NEEDLE" android-logcat.txt; echo exit:$?
```

`grep` 无匹配时 exit **1** 属正常。

### 安装包与原生库

```sh
# Windows：安装目录
grep -rF "$NEEDLE" /path/to/game/Install/ ; echo exit:$?

# 可选：strings 扫 DLL/SO（仅辅助，不误判第三方字符串）
strings path/to/shield.dll | grep -F "$NEEDLE" || true
strings path/to/libshield.so | grep -F "$NEEDLE" || true
```

移动 **APK/IPA**：解压后对 `assets/`、`lib/*.so` 做 `grep -rF`；Flutter 引擎包同样处理。

### HTTP 留档文件（可选）

若用 `acceptance-http.sh` 保存的 `A1-150-*.json`，仅用于核对 **无 origin 字段泄漏**：

```sh
./scripts/acceptance-http.sh a3 docs/acceptance-records/A1-150-*.json
```

## 平台备注

| 平台 | 额外注意 |
| --- | --- |
| Windows | `shield.dll` + 游戏 exe 目录；WPF demo 日志路径见 [demo/windows/README.md](../demo/windows/README.md)。 |
| Android / iOS | 勿把 origin 写进 `strings.xml`/Info.plist；只配 `SessionURL` + 实例凭证。 |
| Flutter | `shield_clink` 插件与 AAR/xcframework **不含** origin；查 `build/app/outputs`。 |
| Unity / Cocos | 脚本层只连 `127.0.0.1`；查玩家包内 `Data/Managed` 与原生插件目录。 |
| clink / 金盾单参 | 与 `Shield_*` 相同原则：`accessPoints` 可见，**源站主机名不可见于客户端**。 |

## 常见不通过

| 现象 | 处理 |
| --- | --- |
| bootstrap 含 `originHost` | 检查 SDK 版本；对照 `session` 响应裁剪逻辑。 |
| stderr 打印了回源地址 | 降为 debug 且默认关闭，或删日志行后重编。 |
| 游戏把规则里的 origin 抄进配置 | 集成整改：游戏只保留 **127.0.0.1:本地端口**。 |
| strings 命中无关第三方库 | 结合上下文判断是否真泄漏；必要时换 needle 为 **本场** `originHost` 全串。 |

## 与 A1 / A2 顺序

1. [A1](acceptance-playbook-A1.md) 拉通会话；
2. [A2](acceptance-playbook-A2.md) 证明只连本机；
3. **A3** 在本轮引导与日志上检索（可在 A2 同一 Init 之后立刻做）。

回填 [acceptance-A1-A8.md](acceptance-A1-A8.md) A3 表：**未删节** `grep` 输出 + `exit` 码，时间 **Asia/Shanghai**。
