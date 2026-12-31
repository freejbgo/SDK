# Unity 接入

在 **IL2CPP / Mono** 手游中使用包内 gomobile 库，游戏只连 **`127.0.0.1` + 本地端口**，不要在 C# 里写源站地址。

## 拷贝到工程

| 平台 | 包内路径 → Unity |
| --- | --- |
| 脚本 | `unity/Runtime/ShieldTunnel.cs` → `Assets/Scripts/Shield/` |
| Android | `unity/Plugins/Android/libs/shield-mobile.aar` |
| iOS | `unity/Plugins/iOS/ShieldMobile.xcframework` 与 `ShieldUnityBridge.mm`（若有） |

## 调用

**双参（推荐）**

```csharp
int code = ShieldTunnel.Init("实例-UUID", "sk-your-key");
if (code != 150) { /* 处理错误 */ return; }
int port = ShieldTunnel.LocalPort(0);
// new TcpClient("127.0.0.1", port);
```

**单参 clink**（需运营提供的移动库已配置实例 UUID）

```csharp
ShieldTunnel.SetAutoChangeLocalPort(true); // 可选，须在 ClinkStart 前
int code = ShieldTunnel.ClinkStart(key);
```

## 注意

- **Windows 独立包** 使用包根 `windows/libclink.dll`，不要用 Android AAR。  
- **Unity Editor** 常未链接真移动库，可能返回 **-1**，以真机为准。

完整说明见 **`docs/sdk-integration-guide.md` 第 8 节**。