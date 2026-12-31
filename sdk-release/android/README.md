# Android

## 文件

`shield-mobile.aar` — 放在 App 模块 `libs/`，`implementation(files("libs/shield-mobile.aar"))`。

## 调用（Kotlin）

```kotlin
import mobile.Shield

val s = Shield()
val code = s.init("实例-UUID", "sk-your-key")
if (code == 150L) {
    val port = s.localPort(0).toInt()
    // Socket → 127.0.0.1:port
}
```

Clink 单参：`s.clinkInit(key)`（需运营提供的 AAR 已配置实例 UUID）。

详见 **`docs/sdk-integration-guide.md` 第 5 节**。