# 统一全平台 SDK 打包（目标规范）

客户与运营的共识：**装好主控、控制台点下载，拿到的 `shield-sdk.zip` 必须同时包含各平台二进制**，不能只有 Windows/Linux，也不能让运营再去 GitHub 手编移动库。

## 包内必备产物

| 目录 | 文件 | 构建环境 |
| --- | --- | --- |
| `windows/` | `shield.dll`、`libclink.dll` 及 `.h` | Linux + mingw（install Docker / CI） |
| `linux-x64/` | `libclink.so`（冒烟/开发） | Linux + CGO |
| `android/` | `shield-mobile.aar` | Linux + JDK + Android SDK + `gomobile` |
| `ios/` | `ShieldMobile.xcframework` | **仅 macOS + Xcode** |
| `docs/` | 接入说明副本（含 uni-app） | 仓库 |
| `flutter/` | `shield_clink` 插件 + example（已嵌入 AAR/xcframework） | 仓库 `demo/flutter` |
| `unity/` | `Runtime` + `Plugins`（已嵌入 AAR/xcframework） | 仓库 `demo/unity` |
| `harmonyos/` | `clink_entry` DevEco 工程 + NAPI 示例 | 仓库 `demo/harmonyos` |
| `cocos/` | Cocos 接入 README | 仓库 `demo/cocos` |

`pack-sdk.sh` 调用 `stage-sdk-engine-bindings.sh`：拷贝引擎薄绑定，并在二进制就绪后把 `android/`、`ios/` 产物**同步进** Flutter 示例、Unity Plugins、鸿蒙 `entry/libs`。

## 为什么不能只在主控容器里「一条命令编完全部」

| 平台 | 在主控机（多为 Linux）Docker 里直编 | 说明 |
| --- | --- | --- |
| Windows DLL | 可以 | mingw 交叉编译 |
| Linux .so | 可以 | CGO |
| Android AAR | **可以但重** | 需在镜像内装 Android SDK、JDK、`gomobile bind`（镜像体积与首次构建时间显著增加） |
| iOS xcframework | **不可以** | Apple 工具链仅 macOS；`bind_ios.sh` 在非 Darwin 上直接退出 |

因此：**「一起建」= 同一条发版流水线、同一个 zip**，而不是强行在 CentOS 主控容器里编 iOS。iOS 必须在 CI 的 `macos-latest` job 编好，再与 Android/Windows/Linux **合并进同一个 zip**。

## 推荐架构（与 install 的关系）

```mermaid
flowchart TB
  subgraph ci [GitHub Actions sdk-release]
    W[ubuntu: win+linux+android]
    M[macos: ios xcframework]
    P[pack-sdk.sh 合并]
    W --> P
    M --> P
    P --> R[shield-sdk.zip]
  end
  subgraph ship [交付]
    R --> REL[GitHub Release]
  end
  subgraph install [install.sh]
    REL -->|下载或 PREFETCH| HOST[deploy/sdk 挂载]
    HOST --> REPACK[重链 Win/Linux SessionURL]
    REPACK --> UI[控制台下载]
  end
```

1. **`sdk-release` 工作流**：并行构建四端 → `pack-sdk.sh` → artifact / `v*` Release。  
2. **control 镜像**：仅含 `control`；SDK 由装主控时写入 `deploy/sdk/`。  
3. **`install.sh`** / **升级脚本**：拉全量 zip → 校验 → 默认重链 PC 库。详见 [sdk-release-ops.md](sdk-release-ops.md)、[install-upgrade-pitfalls.md](install-upgrade-pitfalls.md)。

## SessionURL / InstanceID

- **SessionURL**：`install.sh` 重链 PC 库时写入（`SHIELD_PANEL_PUBLIC_URL` 或 `SHIELD_SDK_SESSION_URL`，否则用面板 IP）。  
- **InstanceID**：clink 单参模式按**实例**不同，无法在「全站一份 DLL」里写死；`shield.dll` 可运行时 `Shield_Init(instance, key)`。包内文档与下载页继续提示实例 UUID。

## 验收标准

- `unzip -l shield-sdk.zip` 含上述路径且单文件大小合理（非 0、非仅 README）。  
- 控制台显示 zip 大小通常为 **数十 MB 级**（含 AAR/xcframework 时更大）。  
- 客户在主控下载后，Android/iOS 工程无需再向运营索取单独库文件。

## 不能在主控「一起编译」时怎么办？（运营视角）

| 场景 | 做法 |
| --- | --- |
| **正常上线** | GitHub Actions `sdk-release.yml` 在 ubuntu + macos 分别编好 Android/iOS，**合并成一个 zip**，挂到 **GitHub Release**（或提供直链）。 |
| **装主控 `install.sh`** | 下载全量 zip → 校验 → **默认**重链 Win/Linux `SessionURL` → `deploy/sdk/`。不在主控编 iOS/Android。 |
| 没有 Release 包 | **安装失败**；可将已有全量 zip 放入 `deploy/sdk/` + `SHIELD_SDK_SKIP_FETCH=1`。 |
| 私有部署无外网 | 运营在能跑 macOS CI 的环境打出 zip，设 `SHIELD_SDK_PREFETCH_URL=file://或内网 HTTPS` 再装主控。 |

**InstanceID** 仍按实例在客户端传入或按实例单独链入移动库（全站一份 zip 无法写死所有实例）。

## 与 PR #631 的关系

实现：**CI 四端合并**、`stage-sdk-engine-bindings`、`fetch-sdk-release-zip.sh`、install 下载 + 默认 PC 重链 + `verify-sdk-zip-contents.sh`；镜像不内置 SDK。