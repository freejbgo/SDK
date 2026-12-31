# Shield SDK 对接指南

本文档随 **shield-sdk.zip** 分发。按目标平台阅读对应章节即可完成接入。  
文中路径均相对 zip 根目录（与 `README.md` 同级）。

---

## 0. 接入前准备（向运营方索取）

| 项 | 说明 | 示例 |
| --- | --- | --- |
| **控制面地址** | HTTPS，用于会话引导 | `https://game-shield.example.com` |
| **SessionURL** | 一般为 `{控制面}/v1/session` | `https://game-shield.example.com/v1/session` |
| **实例 UUID** | 控制台「实例」 | `550e8400-e29b-41d4-a716-446655440000` |
| **实例密钥 Key** | 控制台「密钥」，仅客户端使用 | `sk-live-…`（勿写进公开 UI） |
| **转发规则** | 运营在后台配置「本地端口」↔ 源站 | 游戏只连 **127.0.0.1 + 本地端口** |

你**不需要**在客户端配置节点 IP 列表。线路由主控在引导里下发；运营调整节点后，通常只需 **重新 Init**（改转发规则后一般也要重新 Init）。

**必须遵守**

1. 游戏 **只连接 `127.0.0.1`（或 `::1`）+ SDK 返回的本地 TCP 端口**。  
2. **不要**在安装包、日志、UI 中暴露真实源站 IP/域名/端口。  
3. 同一进程 **不要**同时加载 `shield.dll` 与 `libclink.dll`（或 Shield 与 clink 两套移动 API）。

---

## 1. 工作原理（简要）

```text
[游戏进程]  Init(实例, 密钥) 或 clinkStart(密钥)
    → SDK 监听 127.0.0.1:localPort
    → TLS 隧道经接入节点 → 运营在后台配置的源站
```

1. SDK 向 **SessionURL** 拉取会话与隧道配置。  
2. 在本地绑定 **127.0.0.1:localPort**（对应转发规则里的「本地端口」）。  
3. 游戏 `connect("127.0.0.1", port)`，流量经节点转到源站。

引导里的 **`dialAddr` 为实际连接的 IP**；**`host` 用于 TLS 校验**，不要用 DNS 解析 `host` 来连节点。

---

## 2. 返回值与排错

| 返回值 | 含义 | 建议处理 |
| --- | --- | --- |
| **150** | 隧道就绪 | 连接 `127.0.0.1` + 对应端口 |
| **0** | 网络失败、无可用节点等 | 检查网络、节点在线、规则是否配置 |
| **170** | 密钥错误或实例停用/过期 | 核对 Key、实例状态 |
| **2** | 仅 **clink 单参**：库未配置实例 UUID | 改用双参 `Shield_Init` 或向运营索取正确构建的库 |

双参 **`Shield_Init(instanceUUID, key)`** 不会出现 **2**。

---

## 3. Shield（推荐）与 Clink 兼容

| API | 初始化 | 说明 |
| --- | --- | --- |
| **Shield_*** | `Init(实例UUID, 密钥)` | 新接入、PC 与移动均推荐 |
| **clink** | `clinkStart(密钥)`，实例 UUID 在 **PC/单参移动库** 编译时已写入 | 老项目只换库 |

- PC：`windows/shield.dll`（Shield）或 `windows/libclink.dll`（clink）。  
- 移动：`android/shield-mobile.aar`、`ios/ShieldMobile.xcframework`。

运营分发包中的 **Windows / Linux PC 库** 已写入该环境的 SessionURL；你仍须在运行时传入正确的 **实例 UUID** 与 **密钥**（双参 Shield 时）。

### Clink PC 常用符号（libclink.dll / libclink.so）

| 符号 | 作用 |
| --- | --- |
| `clinkStart(key)` | 启动隧道 |
| `clinkStop()` | 停止 |
| `dunGetRunState()` | 运行中多为 **150** |
| `dunSetAutoChangePort` | 须在 `clinkStart` **之前** 调用（可选） |
| `dunGetCurrentTCPPort` | 取规则对应本地端口 |
| `dunGetClientIP` | 本次引导看到的玩家地址（封禁请在游戏服处理） |

单参 clink 若库内无实例 UUID，`clinkStart` 返回 **2**（不是 170）。

---

## 4. Windows（PC）

### 文件

| 文件 | 路径 |
| --- | --- |
| Shield | `windows/shield.dll` |
| Clink | `windows/libclink.dll`（包内可能有 `libclink.h`） |

将 DLL 放在游戏 **exe 同目录**。

### Shield_Init（推荐）

```c
int code = Shield_Init("实例-UUID", "sk-your-key");
if (code != 150) { /* 见第 2 节 */ return; }
int port = Shield_LocalPort(0);
// connect 127.0.0.1:port
```

### Clink（单参）

1. 确认运营提供的 `libclink.dll` 已为 clink 单参模式配置实例（否则返回 **2**）。  
2. 可选：`dunSetAutoChangePort(1)` 必须在 `clinkStart` **之前**。  
3. `clinkStart(key)` → **150** 后 `dunGetCurrentTCPPort(ruleIndex)`。

退出前：`Shield_Stop()` / `clinkStop()`。

---

## 5. Android

### 文件

- `android/shield-mobile.aar`  
- 插件示例：`flutter/shield_clink/example/android/app/libs/shield-mobile.aar`（若已随包复制）

### Gradle

```kotlin
dependencies {
    implementation(files("libs/shield-mobile.aar"))
}
```

将 AAR 放入 `app/libs/`；建议 **minSdk 21+**。

### Kotlin（Shield 双参）

```kotlin
import mobile.Shield

val shield = Shield()
val code = shield.init(instanceId, key)
if (code != 150) return code
val port = shield.localPort(0)
// Socket → 127.0.0.1:port
```

Clink 单参：`shield.clinkInit(key)`（需运营提供的 AAR 已带实例配置）。

需 **INTERNET** 权限；勿在清单中声明源站地址。

---

## 6. iOS

### 文件

- `ios/ShieldMobile.xcframework`  
- Flutter：`flutter/shield_clink/ios/Frameworks/ShieldMobile.xcframework`

1. 拖入 Xcode，**Embed & Sign**。  
2. 缺符号时再链接 **libc++**。

### Swift（Shield 双参）

```swift
// 模块名以 Xcode 为准，多为 Mobile
let shield = MobileShield()
let code = shield.init("INSTANCE-UUID", "sk-your-key")
guard code == 150 else { return }
let port = shield.localPort(0)
// 连 127.0.0.1:port
```

控制面须 **HTTPS**；上线环境请使用受信任证书。

---

## 7. Flutter

插件目录：`flutter/shield_clink/`

```yaml
dependencies:
  shield_clink:
    path: ../flutter/shield_clink   # 按你解压目录调整
```

- Android：确认 `example/android/app/libs/shield-mobile.aar` 或自行从 `android/` 复制。  
- iOS：Embed 插件内的 `ios/Frameworks/ShieldMobile.xcframework`。

```dart
import 'package:shield_clink/shield_clink.dart';

final ret = await Clink.start(key); // 单参 clink；需库内已配置实例
if (ret == 150) {
  final port = await Clink.currentTcpPort(port: 0);
  // Socket.connect('127.0.0.1', port);
}
```

完整示例见 `flutter/shield_clink/example/lib/shield_session.dart`。  
若要用双参 `Init(instance, key)`，请通过 MethodChannel 调原生 `mobile.Shield`。

---

## 8. Unity

| 内容 | 包内路径 |
| --- | --- |
| 脚本 | `unity/Runtime/ShieldTunnel.cs` |
| Android AAR | `unity/Plugins/Android/libs/shield-mobile.aar` |
| iOS | `unity/Plugins/iOS/ShieldMobile.xcframework` |

```csharp
int code = ShieldTunnel.Init(instanceId, key); // 或 ClinkStart(key) 单参
if (code != 150) return;
int port = ShieldTunnel.LocalPort(0);
// new TcpClient("127.0.0.1", port);
```

- **Windows 独立包** 使用 `windows/libclink.dll`，不要用移动 AAR。  
- Editor 未链真库时可能返回 **-1**。

详见 `unity/README.md`。

---

## 9. 鸿蒙 HarmonyOS

1. 用 DevEco 打开 `harmonyos/clink_entry/`。  
2. AAR：`harmonyos/clink_entry/entry/libs/shield-mobile.aar`（与包根 `android/` 相同）。  
3. 按 `harmonyos/clink_entry/README.md`、`INTEGRATION.md` 接入 NAPI / JNI。  
4. 建议 **API 12+**（Stage 模型）。

---

## 10. Cocos Creator

本包 **不提供** 专用 Cocos 插件；与 Unity 相同：**仅在原生层** 调用 `mobile.Shield` / clink，脚本经 JsbBridge 取端口后连 **127.0.0.1**。

| 目标 | 原生库 |
| --- | --- |
| Android | `shield-mobile.aar` |
| iOS | `ShieldMobile.xcframework` |

步骤见 `cocos/README.md`；可复制 `cocos/native-bridge/android/ShieldBridge.kt` 到工程并按包名修改。

### uni-app

在 **App 原生壳** 中嵌入与 Android/iOS 相同的 AAR/xcframework，原生层 `init` 后把端口回传 Vue/UTS；游戏 socket 只连 **127.0.0.1**。

---

## 11. 转发规则对应关系

| 控制台 | SDK / 游戏 |
| --- | --- |
| 规则列表第 N 条 | `localPort(N-1)` / `Shield_LocalPort(N-1)` |
| 本地端口（如 20001） | SDK 在 **127.0.0.1:20001** 监听 |
| 源站 | 仅节点访问，客户端不可见 |

若 `Init` 为 **150** 但 `localPort` 为 0，请联系运营检查规则与节点状态。

---

## 12. 封禁 IP 与攻击

Shield 控制台 **没有**「填一个 IP 全平台封禁」的开关。

| 需求 | 做法 |
| --- | --- |
| 封玩家公网 IP | 在 **游戏服 / 网关** 封禁；引导响应里的 **`clientIp`** 或 PC 的 **`dunGetClientIP`** 可作参考 |
| 密钥泄露、被刷 | 联系运营换 Key、停用实例 |
| 包内缺少 AAR/xcframework | 联系运营重新发布完整 SDK 包 |

---

## 13. 常见问题

| 现象 | 可能原因 |
| --- | --- |
| `Init` 一直 **0** | 无在线节点、规则未配、实例配额满 |
| **170** | Key 错误、实例停用或过期 |
| **2**（clink 单参） | 库未带实例 UUID |
| 能 Init 但连不上 127.0.0.1 | 端口索引错误 |
| PC 与移动混用两套库 | 同一进程只保留一种 API |

---

## 14. 本包文档

| 文件 | 内容 |
| --- | --- |
| `README.md` | 目录总览 |
| `docs/sdk-integration-guide.md` | 本文档 |
| 各平台 `README.txt` / `unity/README.md` 等 | 该目录速查 |

**版本**：与下载页或 `shield-sdk.json` 中的 `version` 一致。  
接入问题请先核对实例、密钥、规则与返回值，再联系运营并提供失败时间点。