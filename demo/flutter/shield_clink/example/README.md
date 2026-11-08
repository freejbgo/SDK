# clink_example（P916）

金盾同款 **`Clink.start(key)`** 最小 Flutter 壳。依赖父目录 [shield_clink](../) 插件。

## 平台工程（P919）

`android/`、`ios/` 已进仓（Flutter **3.47.9** stable，见 [.metadata](.metadata)）。复制 [android/local.properties.example](android/local.properties.example) → `android/local.properties`，填写 `sdk.dir` 与 `flutter.sdk`。

## 嵌入原生库

与 [demo/android](../../../android/README.md) 相同：

```bash
cd sdk-core
export LDFLAGS='-X shield/sdk-core.SessionURL=https://YOUR/v1/session -X shield/sdk-core.InstanceID=YOUR-UUID'
./bind_android.sh
./bind_ios.sh
```

- **Android**：`cp shield-mobile.aar example/android/app/libs/`，在 `example/android/app/build.gradle.kts` 的 `dependencies` 中加：

```kotlin
implementation(files("libs/shield-mobile.aar"))
```

- **iOS**：在 Xcode 打开 `example/ios/Runner.xcworkspace`，Embed **ShieldMobile.xcframework**。

## 运行

```bash
cd demo/flutter/shield_clink/example
flutter pub get
flutter test    # 无 AAR 时仅测 UI 壳
flutter run     # 需 libs/shield-mobile.aar 与 LDFLAGS 产物
```

真机需能访问控制面 HTTPS。§15 可选留档：`docs/acceptance-records/A6-flutter-*.txt`。

## 代码结构

- [lib/main.dart](lib/main.dart) — 仅 `runApp`，不在此 await 盾启动（与金盾官网片段不同）。
- [lib/shield_session.dart](lib/shield_session.dart) — 推荐封装 `ShieldSession.bind(key)`。

若需升级 Flutter 大版本：在 example 目录 `flutter create . --no-overwrite` 并复核 `.metadata`。
