# clink_entry 示例工程

DevEco 打开本目录。用于演示在鸿蒙应用中通过 **shield-mobile AAR**（`mobile.Shield`）启动隧道。

## 准备

1. 将运营提供的 **`shield-mobile.aar`** 放在 `entry/libs/`（包内通常已带好）。  
2. 向运营索取：**实例 UUID**、**密钥**、控制面 **HTTPS** 地址（移动库 SessionURL 应由运营在构建 AAR 时写入；若使用包内 AAR，按运营说明配置）。

## 运行

在 DevEco 中编译并安装到设备；在示例页填入密钥后启动，返回 **150** 即表示可连 `127.0.0.1` + `localPort`。

默认工程可能带 **JNI 桩**，真网 **150** 需按 **`INTEGRATION.md`** 链接真实 JNI 与 AAR。

更完整的对接说明见包根 **`docs/sdk-integration-guide.md`**。