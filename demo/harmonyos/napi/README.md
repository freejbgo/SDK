# HarmonyOS NAPI 样板（P924）

复制到 DevEco **entry** 工程的 `src/main/cpp/`，并在 `CMakeLists.txt` 中编入 `shield_napi_bridge.cpp`（由本目录 `.example` 改名）且链入 `shield-mobile`（与 [bind_android.sh](../../../sdk-core/bind_android.sh) 相同 AAR / `.so`）。

符号与 Unity [ShieldUnityBridge.mm](../../unity/Plugins/iOS/ShieldUnityBridge.mm) 对齐，便于跨引擎共用测试脚本。

## 文件

| 文件 | 作用 |
| --- | --- |
| `shield_napi_bridge.cpp.example` | `extern "C"` 导出；在 OHOS 工程内 `#include "napi/native_api.h"` 并注册 NAPI |
| `shield_jni_stub.cpp.example` | 若无现成 Java 互操作，用 JNI 调 `mobile.Shield`（与 Android demo 同类） |

## 注册（示意）

在鸿蒙工程的 `Init` 中注册：

```cpp
// napi_value Init(napi_env env, napi_value exports) {
//   napi_property_descriptor desc[] = {
//     { "clinkInit", nullptr, NapiClinkInit, ... },
//     { "localPort", nullptr, NapiLocalPort, ... },
//   };
//   napi_define_properties(env, exports, ...);
// }
```

ArkTS：`import shield from 'libshield.so'`（模块名以工程为准）。

## 构建前置

```bash
cd sdk-core
export LDFLAGS='-X shield/sdk-core.SessionURL=https://<控面>/v1/session -X shield/sdk-core.InstanceID=<UUID>'
./bind_android.sh
```

将产出放入鸿蒙 `libs/`，并按 [demo/harmonyos/README.md](../README.md) 做 §15 A1/A2/A3。

## CI

本目录 **不** 纳入 `ci.sh`（无 DevEco 头文件）；现场以 A6 鸿蒙留档为准。
