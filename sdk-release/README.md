# Shield SDK 接入包

面向**游戏客户端开发**：按目标平台选用对应目录下的库与示例，详细步骤见 **`docs/sdk-integration-guide.md`**。

## 向运营方索取

| 项 | 说明 |
| --- | --- |
| 控制面 HTTPS 地址 | 例如 `https://game-shield.example.com` |
| 实例 UUID | 控制台「实例」 |
| 实例密钥 | 控制台「密钥」，仅放在服务端或安全存储，勿写进公开 UI |
| 转发规则 | 运营配置「本地端口」等；游戏只连 **127.0.0.1 + 本地端口** |

PC 版库的会话地址（SessionURL）已由运营在主控侧写入；移动库在构建插件时由运营提供相同会话地址与（若用单参 clink）实例 UUID。

## 目录说明

| 目录 | 用途 |
| --- | --- |
| `windows/` | PC：`shield.dll`（推荐 `Shield_Init`）或 `libclink.dll`（兼容旧 clink） |
| `linux-x64/` | Linux PC：`libclink.so` |
| `android/` | `shield-mobile.aar` |
| `ios/` | `ShieldMobile.xcframework` |
| `flutter/shield_clink/` | Flutter 插件与示例 |
| `unity/` | `ShieldTunnel.cs` 与 `Plugins/` |
| `harmonyos/clink_entry/` | 鸿蒙 DevEco 示例工程 |
| `cocos/` | Cocos 说明 + `native-bridge/` 示例 |
| `uni-app/` | uni-app App 端接入说明 |
| `docs/` | **对接指南（必读）** |

## 返回值（摘要）

| 码 | 含义 |
| --- | --- |
| **150** | 成功，可连接 `127.0.0.1` + SDK 返回的本地端口 |
| **0** | 网络/隧道失败、无可用节点等 |
| **170** | 密钥错误或实例停用/过期 |
| **2** | 仅单参 clink：库未配置实例 UUID |

版本号见包外或同目录 `shield-sdk.json` 的 `version` 字段（控制台下载页也会显示）。