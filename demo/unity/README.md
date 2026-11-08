# Unity 薄绑定示例（P917）

在 Unity **IL2CPP / Mono** 手游中嵌入与 [mobile-unity-uniapp.md](../../docs/mobile-unity-uniapp.md) 相同的 gomobile 产物，**不**在 C# 里重写隧道逻辑。

## 产物

| 平台 | 文件 | 来源 |
| --- | --- | --- |
| Android | `shield-mobile.aar` | `sdk-core/bind_android.sh` |
| iOS | `ShieldMobile.xcframework` | `sdk-core/bind_ios.sh` |

链接期（与 Flutter/Android demo 相同）：

```bash
export LDFLAGS='-X shield/sdk-core.SessionURL=https://控面/v1/session -X shield/sdk-core.InstanceID=<UUID>'
```

## 目录建议

```
Assets/
  Plugins/Android/libs/shield-mobile.aar
  Plugins/iOS/
    ShieldMobile.xcframework/
    ShieldUnityBridge.mm   # P918：__Internal → MobileShield
  Scripts/Shield/
    ShieldTunnel.cs
```

**iOS**：将 [Plugins/iOS/ShieldUnityBridge.mm](Plugins/iOS/ShieldUnityBridge.mm) 加入 Xcode/Unity iOS 工程，并 Embed `ShieldMobile.xcframework`。`ShieldTunnel.cs` 通过 `DllImport("__Internal")` 调用桥接函数。

## C# 用法（v2 金盾单参）

将 [Runtime/ShieldTunnel.cs](Runtime/ShieldTunnel.cs) 拷入工程。典型流程：

1. （可选）`ShieldTunnel.SetAutoChangeLocalPort(true)` — 须在 `ClinkStart` 前。
2. `int code = ShieldTunnel.ClinkStart(key);` — **150** 成功。
3. `int port = ShieldTunnel.LocalPort(0);` — 游戏 `TcpClient("127.0.0.1", port)`。

v1 双参：`ShieldTunnel.Init(instanceId, key)`。

## 与金盾 / Flutter 文档差异

- 不要求在 Unity 的 `Awake` 里照搬官网 Flutter `main()` 片段；可在登录成功后再调 `ClinkStart`。
- Editor 下脚本返回桩码 **-1**，真机或 Android/iOS Build 才链 AAR/xcframework。
- PC 独立包请用 [demo/windows](../windows/README.md) 的 `libclink.dll`，不要与移动 AAR 同进程加载。

## 验收

- 开发机：`go test ./sdk-core/mobile/...`
- §15 A6：真机构建后留档 `A6-unity-*.txt`
