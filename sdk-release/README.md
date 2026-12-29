# Shield SDK 全平台接入包

本压缩包为**统一 SDK 分发包**：各平台子目录并列，游戏方按自身目标平台选用对应文件。

## 包内结构

| 目录 | 说明 |
| --- | --- |
| `windows/` | PC：`shield.dll`（`Shield_*`）与 `libclink.dll`（clink）；CI 构建，`install.sh` 按主控写入 SessionURL |
| `android/` | `shield-mobile.aar`（CI ubuntu job） |
| `ios/` | `ShieldMobile.xcframework`（CI macOS job 合并进本 zip） |
| `linux-x64/` | `libclink.so`（CI + install 重链 SessionURL） |
| `flutter/` | `shield_clink` 插件 + 示例 App（AAR/xcframework 已嵌入对应路径） |
| `unity/` | `ShieldTunnel.cs`、iOS 桥与 `Plugins/**`（含预置 AAR/xcframework） |
| `harmonyos/` | DevEco `clink_entry` 工程与 NAPI 说明（含 `entry/libs/shield-mobile.aar`） |
| `cocos/` | Cocos 接入说明（README） |
| `docs/` | **`sdk-integration-guide.md`（请先读）**、platform-integration、mobile-unity-uniapp、sdk-core-v2-clink |

控制台点下载应拿到**上述全部目录**；无需再去 GitHub 手编或单独索要移动库。

## 对接文档（给游戏开发）

**请从 [`docs/sdk-integration-guide.md`](docs/sdk-integration-guide.md) 开始**：含接入前清单、各平台逐步说明（Windows / Android / iOS / Flutter / Unity / 鸿蒙 / uni-app / Cocos）、返回值、转发规则对应关系与常见问题。

## 接入要点（摘要）

1. 向运营索取：**SessionURL**、**实例 UUID**、**实例密钥**、转发规则说明。  
2. 游戏只连 **`127.0.0.1` + SDK 本地端口**；源站不出现在客户端。  
3. 返回值：**150** 成功、**0** 网络/隧道失败、**170** 密钥/实例无效。

API 选型与 clink 兼容见对接指南第 3 节及 `docs/sdk-core-v2-clink.md`。