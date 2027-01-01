# 安装 / 升级 / 部署：常见陷阱

运维向速查。完整流程见 [operator-guide.md](operator-guide.md)。

## 做什么用哪条命令

| 目的 | 正确做法 | 错误做法 |
| --- | --- | --- |
| **首次装主控** | `curl … install.sh && ./install.sh` | 手工只 `docker compose up` 而没生成 `.env`/证书/SDK |
| **主控/节点服务器重启后后台 502** | 节点靠 `shield-node-agent` 开机自启。主控须 Docker 开机自启，且 control 要重新挂到 proxy 网络栈。先执行 `sudo /opt/shield/scripts/compose-reload-proxy-control.sh`；升级后会安装 `shield-control.service`，在主机或 Docker 再次启动时自动做这件事。 | 只重启机器、指望 `restart: unless-stopped` 自己恢复 `/v1`（control 与 proxy 共用网络栈，容易留下 nginx 活着、8080 没人听）。 |
| **已装主控，吃新代码** | 任意目录：`curl …/upgrade-control-source.sh` → `sudo ./upgrade-control-source.sh`（成功时 **nginx reload**；失败时用 `compose-reload-proxy-control.sh`） | 先 `cd /opt/shield` 再执行（多余）；或 `restart proxy control`（会拆 **network_mode: service:proxy**） |
| **只重建控制台** | 源码已新：`SHIELD_REBUILD_CONSOLE=1 ./install.sh` | 以为重跑 `curl install.sh` 会更新 GitHub 上的 main |
| **换节点/重装节点** | 主控新建节点 → 复制**新**整行 `node.sh` 到节点机 root 执行 | 删主控记录后仍用旧安装命令（旧 secret 已作废） |
| **整站废弃重来** | 备份 `.env` → `compose down -v` → 删 `/opt/shield` → 首次 install | 日常升级时执行 `down -v`（**会删 Postgres/Redis 命名卷**） |

## 数据会不会丢

| 场景 | 风险 |
| --- | --- |
| **`upgrade-control-source.sh`（当前版）** | 先拉 tar 再 **pg_dump**；不整栈 `down`；备份到 `/root/shield-backup-*/shield-pre-upgrade.sql`。若实例/节点/客户用户均为 0，会 **DROP DATABASE** 后整库导入备份（不能向已有 migrate 的库直灌 dump）。**首次**出现 `Volume shield-pg-data Created` 表示新卷空库，需靠备份恢复或迁旧卷。 |
| **旧版升级脚本 + 旧 compose（无 Postgres 卷）** | `docker compose down` 会删掉容器内数据库 → 后台变「空」。若有该次备份 SQL，可手工 `psql` 导入恢复。 |
| **`docker compose down -v`** | 删除命名卷 → **数据库与 Redis 持久数据全没**。仅用于「整站清空重装」。 |
| **只执行 `install.sh`（不先 upgrade 覆盖源码）** | **不删库**，但也不会更新 `control`/`console`/`sdk-release` 等；PC 重链会报缺目录或 SDK 校验失败。 |

## SDK 包与版本号

| 现象 | 原因 / 处理 |
| --- | --- |
| 下载页版本显示 `main` | `deploy/sdk/shield-sdk.json` 仍是占位；升级脚本在元数据过时时会 **自动拉 GitHub Release**（需主控能访问 `github.com`）。 |
| 升级后报 SDK 完整性 / 缺 `linux-x64/README.txt` | 本地仍是 **v1** 全量 zip，而校验规则已是 **2.x 客户文档布局**。先 `unset SHIELD_SDK_SKIP_FETCH` 并设 `SHIELD_SDK_RELEASE_TAG=v2.0.0` 重跑 `install.sh`，或重新跑已包含 `sdk-release` 同步的 `upgrade-control-source.sh`。 |
| 无 Release / 无外网 | 预置全量 `deploy/sdk/shield-sdk.zip` + 配套 json，或 `SHIELD_SDK_PREFETCH_URL`；见 [sdk-release-ops.md](sdk-release-ops.md)。 |
| 客户下的 zip | 与 `deploy/sdk/` 挂载同一文件，**没有**「内测包 / 正式包」两套下载接口。 |
| 新建规则一直 400，提示检查名称/端口/源站，但表单看起来合法 | 旧版 control 在解析完 JSON 后把正常的 EOF 当成多余正文，**任意合法规则都会 `invalid_body`**。升级到含该修复的 control 镜像并重建容器后再试。若变成 500，查 control 日志里的 `generate_series` 类型错误（须带 `::int`）。 |

## 节点侧

| 说明 |
| --- |
| **节点入站 IP 黑/白名单**（平台或实例 `node_ingress`）依赖 Linux **`ipset`** 与 **`iptables`/`ip6tables`**；`node.sh` 会在缺包时安装。已装节点若从未跑过新版 `node.sh`，可再执行一次主控节点页的安装命令以补齐依赖。 |
| 主控 **删除节点** 不会卸载节点机上的 `node-agent` / systemd。 |
| 在同一台机器 **覆盖安装**：用新节点的 `node.sh` 整行即可（重写 `/etc/shield/*` 并重启服务）。 |
| **没有**单独「节点升级按钮」；要新版本二进制请再跑一遍安装命令（会重编/覆盖 `node-agent`）。 |
| 拨号/出口 IP 变更可在主控 **PATCH 节点**；不必重装，除非换证书/新节点 ID。 |

## 迁移与 schema

- `control/migrations/*.sql` 只在 **空库** 上顺序执行；**不支持**旧生产库在线升级。
- 绿场策略：停服 → 备份 → 新装或恢复 SQL → 控制台里 **重建** 客户/实例/节点；节点机 **重新执行** `node.sh`。

## 控制台 `/` 返回 403

| 现象 | 处理 |
| --- | --- |
| nginx 日志 `directory index of .../console/ is forbidden` | `deploy/nginx.conf` 的 `location /` 须有 **`index index.html;`**（main 已含）；改完后 **`scripts/compose-reload-proxy-control.sh`**（勿 `restart proxy` 或 parallel `restart proxy control`）。 |
| 只执行了 `restart proxy` 后 **`/v1/*` 502** | `control` 与 `proxy` **共用网络命名空间**；执行 **`/opt/shield/scripts/compose-reload-proxy-control.sh`**。 |
| 主控服务器重启后登录页能开，但 **`GET /v1/branding` 502** | Docker 会拉起容器，但 **不会**按 compose `depends_on` 保证 control 挂到新的 proxy 网络栈。立刻执行 **`compose-reload-proxy-control.sh`**。装过新版 `install.sh` 后，`shield-control.service` 会在主机或 Docker 再次启动时自动重挂。节点机：`systemctl is-enabled shield-node-agent` 应为 enabled。 |
| `restart proxy control` 报 **cannot join network of a non running container** | 并行 restart 时 proxy 先停；用 **`compose-reload-proxy-control.sh`**（stop control → restart proxy → force-recreate control）。 |
| 升级末尾 **「控制面未在预期时间内就绪」**，proxy 日志 `connect() failed (111) … 127.0.0.1:8080` | `install.sh` 会 **`force-recreate control`**；失败时升级脚本会跑 **`compose-reload-proxy-control.sh`**。 |
| 恢复 SQL 后运营密码不对 | 库内哈希与 `.env` 不一致；用 **`scripts/reset-operator-password.sh`**（登录名常见 `admin`，见 [operator-guide.md](operator-guide.md#运营密码从备份恢复库后登不上)）。 |
| `curl /v1/branding` 为 200 但 `/` 为 403 | 同上，是静态页配置问题，不是数据库或 control。 |
| 浏览器 **`/` 403**、`/favicon.ico` **500** | 403：确认 `deploy/nginx.conf` 含 `index index.html` 且 **`compose-reload-proxy-control.sh`**；确认宿主机有 `console/dist/index.html`。500：库中无 `system_settings` 行 → 新版 control 启动会补插；或 `curl /v1/branding` 应 200 而非 500。 |
| 升级成功但浏览器仍 **403** | 源站自检：`curl -sI http://127.0.0.1/ \| head -1` 应为 **200**。若为 403：`sudo /opt/shield/scripts/compose-reload-proxy-control.sh`；仍 403 则 `SHIELD_REBUILD_CONSOLE=1 /opt/shield/install.sh`。走 CDN 时再查 CDN 是否拦 `/` 或未回源 80。 |

## 相关脚本

| 脚本 | 作用 |
| --- | --- |
| `install.sh` | 首次安装；已有目录时 bootstrap 会 **转调** 安装目录内旧 `install.sh`（不拉新源码） |
| `scripts/upgrade-control-source.sh` | 覆盖源码 + 备份 + `SHIELD_REBUILD_CONSOLE=1 install.sh` |
| `scripts/compose-reload-proxy-control.sh` | 安全重载 proxy+control（**勿** parallel `restart proxy control`） |
| `scripts/boot-control-stack.sh` | 开机或 Docker 重启后拉起栈并重挂 control（由 `shield-control.service` 调用） |
| `scripts/upgrade-backup-postgres.sh` | 仅 pg_dump（被 upgrade 调用） |
| `scripts/upgrade-restore-postgres-if-empty.sh` | **无**运营/客户/实例/节点时从备份恢复；仅有 `admin` 等新装状态**不会**触发 |
| `node.sh` | 节点一条命令安装/覆盖 |
| `scripts/reset-operator-password.sh` | 恢复库后重置运营控制台密码 |
| `scripts/status.sh` | 本机栈与目录粗检 |