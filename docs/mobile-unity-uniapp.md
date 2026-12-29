# 移动端 / Unity / uni-app 薄绑定（P906）

Android 与 iOS **共用** `sdk-core/mobile` 的 gomobile 导出（与施工报告第 12 节一致），不在各端重写 `engine.go` 逻辑。

## 选哪种 API

| 路径 | 何时用 | 产物 |
| --- | --- | --- |
| **Shield_**（推荐移动新集成） | 双参数实例 + 密钥；与现有 Kotlin/Swift 示例一致 | `shield-mobile.aar` / `ShieldMobile.xcframework` |
| **clink\***（clink 兼容） | 单参数 `key` + 链接期 `InstanceID`；与 Windows `libclink.dll` 语义对齐 | Windows 用 `clinkdll`；**移动仍走 gomobile `ClinkInit`**，不要与 `shielddll` 同进程混载 |

同一进程 **不要** 同时初始化两套符号。

## 构建（与 P840/P841 相同）

```bash
cd sdk-core
# Android
./bind_android.sh # 需要 ANDROID_HOME
# iOS（macOS）
./bind_ios.sh
```

链接期变量（示例）：

```bash
LDFLAGS='-X shield/sdk-core.SessionURL=https://YOUR-CONTROL/v1/session'
# clink 单参 clinkStart：
LDFLAGS="$LDFLAGS -X shield/sdk-core.InstanceID=YOUR-INSTANCE-UUID"
```

将 `LDFLAGS` 传给 `bind_android.sh` / `bind_ios.sh`（脚本内 `go build -ldflags`）。

## gomobile 导出的 clink 辅助方法

在 `Shield` 类型上（Kotlin/Swift 调用名因 bind 而异，一般为 `setAutoChangeLocalPort`、`resolveListenPort` 等）：

| Go | 作用 |
| --- | --- |
| `SetAutoChangeLocalPort` | 须在 `Init` / `ClinkInit` **前**调用 |
| `ResolveListenPort` | TCP 实听端口（P902 映射） |
| `ResolveUDPListenPort` | UDP 实听端口（P904） |
| `ClinkInit(key)` | `clinkStart`；`InstanceID` 在链接期注入 |

`Shield_*` 仍用 `Init(instance, key)`；端口用 `LocalPort(index)` 与上表解析方法组合。

## Unity

1. **Android**：嵌入 AAR，`AndroidJavaObject` 调 `mobile.Shield`（包名以 gomobile 生成为准，常见 `mobile.Mobile` 或 `go.mobile.Mobile`）。
2. **iOS**：嵌入 `ShieldMobile.xcframework`，`[MobileShield ...]` 或 Swift `Mobile` 模块（与 bind 输出一致）。
3. **调用顺序（v2）**：`SetAutoChangeLocalPort` → `ClinkInit` → `ResolveListenPort` 得端口 → 游戏 `connect 127.0.0.1:port`。
4. **Editor / Windows 独立包**：另链 `libclink.dll`，见 [demo/windows/README.md](../demo/windows/README.md)。

不要从 Unity 同时加载 AAR 内的引擎与 Windows `clink.dll`。

## uni-app

1. **App 端**：用 [UTS 原生插件](https://uniapp.dcloud.net.cn/tutorial/run/uts-for-android.html) 或 `uni.requireNativePlugin` 包一层，内部仍调上述 AAR/xcframework 的 `Shield` 方法。
2. **仅文档/Demo 壳**：可保持现有 [demo/android](../demo/android/README.md) 与 [demo/ios](../demo/ios/README.md) 为参考实现，uni-app 插件与二者 **二选一** 文档化，避免双份连接逻辑。
3. **devhttp**：调试构建可继续 `-tags devhttp` 链 `SessionURL` 的 `http://127.0.0.1:…` 规则（§12）；发布构建禁止 devhttp。

## 验收注意

- P906 **不**替代 §15 A6 真机留档；仅补齐官方薄绑定说明。
- `go test ./sdk-core/mobile/...` 与既有 `engine` 测试须保持通过。

更多clink C 符号差异见 [sdk-core-v2-clink.md](sdk-core-v2-clink.md)。**Flutter / 鸿蒙 / 全平台**见 [platform-integration.md](platform-integration.md) · [demo/harmonyos](../demo/harmonyos/README.md)。
