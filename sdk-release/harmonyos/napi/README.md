# HarmonyOS NAPI 参考

将本目录中的 `.example` 源文件复制到你的 DevEco **entry** 工程 `src/main/cpp/`，在 `CMakeLists.txt` 中编入并重命名为正式文件名。

| 文件 | 作用 |
| --- | --- |
| `shield_napi_bridge.cpp.example` | NAPI 导出；在工程内注册 `clinkInit`、`localPort` 等 |
| `shield_jni_stub.cpp.example` | 通过 JNI 调用 `mobile.Shield`（与 Android 相同） |

使用前请在 `entry/libs/` 放入运营提供的 **`shield-mobile.aar`**（或从中解出的 `libgojni.so`）。

ArkTS 通过 `import shield from 'libshield.so'`（模块名以你的工程为准）调用；游戏 socket 只连 **`127.0.0.1`**。

完整步骤见 **`docs/sdk-integration-guide.md` 第 9 节** 与 **`harmonyos/clink_entry/INTEGRATION.md`**。