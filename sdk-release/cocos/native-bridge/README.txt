复制到 Cocos 工程
----------------
Android：将 android/ShieldBridge.kt 放入你的包名路径（与 build.gradle 中 applicationId 一致），
         在 build.gradle 已 implementation(files("libs/shield-mobile.aar")) 的前提下编译。

iOS：可参考包内 unity/Plugins/iOS/ShieldUnityBridge.mm，改成单一 extern "C" 或 ObjC 类供 JsbBridge 调用。

Cocos TS 侧用 native.reflection.callStaticMethod 调用 ShieldBridge 的方法名与签名须与 Kotlin/Java 一致。