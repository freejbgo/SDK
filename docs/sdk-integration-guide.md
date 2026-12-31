# Shield SDK 对接指南（客户开发用）

本文档随 **`shield-sdk.zip`** 分发。按你目标平台跳转到对应章节，逐步完成集成。  
包内路径均相对 zip 根目录（与 `README.md` 同级）。

---

## 0. 接入前准备（向运营方索取）

| 项 | 说明 | 示例 |
| --- | --- | --- |
| **控制面地址** | HTTPS，用于会话引导 | `https://game-shield.example.com` |
| **SessionURL** | 固定为 `{控制面}/v1/session` | `https://game-shield.example.com/v1/session` |
| **实例 UUID** | 控制台「实例」页 | `550e8400-e29b-41d4-a716-446655440000` |
| **实例密钥 Key** | 控制台「密钥」页，**仅客户端使用** | `sk-live-…`（勿写进公开 UI） |
| **转发规则** | 运营在后台配置：`本地端口` ↔ 源站 | 你只连 **127.0.0.1 + 本地端口** |

你**不需要**向运营索取节点 IP 列表，也**不用**在客户端配置接入点。线路由主控在引导里下发（`accessPoints` 的拨号地址）；运营增删节点或调整拨号 IP 后，一般只需 **重新 Init**（改转发规则后通常也必须重新 Init），**不必**改 SessionURL 或实例 UUID。

运营在控制台/API 登记节点时使用四数组 `dialAddrs` / `egressIps` / `dialAddrs6` / `egressIps6`（与引导里的 `dialAddr` 不是同一层 JSON）。速查见仓库 [platform-integration.md](platform-integration.md#运营节点四数组速查)（仅全栈/运维）。

**硬约束（必须遵守）**

1. 游戏客户端 **只连接 `127.0.0.1`（或 `::1`）+ SDK 返回的本地 TCP 端口**。  
2. **不要在**安装包、日志、UI 中暴露真实源站 IP/域名/端口。  
3. 同一进程 **不要**同时加载 `shield.dll` 与 `libclink.dll`（或 Shield 与 clink 两套移动 API）。

---

## 1. 工作原理（1 分钟）

```text
[你的游戏进程]
    │  Init(实例, 密钥) 或 clinkStart(密钥)
    ▼
[SDK 本地监听 127.0.0.1:localPort]
    │  TLS 隧道
    ▼
[接入节点] ──► [你在控制面配置的源站 host:port]
```

1. SDK 向 **SessionURL** 拉取会话与隧道配置（证书、规则、接入点）。  
2. 在本地绑定 **127.0.0.1:localPort**（`localPort` 对应控制台转发规则里的「本地端口」）。  
3. 你的游戏 `connect("127.0.0.1", port)`，流量经节点转到源站。

接入点里：**`dialAddr` 是真实连接的 IP**；**`host` 仅用于 TLS 校验**（可能是运营侧自动生成的内部名，**不要**指望用 DNS 解析 `host` 来连节点）。

---

## 2. 返回值与排错

| 返回值 | 含义 | 建议处理 |
| --- | --- | --- |
| **150** | 隧道就绪，可以连接本地端口 | 继续 `connect 127.0.0.1` |
| **0** | 网络失败、超时、无可用节点等 | 检查网络、节点是否在线、规则是否配置 |
| **170** | 密钥错误或实例停用/过期 | 核对 Key、实例状态、到期时间 |
| **2** | 仅 **clink 单参**模式：链接期未注入 `InstanceID` | 检查构建参数或改用 `Shield_Init(实例, key)` |

双参 **`Shield_Init(instanceUUID, key)`** 不会出现 **2**。

---

## 3. 选择 API：Shield（推荐）还是 Clink 兼容

| API | 初始化 | 适用 |
| --- | --- | --- |
| **Shield_*** | `Init(实例UUID, 密钥)` | 新接入、PC、移动 gomobile 均可 |
| **clink 兼容** | `clinkStart(密钥)`，**InstanceUUID 在编译 DLL/AAR 时注入** | 老项目只换库 |

- PC：`windows/shield.dll`（Shield）或 `windows/libclink.dll`（clink）。  
- 移动：`android/shield-mobile.aar`、`ios/ShieldMobile.xcframework`（gomobile，见下）。  
- 符号细节见 `docs/sdk-core-v2-clink.md`。

主控 `install.sh` 会在分发前把 **Win/Linux 库**里的 `SessionURL` 写成该主控的 `https://…/v1/session`（移动库不变）。集成时仍须在运行时传入正确**实例 UUID** 与**密钥**。

---

## 4. Windows（PC）对接

### 4.1 文件

| 文件 | 路径 |
| --- | --- |
| Shield 动态库 | `windows/shield.dll` + 生成头文件（若包内提供） |
| Clink 兼容库 | `windows/libclink.dll` + `libclink.h` |

将 DLL 放到游戏 **exe 同目录**或加入 `PATH`。

### 4.2 Shield_Init（推荐）

```c
// 伪代码：以包内头文件为准
int code = Shield_Init("550e8400-e29b-41d4-a716-446655440000", "sk-your-key");
if (code != 150) {
    // 0 / 170 见上表
    return;
}
int port = Shield_LocalPort(0);  // 第 0 条就绪规则对应端口
// 使用你的 socket API 连接 127.0.0.1:port
```

### 4.3 Clink（单参）

1. 确认 `libclink.dll` 链接期已注入 `InstanceID`（否则 `clinkStart` 返回 **2**）。  
2. 可选：`dunSetAutoChangePort(1)` **必须在** `clinkStart` **之前**。  
3. `clinkStart(key)` → **150** 后 `dunGetCurrentTCPPort(ruleIndex)` 取端口。  
4. 连接 `127.0.0.1:port`。

### 4.4 生命周期

- 退出前调用 `Shield_Stop()` / `clinkStop()`。  
- 重复 Init：运行中再次 Init 会重新引导，可能断开已有本地连接。

---

## 5. Android 对接

### 5.1 文件

- `android/shield-mobile.aar`  
- 若使用包内 Flutter 示例：已复制到 `flutter/shield_clink/example/android/app/libs/shield-mobile.aar`

### 5.2 Gradle

在 **App** 模块 `build.gradle` / `build.gradle.kts`：

```kotlin
dependencies {
    implementation(files("libs/shield-mobile.aar"))
}
```

将 AAR 放入 `app/libs/`。若 minSdk < 21，请升到 **API 21+**。

### 5.3 Kotlin 示例（Shield 双参）

与包内 Flutter 示例目录旁路的 Android demo 一致（`import mobile.Shield`）：

```kotlin
import mobile.Shield

private val shield = Shield()

fun startShield(instanceId: String, key: String): Int {
    val code = shield.init(instanceId, key)
    if (code != 150) return code
    val port = shield.localPort(0)
    // 后台线程：Socket 连接 InetSocketAddress("127.0.0.1", port)
    return 150
}
```

完整可运行示例见仓库 `demo/android`；包内可参考 `flutter/shield_clink/example/android` 的依赖配置。

**Clink 单参**：`shield.clinkInit(key)`；需 AAR 构建时带 `InstanceID` 链接参数。

### 5.4 权限与网络

- 需要 **INTERNET**。  
- 勿在清单或 UI 中声明源站地址。

### 5.5 验收

- 真机调用 `init` 返回 **150**。  
- Wireshark 仅见访问控制面与节点，游戏 TCP 目标为 **127.0.0.1**。

---

## 6. iOS 对接

### 6.1 文件

- `ios/ShieldMobile.xcframework`  
- Flutter 包内副本：`flutter/shield_clink/ios/Frameworks/ShieldMobile.xcframework`

### 6.2 Xcode

1. 将 `ShieldMobile.xcframework` 拖入工程。  
2. **General → Frameworks, Libraries, and Embedded Content** 设为 **Embed & Sign**。  
3. 链接 **libc++**（若链接报错再添加）。

### 6.3 Swift 示例（Shield）

```swift
import Mobile // gomobile 绑定；若 Xcode 显示不同模块名以工程为准

let shield = MobileShield()
let code = shield.init("INSTANCE-UUID", "sk-your-key")
guard code == 150 else { /* 处理 0/170 */ return }
let port = shield.localPort(0)
// 使用 NWConnection / GCDAsyncSocket 连 127.0.0.1:port
```

Clink：`clinkInit(key)`，顺序与 Android 相同。

### 6.4 App Transport Security

控制面须 **HTTPS**。若试用自签证书，仅在调试阶段按运营说明配置 ATS 例外；上线应使用受信任证书。

---

## 7. Flutter 对接

### 7.1 使用包内插件

路径：`flutter/shield_clink/`

在宿主 `pubspec.yaml`：

```yaml
dependencies:
  shield_clink:
    path: ../flutter/shield_clink   # 解压后按你的目录调整
```

### 7.2 原生库

- Android：`example/android/app/libs/shield-mobile.aar`（包内已带则直接用）。  
- iOS：Embed `ios/Frameworks/ShieldMobile.xcframework`。

### 7.3 Dart 示例

```dart
import 'package:shield_clink/shield_clink.dart';

Future<void> bindTunnel(String key) async {
  final ret = await Clink.start(key);
  if (ret != 150) {
    throw StateError('shield start failed: $ret');
  }
  final port = await Clink.currentTcpPort(port: 0);
  // Socket.connect('127.0.0.1', port);
}
```

完整示例见 `flutter/shield_clink/example/lib/shield_session.dart`（首屏绑定，不阻塞 `runApp`）。

**注意**：`Clink.start` 为 clink 单参路径，需原生库链接期带 `InstanceID`；或改用 MethodChannel 调原生 `Init(instance, key)`。

---

## 8. Unity 对接

### 8.1 拷贝文件

| 平台 | 包内路径 → Unity 工程 |
| --- | --- |
| Android | `unity/Plugins/Android/libs/shield-mobile.aar` → `Assets/Plugins/Android/libs/` |
| iOS | `unity/Plugins/iOS/ShieldMobile.xcframework` + `ShieldUnityBridge.mm` |
| 脚本 | `unity/Runtime/ShieldTunnel.cs` → `Assets/Scripts/Shield/` |

### 8.2 C# 调用（clink 单参）

```csharp
// 登录成功或进服前
ShieldTunnel.SetAutoChangeLocalPort(true); // 可选，须在 ClinkStart 前
int code = ShieldTunnel.ClinkStart(key);
if (code != 150) { /* 错误 */ return; }
int port = ShieldTunnel.LocalPort(0);
// new TcpClient("127.0.0.1", port);
```

双参：`ShieldTunnel.Init(instanceId, key)`。

### 8.3 注意

- **Editor / Windows 独立包** 用 `windows/libclink.dll`，不要用移动 AAR。  
- 真机构建才链移动库；Editor 常返回桩码 **-1**。

详见 `unity/README.md`。

---

## 9. 鸿蒙 HarmonyOS

1. 打开包内 DevEco 工程：`harmonyos/clink_entry/`。  
2. AAR：`harmonyos/clink_entry/entry/libs/shield-mobile.aar`（包内应已存在）。  
3. 阅读 **`harmonyos/clink_entry/INTEGRATION.md`** 与 **`harmonyos/clink_entry/README.md`**，按 NAPI / ArkTS 示例初始化。  
4. 最低 API **12+**（Stage 模型）。

---

## 10. uni-app / Cocos

| 引擎 | 文档 |
| --- | --- |
| uni-app | `docs/mobile-unity-uniapp.md` § uni-app |
| Cocos | `cocos/README.md` |

原则相同：嵌入 **同一份** `shield-mobile.aar` / `ShieldMobile.xcframework`，在原生层调 `Init`，游戏连 **127.0.0.1**。

---

## 11. 与控制台「转发规则」的对应关系

| 控制台 | SDK / 游戏 |
| --- | --- |
| 规则列表第 N 条 | `Shield_LocalPort(N-1)` / `localPort(N-1)` |
| `localPort`（如 20001） | SDK 在 **127.0.0.1:20001** 监听（若规则就绪） |
| 源站 host:port | **仅节点访问**，客户端不可见 |

若 `Init` 返回 **150** 但 `localPort` 为 0，检查该实例是否已添加规则、节点是否被运营信任且在线。

---

## 11.1 封禁玩家 IP、被攻击时怎么办

Shield **控制台没有**「填一个 IP 就全平台封掉」的开关。

| 你想做的事 | 建议 |
| --- | --- |
| 封某个**玩家公网 IP** | 在**你自己的游戏服 / 网关**封禁。引导成功时响应里的 **`clientIp`** 即该次会话看到的客户端地址（PC clink 可用 **`dunGetClientIP`** 等，以包内头文件为准）。 |
| 实例被刷、密钥泄露 | 联系运营：**吊销密钥**、换 Key 后重新 Init；必要时 **停用实例**。 |
| 刷引导接口 | 由运营在 **CDN/WAF** 与主控 **`/v1/session` 按 IP 限流**（默认每 IP 每分钟 30 次）缓解；分散攻击需高防等产品。 |
| 打节点公网端口 | 运营在 **机房 / 节点机防火墙** 处理；客户端无法通过改配置代替。 |

「设备数 / 并发」达限时，**新** `Init` 可能返回 **0**，属于整实例配额，不能替代按 IP 拉黑。

---

## 12. 常见问题

| 现象 | 可能原因 |
| --- | --- |
| `Init` 一直 **0** | 无节点、节点未信任、心跳超时、规则端口与节点 `listen_ports` 无交集 |
| **170** | Key 错误、实例停用、实例过期 |
| **2**（clink） | 单参模式但库未链入 `InstanceID` |
| 能 Init 但连不上 127.0.0.1 | 连错端口索引；防火墙拦截本机回环（少见） |
| Android/iOS 正常、PC 失败 | 是否混载两套 DLL；SessionURL 是否与运营环境一致 |
| zip 里缺 AAR/xcframework | 运营未用 CI 全量包，请联系重新发布 Release 并装主控 |
| 运营换了节点 / IP，要改代码吗 | 通常不用；重新 **Init**。仅当换密钥、换实例、改规则本地端口时才改配置 |
| 要在游戏里封 IP | 用 **`clientIp` / dunGetClientIP**，在源站封，不是在 Shield 控制台填黑名单 |

---

## 13. 文档索引（本包内）

| 文件 | 内容 |
| --- | --- |
| `README.md` | 包结构总览 |
| `docs/sdk-integration-guide.md` | 本文档 |
| `docs/platform-integration.md` | 平台矩阵与 API 对照 |
| `docs/mobile-unity-uniapp.md` | Unity / uni-app 细节 |
| `docs/sdk-core-v2-clink.md` | clink C API 与 `libclink` |

---

**版本**：与 `shield-sdk.json` 中 `version` 字段一致。接入问题请先核对实例、密钥、规则与返回值，再联系运营提供控制面日志时间点。