# Shield SDK 全平台接入包

本压缩包为**统一 SDK 分发包**（与金盾/速盾同类产品形态一致）：各平台子目录并列，游戏方按自身目标平台选用对应文件。

## 包内结构

| 目录 | 说明 |
| --- | --- |
| `windows/` | PC：`shield.dll`（`Shield_*`）或 `libclink.dll`（金盾兼容） |
| `android/` | `shield-mobile.aar` |
| `ios/` | `ShieldMobile.xcframework` |
| `linux-x64/` | 开发/冒烟用 Linux 动态库（若有） |
| `docs/` | 接入文档副本 |

完整构建与各平台 demo 见仓库 `demo/` 与 `docs/platform-integration.md`。

## 接入要点

1. 在控制面创建**实例**并取得 **Instance Key**（密钥只用于客户端，勿写入对外 UI）。
2. 构建 SDK 时注入（链接期 `-ldflags`）：
   - `SessionURL` = `https://<你的主控域名>/v1/session`
   - `InstanceID` = 实例 UUID（金盾单参 `clinkStart` 模式需要）
3. 游戏进程只连接 **`127.0.0.1`** + SDK 返回的本地端口，不要在安装包中暴露源站地址。

## 返回值（与金盾对齐）

- **150**：隧道已就绪  
- **0**：网络或隧道失败  
- **170**：密钥/实例无效  

详细 API 见 `docs/platform-integration.md` 与 `docs/sdk-core-v2-clink.md`。