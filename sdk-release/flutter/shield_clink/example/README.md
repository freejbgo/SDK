# shield_clink 示例 App

演示首屏绑定隧道，逻辑见 `lib/shield_session.dart`。

## 环境

- 安装 Flutter SDK（建议 3.x stable）。  
- Android：复制 `android/local.properties.example` → `android/local.properties`，填写 `sdk.dir` 与 `flutter.sdk`。

## 原生库

包内通常已包含：

- `android/app/libs/shield-mobile.aar`  
- iOS：`../ios/Frameworks/ShieldMobile.xcframework`（在 Xcode 中 Embed）

若缺失，从 SDK 包根 `android/`、`ios/` 复制。

## 运行

```bash
cd example
flutter pub get
flutter run
```

真机需能访问运营提供的控制面 HTTPS。  
对接说明见 **`docs/sdk-integration-guide.md` 第 7 节**。