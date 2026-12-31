# 安装 / 升级 / 部署：常见陷阱

运维向速查。完整流程见 [operator-guide.md](operator-guide.md)。

## 做什么用哪条命令

| 目的 | 正确做法 | 错误做法 |
| --- | --- | --- |
| **首次装主控** | `curl … install.sh && ./install.sh` | 手工只 `docker compose up` 而没生成 `.env`/证书/SDK |
| **已装主控，吃新代码** | 任意目录：`curl …/upgrade-control-source.sh` → `sudo ./upgrade-control-source.sh`（默认改 `/opt/shield`；脚本会 **restart proxy control**） | 先 `cd /opt/shield` 再执行（多余）；或再跑首次 `install.sh`（不会拉新 tar） |
| **只重建控制台** | 源码已新：`SHIELD_REBUILD_CONSOLE=1 ./install.sh` | 以为重跑 `curl install.sh` 会更新 GitHub 上的 main |
| **换节点/重装节点** | 主控新建节点 → 复制**新**整行 `node.sh` 到节点机 root 执行 | 删主控记录后仍用旧安装命令（旧 secret 已作废） |
| **整站废弃重来** | 备份 `.env` → `compose down -v` → 删 `/opt/shield` → 首次 install | 日常升级时执行 `down -v`（**会删 Postgres/Redis 命名卷**） |

## 数据会不会丢

| 场景 | 风险 |
| --- | --- |
| **`upgrade-control-source.sh`（当前版）** | 先拉 tar 再 **pg_dump**；不整栈 `down`；备份到 `/root/shield-backup-*/shield-pre-upgrade.sql`。若实例/节点/客户用户均为 0，会 **DROP DATABASE** 后整库导入备份（不能向已有 migrate 的库直灌 dump）。**首次**出现 `Volume shield-pg-data Created` 表示新卷空库，需靠备份恢复或迁旧卷。 |
| **旧版升级脚本 + 旧 compose（无 Postgres 卷）** | `docker compose down` 会删掉容器内数据库 → 后台变「空」。若有该次备份 SQL，可手工 `psql` 导入恢复。 |
| **`docker compose down -v`** | 删除命名卷 → **数据库与 Redis 持久数据全没**。仅用于「整站清空重装」。 |
| **只执行 `install.sh`（不先 upgrade 覆盖源码）** | **不删库**，但也不会更新 `control`/`console` 源码，你以为升了其实没有。 |

## SDK 包与版本号

| 现象 | 原因 / 处理 |
| --- | --- |
| 下载页版本显示 `main` | `deploy/sdk/shield-sdk.json` 仍是占位；升级脚本在元数据过时时会 **自动拉 GitHub Release**（需主控能访问 `github.com`）。 |
| 无 Release / 无外网 | 预置全量 `deploy/sdk/shield-sdk.zip` + 配套 json，或 `SHIELD_SDK_PREFETCH_URL`；见 [sdk-release-ops.md](sdk-release-ops.md)。 |
| 客户下的 zip | 与 `deploy/sdk/` 挂载同一文件，**没有**「内测包 / 正式包」两套下载接口。 |

## 节点侧

| 说明 |
| --- |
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
| nginx 日志 `directory index of .../console/ is forbidden` | `deploy/nginx.conf` 的 `location /` 须有 **`index index.html;`**（main 已含）；改完后 **`docker compose … restart proxy control`**（勿只 restart proxy）。 |
| 只执行了 `restart proxy` 后 **`/v1/*` 502** | `control` 与 `proxy` **共用网络命名空间**；执行 **`docker compose … restart proxy control`** 或 **`up -d`**。 |
| 升级末尾 **「控制面未在预期时间内就绪」**，proxy 日志 `connect() failed (111) … 127.0.0.1:8080` | `compose up --build` 后 **control 可能仍为 Running**（未挂当前 proxy 网络栈）。新版 `install.sh` 会 **`force-recreate control`**；升级脚本即使 `install.sh` 失败也会 **restart proxy control**。现场：`cd /opt/shield && docker compose -f deploy/compose.yaml --env-file deploy/.env restart proxy control` |
| 恢复 SQL 后运营密码不对 | 库内哈希与 `.env` 不一致；用 **`scripts/reset-operator-password.sh`**（登录名常见 `admin`，见 [operator-guide.md](operator-guide.md#运营密码从备份恢复库后登不上)）。 |
| `curl /v1/branding` 为 200 但 `/` 为 403 | 同上，是静态页配置问题，不是数据库或 control。 |

## 相关脚本

| 脚本 | 作用 |
| --- | --- |
| `install.sh` | 首次安装；已有目录时 bootstrap 会 **转调** 安装目录内旧 `install.sh`（不拉新源码） |
| `scripts/upgrade-control-source.sh` | 覆盖源码 + 备份 + `SHIELD_REBUILD_CONSOLE=1 install.sh` |
| `scripts/upgrade-backup-postgres.sh` | 仅 pg_dump（被 upgrade 调用） |
| `scripts/upgrade-restore-postgres-if-empty.sh` | 客户/实例数为 0 时尝试恢复 |
| `node.sh` | 节点一条命令安装/覆盖 |
| `scripts/reset-operator-password.sh` | 恢复库后重置运营控制台密码 |
| `scripts/status.sh` | 本机栈与目录粗检 |