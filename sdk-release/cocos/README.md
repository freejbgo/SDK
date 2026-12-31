# Cocos Creator 接入

本包 **不** 附带 Cocos 专用插件。做法与 Unity 相同：在 **原生层** 调用 `mobile.Shield`（或 clink），脚本通过 JsbBridge 拿端口后连接 **`127.0.0.1`**。

## 原生库

| 目标 | 文件 |
| --- | --- |
| Android（API 21+） | `android/shield-mobile.aar` |
| iOS（11+） | `ios/ShieldMobile.xcframework` |

## 推荐流程

1. 原生：`init(实例UUID, key)` 或 `clinkInit(key)` → 返回 **150**。  
2. 原生：`localPort(0)`，把端口传给 JS/TS。  
3. 游戏 socket **只连 `127.0.0.1:port`**。

## 脚本侧（示例）

```typescript
const code = native.reflection.callStaticMethod(
  'com/your/pkg/ShieldBridge',
  'start',
  '(Ljava/lang/String;Ljava/lang/String;)I',
  instanceId,
  key,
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

类名与签名以你实现的 `ShieldBridge` 为准；iOS 可参考包内 `unity/Plugins/iOS/` 下的桥接写法。

## 不要

- 不要在 TS 里 `fetch` 源站或把源站写进构建配置。  
- 不要与 PC 的 `libclink.dll` 在同一进程混用两套盾库。

详见 **`docs/sdk-integration-guide.md` 第 10 节**。