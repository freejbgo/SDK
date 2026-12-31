# iOS

## 文件

`ShieldMobile.xcframework` — 拖入 Xcode，**Embed & Sign**；必要时链接 **libc++**。

## 调用（Swift）

```swift
let shield = MobileShield()
let code = shield.init("实例-UUID", "sk-your-key")
guard code == 150 else { return }
let port = shield.localPort(0)
// 连 127.0.0.1:port
```

模块名以 Xcode 为准（多为 `Mobile`）。

详见 **`docs/sdk-integration-guide.md` 第 6 节**。