# shield_clink（Flutter 插件）

封装原生 **clink 单参** `Clink.start(key)`；背后为 gomobile **`ClinkInit`**。  
双参 **`Init(instance, key)`** 请在 Android/iOS 原生层直接调 `mobile.Shield`，或通过 MethodChannel 扩展本插件。

## 返回值

| 值 | 含义 |
| --- | --- |
| 150 | 成功 |
| 0 | 网络/隧道失败 |
| 170 | 密钥无效 |
| 2 | 单参模式但 AAR/xcframework 未配置实例 UUID |

## 集成

```yaml
dependencies:
  shield_clink:
    path: ../flutter/shield_clink
```

- **Android**：`example/android/app/libs/shield-mobile.aar`（包内通常已复制）；或在宿主 `app/libs/` 放入同目录 AAR。  
- **iOS**：Embed `ios/Frameworks/ShieldMobile.xcframework`。

## 示例

```dart
import 'package:shield_clink/shield_clink.dart';

final ret = await Clink.start(key);
if (ret == 150) {
  final port = await Clink.currentTcpPort(port: 0);
}
```

可运行工程：`example/`（见 `example/README.md`）。  
总览见 **`docs/sdk-integration-guide.md` 第 7 节**。