# Shield SDK 全平台接入包

本压缩包为**统一 SDK 分发包**：各平台子目录并列，游戏方按自身目标平台选用对应文件。

## 包内结构

| 目录 | 说明 |
| --- | --- |
| `windows/` | PC：`shield.dll`（`Shield_*`）与 `libclink.dll`（clink 兼容）；安装主控时由 `pack-sdk` 在 Docker 中交叉编译 |
| `android/` | `shield-mobile.aar`（需在打包时设置 `SHIELD_SDK_ANDROID_AAR`，或于 Mac 上 `bind_android.sh` 后重打包） |
| `ios/` | `ShieldMobile.xcframework`（打包时设置 `SHIELD_SDK_IOS_XCFRAMEWORK`，或于 Mac 上 `bind_ios.sh`） |
| `linux-x64/` | `libclink.so`（开发/冒烟；与 Windows 库一同自动编译） |
| `docs/` | 接入文档副本 |

完整构建与各平台 demo 见仓库 `demo/` 与 `docs/platform-integration.md`。

## 接入要点

1. 在控制面创建**实例**并取得 **Instance Key**（密钥只用于客户端，勿写入对外 UI）。
2. 构建 SDK 时注入（链接期 `-ldflags`）：
 - `SessionURL` = `https://<你的主控域名>/v1/session`
 - `InstanceID` = 实例 UUID（clink 单参 `clinkStart` 模式需要）
3. 游戏进程只连接 **`127.0.0.1`** + SDK 返回的本地端口，不要在安装包中暴露源站地址。

## 返回值（按约定）

- **150**：隧道已就绪 
- **0**：网络或隧道失败 
- **170**：密钥/实例无效 

详细 API 见 `docs/platform-integration.md` 与 `docs/sdk-core-v2-clink.md`。