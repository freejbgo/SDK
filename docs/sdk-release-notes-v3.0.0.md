# Shield unified SDK v3.0.0

客户向说明（与 GitHub Release `v3.0.0` 附件 `shield-sdk.json` / `shield-sdk.zip` 一致）。

## 相对 v2.0.0 的主要变化

- **引导 `deviceId`**：未显式设置时，SDK 在用户配置目录持久化 `device_id` 并在 `POST /v1/session` 自动带上，便于同 NAT 多开按设备区分配额（需主控支持 `device_key` / P958+）。
- **`Stop` / 重 `Init` 释放配额**：会异步调用 `POST /v1/session/release`（需主控与 SDK 均为本线版本）。
- **引导 `sdkVersion`**：PC 库编译时写入 **3.0.0**（`shield-sdk.json` 的 `version` 为 **`v3.0.0`** 标签名），便于运营对账。

## 主控配套

请使用与本仓库 **main** 同步的控制面（含边缘 IP/地区 P959+、会话配额与限流等）。绿场 `install.sh` 或升级后拉取本 Release：

```bash
export SHIELD_SDK_RELEASE_TAG=v3.0.0
# 然后 install.sh 或 upgrade-control-source.sh
```

域名就绪后仍可用控制台 **一键重打包** 或 `scripts/repack-sdk-pc-sessionurl.sh` 只改 SessionURL，**不必**为改域名重打 GitHub Release。

## 验收

1. `./scripts/verify-sdk-zip-contents.sh` 通过（或由 CI 已校验）。  
2. 客户按包内 `docs/sdk-integration-guide.md` 对接；`Init` 返回 **150**。