# 运维与验收指南

本文是 **绿场首次部署** 的唯一运维入口：控制面 compose、证明网、HTTP 留档、真网 A1–A8 顺序。技术规格见 [施工报告.md](施工报告.md)（审计/研发用，不必通读）。

## 能力边界

| 包含 | 不包含 |
| --- | --- |
| TCP 本机 `127.0.0.1`、双栈、`clinkdll` | CDN、智能 DNS、对象存储 |
| 控面 + 自管 node-agent + 会话配额 | 未在施工报告增订前的云产品功能 |
| §15 真网验收 + 开发机脚本留档 | 历史环境迁移、旧版二次开发交接 |

新增产品能力：**先改施工报告 §1/§18，再写代码**。

## 状态

```sh
./scripts/status.sh
```

**安装、升级、删库、节点重装、重启后 502** 易踩坑说明（命令对照表）：[install-upgrade-pitfalls.md](install-upgrade-pitfalls.md)。

## 部署步骤

### 一条命令

仓库设为 **Public** 之后，在主控机器上执行（不用安装或登录 Git）：

```sh
curl -fsSL https://github.com/freejbgo/SDK/raw/main/install.sh -o install.sh && chmod +x install.sh && ./install.sh
```

脚本下载源码包，安装 Docker（若还没有），生成 `deploy/.env`，签发试用证书，构建控制台并启动。成功后打印面板地址和运营账号。

国内云主机访问 Docker Hub 易超时、长时间拉取也可能被限速断连。`install.sh` **默认**写入 `/etc/docker/daemon.json` 的 **registry-mirrors**（`SHIELD_DOCKER_MIRROR_CN=1`，可用 `SHIELD_DOCKER_MIRROR_CN=0` 关闭），并设置 **max-concurrent-downloads**（默认 3）与 **max-download-attempts**（默认 5），减轻并发过高触发限速。`docker pull`、下载源码包与 `shield-sdk.zip`、容器内 `npm ci` 均有可配置重试与超时（见 `install.sh` 用法里的 `SHIELD_DOCKER_PULL_*`、`SHIELD_CURL_*`、`SHIELD_NPM_FETCH_*`）。也可自设 `SHIELD_DOCKER_REGISTRY_MIRRORS=https://你的加速地址`。构建控制台时在容器内默认使用 npmmirror（`SHIELD_NPM_REGISTRY` 可覆盖）；海外或自建 npm 代理时可把 `SHIELD_NPM_MAXSOCKETS` 调高。

云主机往往只有内网地址。脚本先看本机网卡；若不是公网地址，再向 `checkip.amazonaws.com`、`api.ipify.org`、`ifconfig.me` 查询出口公网 IPv4。至少两个结果一致才写入试用证书，并在结束时打印公网面板地址。结果不一致或查不到时，证书只含本机地址。要补地址，设置 `SHIELD_CERT_IPS`（逗号分隔的 IPv4），删掉 `deploy/certs/proxy.crt` 和 `deploy/certs/proxy.key`，再执行一次。已有证书不会被覆盖。地址无效时，脚本会指出是哪一个、哪一段不对，并停止签发。

| 可以 | 不可以 |
| --- | --- |
| Ubuntu 22.04、24.04、26.04 | 更早的 CentOS 7、CentOS 8 |
| Debian 11、12、13 | |
| CentOS 7.9、CentOS Stream 9、10 | |
| RHEL、Rocky Linux、AlmaLinux 8、9 和 10 | |

主控用 Docker，不要求你先装 Git。节点与主控同一份系统名单，需要 systemd，架构是 x86_64 或 aarch64。

CentOS 7.9：

- `/etc/os-release` 里的版本号是 7。脚本再用 `/etc/centos-release` 确认是 7.9。
- 不使用 Docker 官方安装脚本。那个脚本会安装仓库里没有的 `docker-model-plugin`。这里安装该仓库还提供的最后一版，并打开 extras 软件源（里面有 `container-selinux`）。
- 官方镜像列表 `mirrorlist.centos.org` 已经无法解析。仍指向它的 CentOS 软件源会改到 `vault.centos.org`。已经在用其他镜像的不动。
- 节点配置不对或主控拒绝时，服务会停住，不会每几秒再连主控。安装结束时如果服务没有保持运行，脚本会报错。

实验室证明网：同一条命令最后加上 `--with-proof`。

### 升级已有主控（curl 安装，不用 Git）

首次用 **`curl … install.sh`** 装好的主控，目录默认在 **`/opt/shield`**。再次只执行同一条 `curl` **不会**自动从 GitHub 拉新源码：`install.sh` 发现已有安装目录后，**只复用磁盘上的旧文件**。`git pull` 对 curl 安装也**无效**（通常没有 `.git`）。要吃到仓库新修复（控制台、API、`install.sh` 等），需要 **用公开 tar.gz 覆盖源码**，再 **强制重建控制台**。

**推荐（一条脚本，保留数据库与 `deploy/.env`、证书）：**

```sh
curl -fsSL https://github.com/freejbgo/SDK/raw/main/scripts/upgrade-control-source.sh -o upgrade-control-source.sh
chmod +x upgrade-control-source.sh
sudo ./upgrade-control-source.sh
```

在 **任意目录**（例如 `/root`）下载并执行即可；脚本默认操作 **`/opt/shield`**（`SHIELD_INSTALL_ROOT` 可改）。**不必** `cd /opt/shield`，也 **不必** 把升级脚本放进安装目录。

脚本会：备份 `deploy/.env`、`deploy/certs` 到 **`/root/shield-backup-时间戳/`**，Postgres 还在跑时同目录写入 **`shield-pre-upgrade.sql`** → **不**执行整栈 `docker compose down`（旧版未给 Postgres 挂数据卷时，`down` 会删掉容器内库）→ 下载 `main` 源码包 → 覆盖 `console`、`control`、`scripts`、`install.sh` 等（**不**覆盖 `.env`、`certs`、`deploy/sdk`）→ 删除旧 `console/dist` → `SHIELD_REBUILD_CONSOLE=1 ./install.sh`。若 `shield-sdk.json` 仍是 `main` 等占位，会**自动**从 GitHub Release 拉全量 zip（主控需能访问 github.com）。升级后若**客户与实例均为 0**且备份存在，会**自动尝试恢复**该 SQL。`compose.yaml` 为 Postgres/Redis 使用命名卷 `shield-pg-data` / `shield-redis-data`；日常升级不要用 `compose down -v`（见 [install-upgrade-pitfalls.md](install-upgrade-pitfalls.md)）。

若升级后后台变空或自动恢复日志里大量 `already exists`：**不要**把整份 `pg_dump` 直接灌进**已有表**的库。到 `/root/shield-backup-时间戳/` 找 `shield-pre-upgrade.sql`（确认非 0 字节），在主控执行（将 **DROP 并重建** `shield` 库后再导入）：

```sh
SQL=/root/shield-backup-时间戳/shield-pre-upgrade.sql
cd /opt/shield
docker compose -f deploy/compose.yaml --env-file deploy/.env exec -T postgres psql -U shield -d postgres -v ON_ERROR_STOP=1 -c "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = 'shield' AND pid <> pg_backend_pid();" -c "DROP DATABASE shield;" -c "CREATE DATABASE shield OWNER shield;"
docker compose -f deploy/compose.yaml --env-file deploy/.env exec -T postgres psql -U shield -d shield -v ON_ERROR_STOP=1 < "$SQL"
./scripts/compose-reload-proxy-control.sh
```

首次挂上命名卷时日志可能出现 `Volume … Created`，Postgres 会是**新空库**；此时应依赖升级前备份按上法整库恢复。若备份也没有，只能从旧匿名卷迁数据（需运维自行 `docker volume` 排查），或控制台里重建客户/实例/节点。

### 运营密码（从备份恢复库后登不上）

从 `pg_dump` 恢复后，**登录校验以库内 `users.password_hash` 为准**，与 `deploy/.env` 里的 `OPERATOR_PASSWORD` **可能不一致**（`.env` 不会被恢复进 SQL）。控制台登录框填 **运营登录名**（`login_name`，常见 `admin`），**不是邮箱**。

查当前运营账号：

```sh
cd /opt/shield
docker compose -f deploy/compose.yaml --env-file deploy/.env exec -T postgres \
  psql -U shield -d shield -c "SELECT login_name, email, role FROM users WHERE role = 'operator';"
```

**推荐：一条脚本重置**（与 control 启动建运营同一套 argon2id 参数）：

```sh
cd /opt/shield
sudo ./scripts/reset-operator-password.sh '你的新密码8到72位'
# 或指定登录名: sudo OPERATOR_LOGIN_NAME=admin ./scripts/reset-operator-password.sh
```

改 nginx、只重启了 proxy、或**主控服务器重启后**若 `/v1/auth/login` 或 `/v1/branding` 报 **502**，先恢复 API（`control` 与 `proxy` 共用网络栈；勿 `restart proxy` 或 parallel `restart proxy control`）：

```sh
sudo /opt/shield/scripts/compose-reload-proxy-control.sh
curl -sS http://127.0.0.1/healthz
```

运营**没有**自助忘密邮件；客户忘密见登录页「忘记密码」（须配置 SMTP）。更多陷阱见 [install-upgrade-pitfalls.md](install-upgrade-pitfalls.md)。

| 变量 / 选项 | 含义 |
| --- | --- |
| `SHIELD_INSTALL_ROOT` | 安装目录，默认 `/opt/shield` |
| `SHIELD_REF` | 分支，默认 `main` |
| `--no-install` | 只覆盖源码，不执行 `install.sh` |
| `--no-down` | 保留选项；当前默认已不整栈 down |

**自检控制台是否已换新前端包**（`console/dist` 不在 Git 里，必须在主控上构建）：

```sh
grep smtpFromPlaceholder /opt/shield/console/src/locales/zh-Hans.json
# 新版应含 noreply{'@'}yourgame.com（vue-i18n 须转义 @）

grep -o 'index-[^"]*\.js' /opt/shield/console/dist/index.html
curl -sk https://127.0.0.1/ | grep -o 'index-[^"]*\.js'
```

两行 `index-*.js` 应一致；若页面仍报 `SyntaxError: 10` 而 hash 不变，说明仍是旧 `dist`，请确认安装日志里有 `==> 构建控制台` 与 `==> 控制台入口脚本:`。

仅重建控制台、不覆盖源码时（**源码已是新版**的前提下）：

```sh
cd /opt/shield
rm -rf console/dist console/node_modules
sudo SHIELD_REBUILD_CONSOLE=1 ./install.sh
```

克隆仓库开发的主控可用 `git pull origin main` 后执行上一段。

**整站清空重装**（实例与数据库一并删除）：先备份 `deploy/.env`，再 `cd /opt/shield/deploy && docker compose --env-file .env down -v`，然后重命名或删除 `/opt/shield`，重新执行首次安装的 `curl … install.sh`。

试用证书只适合不经 CDN、直连源站时打开面板。生产上更常见的是 **CDN 对外 HTTPS、源站 HTTP 回源**，见下一节。

### CDN 回源（推荐）

主控安装后会同时打开 **80** 和 **443**：

| 端口 | 用途 |
| --- | --- |
| **80** | 明文 HTTP，给 **CDN 回源**（面板、`/healthz`、`/v1/*`） |
| **443** | HTTPS + 试用证书，仅用于不经 CDN 直连源站调试 |

典型接法：

1. 域名解析到 **CDN**（不要对公众直接暴露源站 IP，若可以）。
2. CDN 配置 **HTTPS** 证书（例如 Let's Encrypt，由 CDN 申请即可）。
3. CDN **回源协议 HTTP**，回源地址 **主控公网 IP:80**。
4. CDN 对 **`/healthz`、`/v1/*`、控制台静态资源** 做动态转发，**不要缓存** `POST`（节点心跳）和 API。
5. 运营人员可用 **`http://源站IP`** 打开面板（80），也可用 **`https://域名`**（CDN）或 **`https://源站IP`**（443 试用证）。
6. **创建节点**时，安装命令里的 **`--control-url` 始终是 `https://…`**（与当前浏览器里的主机名一致；从 HTTP 打开面板时也会写成 `https://主机`，默认 443），不会生成 `http://`。
7. 节点经 CDN 连主控时，校验的是 **CDN 证书**；不经 CDN 时连 **443 试用证**，由 `node.sh` 建立信任。
8. 在运营设置 **「CDN 与公网域名（安装）」** 填写 **控制台公网 URL**（浏览器登录用的 HTTPS 地址，如 `https://panel.example.com`）。PC SDK **SessionURL** 默认推导为 **`https://api.{主域}/v1/session`**（上例 `https://api.example.com/v1/session`）。域名就绪后在「CDN 与公网域名」点 **一键重打包**（约 5～20 分钟，**会先保存当前控制台 URL 再执行**）：仅在主控机 **覆盖** `deploy/sdk/shield-sdk.zip`（GitHub Release 不变）。请为 `api.{主域}` 配置 DNS/CDN 与证书。

   **SSH 手动重打包**（与一键重打包相同脚本，适合超时或排错）：

   ```bash
   cd /opt/shield
   export SHIELD_CONSOLE_PUBLIC_URL='https://panel.example.com'
   sudo -E bash ./scripts/repack-sdk-pc-sessionurl.sh
   ```

   更完整的说明见 [sdk-release-ops.md](sdk-release-ops.md#3-域名就绪后只改-sessionurl不重新下-github)。

源站 443 上的试用证书可以保留，仅给联调；节点与游戏客户端应对外只认 CDN 域名。

**替换源站 HTTPS**：把受信任的证书与私钥放到 `deploy/certs/proxy.crt`、`deploy/certs/proxy.key`（覆盖试用证），再执行 `sudo bash install.sh` 重建/重载反代；**不会**改写已有 `deploy/.env`。这只影响 **主控对外的 HTTPS（①）**，见下表。

### 证书与连接（三块，别混）

| # | 谁连谁 | 用的证 | 和 `proxy.crt` 关系 |
| --- | --- | --- | --- |
| ① | 浏览器 / 节点 → **主控**（面板、`/v1/*`、心跳） | 反代 `deploy/certs/proxy.crt`，或 CDN 上的证 | **就是这张**（不经 CDN 直连 443 时为试用自签） |
| ② | 玩家 SDK → **主控引导** `POST /v1/session` | SessionURL 的 HTTPS（生产多为 `https://api.域名`，走 **CDN/公网 CA**） | **无关**；SDK 用系统根校验引导 |
| ③ | 玩家 SDK → **节点** `拨号IP:nodePort` | 节点 `server.crt` + 引导里下发的**会话客户端证** | **无关**；隧道用主控签发的节点 CA / 实例 CA，不用 `proxy.crt` |

换源站 `proxy.crt` 后，**节点连主控**若从试用改为正规证，建议再执行一次节点页 **`node.sh`**；玩家进隧道一般只要 SessionURL 与引导正常，**不用**在玩家设备上装 `proxy.crt`。

### 节点一条命令

在主控页面创建节点。页面只显示一次安装命令，到**那台节点机器**上整行粘贴执行。命令形如：

```sh
curl -fsSL https://github.com/freejbgo/SDK/raw/main/node.sh -o node.sh && chmod +x node.sh && ./node.sh --control-url 'https://主控' ...
```

节点系统范围与主控相同，需要 systemd，架构是 x86_64 或 aarch64。装好后等心跳出现，再在主控点信任。真网 A4/A5 建议至少两台节点。

启用 **节点入站 IP 黑/白名单** 时，节点机需要 **`ipset` 与 `iptables`/`ip6tables`**；`node.sh` 会在缺包时安装。老节点可再执行一次节点页安装命令补齐，见 [install-upgrade-pitfalls.md](install-upgrade-pitfalls.md)。

经 CDN 且 `--control-url` 为 `https://域名` 时，节点校验 CDN 的公网证书，一般不必写 `/etc/shield/control.crt`。
不经 CDN、直连源站 `https://IP` 时，试用证书是一张服务器证书，没有 CA 标记。CentOS、RHEL、Rocky、Alma 的系统信任包只收录 CA，这张证书进不去。节点安装时把它写到 `/etc/shield/control.crt`，服务用 `SSL_CERT_FILE` 校验主控。源站换成受信任证书后，再执行一次节点命令。连不上主控时，脚本会写明是没有解析到 IPv4、超时、连接被拒绝、证书不受信任，还是 `/healthz` 正文不是 ok。节点只通过 IPv4 连接主控。

### 拨号地址、出口 IP 与多 IP

创建节点时表单里填写 **`dialAddrs` / `egressIps`**（可多行；至少一条 IPv4 拨号），可选 **`dialAddrs6` / `egressIps6`**（与主列表地址族互补，须成对）。字段约束速查见 [platform-integration.md § 运营节点四数组](platform-integration.md#运营节点四数组速查)。**主机名**由主控自动生成内部名（`*.shield.internal`，仅 TLS 证书用，**不需要**公网 DNS）。

| 字段 | 谁用 | 含义 |
| --- | --- | --- |
| **拨号地址** | 玩家 SDK | 隧道要连的公网 **IP**（再加规则里的公网端口）。全局唯一，不能两台节点重复。 |
| **出口 IP** | 运营 / 源站对白名单 | **客户游戏服日志里看到的隧道来源 IP**。NAT、多线时可能与拨号 IP 不同；**不是**客户游戏服自己的 IP。 |

典型关系：玩家连 **拨号 IP:nodePort** → 节点转发 → 源站日志里常见 **出口 IP**。只有一块公网 IP 时，拨号与出口可先填相同，装节点后在源站日志核对再改。同一台机器多个公网 IP：在同一节点上多行录入（条数一致），仍是一个节点、一张证书；引导里会展开为多个 `accessPoint`，SDK 自动探测与切换。

**不是**用「拨号 / 出口分离」藏第二块 IP 防扫描；出口列用于记录与校验（例如禁止把转发规则的源站填成节点自己的拨号/出口地址）。

### 客户配什么、运营配什么

| 角色 | 配置内容 |
| --- | --- |
| **客户** | 实例、密钥、`Shield_Init`；转发规则（**本地端口** + **源站** host:port）。**不**选节点、**不**填节点 IP。 |
| **运营** | 节点（区域、运营商、拨号/出口、节点组）、安装 `node.sh`、心跳、**信任**；把实例绑到独享节点组（可选）。 |

全平台共用 **一个** SessionURL（如 `https://api.主域/v1/session`）；实例用 **UUID + 密钥** 区分，主控只下发该实例的规则与合格节点列表。

### 节点重装（主控删掉节点后，机器上程序还在）

主控「删除节点」只删**平台记录**与证书关系，**不会** SSH 到机器卸载 `node-agent`。要在同一台机器上**换一个新节点**（新 ID / 新密钥）或**覆盖重装**，在节点上 **root** 执行主控「创建节点」页复制的**整条** `node.sh …` 即可；脚本会重写 `/etc/shield/node.secret`、`server.crt` 等并 `systemctl restart shield-node-agent`。一般**不需要**先手动删目录。

若要彻底清空再装（可选）：`systemctl stop shield-node-agent` 后删除 `/etc/shield/node.secret`、`/etc/shield/node.json`、`/etc/shield/server.crt`、`/etc/shield/server.key`，再执行新安装命令。`node.sh` **不会**自动升级二进制；要换新版本节点程序，重新跑一遍安装命令会重新编译并覆盖 `/usr/local/bin/node-agent`。

### 节点增删与改 IP

| 变更 | 客户侧 | 运营侧 |
| --- | --- | --- |
| 新增 / 删除节点、换拨号 IP | 一般**不用**改编集成；`Init` 与部分运行中刷新会重新拉引导。改**规则**后往往需游戏 **重新 Init**。 | 新建节点、信任；删节点前确认仍有合格节点承接端口。 |
| 改节点上的 IP 列表 | 同上 | 控制台/API 支持 **`PATCH /v1/operator/nodes/:id`** 修改 `name`、拨号/出口四列表、区域、运营商、节点组；**不可改 `host`**（证书 CN）。改拨号后须在节点机器实际监听新地址。 |
| 源站 IP 白名单 | 若客户防火墙只允许隧道来源，应放行运营登记的 **出口 IP**；节点变更后需运营同步名单 | 在节点列表维护准确的出口 IP |

已签发的会话证书在到期前不会因停用实例或删节点而立即作废；紧急止血可 **停用实例**、**吊销密钥**、**冻结客户**（见下节）。

### 安全与 CC（当前产品能力）

| 机制 | 作用 |
| --- | --- |
| **IP / 地区访问** | 运营 → **IP 访问控制**（或 `GET|PUT /v1/operator/security/ip-access`）。三块：**主控**、**玩家引导**（`/v1/session`）、**节点入站**（Linux 节点黑/白名单，白名单仅 GOST 监听 TCP 端口）。**按实例**覆盖：运营 `GET|PUT /v1/operator/instances/{id}/ip-access/session|node-ingress`；客户控制台/API 同源 `GET|PUT /v1/instances/{id}/ip-access/session|node-ingress`（地区树 `GET /v1/ip-access/geo-catalog`）。多实例共节点时节点入站按 **forward 监听端口**（心跳 `portPolicies`）。**绿场**首次部署时 `install.sh` / 容器入口会自动 **`control migrate`**（嵌入包内当前最高版本，现为 **`020_customer_max_instances.sql`**）；尚未运营、空库部署**不必**单独写「升级 migrate」步骤。详 [edge-protection-proposal.md](edge-protection-proposal.md)。IP：每行 **单址 / CIDR / 起止范围**（IPv4/IPv6），条数不限（PUT 体上限 16 MiB）。**地区**：按大洲（`cont:AS`）或国家/地区（`ct:HK`）勾选；**中国大陆 / 香港 / 澳门 / 台湾** 分列（与 CDNfly 同类用法）。与 IP 列表 **OR** 合并判断。**地区 GeoIP 全自动**：`control serve` 每日 **`04:00`**（`SHIELD_GEOIP_UPDATE_TZ`，默认上海）从公共镜像拉取 **Country mmdb + 国家网段表** 并热加载，**无需运营配置 License Key**。若你有自有 MaxMind 账户，可设 **`SHIELD_GEOIP_LICENSE_KEY`** 改走官方源。可选 **`SHIELD_GEOIP_COUNTRY_DB`** 指定落盘路径（默认 `/var/lib/shield/geoip/GeoLite2-Country.mmdb`）。节点入站地区黑名单由主控展开网段经心跳下发。手动：`control geoip-update`。地区目录：`GET /v1/operator/security/ip-access/geo-catalog`。默认 `open`；`blacklist` 拒绝匹配项；`whitelist` 仅允许匹配项。403 `ip_not_allowed`。**不做 CAPTCHA。** |
| **`POST /v1/session` 限流** | 同一客户端 IP：**60 秒内最多 30 次**引导；超出 **429**，不签发证书（主要挡刷 API / CDN 入口）。 |
| **`POST /v1/auth/login` 限流** | 同一客户端 IP **30 次 / 60s**；同一 **loginName** **15 次 / 60s**；超出 **429**（先于未授权响应，减轻撞库/NAT 下单账号刷接口）。 |
| **`POST /v1/auth/register` 限流** | 同一客户端 IP **30 次 / 60s**；超出 **429**（在注册开关检查之前计数，减轻批量开户）。 |
| **`POST /v1/auth/forgot-password` 限流** | 同一 IP **10 次 / 60s**；同一归一化邮箱 **3 次 / 小时**；超出 **429**。 |
| **每应用设备数（device_limit）** | 未过期引导会话按 **不同设备**（`device_key`；默认同 `platform` + 客户端 IP，可选 `deviceId` 区分同 NAT 多开）计 **设备数上限**。达限则新引导 **code 0**。同一 `device_key` 再次引导会替换旧行。用量页展示 **活跃会话** 与 **设备数上限**（控制台称「应用」）。库字段 `concurrency_limit` 与 `device_limit` 同步，不再单独对外配置。释放：证书到期（约 1h）、**`POST /v1/session/release`**，或 SDK **`Stop`/重 `Init`**。 |
| **每客户可建应用数** | `users.max_instances`（运营可按客户设置）或全局 **`trial_max_instances`**（设置 → 默认可建应用数）。仅统计 **`status=active` 且 `expire_at > now()`** 的应用（**停用不占名额**，可新建；再启用时若已满则 **403** `instance_cap_reached`）。`expired` 与已过期时间戳不占。创建已满 **403** `instance_cap_reached`。 |
| **带宽 Mbps** | 仅展示，**不**在隧道上限速切断。 |
| **运营止血** | **停用应用**、**吊销密钥**、**冻结客户**。 |

流量打到 **节点公网端口** 的 CC / flood：需在 **CDN/WAF、机房高防、节点机防火墙（安全组 / iptables）** 上处理；客户若要在游戏内封某个玩家，应在 **源站** 按 SDK 提供的真实客户端 IP（引导体中的 `clientIp` / PC clink 的 `dunGetClientIP`）自行封禁，不由 Shield 后台代填。

**告警 Webhook**（`alertWebhookUrl`）：保存与投递前做 SSRF 校验（拒绝 loopback、RFC1918、链路本地、元数据 IP；拒绝十进制 IP 字面量等绕过）。出站 POST **不跟随重定向**，**30s** 超时，拨号阶段解析 DNS 并逐项拒绝私网地址。

### 1. 控制面（手工，与上面等价）

```sh
cp deploy/.env.example deploy/.env
(cd deploy && ./gencerts.sh)
docker compose -f deploy/compose.yaml --env-file deploy/.env up --build -d
(cd deploy && ./test.sh)
```

- 栈内：**Postgres + Redis + control + nginx**（无 node-agent）。
- 对外 **80**（HTTP）与 **443**（HTTPS）；DB 不映射到宿主机。 
 详见 [deploy/README.md](../deploy/README.md)。

### 2. 证明网（实验室）

```sh
docker compose -f proof/compose.yaml up --build -d
(cd proof && ./test.sh)
```

两栈运行后：`./scripts/compose-smoke.sh` · [proof/README.md](../proof/README.md)

### 4. HTTP 留档（可选）

```sh
export SHIELD_INSTANCE_ID='…'
export SHIELD_INSTANCE_KEY='…'
export SHIELD_CA='deploy/certs/proxy.crt'
./scripts/acceptance-field-kit.sh --http
```

设备数配额：`--http-p907`、`--http-p948` 或 
`./scripts/acceptance-field-kit.sh --all-local-p948`（需实例 `device_limit=1`）。 
说明：[acceptance-field-runbook.md](acceptance-field-runbook.md)。

### 5. §15 真网

```sh
./scripts/acceptance-field-kit.sh --print-only
```

按序打开 [acceptance-index.md](acceptance-index.md) 中 A1–A8 手册。留档目录：`docs/acceptance-records/`（勿提交密钥）。

### 邮件（SMTP，可选）

运营台 **设置 → 邮件** 可开启发信，用于：

- 客户 **忘记密码**（登录页链接 → 邮件内 `/reset-password?token=…`）
- **注册邮箱验证**（设置里打开「邮箱验证」后，注册邮件含 `/verify-email?token=…`；未验证不能登录）
- **告警邮件**（与 Webhook 相同的新增节点离线 / 实例即将到期事件）

在 control 容器/进程环境配置（示例）：

| 变量 | 说明 |
| --- | --- |
| `SHIELD_SMTP_HOST` | SMTP 主机 |
| `SHIELD_SMTP_PORT` | 端口（常用 587） |
| `SHIELD_SMTP_USER` / `SHIELD_SMTP_PASSWORD` | 认证 |
| `SHIELD_SMTP_FROM` | 默认发件人（可被运营台 `smtpFrom` 覆盖） |

运营台还需填写 **控制台公网 URL**（通常与 CDN HTTPS 一致）和可选 **运营告警邮箱**。未配置 SMTP 时，忘密接口返回 503，控制台会提示未启用；开启「邮箱验证」但未配 SMTP 时，注册会返回 503。

### 人工包月（无在线支付）

不做客户账单页、自助续费或支付网关。**开通与续期都在运营后台手工操作即可**：

| 你想做的事 | 运营后台 |
| --- | --- |
| 新客户能用、新应用默认天数/配额 | **客户** → **默认套餐**；或 **设置** → 新应用试用默认（天数、每应用设备数、默认可建应用数、带宽） |
| 限制客户能建几个应用 | **客户** → **应用数上限**；或 **设置** → **默认可建应用数** |
| 不开注册、运营代开户 | **客户** → **创建客户账号**（登录名 + 联系邮箱 + 初始密码；客户用登录名登录） |
| 客户自己建应用 | 打开 **注册**；客户登录后在 **我的应用** 里创建 |
| 代客户操作整台自助台 | **客户** → **以客户身份进入**（应用/密钥/规则/SDK 与客户本人相同；顶栏 **返回运营台**；勿在代登时改密） |
| 收款后延长期限（包月） | **全部应用** → **编辑** → 改 **到期时间**、**设备数上限**、带宽、节点组 |
| 暂停服务 | **停用应用**；或 **客户** → **冻结**（无法登录） |
| 恢复服务 | **启用** / **解冻**；过期应用须先把 **到期时间** 改到未来再启用 |
| 删账号 | **客户** → **删除**（会级联删掉该客户下全部应用与密钥） |
| 只删某一个应用 | **全部应用** 列表 **删除**，或进入应用 **管理** |

无需额外「计费模块」；`expire_at` 到期后会话与引导按规格拒绝，你在后台改时间即视为续费。

### 数据库定时备份（可选）

运营台 **设置 → 数据库备份** 可开启每日 `pg_dump` 全库备份（自定义格式 `.dump`），指定目录、每日执行时间（主控本地时区）与保留天数；也可 **立即备份**（会先保存当前表单中的备份目录与时间，再执行 `pg_dump`）。`install.sh` 会创建可写的 `deploy/backups/`；compose 把它挂到容器内 `/var/lib/shield/backups`。control 镜像内需有 `postgresql-client`；升级源码后若备份报 `pg_dump` 失败，在 `deploy/` 下执行 `docker compose build control && docker compose up -d control`。

**GeoIP 自动更新（与运营台「保存」无关）**：由 compose 环境变量 `SHIELD_GEOIP_UPDATE_TIME`（默认 `04:00`）与 `SHIELD_GEOIP_UPDATE_TZ`（默认 `Asia/Shanghai`）决定，不按运营台时区字段改。验证：主控机 `cd deploy && docker compose exec control control geoip-update`（成功时 stdout 一行 `geoip update: ok /var/lib/shield/geoip/...`；`exec` 不会写入 `docker compose logs control`）；定时成功时在 serve 日志里可见 `geoip update: ok`；`docker compose exec control ls -la /var/lib/shield/geoip/` 应有 `GeoLite2-Country.mmdb` 且 mtime 近期。

## 集成速查

| SDK | 说明 |
| --- | --- |
| 控制台下载 | 登录后顶部 **「下载 SDK」** 或应用详情页：统一下载 `shield-sdk.zip`（客户与运营均可） |
| 多客户/多应用 | 同一主控共用 **一个** SessionURL；**应用 UUID（InstanceID）+ 密钥** 在 `Shield_Init` 区分租户，主控只返回该应用的规则与节点 |
| `Shield_*` | Windows/Android/iOS demo：`demo/windows` 等 |
| clink 兼容 | [sdk-core-v2-clink.md](sdk-core-v2-clink.md) |
| 鸿蒙 | [demo/harmonyos/clink_entry](../demo/harmonyos/clink_entry/README.md) |
| 客户逐步说明 | 包内 [sdk-integration-guide.md](sdk-integration-guide.md)（解压后首选） |
| 矩阵 | [platform-integration.md](platform-integration.md) |

**交付标准**：[sdk-unified-pack.md](sdk-unified-pack.md) · 操作步骤：[sdk-release-ops.md](sdk-release-ops.md)。  
CI 产出**一个**全平台 `shield-sdk.zip`；`install.sh` 下载到 `deploy/sdk/`、校验、并按主控地址重链 PC 库。控制面镜像不内置 SDK；无全量包则安装失败。见 [sdk-release-ops.md](sdk-release-ops.md)。

游戏 **只连本机**；密钥与源站不进客户端 UI。

## 研发（非运维必跑）

[DEV-GATES.md](DEV-GATES.md) · [release-checklist.md](release-checklist.md)
