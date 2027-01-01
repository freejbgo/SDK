# Shield SDK 对接指南

**请只以本文档为准完成接入。** 解压 `shield-sdk.zip` 后，从下方选你的平台，按步骤做到「返回值 150 → 游戏连上 127.0.0.1:端口」即成功。  
文中 `{实例UUID}`、`{密钥}` 向运营方索取；路径均相对 zip 根目录。

---

## 接入检查清单（全部平台通用）

| 步骤 | 你要做的 | 成功标志 |
| --- | --- | --- |
| 1 | 向运营拿到：控制面 HTTPS、**实例 UUID**、**密钥**、已配好的转发规则 | 信息齐全 |
| 2 | 从本 zip 拷贝对应平台的库文件到你的工程 | 编译通过 |
| 3 | 在进游戏服**之前**调用 `Init(实例, 密钥)` 或 `clinkStart(密钥)` | 返回 **150** |
| 4 | 取 `localPort(0)`（或 `Shield_LocalPort(0)` 等） | 端口 > 0 |
| 5 | 游戏 TCP/UDP **只连 `127.0.0.1` + 该端口** | 能进游戏 / 业务通 |
| 6 | 退出或下线时调用 `Stop` / `clinkStop`（可选） | 无残留监听 |

**三条铁律**

1. 不要连源站真实 IP/域名（只在后台由运营配置）。  
2. 不要把源站写进安装包、配置表、日志、UI。  
3. 同一进程不要同时加载 `shield.dll` 与 `libclink.dll`（移动同理，只选一套 API）。

---

## 返回值（排错只看这张表）

| 码 | 含义 | 处理 |
| --- | --- | --- |
| **150** | 隧道就绪 | 连 `127.0.0.1` + 端口 |
| **0** | 网络失败、无节点、配额满等 | 查网络、让运营查节点与规则 |

**配额（code 0）**：`deviceLimit` 限制 **不同设备数**（默认同一 `platform` + 客户端 IP 算一台；同 NAT 多开请区分设备）。新版 SDK 会在引导 JSON 自动带 **`deviceId`**（本机配置文件持久化，路径为用户配置目录下的 `shield/device_id`；也可在 `Init` 前调用 **`SetDeviceID(id)`** 或环境变量 `SHIELD_DEVICE_ID`）。`concurrencyLimit` 限制 **未过期引导会话总数**（并发槽）。两项**分别**判断，任一已满即 `code` 0。同一设备再次 `Init` 会先替换该设备旧会话行。证书约 **1 小时**过期释放；**`Stop`/重 `Init`** 会 `POST /v1/session/release` 释放 `certSerial`（需新版 control + SDK）。
| **170** | 密钥错或实例停用/过期 | 核对密钥与实例状态 |
| **2** | 仅单参 clink：库里没有实例 UUID | 改用双参 `Init`，或向运营要正确构建的库 |

---

## 选 API

| 方式 | 调用 | 适用 |
| --- | --- | --- |
| **推荐** | `Init(实例UUID, 密钥)` | 新项目、PC、Android、iOS |
| **兼容旧 clink** | `clinkStart(密钥)` | 老 PC/移动只换库；实例 UUID 须在运营给你的库里已写好 |

PC 库文件：`windows/shield.dll` + `windows/libclink.dll`，Linux：`linux-x64/libclink.so`。  
移动库：`android/shield-mobile.aar`，`ios/ShieldMobile.xcframework`。

运营给的 **Windows / Linux PC 库** 里 SessionURL 已写好；你仍要在代码里传 **实例 UUID** 和 **密钥**（双参 Init 时）。

---

## A. Windows 游戏（PC）

**库：** `windows/shield.dll`（推荐）或 `windows/libclink.dll`  
**放置：** 与游戏 `exe` 同目录。

### A1 推荐：`Shield_Init`

```c
#include /* 运营包内头文件，若有 */

int code = Shield_Init("{实例UUID}", "{密钥}");
if (code != 150) { /* 查返回值表 */ return; }
int port = Shield_LocalPort(0);   // 第 1 条转发规则
// 用你的 socket API 连接 127.0.0.1:port
```

退出：`Shield_Stop()`。

### A2 旧 clink：`clinkStart`

1. （可选）在 `clinkStart` **之前**：`dunSetAutoChangePort(1)`  
2. `int code = clinkStart("{密钥}");` → 须 **150**  
3. `int port = dunGetCurrentTCPPort(0);`  
4. 若返回 **2**：说明单参库未配实例，改 A1 或换运营提供的库。

退出：`clinkStop()`。

---

## B. Linux 游戏（x64）

**库：** `linux-x64/libclink.so`（与 exe 同目录，或加入 `LD_LIBRARY_PATH`）

步骤同 **A2**（`clinkStart` / `dunGetCurrentTCPPort`）。若运营提供带 `Shield_Init` 的 Linux 构建，步骤同 **A1**。

---

## C. Android

**库：** `android/shield-mobile.aar` → 复制到 App 模块 `app/libs/`。

**1. `app/build.gradle.kts`（或 `.gradle`）**

```kotlin
dependencies {
    implementation(files("libs/shield-mobile.aar"))
}
```

minSdk **21+**，清单保留 `INTERNET`，**不要**写源站域名。

**2. 进服前（Kotlin）**

```kotlin
import mobile.Shield

fun startTunnel(instanceId: String, key: String): Int {
    val s = Shield()
    val code = s.init(instanceId, key)
    if (code != 150L) return code.toInt()
    val port = s.localPort(0).toInt()
    // 后台线程：Socket("127.0.0.1", port)
    return 150
}
```

单参 clink：`s.clinkInit(key)`（须运营 AAR 已配实例 UUID）。

**3. 验收：** 真机 `init` → 150，抓包见游戏连的是 **127.0.0.1**。

---

## D. iOS

**库：** `ios/ShieldMobile.xcframework`

**1.** Xcode 拖入工程 → **General → Embed & Sign**  
**2.** 若链接报错，加 **libc++**  
**3. 进服前（Swift，模块名多为 `Mobile`）**

```swift
let shield = MobileShield()
let code = shield.init("{实例UUID}", "{密钥}")
guard code == 150 else { return }
let port = shield.localPort(0)
// NWConnection / Socket → 127.0.0.1:port
```

控制面必须是 **HTTPS**（正式环境用受信任证书）。

---

## E. Flutter

**插件目录：** `flutter/shield_clink/`

**1. 宿主 `pubspec.yaml`**

```yaml
dependencies:
  shield_clink:
    path: ../flutter/shield_clink   # 按你解压路径改
```

**2. Android：** 把 `android/shield-mobile.aar` 放到  
`flutter/shield_clink/example/android/app/libs/`（或你的 App 的 `libs/`），与 **C** 节相同 `implementation(files(...))`。

**3. iOS：** Xcode Embed `flutter/shield_clink/ios/Frameworks/ShieldMobile.xcframework`（或从 `ios/` 复制）。

**4. Dart（单参 clink，库须已配实例 UUID）**

```dart
import 'package:shield_clink/shield_clink.dart';

final ret = await Clink.start('{密钥}');
if (ret == 150) {
  final port = await Clink.currentTcpPort(port: 0);
  // await Socket.connect('127.0.0.1', port);
}
```

**双参 Init：** 在 Android/iOS 原生写 `mobile.Shield().init(instance, key)`，再用 MethodChannel 把端口传给 Dart。可参考包内 `flutter/shield_clink/example/lib/shield_session.dart` 的调用时机（先 `runApp`，再绑定隧道）。

---

## F. Unity

**拷贝到工程**

| 来源（zip 内） | 放到 Unity 工程 |
| --- | --- |
| `unity/Runtime/ShieldTunnel.cs` | `Assets/Scripts/Shield/` |
| `unity/Plugins/Android/libs/shield-mobile.aar` | `Assets/Plugins/Android/libs/` |
| `unity/Plugins/iOS/ShieldMobile.xcframework` | `Assets/Plugins/iOS/` |

**进服前（C#）**

```csharp
int code = ShieldTunnel.Init("{实例UUID}", "{密钥}");
// 或单参：ShieldTunnel.ClinkStart("{密钥}");
if (code != 150) return;
int port = ShieldTunnel.LocalPort(0);
// new TcpClient("127.0.0.1", port);
```

- **Windows 独立包** 用 `windows/libclink.dll`，不要用 Android AAR。  
- **Editor** 可能返回 -1，以真机/打包为准。

---

## G. 鸿蒙 HarmonyOS

**示例工程：** DevEco 打开 `harmonyos/clink_entry/`  
**AAR：** `harmonyos/clink_entry/entry/libs/shield-mobile.aar`（与 `android/shield-mobile.aar` 相同；若空可向运营补发）

**步骤**

1. DevEco：**entry** 模块依赖本地 AAR（工程结构 → Dependencies → libs）。  
2. 若示例默认是 C++ 桩，按工程内 `entry/src/main/cpp/shield_jni_mobile.cpp.example` 启用真实 JNI（链到 `mobile.Shield`）。  
3. 与 Android 相同调用：`init(实例UUID, 密钥)` → **150** → `localPort(0)` → 游戏连 **127.0.0.1**。  
4. 建议 API **12+**（Stage 模型）。

NAPI/JNI 细节见工程内示例页与 `entry/src/main/cpp/`；逻辑与 **C 节** 一致。

---

## H. Cocos Creator

无单独 Cocos 插件：**Android/iOS 原生层** 嵌入与 **C / D 节** 相同的 AAR、xcframework。

**Android 快捷做法**

1. AAR 放入 Cocos Android 工程 `libs/`，Gradle 增加 `implementation(files("libs/shield-mobile.aar"))`。  
2. 复制 zip 内 `cocos/native-bridge/android/ShieldBridge.kt` 到你的包名目录，改首行 `package`。  
3. TS 示例：

```typescript
const code = native.reflection.callStaticMethod(
  'com/yourcompany/yourgame/ShieldBridge',
  'start',
  '(Ljava/lang/String;Ljava/lang/String;)I',
  instanceId,
  key,
) as number;
if (code === 150) {
  const port = native.reflection.callStaticMethod(
    'com/yourcompany/yourgame/ShieldBridge',
    'localPort',
    '(I)I',
    0,
  ) as number;
  // 连 127.0.0.1:port
}
```

**iOS：** 参考 `unity/Plugins/iOS/` 下桥接方式，在原生注册同样两个方法供 JsbBridge 调用。

---

## I. uni-app（App 壳）

没有独立 uni 模块：**自定义基座 / 原生插件** 里做 **C 节或 D 节**，再把端口数字回传 uni-app：

1. Android：`mobile.Shield().init(实例, key)`  
2. iOS：同上 Swift/ObjC  
3. uni 侧 `uni.requireNativePlugin` 或 UTS 调原生，拿到 port 后 socket 只连 **127.0.0.1**。

---

## 转发规则怎么对应

| 运营控制台 | 你的代码 |
| --- | --- |
| 规则列表第 1 条 | `localPort(0)` / `Shield_LocalPort(0)` |
| 第 N 条 | 索引 `N-1` |
| 「本地端口」如 20001 | SDK 在 **127.0.0.1:20001** 监听 |

**150 但 port 为 0：** 让运营查是否已加规则、节点是否在线。

---

## 常见问题

| 现象 | 原因与处理 |
| --- | --- |
| 一直 **0** | 无节点、规则未配、实例并发满 → 找运营 |
| **170** | 密钥或实例 → 核对后重 Init |
| **2** | 单参 clink 库缺实例 UUID → 双参 Init |
| Init 成功但连不上 | 用错规则序号；或连错地址（必须 127.0.0.1） |
| zip 里没有 aar/xcframework | 向运营要**完整** SDK 包 |

封玩家 IP：在**你自己的游戏服**处理；PC 可用 `dunGetClientIP`，引导里也有 `clientIp`。控制台没有「一键封全世界某 IP」。

---

## 包内其它文件是干什么的

| 路径 | 用途 |
| --- | --- |
| `docs/sdk-integration-guide.md` | **本文档（唯一必读说明）** |
| `README.md` | 目录索引，指向本文档 |
| `windows/`、`linux-x64/`、`android/`、`ios/` | 各平台**库文件** + 一行说明 |
| `flutter/`、`unity/`、`harmonyos/`、`cocos/` | **示例工程或可复制代码**，按上文章节接入 |
| `uni-app/` | 指向 **I 节** |

版本号：下载页或 `shield-sdk.json` 的 `version`。仍失败时，把**返回值、时间、实例名（勿发密钥）** 发给运营排查。