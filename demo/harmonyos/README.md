# HarmonyOS / 鸿蒙 接入（P922）

与 [platform-integration.md](../../docs/platform-integration.md) 一致：游戏仍只连 **`127.0.0.1`** + 本地端口；**源站不出现在安装包或 UI**。本目录为 **文档与集成骨架**（无 CI 真机门禁），实现方式与 Android **gomobile AAR**、Unity/Cocos 原生桥相同。

## 适用版本

| 形态 | 说明 |
| --- | --- |
| **HarmonyOS NEXT**（API 12+，纯鸿蒙） | 推荐 **NAPI** 包装层调用与 Android 相同的 `shield-mobile` 逻辑（见下「NAPI 路径」）。 |
| **Stage 模型 + ArkTS** | UI 用 ArkTS；隧道生命周期在 Native 模块。 |
| 兼容 Android 的方舟运行时（若贵司仍双包） | 可直接嵌入 [demo/android](../android/README.md) 的 `shield-mobile.aar` + Kotlin 桥，步骤同 Android demo。 |

最低系统版本以华为应用市场与贵司 SDK 定为 **API 12+**（与金盾「多平台」对标口径一致）。

## 产物

```bash
cd sdk-core
export LDFLAGS='-X shield/sdk-core.SessionURL=https://<控面>/v1/session'
# 金盾单参（链接期 InstanceID）：
export LDFLAGS="$LDFLAGS -X shield/sdk-core.InstanceID=<实例 UUID>"
./bind_android.sh
# → 产出 shield-mobile.aar（与 Android 共用 mobile 包）
```

将 `shield-mobile.aar` / 解出的 `libgojni.so` 放入鸿蒙工程的 `libs/`（路径以 DevEco 工程为准）。

## 集成路径（二选一）

### A. NAPI（NEXT 推荐）

1. 在 `entry/src/main/cpp` 增加 **NAPI 模块**（C++），与 Unity [ShieldUnityBridge.mm](../unity/Plugins/iOS/ShieldUnityBridge.mm) 同类：导出 `clinkInit(key) -> int`、`localPort() -> int`、`stop()`。
2. NAPI 内部通过 JNI 或 **静态链接已导出的 Go 移动库** 调用 `mobile.Shield.ClinkInit`（与 `bind_android.sh` 一致符号）。
3. ArkTS 侧：

```typescript
// 伪代码：真实符号名以 NAPI 注册名为准
import shield from 'libshield.so'
const ret: number = shield.clinkInit(appKey)
if (ret === 150) {
  const port: number = shield.localPort()
  // 游戏 socket 连 127.0.0.1:port
}
```

4. 链接期已注入 `SessionURL` / `InstanceID`；**勿**在 ArkTS 常量里写源站或 `originHost`。

### B. Android 兼容 AAR（双框架包）

若包体仍含 Android 兼容层：

1. 按 [demo/android/README.md](../android/README.md) 嵌入 `shield-mobile.aar`。
2. 在 ArkTS 通过 **系统提供的 Java/Kotlin 互操作**（或已有 bridge）调用 `mobile.Shield.Init` / `ClinkInit`。
3. §15 **A3**：对 HAP 解压后 `grep -rF originHost`，见 [acceptance-playbook-A3.md](../../docs/acceptance-playbook-A3.md)。

## 返回值

与金盾 / Flutter 相同：**150** 成功、**0** 网络失败、**170** 密钥无效；金盾单参缺链接期 `InstanceID` 可能 **2**。

## §15 验收

| 项 | 留档 |
| --- | --- |
| A1 | Init 150 / 170 + PID：[acceptance-playbook-A1.md](../../docs/acceptance-playbook-A1.md) |
| A2 | 仅 `127.0.0.1`：[acceptance-playbook-A2.md](../../docs/acceptance-playbook-A2.md) |
| A3 | 无源站串：[acceptance-playbook-A3.md](../../docs/acceptance-playbook-A3.md) |
| A6 | 真机鸿蒙条目：`A6-harmonyos-*.txt`，并入 [acceptance-playbook-A6.md](../../docs/acceptance-playbook-A6.md) 三端清单 |

## DevEco 完整工程（P926）

[clink_entry/](clink_entry/) — Stage 工程，DevEco **Open** 即可编译；默认 NAPI 桩，嵌入 `shield-mobile` 后真网联调。

## NAPI 样板（P924）

DevEco 可复制源文件：[napi/](napi/)（`shield_napi_bridge.cpp.example` + JNI stub）；P926 工程内已含可编译 NAPI 源。

## 相关文档

- [mobile-unity-uniapp.md](../../docs/mobile-unity-uniapp.md)（构建与 `LDFLAGS`）
- [demo/flutter/shield_clink](../flutter/shield_clink/README.md)（ArkTS 可参考 `ShieldSession` 非阻塞绑定）
- [demo/cocos](../cocos/README.md)（JSB / 原生桥模式）
