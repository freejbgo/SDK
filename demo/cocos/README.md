# Cocos Creator 接入（P918）

金盾将 Cocos 归入「其他平台」；本仓库 **不** 维护专用 Cocos 插件包，沿用与 **Unity 相同** 的约定：**只在原生层** 调用 gomobile `mobile.Shield` / `ClinkInit`，脚本侧拿返回码与 `127.0.0.1` 端口。

## 推荐架构

| Cocos 目标 | 原生层 | 脚本层 |
| --- | --- | --- |
| **Android**（5.0+ / API 21） | `shield-mobile.aar`，Java/Kotlin 调 `mobile.Shield` | JS/TS 经 [JsbBridge](https://docs.cocos.com/creator/manual/) 或自定义 native 反射 |
| **iOS**（11+） | `ShieldMobile.xcframework` | 同上，或 ObjC++ 薄封装 |
| **HarmonyOS 等** | 未覆盖 | 需自研原生桥 |

与 [demo/unity](../unity/README.md) 相同：构建 AAR/xcframework 时必须 `LDFLAGS` 注入 `SessionURL` 与 `InstanceID`（金盾单参 `clinkInit`）。

## 调用顺序（clink）

1. 原生：`setAutoChangeLocalPort(true)`（可选，须在 start 前）。
2. 原生：`clinkInit(key)` → **150** 成功。
3. 原生：`localPort(0)` → 把端口回传脚本。
4. 游戏 socket 只连 **`127.0.0.1:port`**，不要写源站主机名。

## 脚本示例（伪代码）

```typescript
// 假设已在原生注册 cocos.shield.clinkStart
const code = native.reflection.callStaticMethod(
  'com/your/pkg/ShieldBridge',
  'clinkStart',
  '(Ljava/lang/String;)I',
  bootstrapKey,
);
if (code === 150) {
  const port = native.reflection.callStaticMethod(
    'com/your/pkg/ShieldBridge',
    'localPort',
    '(I)I',
    0,
  );
  // net.connect('127.0.0.1', port)
}
```

具体类名与签名以你实现的 `ShieldBridge.java` / iOS `.mm` 为准；可直接复用 [demo/unity/Plugins/iOS/ShieldUnityBridge.mm](../unity/Plugins/iOS/ShieldUnityBridge.mm) 中的 C 符号名，改成单一 `extern "C"` 库供多引擎调用。

## 不要做的事

- 不要在 TypeScript 里用 `fetch` 直连源站或把源站写进构建配置（违反施工报告 A3）。
- 不要同时加载 Cocos 原生壳与 Windows `libclink.dll`。
- 不要用 `localhost` 代替 `127.0.0.1`（与 SDK 监听一致）。

## 验收

- 原生单测仍以 `go test ./sdk-core/...` 为准。
- 真机留档可命名 `docs/acceptance-records/A6-cocos-*.txt`（gitignore）。
