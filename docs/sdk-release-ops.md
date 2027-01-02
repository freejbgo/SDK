# SDK 发版与主控安装（绿场 checklist）

新发系统**只有一种交付形态**：控制台下载的 `shield-sdk.zip` 必须是 **CI 合并的全平台包**（含 Android AAR + iOS xcframework）。控制面镜像**不内置** SDK；`deploy/sdk/` 由 `install.sh` 或升级脚本写入。运维命令陷阱见 [install-upgrade-pitfalls.md](install-upgrade-pitfalls.md)。

## 1. CI 产出全平台包

| 步骤 | 动作 |
| --- | --- |
| 合并 | `main` 含 `sdk-release.yml` |
| 触发 | **打 `v*`** 或 Actions 里 **workflow_dispatch**（推送 `main` 不跑全平台编包，省 Actions 额度） |
| 产物 | Actions → **SDK unified pack** → `shield-sdk-unified` |
| Release | 打 `v*` 标签（当前客户线 **v3.0.0**）触发上传 `shield-sdk.zip` + `shield-sdk.json`（`version` 字段 = 标签名，如 `v3.0.0`） |

Actions 可暂时关闭以便开发；**上线前打开**并打 `v*`。包内须有 **`docs/sdk-integration-guide.md`（唯一长文档，给客户对接用）**、各平台简短 `README.txt` / 引擎 README、移动库与各引擎目录；**不**再打包仓库内的 `platform-integration.md`、施工/P 表等研发文档。

```bash
git tag -a v3.0.0 -m "Shield unified SDK 3.0.0"
git push origin v3.0.0
```

装主控时设置 `SHIELD_SDK_RELEASE_TAG=v3.0.0`，与 Release 中 `shield-sdk.json` 的 `version` 一致。发版说明见 [sdk-release-notes-v3.0.0.md](sdk-release-notes-v3.0.0.md)。

## 2. 安装主控（唯一生产路径）

```bash
export SHIELD_SDK_RELEASE_TAG=v3.0.0   # 可选
# export SHIELD_SDK_PREFETCH_URL=https://内网/shield-sdk.zip   # 内网/离线

curl -fsSL .../install.sh | bash
```

`install.sh` 会：

1. 下载（或 `SHIELD_SDK_SKIP_FETCH=1` 使用 `deploy/sdk/shield-sdk.zip`）  
2. `verify-sdk-zip-contents.sh` 校验  
3. **默认**重链 Win/Linux 库中的 `SessionURL`：设 `SHIELD_CONSOLE_PUBLIC_URL=https://控制台登录域名` 时推导为 `https://api.{主域}/v1/session`；或直接 `SHIELD_PANEL_PUBLIC_URL`；`SHIELD_SDK_SKIP_REPACK_PC=1` 可关闭

无全量 Release → **安装失败**（不会回退到半成品本地编包）。

## 3. 域名就绪后只改 SessionURL（不重新下 GitHub）

优先用控制台 **运营设置 → CDN 与公网域名 → 一键重打包 SDK**（主控 API 调用与下文相同的 `scripts/repack-sdk-pc-sessionurl.sh`）。Docker 重链 Win/Linux 库通常 **5～20 分钟**；控制台、control 与 nginx 对该接口的超时已放宽到 **30 分钟**（需主控升级到含该改动的版本，并执行 `scripts/upgrade-control-source.sh` 刷新控制台与 `nginx.conf`）。

若控制台失败（例如过早报 `signal timed out`）、或希望不经过浏览器，在**主控机 SSH** 执行：

```bash
cd /opt/shield   # 与 deploy/.env 中 SHIELD_INSTALL_ROOT 一致；非默认路径请改为实际安装根
export SHIELD_CONSOLE_PUBLIC_URL='https://panel.example.com'   # 控制台公网 HTTPS，与运营设置一致
sudo -E bash ./scripts/repack-sdk-pc-sessionurl.sh
```

单行等价写法（域名换成你的）：

```bash
sudo SHIELD_CONSOLE_PUBLIC_URL=https://panel.example.com /opt/shield/scripts/repack-sdk-pc-sessionurl.sh
```

说明：

- 未设 `SHIELD_CONSOLE_PUBLIC_URL` 时，可改设 `SHIELD_SDK_SESSION_URL`，或将完整 Session URL 作为脚本第一个参数。
- 在**本机覆盖** `deploy/sdk/shield-sdk.zip` 与 `shield-sdk.json`（GitHub Release 不变）。
- 编译进行中时 `docker ps` 应能看到 `golang:…-alpine` 容器；有则继续等待，勿重复开第二次重打包。
- 需已存在全量 `deploy/sdk/shield-sdk.zip`，且 `deploy/.env` 中 **`SHIELD_INSTALL_ROOT` 为宿主机绝对路径**（如 `/opt/shield`，`install.sh` 会写入）；一键重打包还要求 control 带上 `SHIELD_HOST_*` 环境变量（升级 `compose.yaml` 后 `upgrade-control-source.sh` 会重建 control）。运营设置页复制的 SSH 块含 `cd /opt/shield`、`export` + `sudo -E bash ./scripts/...`（与上文等价；勿用仅 `sudo VAR=... script` 而不用 `-E`，否则可能漏掉 export）。

## 4. 未开 Actions / 离线时

| 场景 | 做法 |
| --- | --- |
| 手头有 CI 全量 zip | 放入 `deploy/sdk/`，`SHIELD_SDK_SKIP_FETCH=1` 重跑 `install.sh` |
| 内网镜像 | `SHIELD_SDK_PREFETCH_URL`（`https://` 或 `file://`） |
| 仅改脚本、无 zip | **不能**装出可交付主控；本地用 `scripts/pack-sdk.sh` 仅用于维护打包脚本，不是客户包 |

## 5. 验收

1. 控制台 **下载 SDK** → 体积 **数十 MB**。  
2. `./scripts/verify-sdk-zip-contents.sh deploy/sdk/shield-sdk.zip`  
3. 客户**仅**按包内 `docs/sdk-integration-guide.md` 对接；各目录 `README.txt` 只做索引。

相关：[sdk-unified-pack.md](sdk-unified-pack.md) · [development-report.md](development-report.md)