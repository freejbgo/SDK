# iOS Shield demo (P841)

SwiftUI sample that calls `MobileShield.init` off the main actor, shows the returned code (150 / 170 on device as exercised manually), then TLS-pings `127.0.0.1` on `localPort(0)` and lists replies. The form only asks for instance id and key — no origin host or port.

`Info.plist` intentionally omits `NSAppTransportSecurity` exceptions (release-friendly per §12).

## Build the xcframework (macOS)

```bash
cd sdk-core
./bind_ios.sh
cp -R ShieldMobile.xcframework ../demo/ios/
```

## Xcode

1. Create a new iOS App (SwiftUI) named **ShieldDemo** or open the sources under `demo/ios/ShieldDemo/`.
2. Embed `ShieldMobile.xcframework` (from gomobile bind).
3. Link `Mobile` / import `Mobile` in Swift (adjust if your bind output uses a different module name).
4. Set `SessionURL` via `-ldflags` when rebuilding the mobile bind if needed.
5. Run on a simulator or device; verify Init shows **150** with a live backend and that `pong` lines appear.

Record device results for §15 acceptance (150 and 170 paths) outside this repo step.

## Unity / uni-app / 金盾 v2（P906）

- 官方薄绑定说明：[docs/mobile-unity-uniapp.md](../../docs/mobile-unity-uniapp.md)
- 本 Demo 使用 v1 `Init`；v2 单参 `ClinkInit` 与端口映射 API 见上，链接期须注入 `InstanceID`。
