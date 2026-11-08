# HarmonyOS DevEco 完整工程（P926）

可用 **DevEco Studio** 直接 **Open** 本目录的 Stage 工程：ArkTS 首页点 **ClinkInit**，经 NAPI 模块 `libshieldtunnel.so` 调隧道（需自行嵌入 gomobile 产物后才能在真网得到 **150**）。

与 [platform-integration.md](../../../docs/platform-integration.md) 一致：**只连 `127.0.0.1`**；**不做** CDN/DNS/对象存储。

## 打开与编译

1. 安装 [DevEco Studio](https://developer.huawei.com/consumer/cn/deveco-studio/)（API **12+** 对应 SDK 以本机为准）。
2. **File → Open** → 选择本目录 `demo/harmonyos/clink_entry`。
3. 若 `compatibleSdkVersion` 与本地 SDK 不一致，按 IDE 提示 **Sync** 或改根目录 [build-profile.json5](build-profile.json5) / 模块 [entry/build-profile.json5](entry/build-profile.json5)。
4. 配置签名（Debug 自动或手动）；连接鸿蒙真机 → **Run**。

默认 **未链** `shield-mobile`：无 AAR/so 时 `clinkInit` 多为 **0**（桩返回），用于验证工程与 NAPI 通路；链入库后行为与 Android demo 相同（**150** / **170** 等）。

## 嵌入 gomobile

```bash
cd sdk-core
export LDFLAGS='-X shield/sdk-core.SessionURL=https://<控面>/v1/session -X shield/sdk-core.InstanceID=<UUID>'
./bind_android.sh
```

将 `shield-mobile.aar` 或解出的 **arm64** `.so` 放入 [entry/libs/](entry/libs/)，在 [shield_jni_stub.cpp](entry/src/main/cpp/shield_jni_stub.cpp) 中接上 JNI/`mobile.Shield`（可参考 [../napi/shield_jni_stub.cpp.example](../napi/shield_jni_stub.cpp.example)）。

## 工程结构

| 路径 | 说明 |
| --- | --- |
| `AppScope/` | 应用级 bundleName、图标 |
| `entry/src/main/ets/pages/Index.ets` | 示例 UI（非阻塞，类似 Flutter `ShieldSession`） |
| `entry/src/main/cpp/` | NAPI `shieldtunnel` |
| `entry/libs/` | 本地 AAR/so（gitignore 二进制，仅 `.gitkeep` 进仓） |

## §15

真网 A1/A2/A3/A6 见 [acceptance-playbook-A6.md](../../../docs/acceptance-playbook-A6.md) 鸿蒙可选行；留档前缀 `A6-harmonyos-*`。

## CI

本工程 **不** 纳入 `./scripts/ci.sh`（无 DevEco/OHOS SDK 的云构建）。
