# SDK 接入系统

玩家侧 TCP 隧道：游戏进程只连 **`127.0.0.1`**，接入节点经 GOST TLS 回源。架构为 **主控（控制面 + 控制台）** + **接入节点** + **客户端 SDK**。

## 安装与部署

### 支持环境

| 组件 | 要求 |
| --- | --- |
| **主控** | Docker；Ubuntu 22.04/24.04/26.04、Debian 11/12/13、CentOS 7.9、CentOS Stream 9/10、RHEL/Rocky/AlmaLinux 8/9/10 |
| **节点** | 与主控相同的系统列表；`systemd`；`x86_64` 或 `aarch64` |
| **更早系统** | CentOS 7（非 7.9）、CentOS 8 不支持 |

仓库设为 **Public** 后，主控与节点均可用 `curl` 拉取脚本，**无需登录 Git**。

### 1. 主控（推荐：一条命令）

在主控机器上执行：

```sh
curl -fsSL https://github.com/freejbgo/SDK/raw/main/install.sh -o install.sh && chmod +x install.sh && ./install.sh
```

脚本会：安装 Docker（如需要）、生成 `deploy/.env`、签发试用证书、**下载 CI 全平台 SDK zip** 到 `deploy/sdk/`、构建控制台并 `docker compose up`。结束时打印面板地址与运营账号（须已有 GitHub Release 全量包，见 [docs/sdk-release-ops.md](docs/sdk-release-ops.md)）。

- **状态检查**：`./scripts/status.sh`
- **IP / 地区访问控制**（无 CAPTCHA）：[docs/edge-protection-proposal.md](docs/edge-protection-proposal.md)（绿场安装会自动 `control migrate`，无需单独升级步骤）
- **实验室证明网**（可选）：`./install.sh --with-proof`
- **公网 IP 写入试用证**：云机若只有内网地址，脚本会向多个来源查询出口 IPv4；也可用 `SHIELD_CERT_IPS=1.2.3.4` 指定后删掉 `deploy/certs/proxy.crt` 与 `proxy.key` 重装

#### CDN 回源（生产常见）

主控同时开放 **80（HTTP）** 与 **443（HTTPS 试用证）**：

1. 域名解析到 CDN，CDN 配置 HTTPS 证书。
2. CDN **回源 HTTP** → 主控公网 **IP:80**。
3. 动态接口（`/healthz`、`/v1/*`、控制台）勿缓存 `POST`。
4. 用 **`https://域名`** 打开控制台时，节点安装命令里的 `--control-url` 为该域名（始终 **`https://`**，不会生成 `http://`）。

细节见 [docs/operator-guide.md](docs/operator-guide.md)。

#### 主控（手工等价步骤）

```sh
cp deploy/.env.example deploy/.env   # 填写 POSTGRES_PASSWORD、OPERATOR_EMAIL、OPERATOR_PASSWORD
# deploy/sdk/shield-sdk.zip 须为 CI Release 全量包（install.sh 默认会下载）
(cd deploy && ./gencerts.sh)
docker compose -f deploy/compose.yaml --env-file deploy/.env up --build -d
(cd deploy && ./test.sh)
```

### 2. 节点

1. 登录主控 → **运营后台** → 创建节点。
2. 复制页面**只显示一次**的安装命令，在节点机上整行执行。形如：

```sh
curl -fsSL https://github.com/freejbgo/SDK/raw/main/node.sh -o node.sh && chmod +x node.sh && ./node.sh --control-url 'https://主控地址或CDN域名' ...
```

3. 回到主控对节点 **信任**，确认心跳在线。

`--control-url` 必须与节点访问主控的方式一致（IP 或域名），且仅 **HTTPS**（本地调试 `http://127.0.0.1` 除外）。不经 CDN 直连源站时，节点安装脚本会处理试用证书信任。

### 3. 业务配置（客户后台）

创建 **实例** → **密钥** → **转发规则**（源站 host/port）。游戏侧使用 SDK 连本机端口，不要在客户端暴露源站地址。

### 4. 控制台下载 SDK

登录后顶栏 **「下载 SDK」**：统一下载 `shield-sdk.zip`（**全平台一个包**）。发版与装主控步骤见 [docs/sdk-release-ops.md](docs/sdk-release-ops.md)；规格见 [docs/sdk-unified-pack.md](docs/sdk-unified-pack.md)；客户对接见包内 [docs/sdk-integration-guide.md](docs/sdk-integration-guide.md)。

### 5. 验收与排错

| 用途 | 文档 / 命令 |
| --- | --- |
| 运维完整说明 | [docs/operator-guide.md](docs/operator-guide.md) |
| 真网 A1–A8 | [docs/acceptance-field-runbook.md](docs/acceptance-field-runbook.md) |
| HTTP 留档 | `./scripts/acceptance-field-kit.sh --http` |

## 研发

[docs/DEV-GATES.md](docs/DEV-GATES.md) · `./scripts/ci.sh` · `./scripts/no-docker-gate.sh`

CI：`proof/step6.sh` + `shellcheck.sh`（race 见 [docs/ci-and-race.md](docs/ci-and-race.md)）。

## 游戏集成

| 主题 | 文档 |
| --- | --- |
| clink 兼容 / Shield | [docs/sdk-core-v2-clink.md](docs/sdk-core-v2-clink.md) |
| 全平台 | [docs/platform-integration.md](docs/platform-integration.md) |
| 回归清单 | [docs/release-checklist.md](docs/release-checklist.md) |

文档地图：[docs/README.md](docs/README.md) · 规格：[docs/施工报告.md](docs/施工报告.md)