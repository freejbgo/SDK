# 鸿蒙嵌入 shield-mobile

游戏 **只连 `127.0.0.1`**；不要在应用内配置源站、CDN 或对象存储地址。

## 1. AAR

路径：`entry/libs/shield-mobile.aar`（与 SDK 包根目录 `android/shield-mobile.aar` 相同）。

若目录为空，请向运营索取完整 SDK 包或单独提供 AAR。

## 2. DevEco 依赖

1. 在 **entry** 模块添加对本地 AAR 的依赖（*Project Structure → Dependencies → libs*，以当前 DevEco 菜单为准）。  
2. 若示例使用 C++ 桩，按工程内 `shield_jni_mobile.cpp.example` 说明替换桩实现，使 JNI 调用 **`mobile.Shield`**（与 Android 相同类名）。

也可从 AAR 解出 `libgojni.so` 放入 `entry/libs/arm64-v8a/` 并在 CMake 中链接，JNI 入口仍为 `Java_mobile_Shield_*`。

## 3. 调用顺序

| 步骤 | 说明 |
| --- | --- |
| 双参 | `init(实例UUID, key)` → **150** |
| 单参 clink | `clinkInit(key)` → **150**（需 AAR 已配置实例 UUID） |
| 取端口 | `localPort(0)` 对应控制台第一条就绪规则 |
| 游戏连接 | `127.0.0.1:port` |

返回值：**150** 成功，**0** 网络/节点问题，**170** 密钥或实例问题，**2** 单参 clink 未配置实例。

## 4. ArkTS / NAPI

示例页在 `entry/src/main/ets/`，经 NAPI 调用上述 JNI。修改密钥与实例时请使用运营提供的测试实例，勿把密钥提交到公开仓库。

总览见 **`docs/sdk-integration-guide.md` 第 9 节**。