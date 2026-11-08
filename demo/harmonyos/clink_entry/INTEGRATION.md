# clink_entry — 嵌入 shield-mobile（P927）

工程默认 **NAPI 桩** 返回 **0**；真网 **150** 需链入 `sdk-core/bind_android.sh` 产物。仍只连 **`127.0.0.1`**；**不做** CDN/DNS/OSS。

## 1. 构建 AAR

```bash
cd sdk-core
export ANDROID_HOME="$HOME/Android/Sdk"
export LDFLAGS='-X shield/sdk-core.SessionURL=https://<控面>/v1/session'
export LDFLAGS="$LDFLAGS -X shield/sdk-core.InstanceID=<实例 UUID>"
./bind_android.sh
cp shield-mobile.aar ../demo/harmonyos/clink_entry/entry/libs/
```

`entry/libs/*.aar` 已在 `.gitignore`；勿提交密钥或 AAR 到公开仓。

## 2. DevEco 依赖方式（二选一）

### A. 兼容 Android 运行时 / 双框架

若包体仍可加载标准 **AAR**：

1. 在 DevEco 为 `entry` 配置 **依赖本地 HAR/AAR**（以当前 SDK 菜单为准：*Project Structure → Dependencies → libs*）。
2. **P931**：用 [shield_jni_mobile.cpp.example](entry/src/main/cpp/shield_jni_mobile.cpp.example) 替换 `CMakeLists.txt` 中的 `shield_jni_mobile_stub.cpp`（见文件内 `SHIELD_HAVE_JNI` 说明）。
3. [shield_jni_stub.cpp](entry/src/main/cpp/shield_jni_stub.cpp) 已转调 `shield_mobile_jni_*`；与 [demo/android](../../android/README.md) 相同 **`mobile.Shield`** 实例方法。

### B. 仅原生 `.so`

从 AAR 解出 `jni/arm64-v8a/libgojni.so` 等放入 `entry/libs/arm64-v8a/`，在 `CMakeLists.txt` 中 `target_link_libraries` 或通过 `externalNativeOptions` 打包；JNI 仍经 `Java_mobile_Shield_*` 入口。

## 3.  JNI 伪代码（ClinkInit）

```cpp
// After JNIEnv* env and jobject/class resolved once per process:
jclass cls = env->FindClass("mobile/Shield");
jobject shield = env->NewObject(cls, env->GetMethodID(cls, "<init>", "()V"));
jmethodID mid = env->GetMethodID(cls, "clinkInit", "(Ljava/lang/String;)J");
jstring jkey = env->NewStringUTF(key);
jlong code = env->CallLongMethod(shield, mid, jkey);
env->DeleteLocalRef(jkey);
return (int)code;
```

v1 双参用 `init(Ljava/lang/String;Ljava/lang/String;)J`。

## 4. 码表与 A3

| 码 | 含义 |
| --- | --- |
| 150 | 成功 → `localPort()` → 游戏连 `127.0.0.1:port` |
| 0 / 170 | 同 [platform-integration.md](../../../docs/platform-integration.md) |

§15 **A3**：对 release HAP 解压 `grep -rF <originHost>`，见 [acceptance-playbook-A3.md](../../../docs/acceptance-playbook-A3.md)。

## 5. §15 真网

逐步留档：[acceptance-playbook-harmonyos.md](../../../docs/acceptance-playbook-harmonyos.md)。

## 6. 仍不做

CDN、DNS、对象存储 — [v2-product-boundary.md](../../../docs/v2-product-boundary.md)（产品向 **P933+** 才增订施工报告）。
