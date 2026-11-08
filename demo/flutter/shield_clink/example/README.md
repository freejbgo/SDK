# clink_example（P916）

金盾同款 **`Clink.start(key)`** 最小 Flutter 壳。依赖父目录 [shield_clink](../) 插件。

## 首次生成平台工程（本仓库未提交完整 `android/`/`ios/`，避免锁死 Flutter 版本）

在已安装 [Flutter 3.x](https://docs.flutter.dev/get-started/install) 的机器上：

```bash
cd demo/flutter/shield_clink
# 若尚无 example/android，在 example 目录生成平台文件：
cd example
flutter create . --project-name clink_example --org com.shield --platforms=android,ios
```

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
flutter run
```

真机需能访问控制面 HTTPS。§15 可选留档：`docs/acceptance-records/A6-flutter-*.txt`。

## 代码结构

- [lib/main.dart](lib/main.dart) — 仅 `runApp`，不在此 await 盾启动（与金盾官网片段不同）。
- [lib/shield_session.dart](lib/shield_session.dart) — 推荐封装 `ShieldSession.bind(key)`。

`flutter create` 时不要覆盖已有 `lib/`（使用 `--no-overwrite` 或只生成平台目录）。
