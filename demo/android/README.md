# Android Shield demo (P840)

Sample app that calls `Shield.init` on a **background worker thread**, shows the returned code (expected **150**), then connects to `127.0.0.1` on `Shield.localPort(0)` over TLS and appends `pong` lines. The UI only collects instance id and key — no origin host or port.

## Build the gomobile AAR

```bash
cd sdk-core
export ANDROID_HOME=...   # Android SDK
./bind_android.sh
cp shield-mobile.aar ../demo/android/app/libs/
```

## Run

Open `demo/android` in Android Studio or:

```bash
cd demo/android
./gradlew :app:assembleDebug
```

Install the APK on a device or emulator that can reach your control plane and local tunnel. Set `SessionURL` on the engine at AAR build time (`-ldflags "-X shield/sdk-core.SessionURL=..."`) when linking the mobile package.

## Unity / uni-app / 金盾 v2（P906）

- 薄绑定与 **Shield vs clink** 选型、gomobile 上的 `SetAutoChangeLocalPort` / `ResolveListenPort` / `ClinkInit`：[docs/mobile-unity-uniapp.md](../../docs/mobile-unity-uniapp.md)
- 本 Demo 仍用 v1 **`Init(instance, key)`**；金盾兼容：按该文档链 `InstanceID` 并改调 `ClinkInit`。
