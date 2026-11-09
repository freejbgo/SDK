# Flutter：shield_clink（P915）

金盾风格 **`Clink.start(key)`**，背后调用 gomobile **`ClinkInit`**（单参 + 链接期 `InstanceID`）或过渡期双参 **`Init`**（instance + key）。

## 返回值

| 值 | 含义 |
| --- | --- |
| 150 | 成功 |
| 0 | 网络/隧道不通 |
| 170 | 密钥无效 |
| 2 | 未注入 `InstanceID`（仅单参 clink） |

## 前置：绑定原生库

与 [demo/android](../../android/README.md) / [demo/ios](../../ios/README.md) 相同：

```bash
cd sdk-core
export LDFLAGS='-X shield/sdk-core.SessionURL=https://YOUR/v1/session -X shield/sdk-core.InstanceID=YOUR-UUID'
export ANDROID_HOME=...
./bind_android.sh
./bind_ios.sh   # macOS
```

## 集成到 Flutter App

1. `pubspec.yaml`：

```yaml
dependencies:
  shield_clink:
    path: ../demo/flutter/shield_clink   # 或发版后 git/path 依赖
```

2. **Android**：把 `shield-mobile.aar` 放入 App `android/app/libs/`，`build.gradle` 增加：

```kotlin
dependencies {
    implementation(files("libs/shield-mobile.aar"))
}
```

并在根工程 `settings.gradle` 引入本插件（Flutter 3 自动注册 `pubspec` 中的 plugin）。

3. **iOS**：在宿主 Xcode 工程 **Embed** `ShieldMobile.xcframework`，`pod install` 后编译。

4. **main.dart**：

```dart
import 'package:shield_clink/shield_clink.dart';

void main() async {
  WidgetsFlutterBinding.ensureInitialized();
  const key = 'YOUR_KEY';
  final ret = await Clink.start(key);
  if (ret == 150) {
    debugPrint('APP盾启动成功');
  }
  runApp(const MyApp());
}
```

5. 游戏 TCP：连 `127.0.0.1` + `await Clink.currentTcpPort(port: ruleLocalPort)`。

## 示例 App（P916）

```bash
cd example
# 首次见 example/README.md — flutter create 与 AAR 嵌入
flutter pub get && flutter run
```

## 限制

- 本包 **不** 内含 AAR/xcframework（体积与 LDFLAGS 因实例而异）。
- CI 不跑 Flutter；本地 `flutter analyze` 需在安装 Flutter SDK 后于本目录执行。
- §15 A6 Flutter 留档：见 [docs/platform-integration.md](../../../docs/platform-integration.md)。
