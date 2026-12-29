# SDK 发版与主控安装（运营 checklist）

客户应从控制台下载 **含 iOS/Android 的完整** `shield-sdk.zip`。主控**不在生产环境本地编移动库**。

## 0. 开发期（GitHub Actions 暂时关闭）

仓库可在设置里关闭 Actions，继续改代码；**发版前再打开**并跑通 `sdk-release` 即可。

| 目的 | 做法 |
| --- | --- |
| 主控联调（已有全量 zip） | 将 `shield-sdk.zip` 放到 `deploy/sdk/`，`export SHIELD_SDK_SKIP_FETCH=1` 后跑 `install.sh`（会跑 `verify-sdk-zip-contents.sh`） |
| 主控联调（仅 PC，无 iOS） | `SHIELD_SDK_SKIP_FETCH=1 SHIELD_SDK_LOCAL_PACK=1`（**勿**给客户；控制台 zip 不完整） |
| 内网/离线全量包 | `SHIELD_SDK_PREFETCH_URL` 设为 `https://…` 或 `file:///path/shield-sdk.zip`（须含 `ios/ShieldMobile.xcframework`） |
| 临时绕过校验 | `SHIELD_SDK_SKIP_VERIFY=1` 仅自查，**禁止生产** |

开发完毕：合并 `main` → **开启 Actions** → 打 `v*` → 生产安装用默认下载或 `SHIELD_SDK_RELEASE_TAG`。

## 1. GitHub CI 打全平台包

| 步骤 | 动作 |
| --- | --- |
| 合并 | `main` 合入含 `sdk-release.yml` 的发布分支（如 PR #631） |
| 触发 | 推送 `main`，或打标签 `v*`（推荐，如 `v0.1.0`） |
| 产物 | Actions → **SDK unified pack** → artifact `shield-sdk-unified` |
| Release | 打 `v*` 后 job **sdk-release-attach** 上传 `shield-sdk.zip` + `shield-sdk.json` |

包内须含：`android/shield-mobile.aar`、`ios/ShieldMobile.xcframework`、`docs/sdk-integration-guide.md`、各引擎目录。

## 2. 安装主控（下载，非本地编）

```bash
# 可选：指定版本
export SHIELD_SDK_RELEASE_TAG=v0.1.0
# 或内网直链
# export SHIELD_SDK_PREFETCH_URL=https://内网/shield-sdk.zip

curl -fsSL .../install.sh | bash
```

- **默认**：`install.sh` 从 GitHub **Release** 下载全平台 zip 到 `deploy/sdk/`。  
- **无 Release**：安装失败；勿在生产用 `SHIELD_SDK_LOCAL_PACK=1`。  
- **可选**：`SHIELD_SDK_REPACK_PC=1` 仅在需要把 SessionURL 链入 PC DLL 时使用。

## 3. 控制台验收

1. 登录 → **下载 SDK** → 确认大小为 **数十 MB 级**（非几 KB）。  
2. 解压核对：`./scripts/verify-sdk-zip-contents.sh deploy/sdk/shield-sdk.zip`（或手工看 `docs/sdk-integration-guide.md`、`ios/ShieldMobile.xcframework`）。  
3. 将 zip 分给游戏开发；密钥与实例 UUID 在控制台单独索取。

## 4. 客户开发

解压后阅读 **`docs/sdk-integration-guide.md`**（分平台步骤与排错）。

相关规格：[sdk-unified-pack.md](sdk-unified-pack.md) · 产品差距：[development-report.md](development-report.md)