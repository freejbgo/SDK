uni-app（App 端）
----------------
无单独 uni-app 模块；在 **App 原生壳**（Android / iOS）中嵌入本包移动库，与 Android/iOS 章节相同。

1. Android：app 模块 dependencies 引入 shield-mobile.aar，在 Activity/UTS 原生层 mobile.Shield.init(实例, key)
2. iOS：Embed ShieldMobile.xcframework，在原生层 init 后把 localPort 回传 uni-app
3. 游戏逻辑里 socket 只连 127.0.0.1 + 端口，不要在 manifest/pages 写源站

详见 docs/sdk-integration-guide.md 第 10 节「uni-app」。